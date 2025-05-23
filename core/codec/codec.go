package codec

import (
	"fmt"

	gjson "github.com/goccy/go-json"
	"github.com/gogo/protobuf/proto"
	"github.com/gorilla/websocket"
	"github.com/pkg/errors"
)

// Default support content type
const (
	ContentTypePB   = "protobuf"
	ContentTypeJSON = "json"
	ContentTypeText = "textplain"
)

// Marshaller 序列化接口
type Marshaller interface {
	Marshal(v interface{}) ([]byte, error)
}

// Unmarshaller 反序列化接口
type Unmarshaller interface {
	Unmarshal(data []byte, v interface{}) error
}

// Codec 编解码
type Codec struct {
	Encoders map[string]Marshaller
	Decoder  map[string]Unmarshaller
}

// NewCodec 编解码
func NewCodec() *Codec {
	codec := &Codec{
		Encoders: make(map[string]Marshaller),
		Decoder:  make(map[string]Unmarshaller),
	}
	defaultPBCodec := NewGoGoPBCodec()
	codec.Encoders[ContentTypePB] = defaultPBCodec
	codec.Decoder[ContentTypePB] = defaultPBCodec

	defaultJSONCodec := NewGoJSONCodec()
	codec.Encoders[ContentTypeJSON] = defaultJSONCodec
	codec.Decoder[ContentTypeJSON] = defaultJSONCodec

	defaultTextCodec := NewTextPlainCodec()
	codec.Encoders[ContentTypeText] = defaultTextCodec
	codec.Decoder[ContentTypeText] = defaultTextCodec
	return codec
}

// SetEncoder 设置content type 对应编码器，会覆盖原有相同content type的编码器
func (c *Codec) SetEncoder(contentType string, marshaller Marshaller) {
	if c.Encoders == nil {
		c.Encoders = make(map[string]Marshaller)
	}
	c.Encoders[contentType] = marshaller
}

// SetDecoder 设置content type 对应解码器，会覆盖原有相同content type的解码器
func (c *Codec) SetDecoder(contentType string, unmarshaller Unmarshaller) {
	if c.Decoder == nil {
		c.Decoder = make(map[string]Unmarshaller)
	}
	c.Decoder[contentType] = unmarshaller
}

// GetEncoder 获取content type 对应编码器
func (c *Codec) GetEncoder(contentType string) Marshaller {
	if m, ok := c.Encoders[contentType]; ok {
		return m
	}
	return nil
}

// GetDecoder 获取content type 对应解码器
func (c *Codec) GetDecoder(contentType string) Unmarshaller {
	if u, ok := c.Decoder[contentType]; ok {
		return u
	}
	return nil
}

// GetDecoderByMsgType  根据ws消息类型获取对应解码器
// TextMessage 默认为json协议
// BinaryMessage 默认为protobuf协议
func (c *Codec) GetDecoderByMsgType(msgType int) (string, Unmarshaller) {
	var contentType string
	switch msgType {
	case websocket.TextMessage:
		contentType = ContentTypeJSON
	case websocket.BinaryMessage:
		contentType = ContentTypePB
	default:
		return "", nil
	}

	if u, ok := c.Decoder[contentType]; ok {
		return contentType, u
	}
	return "", nil
}

// GoJSONCodec 使用goccy/go-json库的json编解码器
type GoJSONCodec struct{}

// NewGoJSONCodec 构造函数
func NewGoJSONCodec() *GoJSONCodec {
	return &GoJSONCodec{}
}

// Marshal 序列化方法
func (e *GoJSONCodec) Marshal(v interface{}) ([]byte, error) {
	return gjson.Marshal(v)
}

// Unmarshal 反序列化方法
func (e *GoJSONCodec) Unmarshal(data []byte, v interface{}) error {
	return gjson.Unmarshal(data, v)
}

// GoGoPBCodec 使用gogo/protobuf库的protobuf编解码器
type GoGoPBCodec struct{}

// NewGoGoPBCodec 构造函数
func NewGoGoPBCodec() *GoGoPBCodec {
	return &GoGoPBCodec{}
}

// Marshal 序列化方法
func (e *GoGoPBCodec) Marshal(v interface{}) ([]byte, error) {
	pb, ok := v.(proto.Message)
	if !ok {
		return nil, errors.New("message not implement gogo proto.Message interface")
	}
	return proto.Marshal(pb)
}

// Unmarshal 反序列化方法
func (e *GoGoPBCodec) Unmarshal(data []byte, v interface{}) error {
	pb, ok := v.(proto.Message)
	if !ok {
		return errors.New("message not implement gogo proto.Message interface")
	}
	err := proto.Unmarshal(data, pb)
	if err != nil {
		return err
	}
	return nil
}

// TextPlainCodec text/plain编解码器
type TextPlainCodec struct{}

// NewTextPlainCodec 构造函数
func NewTextPlainCodec() *TextPlainCodec {
	return &TextPlainCodec{}
}

// Marshal ...
func (e *TextPlainCodec) Marshal(v interface{}) ([]byte, error) {
	return []byte(fmt.Sprint(v)), nil
}

// Unmarshal ...
func (e *TextPlainCodec) Unmarshal(data []byte, v interface{}) error {
	if t, ok := v.(*string); ok {
		*t = string(data)
	} else {
		return errors.Errorf("unsupported type")
	}
	return nil
}

// DefaultCodec ...
var DefaultCodec = NewCodec()
