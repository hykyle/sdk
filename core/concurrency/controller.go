package concurrency

import (
	"context"
	"time"
)

// Controller 并发控制器接口
type Controller interface {
	Exec(runnable Runnable) error // 请求执行
	Name() string                 // 获取名字
}

// Runnable 可运行对象接口
type Runnable interface {
	Run()                     // 运行
	Context() context.Context // 获取上下文，包含Runnable的调度信息
	CreateTime() time.Time    // 获取创建时间
}
