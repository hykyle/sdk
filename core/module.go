package core

import (
	"context"
	"fmt"

	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/concurrency"
	"github.com/kyle-hy/sdk/core/pb"
	"github.com/kyle-hy/sdk/core/room"
	"github.com/kyle-hy/sdk/core/user"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/sdk/errors"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"

	"github.com/golang/protobuf/proto"
)

// ModuleManager 模块管理器
type ModuleManager struct {
	moduleName     string                  // 模块名称
	moduleCC       concurrency.Controller  // 模块并发控制器
	handleEntries  map[string]*handleEntry // 协议注册容器
	wrapper        HandlerWrapper          // 函数包装
	roomMgr        *room.Manager           // 模块房间管理
	roomCallback   RoomCallbackController  // 房间事件回调
	alwaysCallback bool
}

// NewModuleManager ...
func NewModuleManager(moduleName string) *ModuleManager {
	manager := &ModuleManager{
		moduleName: moduleName,
	}
	return manager
}

// RoomMgr 获取房间管理对象
func (m *ModuleManager) RoomMgr() *room.Manager {
	return m.roomMgr
}

// Wrapper 获取处理函数Wrapper
func (m *ModuleManager) Wrapper() HandlerWrapper {
	return m.wrapper
}

// SetConcurrency 注册模块默认并发控制器
func (m *ModuleManager) SetConcurrency(cc concurrency.Controller) {
	if cc != nil {
		m.moduleCC = cc
	}
}

// SetHandlerWrapper ...
func (m *ModuleManager) SetHandlerWrapper(wrapper HandlerWrapper) {
	m.wrapper = wrapper
}

func (m *ModuleManager) handlerMux() map[string]*handleEntry {
	return m.handleEntries
}

// RegRoomController 注册房间控制对象，对象实现RoomController接口
func (m *ModuleManager) RegRoomController(controller RoomCallbackController, opt ...RegRoomOption) {
	options := &RegRoomOptions{}
	for _, o := range opt {
		o(options)
	}
	m.roomMgr = room.NewRoomManager(m.moduleName)
	m.roomCallback = controller
	m.alwaysCallback = options.EnterRoomAlwaysCallback
	m.initRoomHandler()
}

func (m *ModuleManager) initRoomHandler() {
	// 进入模块房间
	name := utils.MessageName(proto.MessageName((*pb.EnterRoom)(nil)))
	m.RegHandleFunc(name, func(ctx *CtxParam, data interface{}) error {
		ctx.SetLogSendBody(utils.SendNeedLogging(ctx, utils.Unset))
		enter := data.(*pb.EnterRoom)
		return m.roomCallback.OnEnter(ctx, &EnterRoom{
			ExtraStr:   enter.ExtraStr,
			ExtraBytes: enter.ExtraBytes,
		})
	}, m.roomMgr.DecodeEnter)

	// 离开模块房间
	name = utils.MessageName(proto.MessageName((*pb.LeaveRoom)(nil)))
	m.RegHandleFunc(name, func(ctx *CtxParam, data interface{}) error {
		ctx.SetLogSendBody(utils.SendNeedLogging(ctx, utils.Unset))
		defer m.roomMgr.HandleLeave(ctx)
		leave := data.(*pb.LeaveRoom)
		return m.roomCallback.OnLeave(ctx, &LeaveRoom{
			ExtraStr:        leave.ExtraStr,
			ExtraBytes:      leave.ExtraBytes,
			LeaveRoomReason: LeaveRoomReason(leave.Reason),
		})
	}, m.roomMgr.DecodeLeave)

	// 模块房间内透传
	name = utils.MessageName(proto.MessageName((*pb.Passthrough)(nil)))
	m.RegHandleFunc(name, func(ctx *CtxParam, data interface{}) error {
		ctx.SetLogSendBody(utils.SendNeedLogging(ctx, utils.Unset))
		pt := data.(*pb.Passthrough)
		pt.From = ctx.UID()
		pt.FromConnID = ctx.ConnID()
		return ctx.sendInRoom(pt.To, pt, user.Include(pt.ToConnID))
	}, m.roomMgr.DecodePassthrough)
}

