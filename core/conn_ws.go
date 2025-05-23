package core

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/protobuf/proto"
	"github.com/gorilla/websocket"
	cutils "github.com/kyle-hy/common/utils"
	"github.com/kyle-hy/component/claims"
	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/pb"
	"github.com/kyle-hy/sdk/core/user"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/zlog"
	"go.uber.org/atomic"
	"go.uber.org/zap"
)

// NewSendTextEvent .
func NewSendTextEvent(msg []byte) *SendEvent {
	return &SendEvent{
		t:   websocket.TextMessage,
		msg: msg,
	}
}

// NewSendBinaryEvent .
func NewSendBinaryEvent(msg []byte) *SendEvent {
	return &SendEvent{
		t:   websocket.BinaryMessage,
		msg: msg,
	}
}

// NewConnection ...
func NewConnection(conn *websocket.Conn, ctx *gin.Context) *Connection {
	c := &Connection{
		sendQueue: make(chan *SendEvent, 2*1024),
		conn:      conn,
		connID:    cutils.UUID(),
	}
	jwtClaims, err := claims.ParseToken(ctx)
	if err == nil {
		c.auth = true
		c.tentantID = jwtClaims.Tid
	}
	zlog.Debug("new conn", zap.String("connIP", conn.RemoteAddr().String()), zap.String("connID", c.connID))
	return c
}

// Connection ...
type Connection struct {
	Module           string
	seq              int64
	sendQueue        chan *SendEvent
	conn             *websocket.Conn
	connID           string
	tentantID        int64
	mutex            sync.Mutex
	frameTicker      *time.Ticker
	closed           atomic.Bool
	frameID          int64
	pingFrameID      int64
	checkPingFrameID int64

	// 与连接绑定的相关数据
	uid         string
	contentType string
	userAgent   string // 三端标识 pc mobile web
	auth        bool   //
}

// 重置与连接绑定的相关数据
func (c *Connection) reset() {
	c.uid = ""
	c.userAgent = ""
	c.contentType = ""
	c.auth = false
}

// Run ...
func (c *Connection) Run() {
	go c.readPump()
	go c.writePump()

	c.frameTicker = time.NewTicker(frameInterval)
	defer func() {
		c.frameTicker.Stop()
		zlog.Debug("run stop", zap.String("connID", c.connID))
	}()

	for {
		if c.closed.Load() {
			break
		}

		select {
		case <-c.frameTicker.C:
			c.Frame()
		}
	}
}

// Frame .
func (c *Connection) Frame() {
	c.frameID++

	if c.frameID >= c.checkPingFrameID {
		c.checkPingFrameID = c.frameID + int64(checkPingInterval/frameInterval)

		c.CheckPing()
	}
}

// CheckPing .
func (c *Connection) CheckPing() {
	pingElapseTime := time.Duration(c.frameID-c.pingFrameID) * frameInterval
	if pingElapseTime < pingTimeout {
		return
	}
	zlog.Info("ping time out", c.logFields()...)
	c.Close(true)
}

func (c *Connection) logFields() []zap.Field {
	return []zap.Field{
		zap.String("connID", c.connID),
		zap.String("uid", c.uid),
		zap.String("userAgent", c.userAgent),
		zap.String("contentType", c.contentType),
	}
}

// 默认 TextMessage 为json协议,BinaryMessage为protobuf协议
func (c *Connection) readPump() {
	defer func() {
		c.Close(false)
		zlog.Debug("read stop", zap.String("connID", c.connID))
	}()

	for {
		if c.closed.Load() {
			break
		}

		msgType, msg, err := c.conn.ReadMessage()
		if err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived) {
			}
			zlog.Info("read pump error. "+err.Error(), c.logFields()...)
			break
		}

		var upstream pb.Upstream
		var contentType, codec = codec.DefaultCodec.GetDecoderByMsgType(msgType)
		if codec == nil {
			zlog.Warn("not found decoder for message ", zap.Int("type", msgType))
			continue
		}
		err = codec.Unmarshal(msg, &upstream)
		if err != nil {
			zlog.Warn(err.Error())
			continue
		}

		// 数据类型
		if upstream.ContentType == "" {
			upstream.ContentType = contentType
		}

		// 容错处理，前端有可能切换登录账号但不切换连接。
		// 因此需要在用户变更时，清空用户与连接的绑定，由后续流程重新绑定
		if c.uid != upstream.Uid && c.uid != "" && upstream.Uid != "" {
			user.UserMgr.DeleteUserAgent(c.uid, c.userAgent, c.connID)
			c.reset()
			zlog.Info("unbind uid from conn", zap.String("coonID", c.connID), zap.String("uid", c.uid))
		}

		// 连接未绑定时，绑定连接到用户
		if c.uid == "" && len(upstream.Uid) > 0 {
			c.uid = upstream.Uid
			c.userAgent = upstream.UserAgent
			c.contentType = upstream.ContentType
			old := user.UserMgr.SetUser(c.uid, c)
			if old != nil {
				// 发送多端互斥被踢下线消息
				multiOnlineKickNotice(old)
				old.Close(false)
			}
			zlog.Info("bind uid to conn", zap.String("coonID", c.connID), zap.String("uid", c.uid))
		}

		// 任何一条消息都视为ping
		c.pingFrameID = c.frameID

		if len(upstream.Uid) == 0 {
			upstream.Uid = c.uid
		}
		upstream.ConnId = c.connID
		upstream.TentantID = c.tentantID
		if sdk.recvLog == utils.Enable && upstream.BodyName != proto.MessageName((*pb.Ping)(nil)) {
			zlog.Info("upstream", utils.UpstreamWithoutBody(&upstream)...)
		}

		ctx := context.Background()
		ctx = utils.SetGlobalLogSwitch(ctx, sdk.recvLog, sdk.recvLog)
		if sdk.auth {
			ctx = utils.SetAuth(ctx, c.auth)
		}
		sdk.dispatcher.RecvAndExec(ctx, c, &upstream)
	}
}

