package monitor

import (
	"strconv"
	"sync/atomic"
)

//CCNameNumber 并发控制器名字编号
var CCNameNumber int64

//NewCCName 新建名字
func NewCCName() string {
	n := atomic.AddInt64(&CCNameNumber, 1)
	return "cc_" + strconv.FormatInt(n, 10)
}

//WorkerNameNumber 协程池Worker名字编号
var WorkerNameNumber int64

//NewWorkerName 新建名字
func NewWorkerName() string {
	n := atomic.AddInt64(&WorkerNameNumber, 1)
	return "wk_" + strconv.FormatInt(n, 10)
}
