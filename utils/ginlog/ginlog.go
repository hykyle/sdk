package ginlog

import (
	"bytes"
	"io"
	"io/ioutil"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/sdk/utils"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

var (
	ignoreReqPath = map[string]bool{} //完全不打印
	ignoreRspPath = map[string]bool{} //不打印response内容
)

// Ignore 忽略请求的日志
func Ignore(path string) {
	IgnoreReq(path)
	IgnoreRsp(path)
}

// IgnoreReq 忽略请求的日志
func IgnoreReq(path string) {
	ignoreReqPath[path] = true
}

// IgnoreRsp 忽略响应的日志
func IgnoreRsp(path string) {
	ignoreRspPath[path] = true
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// GinLogger gin请求和有应答日志
func GinLogger(writer io.Writer) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		uuid := utils.UUID()

		//  打印输入
		var buf bytes.Buffer
		buf.ReadFrom(c.Request.Body)
		if _, ok := ignoreReqPath[c.Request.URL.Path]; !ok {
			var fields []zap.Field
			fields = append(fields, zap.String("cid", uuid), zap.String("method", c.Request.Method),
				zap.String("url", c.Request.URL.String()), zap.String("body", buf.String()))
			zlog.Info("request", fields...)
		}
		c.Request.Body = ioutil.NopCloser(&buf)

		//  替换writer
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		//  处理请求
		c.Next()

		//  打印输出
		if _, ok := ignoreRspPath[c.Request.URL.Path]; !ok {
			zlog.Info("response", zap.String("cid", uuid), zap.String("url", c.Request.URL.String()),
				zap.String("body", strings.TrimRight(blw.body.String(), "\n")))
		}

		clientIP := c.ClientIP()
		if len(c.Request.Header["X-Forwarded-For"]) > 0 {
			clientIP = c.Request.Header["X-Forwarded-For"][0]
		}

		zlog.Info("finish", zap.String("cid", uuid), zap.Int("code", c.Writer.Status()),
			zap.String("method", c.Request.Method), zap.String("ip", clientIP), zap.String("path", c.Request.URL.Path), zap.Int64("us", time.Now().Sub(start).Nanoseconds()/1000), zap.Int("size", blw.body.Len()))
	}
}
