package errors

import "github.com/pkg/errors"

var (
	// ErrStreamBroken 与gateway sidecar的stream链接断开
	ErrStreamBroken = errors.New("stream broken")
	// ErrModuleNotFound 找不到相应模块，模块未注册
	ErrModuleNotFound = errors.New("module not found")
	// ErrModuleRegistered 模块已注册
	ErrModuleRegistered = errors.New("module registered")
	// ErrMessageRegistered 消息处理函数重复注册
	ErrMessageRegistered = errors.New("message registered")
	// ErrWrongLoadBalanceType 负载均衡类型错误
	ErrWrongLoadBalanceType = errors.New("wrong load balance type")
	// ErrRoomNotExists 房间不存在
	ErrRoomNotExists = errors.New("room not exist")
	// ErrNotInRoom （用户）未进房
	ErrNotInRoom = errors.New("not in room")
	// ErrUserNotOnline 用户不在线
	ErrUserNotOnline = errors.New("user not online")
)