// RegHandleFunc 注册Message相应处理函数
func (m *ModuleManager) RegHandleFunc(messageName utils.MessageName, handler HandleFunc, decode DecodeFunc, opt ...RegHandleOption) {
	options := NewRegHandleOptions()
	for _, o := range opt {
		o(options)
	}

	if m.handleEntries == nil {
		m.handleEntries = make(map[string]*handleEntry)
	}

	var cc concurrency.Controller
	if options.Concurrency != nil {
		cc = options.Concurrency
	}
	if cc == nil {
		cc = m.moduleCC
	}
	key := getHandlerMuxKey(m.moduleName, messageName)
	m.handleEntries[key] = makeHandleEntry(handler, decode, cc, options.AuthFree)
}

func (m *ModuleManager) logFields(roomID, uid string, pb proto.Message) []zap.Field {
	fs := []zap.Field{
		zap.String("module", m.moduleName),
		zap.String("roomID", roomID),
		zap.String("name", proto.MessageName(pb)),
		zap.Reflect("body", pb),
	}
	if len(uid) > 0 {
		fs = append(fs, zap.String("uid", uid))
	}
	return fs
}

// 编码包体
func (m *ModuleManager) encode(contentType string, data proto.Message) ([]byte, error) {
	marshaller := codec.DefaultCodec.GetEncoder(contentType)
	if marshaller == nil {
		err := fmt.Errorf("not found encoder for content type:%s", contentType)
		return nil, err
	}
	return marshaller.Marshal(data)
}

// Send 房间内单播接口
func (m *ModuleManager) Send(roomID, uid string, data proto.Message) error {
	rm := m.roomMgr.GetRoom(roomID)
	if rm == nil {
		return errors.ErrRoomNotExists
	}
	member, ok := rm.GetMember(uid)
	if !ok {
		return errors.ErrNotInRoom
	}

	// 打印发送的数据
	if sdk.sendLog == utils.Enable {
		zlog.Info("send msg in room", m.logFields(roomID, uid, data)...)
	}

	connID := member.ConnID
	do := func(agent *user.Agent) {
		// 编码包体
		msg, err := m.encode(agent.GetContentType(), data)
		if err != nil {
			zlog.Warn("encode content err. "+err.Error(), zap.String("type", agent.GetContentType()))
			return
		}

		// 发送下行数据
		downstream := &pb.Downstream{
			Path:        m.moduleName,
			ConnId:      connID,
			RoomId:      roomID,
			Uid:         uid,
			BodyName:    proto.MessageName(data),
			ContentType: agent.GetContentType(),
			UserAgent:   agent.GetUserAgent(),
			Body:        msg,
		}
		agent.Sender.Send(agent.GetContentType(), downstream)
	}

	u, ok := user.UserMgr.GetUser(member.UID)
	if !ok {
		zlog.Warn("user not found", m.logFields(roomID, uid, data)...)
		return errors.ErrUserNotOnline
	}
	u.WalkAgents(do)

	return nil
}

