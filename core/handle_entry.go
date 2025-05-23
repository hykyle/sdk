package core

import (
	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/concurrency"
)

// HandleFunc 处理函数定义
type HandleFunc func(ctx *CtxParam, data interface{}) error

// DecodeFunc 解码函数定义
type DecodeFunc func(unmarshaller codec.Unmarshaller, msg []byte) (interface{}, error)

type handleEntry struct {
	handler  HandleFunc
	decode   DecodeFunc
	cc       concurrency.Controller
	authFree bool
}

func (h *handleEntry) Wrap(wrapper HandlerWrapper) {
	h.handler = wrapper(h.handler)
}

func (h *handleEntry) Decode(unmarshaller codec.Unmarshaller, msg []byte) (interface{}, error) {
	return h.decode(unmarshaller, msg)
}

func (h *handleEntry) Handle(ctx *CtxParam, data interface{}) error {
	return h.handler(ctx, data)
}

func (h *handleEntry) AuthFree() bool {
	return h.authFree
}

// makeHandleEntry 构造处理条目
func makeHandleEntry(handler HandleFunc, decode DecodeFunc, cc concurrency.Controller, authFree bool) *handleEntry {
	return &handleEntry{handler: handler, decode: decode, cc: cc, authFree: authFree}
}
