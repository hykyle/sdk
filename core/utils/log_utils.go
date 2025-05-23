package utils

import (
	"context"

	"github.com/kyle-hy/sdk/core/pb"
	"go.uber.org/zap"
)

// LogStatus 日志打印开关
type LogStatus int64

// 日志打印选项
const (
	Unset LogStatus = iota
	Enable
	Disable
)

// UpstreamWithoutBody 构造upstream的ylog字段，除body
func UpstreamWithoutBody(stream *pb.Upstream) []zap.Field {
	return []zap.Field{
		zap.String("path", stream.Path),
		zap.Int64("seqID", stream.Seq),
		zap.String("connID", stream.ConnId),
		zap.String("uid", stream.Uid),
		zap.String("roomID", stream.RoomId),
		zap.String("contentType", stream.ContentType),
		zap.String("userAgent", stream.UserAgent),
		zap.String("bodyName", stream.BodyName),
	}
}

// LogFieldsFromDownstream 构造downstream的ylog字段，除body
func LogFieldsFromDownstream(stream *pb.Downstream) []zap.Field {
	return []zap.Field{
		zap.String("roomID", stream.RoomId),
		zap.Int64("seqID", stream.Seq),
		zap.String("connID", stream.ConnId),
		zap.String("uid", stream.Uid),
		zap.String("bodyName", stream.BodyName),
		zap.String("userAgent", stream.UserAgent),
		zap.String("path", stream.Path),
	}
}

// LogFieldsFromCtx ...
func LogFieldsFromCtx(ctx context.Context) []zap.Field {
	return []zap.Field{
		zap.String("roomID", MustGetRoomID(ctx)),
		zap.Int64("seqID", MustGetSeq(ctx)),
		zap.String("connID", MustGetConnID(ctx)),
		zap.String("uid", MustGetUID(ctx)),
		zap.String("bodyName", MustGetBodyName(ctx)),
		zap.String("userAgent", MustGetUserAgent(ctx)),
		zap.String("path", MustGetPath(ctx)),
	}
}
