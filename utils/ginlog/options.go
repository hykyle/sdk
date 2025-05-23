package ginlog

import (
	"github.com/kyle-hy/sdk/core/utils"
)

// Options gin库日志选项
type Options struct {
	LogReq utils.LogStatus
	LogRsp utils.LogStatus
}

// Option 注册处理函数选项函数
type Option func(opt *Options)

// EnableLog 允许打印路由的请求和响应日志
func EnableLog() Option {
	return func(opt *Options) {
		opt.LogReq = utils.Enable
		opt.LogRsp = utils.Enable
	}
}

// DisableLog 禁止打印路由的请求和响应日志
func DisableLog() Option {
	return func(opt *Options) {
		opt.LogReq = utils.Disable
		opt.LogRsp = utils.Disable
	}
}

// EnableReqLog 允许打印路由的请求日志
func EnableReqLog() Option {
	return func(opt *Options) {
		opt.LogReq = utils.Enable
	}
}

// DisableReqLog 禁止打印路由的请求日志
func DisableReqLog() Option {
	return func(opt *Options) {
		opt.LogReq = utils.Disable
	}
}

// EnableRspLog 允许打印路由的请求和响应日志
func EnableRspLog() Option {
	return func(opt *Options) {
		opt.LogRsp = utils.Enable
	}
}

// DisableRspLog 禁止打印路由的请求和响应日志
func DisableRspLog() Option {
	return func(opt *Options) {
		opt.LogRsp = utils.Disable
	}
}
