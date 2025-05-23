package utils

import "strings"

// MessageName Protocol Buffers Message名封装
type MessageName string

// Package 返回Protocol Buffers的包名
func (n MessageName) Package() string {
	id := strings.LastIndex(string(n), ".")
	if id < 0 {
		return ""
	}
	return n[:id].String()
}

// Name 返回Protocol Buffers的Message名称
func (n MessageName) Name() string {
	id := strings.LastIndex(string(n), ".")
	if id < 0 {
		return n.String()
	}
	return n[id+1:].String()
}

// String 返回字符串类型
func (n MessageName) String() string {
	return string(n)
}
