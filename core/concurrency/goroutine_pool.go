package concurrency

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/kyle-hy/sdk/core/concurrency/internal/monitor"
	"github.com/kyle-hy/sdk/core/utils"
)

const defaultPoolSize = 4096
const defaultWorkerQueueSize = 1024

// DropPolicy 队列丢包策略
type DropPolicy int64

// DropPolicy
const (
	DropNewest DropPolicy = iota + 1
	DropOldest
)

// GoroutinePoolCC 协程池并发控制器
type GoroutinePoolCC struct {
	name         string
	poolSize     int
	msgQueueSize int
	dropPolicy   DropPolicy

	workers  map[string]*worker
	selector PoolSelector
	once     sync.Once
}

// NewGoroutinePoolCC 创建协程池并发控制器，默认开启4096个协程，
// 默认使用轮训式的协程负载均衡器。
func NewGoroutinePoolCC() *GoroutinePoolCC {
	return &GoroutinePoolCC{
		name:         monitor.NewCCName(),
		poolSize:     defaultPoolSize,
		msgQueueSize: defaultWorkerQueueSize,
		dropPolicy:   DropOldest,

		workers:  make(map[string]*worker),
		selector: NewRoundRobinSelector(),
	}
}

// Exec implement
func (g *GoroutinePoolCC) Exec(runnable Runnable) error {
	hashKey, found := utils.GetHashKey(runnable.Context())
	if !found {
		hashKey = g.selector.GetHashKey(runnable.Context())
	}

	workerKey, _ := g.selector.Select(hashKey)
	worker := g.workers[workerKey]

	return worker.handleRunnable(runnable)
}

// Start ...
func (g *GoroutinePoolCC) Start() {
	g.once.Do(func() {
		for i := 0; i < g.poolSize; i++ {
			key := strconv.Itoa(i)
			worker := &worker{
				name:       monitor.NewWorkerName(),
				dropPolicy: g.dropPolicy,
				runnableQ:  make(chan Runnable, g.msgQueueSize),
			}
			go worker.run()
			g.workers[key] = worker
			g.selector.AddItem(key)
		}
	})
}

// Name 获取协程池名字
func (g *GoroutinePoolCC) Name() string {
	return g.name
}

// SetSelector 更改协程池控制器的协程选择方式
func (g *GoroutinePoolCC) SetSelector(selector PoolSelector) {
	g.selector = selector
}

// SetPoolSize 设置协程池大小
func (g *GoroutinePoolCC) SetPoolSize(size int) {
	g.poolSize = size
}

// SetQueueSize 设置每个协程消息队列长度
func (g *GoroutinePoolCC) SetQueueSize(size int) {
	g.msgQueueSize = size
}

// SetDropPolicy 设置队列满时丢包策略
func (g *GoroutinePoolCC) SetDropPolicy(policy DropPolicy) {
	g.dropPolicy = policy
}

// worker 协程管理对象
type worker struct {
	name       string
	dropPolicy DropPolicy
	runnableQ  chan Runnable
	close      chan bool
}

func (w *worker) run() {
	ticker := time.NewTicker(time.Minute)
	for {
		select {
		case <-ticker.C:
		case runnable := <-w.runnableQ:
			runnable.Run()
		case <-w.close:
			break
		}
	}
}

func (w *worker) handleRunnable(runnable Runnable) error {
	select {
	case w.runnableQ <- runnable:
	default:
		if w.dropPolicy == DropOldest {
			dropCount := len(w.runnableQ) / 2
			for i := 0; i < dropCount; i++ {
				select {
				case <-w.runnableQ:
				default:
					break
				}
			}
			w.runnableQ <- runnable
		}

		return fmt.Errorf("worker queue is full, task dropped")
	}

	return nil
}
