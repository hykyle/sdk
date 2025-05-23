package core

import (
	"context"

	"github.com/kyle-hy/sdk/core/concurrency"
	"github.com/kyle-hy/sdk/core/pb"
	"github.com/kyle-hy/sdk/core/sender"
	"github.com/kyle-hy/sdk/core/user"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/sdk/errors"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"

	"github.com/golang/protobuf/proto"
)

// Dispatcher 请求分发
type Dispatcher struct {
	// handlerMux map[string]*handleEntry
	defaultCC concurrency.Controller
	container *handlerContainer
}

// NewDispatcher ...
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		container: newMessageHandlerContainer(),
		defaultCC: concurrency.NewPureGoroutineCC(),
	}
}

// RecvAndExec ...
func (m *Dispatcher) RecvAndExec(ctx context.Context, sender sender.Sender, upstream *pb.Upstream) {
	var enteredRoomModule *ModuleManager
	if len(upstream.RoomId) != 0 {
		modules := m.getRegisteredModules()
		enteredRoomModule = modules[upstream.Path]
	}

	m.moduleExec(ctx, upstream, enteredRoomModule, sender)
}

func (m *Dispatcher) moduleExec(ctx context.Context, upstream *pb.Upstream, enteredRoomModule *ModuleManager, sender sender.Sender) {
	fwCtx := makeCtxParamFromStream(ctx, upstream, enteredRoomModule, sender)
	handleEntry, cc := m.container.getHandleEntry(upstream.Path, utils.MessageName(upstream.BodyName))
	if handleEntry == nil {
		if upstream.BodyName == proto.MessageName((*pb.Ping)(nil)) {
			handlePingMsg(fwCtx, upstream)
			return
		}
		zlog.Warn("upstream handler not found. ", zap.String("module", upstream.Path),
			zap.Reflect("upstream", upstream))
		return
	}

	// 检查是否授权
	if !utils.GetAuth(fwCtx) && !handleEntry.AuthFree() {
		zlog.Warn("not authorize", utils.LogFieldsFromCtx(fwCtx)...)
		return
	}

	switch upstream.BodyName {
	case proto.MessageName((*pb.LeaveRoom)(nil)):
		// 退出已不存在房间或用户不在房间时，忽略请求
		if handleLeaveRoomMsg(fwCtx, upstream) {
			return
		}
	case proto.MessageName((*pb.EnterRoom)(nil)):
		// 进房协议先处理gateway进房逻辑
		if handleEnterRoomMsg(fwCtx, enteredRoomModule, upstream) {
			return
		}
	case proto.MessageName((*pb.Ping)(nil)):
		handlePingMsg(fwCtx, upstream)
		return
	default:
	}

	runner := newUpstreamRunner(fwCtx, upstream, handleEntry)
	if cc != nil {
		_ = cc.Exec(runner)
	} else {
		_ = m.defaultCC.Exec(runner)
	}
}

func handleEnterRoomMsg(fwCtx *CtxParam, enteredRoomModule *ModuleManager, upstream *pb.Upstream) bool {
	if upstream.Uid == "" {
		zlog.Warn("uid is empty", utils.LogFieldsFromCtx(fwCtx)...)
		return true
	}

	// 用户已进入房间时，忽略请求
	if fwCtx.Room() == nil {
		fwCtx.room = enteredRoomModule.roomMgr.HandleEnter(fwCtx.Context)
		u, ok := user.UserMgr.GetUser(fwCtx.UID())
		if ok {
			u.SetModuleRoomID(fwCtx.ModuleName(), fwCtx.RoomID())
		} else {
			zlog.Warn("not found user", utils.LogFieldsFromCtx(fwCtx)...)
		}
		return false
	}
	member, found := fwCtx.Room().GetMember(fwCtx.UID())
	if !found || member.ConnID != upstream.ConnId {
		fwCtx.room = enteredRoomModule.roomMgr.HandleEnter(fwCtx.Context)
		u, ok := user.UserMgr.GetUser(fwCtx.UID())
		if ok {
			u.SetModuleRoomID(fwCtx.ModuleName(), fwCtx.RoomID())
		} else {
			zlog.Warn("not found user", utils.LogFieldsFromCtx(fwCtx)...)
		}
	} else if !enteredRoomModule.alwaysCallback {
		zlog.Info("do not callback. alwaysCallback is false", utils.LogFieldsFromCtx(fwCtx)...)
		return true
	}
	return false
}

