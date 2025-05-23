package core

import (
	"crypto/sha1"
	"log"
	"sync"

	"github.com/xtaci/kcp-go/v5"
	"go.uber.org/atomic"
	"golang.org/x/crypto/pbkdf2"
)

// KCPServer .
type KCPServer struct {
	svr    *kcp.Listener
	wg     sync.WaitGroup
	isQuit atomic.Bool
}

// Quit 通知服务器退出
func (s *KCPServer) Quit() {
	if !s.isQuit.CompareAndSwap(false, true) {
		return
	}

	// 关闭agent监听，不再允许进入新连接
	s.stopWSServer()
}

// Wait 等待服务完成退出
func (s *KCPServer) Wait() {
	s.wg.Wait()
}

// NewKCPServer .
func NewKCPServer() *KCPServer {
	return &KCPServer{}
}

// Mode kcp服务模式
type Mode string

// 四种模式
var (
	Normal Mode = "normal"
	Fast1  Mode = "fast"
	Fast2  Mode = "fast2"
	Fast3  Mode = "fast3"
)

// ListenAndServe .
func (s *KCPServer) ListenAndServe(addr, pass, salt string, mode ...Mode) {
	key := pbkdf2.Key([]byte(pass), []byte(salt), 1024, 32, sha1.New)
	block, _ := kcp.NewAESBlockCrypt(key)
	listener, err := kcp.ListenWithOptions(addr, block, 10, 3)
	if err != nil {
		return
	}
	s.svr = listener
	s.wg.Add(1) // 对应本携程
	go func() {
		md := Fast3
		if len(mode) > 0 {
			md = mode[0]
		}
		noDelay, interval, resend, noCongestion := 0, 40, 2, 1
		switch md {
		case Normal:
			noDelay, interval, resend, noCongestion = 0, 40, 2, 1
		case Fast1:
			noDelay, interval, resend, noCongestion = 0, 30, 2, 1
		case Fast2:
			noDelay, interval, resend, noCongestion = 1, 20, 2, 1
		case Fast3:
			noDelay, interval, resend, noCongestion = 1, 10, 2, 1
		}
		for {
			if s.isQuit.Load() {
				break
			}

			rawConn, err := listener.AcceptKCP()
			if err != nil {
				log.Fatal(err)
			}
			rawConn.SetWriteDelay(false)
			rawConn.SetNoDelay(noDelay, interval, resend, noCongestion)
			rawConn.SetWindowSize(128, 512)
			rawConn.SetMtu(1350)
			rawConn.SetACKNoDelay(true)

			conn := NewConnectionKCP(rawConn)
			go conn.Run()
		}
	}()
}

func (s *KCPServer) stopWSServer() {
	s.wg.Done()
}
