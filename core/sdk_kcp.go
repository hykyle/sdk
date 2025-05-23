package core

import (
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/kyle-hy/sdk/core/user"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

var kcpSDK *KCPSDK
var kcpSDKOnce sync.Once

// GetKCPSDK 获取全局sdk
func GetKCPSDK() *KCPSDK {
	kcpSDKOnce.Do(func() {
		kcpSDK = &KCPSDK{
			dispatcher: NewDispatcher(),
			srv:        NewKCPServer(),
		}
	})
	return kcpSDK
}

// KCPSDK .
type KCPSDK struct {
	srv         *KCPServer
	dispatcher  *Dispatcher
	recvLog     utils.LogStatus
	sendLog     utils.LogStatus
	multiAgent  bool // 允许多端登录
	multiOnline bool // 允许多端多登
	auth        bool // 启用连接通行授权
}

// SetRSLog 设置收发日志开关
func (s *KCPSDK) SetRSLog(recvLog, sendLog utils.LogStatus) {
	s.recvLog = recvLog
	s.sendLog = sendLog
}

// SetMultiOnline 设置允许多端登录，并且设置是否允许多端多登
func (s *KCPSDK) SetMultiOnline(multiOnline bool) {
	s.multiAgent = true
	s.multiOnline = multiOnline
}

// UseAuth 启用连接通行授权
func (s *KCPSDK) UseAuth() {
	s.auth = true
}

// Run 启动服务
func (s *KCPSDK) Run(addr, pass, salt string, mode ...Mode) {
	user.InitUserMgr(s.multiAgent, s.multiOnline)
	s.dispatcher.Start()
	s.srv.ListenAndServe(addr, pass, salt, mode...)

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGTERM, syscall.SIGKILL, syscall.SIGINT)
	signal := <-c

	kcpSDK.Quit()
	zlog.Warn("server exit", zap.String("signal", signal.String()))
}

// Quit 关闭服务
func (s *KCPSDK) Quit() {
	s.srv.Quit()
	s.srv.Wait()
}

// RegisterModule 注册模块
func (s *KCPSDK) RegisterModule(register *ModuleManager) error {
	return s.dispatcher.RegisterModule(register)
}

// RegRoomController 注册房间事件回调
func (s *KCPSDK) RegRoomController(register Register, controller RoomController, opt ...RegRoomOption) {
	ctrl := newInternalRoomController(controller)
	register.RegRoomController(ctrl, opt...)
}

// Report .
func (s *KCPSDK) Report() map[string]interface{} {
	rp := map[string]interface{}{}
	mrp := user.UserMgr.Report()
	for k, v := range mrp {
		rp[k] = v
	}

	mrp = s.dispatcher.Report()
	for k, v := range mrp {
		rp[k] = v
	}

	return rp
}