// Broadcast 模块房间内广播
func (m *ModuleManager) Broadcast(roomID string, data proto.Message, opt ...RoomBcOption) error {
	var option RoomBcOptions
	for _, o := range opt {
		o(&option)
	}
	excludeMap := make(map[string]bool)
	for _, uid := range option.excludes {
		excludeMap[uid] = true
	}

	msgs := map[string][]byte{} // 缓存序列化后的数据
	rm := m.roomMgr.GetRoom(roomID)
	if rm == nil {
		return errors.ErrRoomNotExists
	}

	// 打印发送的数据
	if sdk.sendLog == utils.Enable {
		zlog.Info("Broadcast msg in room", m.logFields(roomID, "", data)...)
	}

	members := rm.GetMembers()
	for _, member := range members {
		if _, ok := excludeMap[member.UID]; ok {
			continue
		}

		connID := member.ConnID
		uid := member.UID
		do := func(agent *user.Agent) {
			// 获取缓存的序列化数据,一种编码只序列化一次
			msg, ok := msgs[agent.GetContentType()]
			if !ok {
				d, err := m.encode(agent.GetContentType(), data)
				if err != nil {
					return
				}
				msgs[agent.GetContentType()] = d
				msg = d
			}

			// 发送下行数据
			downstream := &pb.Downstream{
				Path:        m.moduleName,
				ConnId:      connID,
				RoomId:      roomID,
				Uid:         uid,
				BodyName:    proto.MessageName(data),
				ContentType: agent.GetContentType(),
				UserAgent:   agent.GetUserAgent(),
				Body:        msg,
			}
			agent.Sender.Send(agent.GetContentType(), downstream)
		}

		u, ok := user.UserMgr.GetUser(member.UID)
		if ok {
			u.WalkAgents(do)
		}
	}
	return nil
}

// KickMember 房间踢人请求接口
// 踢人动作会向被踢用户下发pb.LeaveRoom协议，
// 原因是pb.LeaveRoomReason_Kick；并且会调用已注册的OnLeave回调。
func (m *ModuleManager) KickMember(roomID, uid string, extraStr string, extraBytes []byte) error {
	leaveRoomMsg := &pb.LeaveRoom{
		Uid:        uid,
		Reason:     pb.LeaveRoomReason_Kick,
		ExtraStr:   extraStr,
		ExtraBytes: extraBytes,
	}

	rm := m.roomMgr.GetRoom(roomID)
	if rm == nil {
		return errors.ErrRoomNotExists
	}

	member, ok := rm.GetMember(uid)
	if !ok {
		return errors.ErrNotInRoom
	}

	ctx := utils.SetConnID(context.Background(), member.ConnID)
	ctx = utils.SetRoomID(ctx, roomID)
	ctx = utils.SetUID(ctx, uid)
	if m.roomCallback != nil {
		_ = m.roomCallback.OnLeave(&CtxParam{
			Context: ctx,
			room:    rm,
			module:  m,
		}, &LeaveRoom{
			ExtraStr:        extraStr,
			ExtraBytes:      extraBytes,
			LeaveRoomReason: LeaveRoomReason(pb.LeaveRoomReason_Kick),
		})
	}
	m.roomMgr.HandleLeave(ctx)
	return m.Send(roomID, uid, leaveRoomMsg)
}

// AddRoomTask 往模块内添加可执行的任务，按RoomID哈希到module的协程池，
// 带sdk的room上下文,若room已释放则返回错误、添加任务失败.
func (m *ModuleManager) AddRoomTask(roomID string, handle RoomTaskHandler) error {
	rm := m.roomMgr.GetRoom(roomID)
	if rm == nil {
		return errors.ErrRoomNotExists
	}
	ctx := utils.SetRoomID(context.Background(), roomID)
	rctx := &RoomTaskContext{
		ctx:    ctx,
		room:   rm,
		module: m,
	}
	runnable := NewCustomRunnable(ctx, func(ctx context.Context) error {
		handle(rctx)
		return nil
	})

	return m.moduleCC.Exec(runnable)
}

// AddTask 往模块内添加可执行的任务, 按hashKey哈希到module的协程池、如：roomID、uid等
func (m *ModuleManager) AddTask(hashKey string, handle TaskHandler) error {
	ctx := utils.SetHashKey(context.Background(), hashKey)
	tctx := &TaskContext{
		ctx: ctx,
	}
	runnable := NewCustomRunnable(ctx, func(ctx context.Context) error {
		handle(tctx)
		return nil
	})

	return m.moduleCC.Exec(runnable)
}
