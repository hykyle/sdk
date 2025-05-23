package concurrency

import (
	"context"
	"time"

	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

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
			zlog.Error("panic err", zap.Reflect("err", err))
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
