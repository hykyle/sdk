package concurrency

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/kyle-hy/sdk/core/concurrency/internal/monitor"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

// PureGoroutineCC 协程并发控制器，每个请求上来开一个协程，与http包行为相似
type PureGoroutineCC struct {
	name      string
	goCounter int64 // 当前正在运行的协程数量
	once      sync.Once
}

// NewPureGoroutineCC ...
func NewPureGoroutineCC() *PureGoroutineCC {
	g := &PureGoroutineCC{
		name: monitor.NewCCName(),
	}
	g.start()
	return g
}

// Exec implement
func (g *PureGoroutineCC) Exec(runnable Runnable) error {
	atomic.AddInt64(&g.goCounter, 1)
	go func() {
		defer atomic.AddInt64(&g.goCounter, -1)
		runnable.Run()
	}()

	return nil
}

// Start ...
func (g *PureGoroutineCC) start() {
	g.once.Do(func() {
		go func() {
			for {
				<-time.After(time.Minute)
				if g.goCounter > 0 {
					zlog.Info("pure goroutine count", zap.Int64("count", g.goCounter))
				}
			}
		}()
	})
}

// Name 获取并发控制名字
func (g *PureGoroutineCC) Name() string {
	return g.name
}
