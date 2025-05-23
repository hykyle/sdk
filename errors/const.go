package errors

import (
	"strconv"
)

// ErrorCode - 错误码
//
//   通用错误码保留段为[0. 999]
//
// 	 Note:
// 	   * 只定义通用且较笼统的错误码，避免定义过度业务化或不通用的错误码造成错误码过多难以维护
//     * 如遇特殊情况需要定义业务化错误码，定义在业务相关的项目中，禁止放在通用库中定义，错误码从10000开始定义，
type ErrorCode int64

func (e ErrorCode) String() string {
	return "error code = " + strconv.FormatInt(int64(e), 10) + ". "
}

// Int64 ...
func (e ErrorCode) Int64() int64 {
	return int64(e)
}

// ErrorCode
const (
	// 成功
	ErrorCodeOK ErrorCode = 0

	// 不支持资源格式或特定的功能
	ErrorCodeNotSupported ErrorCode = 1

	// 无权限或拒绝当前操作
	ErrorCodeForbidden ErrorCode = 2

	// 无效授权
	ErrorCodeUnauthenticated ErrorCode = 3

	// 无效的参数
	ErrorCodeInvalidParams ErrorCode = 4

	// 系统内部错误
	ErrorCodeInternal ErrorCode = 5

	// 资源找不到或不存在
	ErrorCodeNotFound ErrorCode = 6

	// 资源已存在
	ErrorCodeAlreadyExists ErrorCode = 7

	// 资源状态错误或异常
	ErrorCodeStatus ErrorCode = 8

	// 语法错误
	ErrorCodeSyntax ErrorCode = 9

	// 超时
	ErrorCodeTimeout ErrorCode = 10

	// 资源不足
	ErrorCodeResourceExhausted ErrorCode = 11

	// 重复
	ErrorCodeDuplicated ErrorCode = 12

	// 超出范围
	ErrorCodeOutOfRange ErrorCode = 13

	// 过于频繁
	ErrorCodeTooFrequent ErrorCode = 14

	// Note: 新增错误码记得加上默认消息与 grpc code对应表
)

var unknownReason = "未知错误"

// 外部错误码对应的默认错误信息
// Note: 新增错误码记得加上
var defaultReasons = map[ErrorCode]string{
	ErrorCodeOK:                "成功",
	ErrorCodeNotSupported:      "暂不支持当前操作",
	ErrorCodeForbidden:         "请求被拒绝",
	ErrorCodeInvalidParams:     "无效参数",
	ErrorCodeInternal:          "系统内部错误",
	ErrorCodeNotFound:          "资源不存在",
	ErrorCodeAlreadyExists:     "资源已存在",
	ErrorCodeStatus:            "资源状态异常",
	ErrorCodeUnauthenticated:   "授权失效",
	ErrorCodeSyntax:            "语法错误",
	ErrorCodeTimeout:           "请求超时",
	ErrorCodeResourceExhausted: "资源不足",
	ErrorCodeDuplicated:        "资源重复",
	ErrorCodeOutOfRange:        "超出范围",
	ErrorCodeTooFrequent:       "过于频繁",
}
