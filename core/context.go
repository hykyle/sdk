package core

import (
	"context"
	"fmt"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/pb"
	"github.com/kyle-hy/sdk/core/room"
	"github.com/kyle-hy/sdk/core/sender"
	"github.com/kyle-hy/sdk/core/user"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/sdk/errors"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

// CtxParam 上下文对象
type CtxParam struct {
	// 服务上下文
	Context     context.Context
	room        *room.Room
	module      *ModuleManager
	sender      sender.Sender
	logSendBody bool
}

// SetLogSendBody 设置发包的日志开关
func (c *CtxParam) SetLogSendBody(logSendBody bool) {
	c.logSendBody = logSendBody
}

// Room 获取房间信息，返回空表明没有进入房间
func (c *CtxParam) Room() *room.Room {
	return c.room
}

// InRoom 判断用户是否已进入房间
func (c *CtxParam) InRoom() bool {
	return c.room != nil
}

// UID 获取uid信息
func (c *CtxParam) UID() string {
	return utils.MustGetUID(c)
}

// TentantID 获取租户id信息
func (c *CtxParam) TentantID() int64 {
	return utils.MustGetTentantID(c)
}

// RoomID 获取RoomID信息, 没有进入房间返回空字符串
func (c *CtxParam) RoomID() string {
	if c.room == nil {
		return ""
	}
	return utils.MustGetRoomID(c)
}

// ModuleName 获取模块名
func (c *CtxParam) ModuleName() string {
	return utils.MustGetPath(c)
}

// BodyName 协议的bodyName，相当于uri的作用。每个pb的message会有一个对应
// 的body name。通过proto.MessageName接口获得。
func (c *CtxParam) BodyName() string {
	return utils.MustGetBodyName(c)
}

// ConnID 链接ID，每个用户链接上来会分配一个ConnID与Websocket链接绑定。当
// Websocket链接重连时，ConnID会改变。
func (c *CtxParam) ConnID() string {
	return utils.MustGetConnID(c)
}

// Seq 获取Sequence
func (c *CtxParam) Seq() int64 {
	return utils.MustGetSeq(c)
}

// UserAgent 获取userAgent
func (c *CtxParam) UserAgent() string {
	return utils.MustGetUserAgent(c)
}

// ContentType 获取contentType
func (c *CtxParam) ContentType() string {
	return utils.MustGetContentType(c)
}

// SendInRoomJSON 房间内单播json接口
func (c *CtxParam) sendInRoom(uid string, data proto.Message, opts ...user.Option) error {
	if c.room == nil {
		return errors.ErrRoomNotExists
	}

	member, ok := c.room.GetMember(uid)
	if !ok {
		return errors.ErrNotInRoom
	}

	if c.logSendBody {
		zlog.Info("send msg to user", append(utils.LogFieldsFromCtx(c.Context), zap.String("uid", uid),
			zap.String("name", proto.MessageName(data)), zap.Reflect("data", data))...)
	}

	do := func(agent *user.Agent) {
		// 编码包体
		msg, err := c.encode(agent.GetContentType(), data)
		if err != nil {
			zlog.Warn("encode content err. "+err.Error(), zap.String("type", agent.GetContentType()))
			return
		}

		// 发送下行数据
		downstream := buildDownStream(c.Context, proto.MessageName(data), agent.GetContentType(), msg)
		downstream.ConnId = agent.GetConnID()
		if downstream.Uid != agent.GetUID() {
			downstream.Uid = agent.GetUID()
			downstream.Seq = 0
		}
		agent.Sender.Send(agent.GetContentType(), downstream)
	}

	u, ok := user.UserMgr.GetUser(member.UID)
	if !ok {
		fs := append(utils.LogFieldsFromCtx(c.Context),
			zap.String("touid", uid),
			zap.String("bodyName", proto.MessageName(data)),
			zap.Reflect("body", data))
		zlog.Warn("user not found", fs...)
		return errors.ErrUserNotOnline
	}
	u.WalkAgents(do, opts...)
	return nil
}

// SendInRoom 房间内单播接口
func (c *CtxParam) SendInRoom(uid string, data proto.Message, opts ...user.Option) error {
	return c.sendInRoom(uid, data, opts...)
}

// reply回复消息
func (c *CtxParam) reply(contentType string, data proto.Message) error {
	if c.logSendBody {
		fields := append(utils.LogFieldsFromCtx(c.Context),
			zap.String("replyName", proto.MessageName(data)),
			zap.Reflect("body", data))
		zlog.Info("send msg", fields...)
	}

	return c.send(c.sender, contentType, data)
}

// Authorize 原路回复消息
func (c *CtxParam) Authorize(auth bool) {
	c.sender.SetAuth(auth)
}

// Reply 原路回复消息
func (c *CtxParam) Reply(data proto.Message) error {
	contenType := utils.MustGetContentType(c)
	return c.reply(contenType, data)
}

func (c *CtxParam) send(sender sender.Sender, contentType string, data proto.Message) error {
	msg, err := c.encode(contentType, data)
	if err != nil {
		return err
	}
	return sender.Send(contentType, buildDownStream(c.Context, proto.MessageName(data), contentType, msg))
}

func (c *CtxParam) encode(contentType string, data proto.Message) ([]byte, error) {
	var encoder = codec.DefaultCodec.GetEncoder(contentType)
	if encoder == nil {
		err := fmt.Errorf("not found encoder for content type:%s", contentType)
		return nil, err
	}
	return encoder.Marshal(data)
}

// RoomBcOptions ...
type RoomBcOptions struct {
	excludes   []string
	disableLog bool
}

// RoomBcOption ...
type RoomBcOption func(opt *RoomBcOptions)

// ExcludeUIDList 广播忽略UID选项
func ExcludeUIDList(uids []string) RoomBcOption {
	return func(opt *RoomBcOptions) {
		opt.excludes = uids
	}
}

// RoomBroadcast 房间广播
func (c *CtxParam) RoomBroadcast(data proto.Message, opt ...RoomBcOption) error {
	if c.room == nil {
		return errors.ErrRoomNotExists
	}

	if c.logSendBody {
		fs := []zap.Field{
			zap.String("module", c.module.moduleName),
			zap.String("roomID", c.room.GetRoomID()),
			zap.String("name", proto.MessageName(data)),
			zap.Reflect("body", data),
		}
		zlog.Info("broadcast msg", fs...)
	}

	var option RoomBcOptions
	for _, o := range opt {
		o(&option)
	}
	excludeMap := make(map[string]bool)
	for _, uid := range option.excludes {
		excludeMap[uid] = true
	}

	msgs := map[string][]byte{} // 缓存序列化后的数据
	doWalkAgent := func(agent *user.Agent) {
		// 获取缓存的序列化数据,一种编码只序列化一次
		msg, ok := msgs[agent.GetContentType()]
		if !ok {
			d, err := c.encode(agent.GetContentType(), data)
			if err != nil {
				return
			}
			msgs[agent.GetContentType()] = d
			msg = d
		}

		// 发送下行数据
		downstream := buildDownStream(c.Context, proto.MessageName(data), agent.GetContentType(), msg)
		downstream.ConnId = agent.GetConnID()
		if downstream.Uid != agent.GetUID() {
			downstream.Uid = agent.GetUID()
			downstream.Seq = 0
		}
		agent.Sender.Send(agent.GetContentType(), downstream)
	}

	doWalkMember := func(uid string, mber *room.Member) {
		u, ok := user.UserMgr.GetUser(uid)
		if ok {
			u.WalkAgents(doWalkAgent)
		}
	}
	c.room.WalkMembers(doWalkMember, excludeMap)

	return nil
}

// EnterRoomBroadcast 进房事件广播
func (c *CtxParam) EnterRoomBroadcast(extraStr string, extraBytes []byte) error {
	enter := &pb.EnterRoom{
		Uid:        c.UID(),
		UserAgent:  c.UserAgent(),
		ExtraStr:   extraStr,
		ExtraBytes: extraBytes,
	}
	return c.RoomBroadcast(enter)
}

// LeaveRoomBroadcast 出房事件广播
func (c *CtxParam) LeaveRoomBroadcast(reason LeaveRoomReason, extraStr string, extraBytes []byte) error {
	leave := &pb.LeaveRoom{
		Uid:        c.UID(),
		Reason:     pb.LeaveRoomReason(reason),
		UserAgent:  c.UserAgent(),
		ExtraStr:   extraStr,
		ExtraBytes: extraBytes,
	}
	return c.RoomBroadcast(leave)
}

// Deadline ...
func (c *CtxParam) Deadline() (deadline time.Time, ok bool) {
	return c.Context.Deadline()
}

// Done ...
func (c *CtxParam) Done() <-chan struct{} {
	return c.Context.Done()
}

// Err ...
func (c *CtxParam) Err() error {
	return c.Context.Err()
}

// Value ...
func (c *CtxParam) Value(key interface{}) interface{} {
	return c.Context.Value(key)
}

func makeCtxParamFromStream(ctx context.Context, stream *pb.Upstream, module *ModuleManager, sender sender.Sender) *CtxParam {
	ctx = utils.SetUID(ctx, stream.Uid)
	ctx = utils.SetRoomID(ctx, stream.RoomId)
	ctx = utils.SetBodyName(ctx, stream.BodyName)
	ctx = utils.SetPath(ctx, stream.Path)
	ctx = utils.SetConnID(ctx, stream.ConnId)
	ctx = utils.SetSeq(ctx, stream.Seq)
	ctx = utils.SetContentType(ctx, stream.ContentType)
	ctx = utils.SetUserAgent(ctx, stream.UserAgent)
	ctx = utils.SetTentantID(ctx, stream.TentantID)
	var rm *room.Room
	if module != nil && module.RoomMgr() != nil {
		rm = module.RoomMgr().GetRoom(stream.RoomId)
	}
	return &CtxParam{
		Context: ctx,
		module:  module,
		room:    rm,
		sender:  sender,
	}
}

// Context 上下文对象，包含请求内的上下文信息，并提供下行包发送接口，可原路返回下行消息
type Context struct {
	ctx *CtxParam
}

// NewContext 创建, 无需用户调用，由生成代码调用
func NewContext(ctx *CtxParam) *Context {
	return &Context{ctx: ctx}
}

// Context 返回标准Context接口对象
func (c *Context) Context() context.Context {
	return c.ctx.Context
}

// Room 获取房间信息，返回空表明没有进入房间
func (c *Context) Room() *room.Room {
	return c.ctx.Room()
}

// InRoom 判断用户是否已进入房间
func (c *Context) InRoom() bool {
	return c.ctx.InRoom()
}

// UID 获取uid信息
func (c *Context) UID() string {
	return c.ctx.UID()
}

// TentantID 获取租户id信息
func (c *Context) TentantID() int64 {
	return c.ctx.TentantID()
}

// RoomID 获取RoomID信息, 没有进入房间返回空字符串
func (c *Context) RoomID() string {
	return c.ctx.RoomID()
}

// ModuleName 获取模块名
func (c *Context) ModuleName() string {
	return c.ctx.ModuleName()
}

// BodyName 协议的bodyName，相当于uri的作用。每个pb的message会有一个对应
// 的body name。通过proto.MessageName接口获得。
func (c *Context) BodyName() string {
	return utils.MustGetBodyName(c.ctx)
}

// ConnID 链接ID，每个用户链接上来会分配一个ConnID与Websocket链接绑定。当
// Websocket链接重连时，ConnID会改变。
func (c *Context) ConnID() string {
	return utils.MustGetConnID(c.ctx)
}

// Seq 获取Sequence
func (c *Context) Seq() int64 {
	return utils.MustGetSeq(c.ctx)
}

// Reply 回复类型消息
func (c *Context) Reply(data proto.Message) error {
	return c.ctx.Reply(data)
}

// Authorize 授权连接通行
func (c *Context) Authorize(auth bool) {
	c.ctx.Authorize(auth)
}

// SendInRoom 房间内单播接口
func (c *Context) SendInRoom(uid string, data proto.Message, opts ...user.Option) error {
	return c.ctx.SendInRoom(uid, data, opts...)
}

// RoomBroadcast 房间内广播接口
func (c *Context) RoomBroadcast(data proto.Message, opt ...RoomBcOption) error {
	return c.ctx.RoomBroadcast(data, opt...)
}

// EnterRoomBroadcast 进房事件广播
func (c *Context) EnterRoomBroadcast(extraStr string, extraBytes []byte) error {
	return c.ctx.EnterRoomBroadcast(extraStr, extraBytes)
}

// LeaveRoomBroadcast 出房事件广播
func (c *Context) LeaveRoomBroadcast(reason LeaveRoomReason, extraStr string, extraBytes []byte) error {
	return c.ctx.LeaveRoomBroadcast(reason, extraStr, extraBytes)
}

func buildDownStream(ctx context.Context, bodyName, contentType string, msg []byte) *pb.Downstream {
	downstream := &pb.Downstream{
		ContentType: contentType,
		BodyName:    bodyName,
		Body:        msg,
	}
	if roomID, ok := utils.GetRoomID(ctx); ok {
		downstream.RoomId = roomID
	}
	if path, ok := utils.GetPath(ctx); ok {
		downstream.Path = path
	}
	if connID, ok := utils.GetConnID(ctx); ok {
		downstream.ConnId = connID
	}
	if uid, ok := utils.GetUID(ctx); ok {
		downstream.Uid = uid
	}
	if seq, ok := utils.GetSeq(ctx); ok {
		downstream.Seq = seq
	}
	if userAgent, ok := utils.GetUserAgent(ctx); ok {
		downstream.UserAgent = userAgent
	}
	return downstream
}
