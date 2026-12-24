package sender

import (
	"github.com/hykyle/sdk/core/pb"
)

// Sender 下行数据发送者
type Sender interface {
	Send(contentType string, downstream *pb.Downstream) error
	GetUID() string
	GetConnID() string
	GetTentantID() int64
	GetContentType() string
	GetUserAgent() string
	SetAuth(bool)
	Close(bool)
}
