package core

import (
	"github.com/kyle-hy/sdk/core/concurrency"
	"github.com/kyle-hy/sdk/core/utils"
)

// InitOptions 初始化选项
type InitOptions struct {
	streamCnt   int64
	recvLog     utils.LogStatus
	sendLog     utils.LogStatus
	recvBodyLog utils.LogStatus
	sendBodyLog utils.LogStatus
}

func newInitOptions() *InitOptions {
	return &InitOptions{
		streamCnt:   10,
		recvLog:     utils.Enable,
		sendLog:     utils.Enable,
		recvBodyLog: utils.Enable,
		sendBodyLog: utils.Enable,
	}
}

// InitOption 初始化选项
type InitOption func(option *InitOptions)

// RegHandleWithCC 单独为处理函数分配独立的并发控制器
func RegHandleWithCC(controller concurrency.Controller) RegHandleOption {
	return func(opt *RegHandleOptions) {
		if controller != nil {
			opt.Concurrency = controller
		}
	}
}

// EnableRSBodyLog 注册处理函数时，打开收发包协议体日志
func EnableRSBodyLog() RegHandleOption {
	return func(opt *RegHandleOptions) {
		opt.LogRecvBody = utils.Enable
		opt.LogSendBody = utils.Enable
	}
}

// DisableRSBodyLog 注册处理函数时，关闭收发包协议体日志
func DisableRSBodyLog() RegHandleOption {
	return func(opt *RegHandleOptions) {
		opt.LogRecvBody = utils.Disable
		opt.LogSendBody = utils.Disable
	}
}

// AuthFree 接口免鉴权
func AuthFree() RegHandleOption {
	return func(opt *RegHandleOptions) {
		opt.AuthFree = true
	}
}

// EnableRecvBodyLog 注册处理函数时，打开收包协议体日志
func EnableRecvBodyLog() RegHandleOption {
	return func(opt *RegHandleOptions) {
		opt.LogRecvBody = utils.Enable
	}
}

// DisableRecvBodyLog 注册处理函数时，关闭收包协议体日志
func DisableRecvBodyLog() RegHandleOption {
	return func(opt *RegHandleOptions) {
		opt.LogRecvBody = utils.Disable
	}
}

// EnableSendBodyLog 注册处理函数时，打开发包协议体日志
func EnableSendBodyLog() RegHandleOption {
	return func(opt *RegHandleOptions) {
		opt.LogSendBody = utils.Enable
	}
}

// DisableSendBodyLog 注册处理函数时，关闭发包协议体日志
func DisableSendBodyLog() RegHandleOption {
	return func(opt *RegHandleOptions) {
		opt.LogSendBody = utils.Disable
	}
}

// EnterRoomAlwaysCallback 设置重复进房时，都会进行进房回调
func EnterRoomAlwaysCallback() RegRoomOption {
	return func(opt *RegRoomOptions) {
		opt.EnterRoomAlwaysCallback = true
	}
}

// WithRoomCCSelector 设置模块内房间控制的协程池协程分配策略
// Deprecated: pool in room manager no longer uses
func WithRoomCCSelector(selector concurrency.PoolSelector) RegRoomOption {
	return func(option *RegRoomOptions) {
		option.Selector = selector
	}
}
