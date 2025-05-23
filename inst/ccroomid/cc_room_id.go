package ccroomid

import (
	"sync"

	"github.com/kyle-hy/sdk/core/concurrency"
	"github.com/kyle-hy/sdk/inst/options"
)

// 全局唯一变量，共同使用一个并发控制器
// 使用roomID做一次性哈希路由
var cc *concurrency.GoroutinePoolCC
var ccOnce sync.Once

// Init 初始化并发控制器
func Init(opt ...options.CCOption) {
	var opts options.CCOptions
	for _, o := range opt {
		o(&opts)
	}

	ccOnce.Do(func() {
		cc = concurrency.NewGoroutinePoolCC()
		cc.SetSelector(concurrency.NewRoomIDHashSelector())
		if opts.PoolSize > 0 {
			cc.SetPoolSize(opts.PoolSize)
		}
		if opts.QueueSize > 0 {
			cc.SetQueueSize(opts.QueueSize)
		}

		if opts.DropPolicy > 0 {
			cc.SetDropPolicy(opts.DropPolicy)
		}

		cc.Start()
	})
}

// Inst roomID发控制器
func Inst() *concurrency.GoroutinePoolCC {
	ccOnce.Do(func() {
		cc = concurrency.NewGoroutinePoolCC()
		cc.SetSelector(concurrency.NewRoomIDHashSelector())
		cc.Start()
	})

	return cc
}
