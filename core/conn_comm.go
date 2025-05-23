package core

import (
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/pb"
	"github.com/kyle-hy/sdk/core/user"
)

// 通用常量
const (
	frameInterval     = time.Second / 8  // 每秒的帧率
	checkPingInterval = time.Second * 2  // 检测ping间隔
	pingTimeout       = time.Second * 20 // ping超时时间

	ReadBufferSize  = 10 * 1024 // 读缓冲区大小
	WriteBufferSize = 10 * 1024 // 写缓冲区大小
)

// SendEvent 发送包体
type SendEvent struct {
	t   int
	msg []byte
}

// 多端互斥下线提醒
func multiOnlineKickNotice(agent *user.Agent) {
	leaveRoomMsg := &pb.LeaveRoom{
		Uid:    agent.GetUID(),
		Reason: pb.LeaveRoomReason_MultiOnline,
	}
	// 编码包体
	marshaller := codec.DefaultCodec.GetEncoder(agent.GetContentType())
	if marshaller == nil {
		return
	}
	msg, err := marshaller.Marshal(leaveRoomMsg)
	if err != nil {
		return
	}

	// 发送下行数据
	downstream := &pb.Downstream{
		ConnId:      agent.GetConnID(),
		Uid:         agent.GetUID(),
		BodyName:    proto.MessageName(leaveRoomMsg),
		ContentType: agent.GetContentType(),
		UserAgent:   agent.GetUserAgent(),
		TentantID:   agent.GetTentantID(),
		Body:        msg,
	}
	agent.Send(agent.GetContentType(), downstream)
}
