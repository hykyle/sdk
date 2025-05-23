package core

import (
	"context"
	"time"

	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/pb"
	"github.com/kyle-hy/sdk/errors"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

// UpstreamRunnable 运行对象
type UpstreamRunnable struct {
	ctx    *CtxParam
	stream *pb.Upstream
	entry  handler
	tm     time.Time
}

// newUpstreamRunner 创建Upstream的运行对象
func newUpstreamRunner(ctx *CtxParam, stream *pb.Upstream, entry handler) *UpstreamRunnable {
	return &UpstreamRunnable{
		ctx:    ctx,
		stream: stream,
		entry:  entry,
		tm:     time.Now(),
	}
}

// Context 获取上下文
func (p *UpstreamRunnable) Context() context.Context {
	return p.ctx
}

// CreateTime 获取创建时间
func (p *UpstreamRunnable) CreateTime() time.Time {
	return p.tm
}

// Runnable Error Code
const (
	ErrorUnsupportedContentType errors.ErrorCode = 1000
	ErrorDecodeFail             errors.ErrorCode = 1001
	ErrorHandleError            errors.ErrorCode = 1002
)

// Run 运行
func (p *UpstreamRunnable) Run() {
	defer func() {
		if err := recover(); err != nil {
			zlog.Error("panic", zap.Reflect("err", err))
		}
	}()
	msg := p.stream.Body
	unmarshaller := codec.DefaultCodec.GetDecoder(p.stream.ContentType)
	if unmarshaller == nil {
		zlog.Error("not found decoder for content", zap.String("type", p.stream.ContentType))
		return
	}
	data, err := p.entry.Decode(unmarshaller, []byte(msg))
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	err = p.entry.Handle(p.ctx, data)
	if err != nil {
		zlog.Error(err.Error())
	}
}

// CustomRunnable 自定义
type CustomRunnable struct {
	ctx        context.Context
	createTime time.Time
	handle     func(ctx context.Context) error
}

// NewCustomRunnable 新建
func NewCustomRunnable(ctx context.Context, handle func(ctx context.Context) error) *CustomRunnable {
	return &CustomRunnable{
		ctx:        ctx,
		createTime: time.Now(),
		handle:     handle,
	}
}

// Run ...
func (c *CustomRunnable) Run() {
	defer func() {
		if err := recover(); err != nil {
			zlog.Error("panic", zap.Reflect("err", err))
		}
	}()
	_ = c.handle(c.ctx)
}

// Context ...
func (c *CustomRunnable) Context() context.Context {
	return c.ctx
}

// CreateTime ...
func (c *CustomRunnable) CreateTime() time.Time {
	return c.createTime
}
