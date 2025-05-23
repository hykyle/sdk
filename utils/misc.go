package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"math/rand"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
)

// UUID 生成连接唯一ID (uuid), 使用base64减少长度 （比hex编码减少12字节)
func UUID() string {
	id := uuid.New()
	return Base64UrlEncode(id[:])
}

// Base64UrlEncode .
func Base64UrlEncode(source []byte) string {
	bytearr := base64.URLEncoding.EncodeToString(source)
	safeurl := strings.TrimRight(bytearr, "=")
	return safeurl
}

// GenMAC 生成秘钥
func GenMAC(msg, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(msg))
	return Base64UrlEncode(mac.Sum(nil))
}

// CheckMAC 报告 mac 是否是消息的有效 HMAC 标记。
func CheckMAC(msg, key, mac string) bool {
	m := GenMAC(msg, key)
	return m == mac
}

// IsLocalAddress 判断指定ip是否本地地址
func IsLocalAddress(addr string) bool {
	ip, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}

	if ip == "localhost" || ip == "127.0.0.1" {
		return true
	}

	ifAddr, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}

	for _, rawAddr := range ifAddr {
		var ifIP net.IP
		switch addr := rawAddr.(type) {
		case *net.IPAddr:
			ifIP = addr.IP
		case *net.IPNet:
			ifIP = addr.IP
		default:
			continue
		}

		// only care about ipv4
		// TODO: how about ipv6?
		if ifIP.To4() == nil {
			continue
		}

		if ifIP.String() == ip {
			return true
		}
	}

	return false
}

// RandStr 获取随机字符串
func RandStr(length int) string {
	str := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	bytes := []byte(str)
	result := []byte{}
	rand.Seed(time.Now().UnixNano() + int64(rand.Intn(100)))
	for i := 0; i < length; i++ {
		result = append(result, bytes[rand.Intn(len(bytes))])
	}
	return string(result)
}
