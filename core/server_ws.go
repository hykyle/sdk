package core

import (
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/kyle-hy/component/config/corscfg"
	"github.com/kyle-hy/component/middleware/mwcors"
	"github.com/kyle-hy/sdk/utils/ginlog"
	"github.com/kyle-hy/zlog"
	"go.uber.org/atomic"
)

// WSServer .
type WSServer struct {
	svr    *gin.Engine
	wg     sync.WaitGroup
	isQuit atomic.Bool
}

// UPGRADER .
var UPGRADER = websocket.Upgrader{
	ReadBufferSize:  ReadBufferSize,
	WriteBufferSize: WriteBufferSize,
}

// Quit 通知服务器退出
func (s *WSServer) Quit() {
	if !s.isQuit.CompareAndSwap(false, true) {
		return
	}

	// 关闭agent监听，不再允许进入新连接
	s.stopWSServer()
}

// Wait 等待服务完成退出
func (s *WSServer) Wait() {
	s.wg.Wait()
}

// NewWSServer .
func NewWSServer() *WSServer {
	e := gin.New()
	e.Use(gin.Recovery())
	e.Use(ginlog.GinLogger(nil))
	// 是否启用跨域配置
	if strings.ToLower(corscfg.C.CORSCfg.OpenCORS) == "true" {
		e.Use(mwcors.CORS())
	}
	return &WSServer{
		svr: e,
	}
}

// ListenAndServe .
func (s *WSServer) ListenAndServe(addr string) {
	UPGRADER.CheckOrigin = func(r *http.Request) bool {
		return true
	}

	handlerWS := func(ctx *gin.Context) {
		rawConn, err := UPGRADER.Upgrade(ctx.Writer, ctx.Request, nil)
		if err != nil {
			return
		}

		conn := NewConnection(rawConn, ctx)
		go conn.Run()

	}
	s.svr.GET("/ws", handlerWS)
	s.wg.Add(1) // 对应本携程
	go func() {
		err := s.svr.Run(addr)
		if err != nil {
			zlog.Panic(err.Error())
		}

		s.svr = nil
	}()
}

func (s *WSServer) stopWSServer() {
	s.wg.Done()
}
