package core

import (
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/sdk/core/user"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

var sdk *SDK
var sdkOnce sync.Once

// GetSDK 获取全局sdk
func GetSDK() *SDK {
	sdkOnce.Do(func() {
		sdk = &SDK{
			dispatcher: NewDispatcher(),
			srv:        NewWSServer(),
		}
	})
	return sdk
}

// SDK .
type SDK struct {
	srv         *WSServer
	dispatcher  *Dispatcher
	recvLog     utils.LogStatus
	sendLog     utils.LogStatus
	multiAgent  bool // 允许多端登录
	multiOnline bool // 允许多端多登
	auth        bool // 启用连接通行授权
}

// SetRSLog 设置收发日志开关
func (s *SDK) SetRSLog(recvLog, sendLog utils.LogStatus) {
	s.recvLog = recvLog
	s.sendLog = sendLog
}

// SetMode 设置gin运行模式
func (s *SDK) SetMode(mode string) {
	switch mode {
	case "dev", "debug":
		gin.SetMode(gin.DebugMode)
	case "test":
		gin.SetMode(gin.TestMode)
	case "pro", "release":
		gin.SetMode(gin.ReleaseMode)
	}
}

// SetMultiOnline 设置允许多端登录，并且设置是否允许多端多登
func (s *SDK) SetMultiOnline(multiOnline bool) {
	s.multiAgent = true
	s.multiOnline = multiOnline
}

// UseAuth 启用连接通行授权
func (s *SDK) UseAuth() {
	s.auth = true
}

// Group gin服务GroupRouter
func (s *SDK) Group(group ...string) *RouterGroupWrap {
	if len(group) > 0 {
		return &RouterGroupWrap{s.srv.svr.Group(group[0])}
	}
	return &RouterGroupWrap{&s.srv.svr.RouterGroup}
}

// Routes gin服务路由信息
func (s *SDK) Routes() gin.RoutesInfo {
	return s.srv.svr.Routes()
}

// Engine gin框架Engine
func (s *SDK) Engine() *gin.Engine {
	return s.srv.svr
}

// Use gin使用中间件
func (s *SDK) Use(middleware ...gin.HandlerFunc) {
	s.srv.svr.Use(middleware...)
}

// Run 启动服务
func (s *SDK) Run(addr string) {
	user.InitUserMgr(s.multiAgent, s.multiOnline)
	s.dispatcher.Start()
	s.srv.ListenAndServe(addr)

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGTERM, syscall.SIGKILL, syscall.SIGINT)
	signal := <-c

	sdk.Quit()
	zlog.Warn("server exit", zap.String("signal", signal.String()))
}

// Quit 关闭服务
func (s *SDK) Quit() {
	s.srv.Quit()
	s.srv.Wait()
}

// RegisterModule 注册模块
func (s *SDK) RegisterModule(register *ModuleManager) error {
	return s.dispatcher.RegisterModule(register)
}

// RegRoomController 注册房间事件回调
func (s *SDK) RegRoomController(register Register, controller RoomController, opt ...RegRoomOption) {
	ctrl := newInternalRoomController(controller)
	register.RegRoomController(ctrl, opt...)
}

// Report .
func (s *SDK) Report() map[string]interface{} {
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