func handleLeaveRoomMsg(fwCtx *CtxParam, upstream *pb.Upstream) bool {
	_ = upstream // 满足框架接口的同时消除告警
	if fwCtx.Room() == nil {
		zlog.Info("room not exist", utils.LogFieldsFromCtx(fwCtx)...)
		return true
	}
	_, found := fwCtx.Room().GetMember(fwCtx.UID())
	if !found {
		zlog.Info("not in room", utils.LogFieldsFromCtx(fwCtx)...)
		return true
	}

	u, ok := user.UserMgr.GetUser(fwCtx.UID())
	if ok {
		u.DeleteModuleRoomID(fwCtx.ModuleName(), fwCtx.RoomID())
	} else {
		zlog.Warn("not found user", utils.LogFieldsFromCtx(fwCtx)...)
	}
	return false
}

func handlePingMsg(fwCtx *CtxParam, upstream *pb.Upstream) bool {
	downstream := buildDownStream(fwCtx.Context, proto.MessageName((*pb.Pong)(nil)), upstream.ContentType, upstream.Body)
	downstream.ConnId = fwCtx.ConnID()
	downstream.ContentType = upstream.ContentType
	fwCtx.sender.Send(upstream.ContentType, downstream)
	return true
}

// Start ...
func (m *Dispatcher) Start() error {
	err := m.container.init()
	if err != nil {
		return err
	}
	return nil
}

// RegisterModule ...
func (m *Dispatcher) RegisterModule(register *ModuleManager) error {
	return m.container.RegisterModule(register)
}

// getRegisteredModules ...
func (m *Dispatcher) getRegisteredModules() map[string]*ModuleManager {
	return m.container.GetRegisteredModules()
}

// SetHandlerWrapper ...
func (m *Dispatcher) SetHandlerWrapper(wrapper HandlerWrapper) {
	m.container.wrapper = wrapper
}

// Report .
func (m *Dispatcher) Report() map[string]interface{} {
	rp := map[string]interface{}{}
	modules := m.getRegisteredModules()
	for _, module := range modules {
		report := module.roomMgr.Report()
		if report != nil {
			rp["module-"+module.moduleName] = report
		}
	}
	return rp
}

type handlerContainer struct {
	modules    map[string]*ModuleManager
	wrapper    HandlerWrapper
	handlerMux map[string]*handleEntry // 优化做法，平铺module内的handlerMux
}

// getHandleEntry 获取处理函数
func (r *handlerContainer) getHandleEntry(path string, bodyName utils.MessageName) (handler, concurrency.Controller) {
	if entry, ok := r.handlerMux[getHandlerMuxKey(path, bodyName)]; ok {
		return entry, entry.cc
	}
	return nil, nil
}

func getHandlerMuxKey(bodyName string, name utils.MessageName) string {
	return bodyName + ":" + name.String()
}

// newMessageHandlerContainer 新建Dispatcher
func newMessageHandlerContainer() *handlerContainer {
	return &handlerContainer{
		modules:    make(map[string]*ModuleManager),
		handlerMux: make(map[string]*handleEntry),
	}
}

func (r *handlerContainer) init() error {
	for _, manager := range r.modules {
		for key, entry := range manager.handlerMux() {
			if _, ok := r.handlerMux[key]; ok {
				return errors.ErrMessageRegistered
			}

			if manager.Wrapper() != nil {
				entry.Wrap(manager.Wrapper())
			}

			if r.wrapper != nil {
				entry.Wrap(r.wrapper)
			}
			r.handlerMux[key] = entry
			zlog.Info(key)
		}
	}
	return nil
}

// GetModule 获取已注册模块
func (r *handlerContainer) GetModule(moduleName string) (*ModuleManager, error) {
	if mod, ok := r.modules[moduleName]; ok {
		return mod, nil
	}
	return nil, errors.ErrModuleNotFound
}

// getRegisteredModules 获取已注册模块
func (r *handlerContainer) GetRegisteredModules() map[string]*ModuleManager {
	return r.modules
}

// RegisterModule 注册模块
func (r *handlerContainer) RegisterModule(moduleManager *ModuleManager) error {
	if r.modules == nil {
		r.modules = make(map[string]*ModuleManager)
	}
	if _, ok := r.modules[moduleManager.moduleName]; ok {
		return errors.ErrModuleRegistered
	}
	r.modules[moduleManager.moduleName] = moduleManager
	return nil
}
