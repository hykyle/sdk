package options

import "github.com/kyle-hy/sdk/core/concurrency"

// CCOptions 并发控制器选项
type CCOptions struct {
	PoolSize   int
	QueueSize  int
	DropPolicy concurrency.DropPolicy
}

// CCOption 并发控制器属性选项
type CCOption func(opt *CCOptions)

// PoolSize 并发量
func PoolSize(poolSize int) CCOption {
	return func(opt *CCOptions) {
		opt.PoolSize = poolSize
	}
}

// QueueSize 缓存数量
func QueueSize(queueSize int) CCOption {
	return func(opt *CCOptions) {
		opt.QueueSize = queueSize
	}
}

// DropPolicy 消息溢出的丢弃策略
func DropPolicy(dropPolicy concurrency.DropPolicy) CCOption {
	return func(opt *CCOptions) {
		opt.DropPolicy = dropPolicy
	}
}
