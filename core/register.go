package core

import (
	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/concurrency"
	"github.com/kyle-hy/sdk/core/utils"
)

// Register 请求注册对象接口
type Register interface {
	RegHandleFunc(messageName utils.MessageName, handler HandleFunc, decodeFunc DecodeFunc, opt ...RegHandleOption)
	RegRoomController(controller RoomCallbackController, opt ...RegRoomOption)
}

type handler interface {
	Wrap(wrapper HandlerWrapper)
	Decode(unmarshaller codec.Unmarshaller, msg []byte) (interface{}, error)
	Handle(ctx *CtxParam, data interface{}) error
	AuthFree() bool
}

// RegHandleOptions 处理函数注册选项
type RegHandleOptions struct {
	Concurrency concurrency.Controller
	LogRecvBody utils.LogStatus
	LogSendBody utils.LogStatus
	AuthFree    bool
}

// NewRegHandleOptions 创建
func NewRegHandleOptions() *RegHandleOptions {
	return &RegHandleOptions{
		LogRecvBody: utils.Unset,
		LogSendBody: utils.Unset,
	}
}

// RegHandleOption 注册处理函数选项函数
type RegHandleOption func(opt *RegHandleOptions)

// RegRoomOptions 注册房间选项struct
type RegRoomOptions struct {
	Selector                concurrency.PoolSelector
	EnterRoomAlwaysCallback bool
}

// RegRoomOption 注册房间回调选项函数
type RegRoomOption func(option *RegRoomOptions)

// RoomCallbackController 用户自定义房间控制器接口
type RoomCallbackController interface {
	OnEnter(ctx *CtxParam, op *EnterRoom) error
	OnLeave(ctx *CtxParam, op *LeaveRoom) error
}

// EnterRoom 进入房间操作参数
type EnterRoom struct {
	ExtraStr   string
	ExtraBytes []byte
}

// LeaveRoomReason 离开房间原因
type LeaveRoomReason int32

// 原因枚举
const (
	// 用户主动退出
	LeaveRoomReasonClientExit LeaveRoomReason = 0
	// 踢出房间
	LeaveRoomReasonKick LeaveRoomReason = 1
	// 用户掉线
	LeaveRoomReasonClientConnectionLost LeaveRoomReason = 2
	// 服务端掉线
	LeaveRoomReasonServerConnectionLost LeaveRoomReason = 3
)

// LeaveRoom 出入房间操作参数
type LeaveRoom struct {
	ExtraStr        string
	ExtraBytes      []byte
	LeaveRoomReason LeaveRoomReason
}