func (c *Connection) writePump() {
	defer func() {
		c.Close(true)
		zlog.Debug("write stop", zap.String("connID", c.connID))
	}()

	for {
		s, ok := <-c.sendQueue
		if !ok {
			break
		}

		c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := c.conn.WriteMessage(s.t, s.msg); err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived) {
			}
			zlog.Info("write pump error. "+err.Error(), c.logFields()...)
			break
		}
	}
}

// Send 发送数据
func (c *Connection) Send(contentType string, downstream *pb.Downstream) error {
	if sdk.sendLog == utils.Enable && downstream.BodyName != proto.MessageName((*pb.Pong)(nil)) {
		zlog.Info("downstream", utils.LogFieldsFromDownstream(downstream)...)
	}

	switch contentType {
	case codec.ContentTypeJSON:
		return c.SendJSON(downstream)
	case codec.ContentTypePB:
		return c.SendPB(downstream)
	}
	return fmt.Errorf("unknown content type:%s", contentType)
}

// SendJSON 发送json协议数据
func (c *Connection) SendJSON(downstream *pb.Downstream) error {
	downstream.TentantID = c.tentantID
	marshaller := codec.DefaultCodec.GetEncoder(downstream.ContentType)
	if marshaller == nil {
		err := fmt.Errorf("not found encoder for content type:%s", downstream.ContentType)
		return err
	}
	b, err := marshaller.Marshal(downstream)
	if err != nil {
		return err
	}

	c.SendText(b)
	return nil
}

// SendPB 发送protobuffer协议数据
func (c *Connection) SendPB(downstream *pb.Downstream) error {
	downstream.TentantID = c.tentantID
	marshaller := codec.DefaultCodec.GetEncoder(downstream.ContentType)
	if marshaller == nil {
		err := fmt.Errorf("not found encoder for content type:%s", downstream.ContentType)
		return err
	}
	b, err := marshaller.Marshal(downstream)
	if err != nil {
		return err
	}

	c.SendBinary(b)
	return nil
}

// SendText .
func (c *Connection) SendText(msg []byte) {
	c.writeSendQueue(NewSendTextEvent(msg))
}

// SendBinary .
func (c *Connection) SendBinary(msg []byte) {
	c.writeSendQueue(NewSendBinaryEvent(msg))
}

func (c *Connection) writeSendQueue(e *SendEvent) {
	if c.closed.Load() {
		return
	}

	select {
	case c.sendQueue <- e:
	default:
		dropCount := len(c.sendQueue) / 2
		for i := 0; i < dropCount; i++ {
			select {
			case <-c.sendQueue:
			default:
				break
			}
		}
		c.sendQueue <- e
		zlog.Warn("send queue full", c.logFields()...)
	}
}

// Close ...
func (c *Connection) Close(force bool) {
	if !c.closed.CAS(false, true) {
		if force {
			c.conn.Close() // 重复关闭，处理数据发送完后才关闭网络连接的场景
		}
		return
	}

	zlog.Debug("conn closed", c.logFields()...)
	close(c.sendQueue)
	// 是否等待数据发送完毕后再关闭
	if force {
		c.conn.Close()
	}
	u, ok := user.UserMgr.DeleteUserAgent(c.uid, c.userAgent, c.connID)
	if ok {
		c.invokeLeaveRoom(u)
	}
	return
}

// 通知房间管理用户退出
func (c *Connection) invokeLeaveRoom(u *user.User) {
	leaveRoomMsg := &pb.LeaveRoom{
		Uid:    c.uid,
		Reason: pb.LeaveRoomReason_ClientConnLost,
	}
	zlog.Info("leave room msg", zap.Reflect("leaveMsg", leaveRoomMsg), zap.Reflect("modules", u.GetAllModuleRoomID()))

	marshaller := codec.DefaultCodec.GetEncoder(codec.ContentTypePB)
	body, _ := marshaller.Marshal(leaveRoomMsg)
	ctx := context.Background()
	ctx = utils.SetGlobalLogSwitch(ctx, sdk.recvLog, sdk.recvLog)
	for moduleName, roomIDs := range u.GetAllModuleRoomID() {
		for _, roomID := range roomIDs {
			upstream := &pb.Upstream{
				Path:        moduleName,
				Seq:         0,
				ConnId:      c.connID,
				Uid:         c.uid,
				RoomId:      roomID,
				ContentType: codec.ContentTypePB,
				UserAgent:   c.userAgent,
				BodyName:    proto.MessageName(leaveRoomMsg),
				Body:        body,
			}
			sdk.dispatcher.RecvAndExec(ctx, c, upstream)
		}
	}
}

// GetUID .
func (c *Connection) GetUID() string {
	return c.uid
}

// GetConnID .
func (c *Connection) GetConnID() string {
	return c.connID
}

// GetTentantID int64 .
func (c *Connection) GetTentantID() int64 {
	return c.tentantID
}

// GetContentType .
func (c *Connection) GetContentType() string {
	return c.contentType
}

// GetUserAgent .
func (c *Connection) GetUserAgent() string {
	return c.userAgent
}

// SetAuth .
func (c *Connection) SetAuth(auth bool) {
	c.auth = auth
}
