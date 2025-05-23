package utils

import (
	"context"
)

type keyDefaultHashKey struct{}

// SetHashKey 添加默认hash key
func SetHashKey(ctx context.Context, hashkey string) context.Context {
	return context.WithValue(ctx, keyDefaultHashKey{}, hashkey)
}

// GetHashKey 获取默认hash key
func GetHashKey(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(keyDefaultHashKey{}).(string)
	return id, ok
}

type keyStreamID struct{}

// SetStreamID 添加gateway stream id
func SetStreamID(ctx context.Context, uuid string) context.Context {
	return context.WithValue(ctx, keyStreamID{}, uuid)
}

// GetStreamID 获取gateway stream id
func GetStreamID(ctx context.Context) string {
	id, _ := ctx.Value(keyStreamID{}).(string)
	return id
}

type keyUID struct{}

// SetUID 添加uid
func SetUID(ctx context.Context, uid string) context.Context {
	return context.WithValue(ctx, keyUID{}, uid)
}

// GetUID 获取uid信息
func GetUID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(keyUID{}).(string)
	return id, ok
}

// MustGetUID 获取uid信息
func MustGetUID(ctx context.Context) string {
	id, _ := ctx.Value(keyUID{}).(string)
	return id
}

type keyTentantID struct{}

// SetTentantID 添加租户id
func SetTentantID(ctx context.Context, tentantID int64) context.Context {
	return context.WithValue(ctx, keyTentantID{}, tentantID)
}

// GetTentantID 获取租户id
func GetTentantID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(keyTentantID{}).(int64)
	return id, ok
}

// MustGetTentantID 获取租户id
func MustGetTentantID(ctx context.Context) int64 {
	id, _ := ctx.Value(keyTentantID{}).(int64)
	return id
}

type keyRoomID struct{}

// SetRoomID 添加uid
func SetRoomID(ctx context.Context, roomID string) context.Context {
	return context.WithValue(ctx, keyRoomID{}, roomID)
}

// GetRoomID 获取roomid信息
func GetRoomID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(keyRoomID{}).(string)
	return id, ok
}

// MustGetRoomID 获取uid信息
func MustGetRoomID(ctx context.Context) string {
	id, _ := ctx.Value(keyRoomID{}).(string)
	return id
}

type keyPath struct{}

//SetPath 设置Path
func SetPath(ctx context.Context, path string) context.Context {
	return context.WithValue(ctx, keyPath{}, path)
}

// GetPath 获取消息注册路径
func GetPath(ctx context.Context) (string, bool) {
	path, ok := ctx.Value(keyPath{}).(string)
	return path, ok
}

// MustGetPath ...
func MustGetPath(ctx context.Context) string {
	path, _ := ctx.Value(keyPath{}).(string)
	return path
}

type bodyName struct{}

//SetBodyName 设置BodyName
func SetBodyName(ctx context.Context, path string) context.Context {
	return context.WithValue(ctx, bodyName{}, path)
}

// GetBodyName 获取消息注册路径
func GetBodyName(ctx context.Context) (string, bool) {
	bodyName, ok := ctx.Value(bodyName{}).(string)
	return bodyName, ok
}

// MustGetBodyName ...
func MustGetBodyName(ctx context.Context) string {
	bodyName, _ := ctx.Value(bodyName{}).(string)
	return bodyName
}

type connID struct{}

//SetConnID 设置ConnID
func SetConnID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, connID{}, id)
}

// GetConnID 获取消息注册路径
func GetConnID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(connID{}).(string)
	return id, ok
}

// MustGetConnID ...
func MustGetConnID(ctx context.Context) string {
	id, _ := ctx.Value(connID{}).(string)
	return id
}

type keySeq struct{}

//SetSeq 设置序列号
func SetSeq(ctx context.Context, seq int64) context.Context {
	return context.WithValue(ctx, keySeq{}, seq)
}

// GetSeq 获取消息注册路径
func GetSeq(ctx context.Context) (int64, bool) {
	seq, ok := ctx.Value(keySeq{}).(int64)
	return seq, ok
}

// MustGetSeq ...
func MustGetSeq(ctx context.Context) int64 {
	seq, _ := ctx.Value(keySeq{}).(int64)
	return seq
}

type keyContentType struct{}

//SetContentType 设置协议编码类型
func SetContentType(ctx context.Context, contentType string) context.Context {
	return context.WithValue(ctx, keyContentType{}, contentType)
}

// GetContentType 获取协议编码类型
func GetContentType(ctx context.Context) (string, bool) {
	seq, ok := ctx.Value(keyContentType{}).(string)
	return seq, ok
}

// MustGetContentType ...
func MustGetContentType(ctx context.Context) string {
	seq, _ := ctx.Value(keyContentType{}).(string)
	return seq
}

type keyUserAgent struct{}

//SetUserAgent 设置客户端类型
func SetUserAgent(ctx context.Context, userAgent string) context.Context {
	return context.WithValue(ctx, keyUserAgent{}, userAgent)
}

// GetUserAgent 获取客户端类型
func GetUserAgent(ctx context.Context) (string, bool) {
	seq, ok := ctx.Value(keyUserAgent{}).(string)
	return seq, ok
}

// MustGetUserAgent ...
func MustGetUserAgent(ctx context.Context) string {
	seq, _ := ctx.Value(keyUserAgent{}).(string)
	return seq
}

type keyRecvLog struct{}
type keySendLog struct{}

//SetGlobalLogSwitch 设置全局日志开关
func SetGlobalLogSwitch(ctx context.Context, recvLog LogStatus, sendLog LogStatus) context.Context {
	ctxNew := context.WithValue(ctx, keyRecvLog{}, recvLog)
	return context.WithValue(ctxNew, keySendLog{}, sendLog)
}

//MustGetGlobalRecvLog 获取全区收包日志开关
func MustGetGlobalRecvLog(ctx context.Context) LogStatus {
	recvLogStatus, _ := ctx.Value(keyRecvLog{}).(LogStatus)
	return recvLogStatus
}

//MustGetGlobalSendLog 获取全局发包日志开关
func MustGetGlobalSendLog(ctx context.Context) LogStatus {
	sendLogStatus, _ := ctx.Value(keySendLog{}).(LogStatus)
	return sendLogStatus
}

type keyAuth struct{}

//SetAuth 设置连接通行授权
func SetAuth(ctx context.Context, auth bool) context.Context {
	return context.WithValue(ctx, keyAuth{}, auth)
}

//GetAuth 获取连接通行授权，默认运行为true
func GetAuth(ctx context.Context) bool {
	auth, ok := ctx.Value(keyAuth{}).(bool)
	if ok {
		return auth
	}
	return true
}

//RecvNeedLogging 判断是否需要打印收包日志
func RecvNeedLogging(ctx context.Context, status LogStatus) bool {
	switch status {
	case Unset:
		return MustGetGlobalRecvLog(ctx) == Enable
	case Enable:
		return true
	}
	return false
}

//SendNeedLogging 判断是否打印发包日志
func SendNeedLogging(ctx context.Context, status LogStatus) bool {
	switch status {
	case Unset:
		return MustGetGlobalSendLog(ctx) == Enable
	case Enable:
		return true
	}
	return false
}
