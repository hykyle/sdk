package concurrency

import (
	"context"
	"hash/crc32"
	"sync/atomic"

	"github.com/kyle-hy/sdk/core/utils"
)

// PoolSelector 协程分派选择器接口
type PoolSelector interface {
	GetHashKey(ctx context.Context) string
	Select(key string) (string, error)
	AddItem(item string)
}

// UIDHashSelector uid hash 选择器
type UIDHashSelector struct {
	*CHash
}

// GetHashKey returns uid
func (u *UIDHashSelector) GetHashKey(ctx context.Context) string {
	uid, _ := utils.GetUID(ctx)
	return uid
}

// NewUIDHashSelector returns new UIDHashSelector
func NewUIDHashSelector() *UIDHashSelector {
	return &UIDHashSelector{
		CHash: NewCHash(),
	}
}

// RoomIDHashSelector roomID hash 选择器
type RoomIDHashSelector struct {
	*CHash
}

// GetHashKey returns roomID
func (u *RoomIDHashSelector) GetHashKey(ctx context.Context) string {
	roomID, _ := utils.GetRoomID(ctx)
	return roomID
}

// NewRoomIDHashSelector returns new RoomIDHashSelector
func NewRoomIDHashSelector() *RoomIDHashSelector {
	return &RoomIDHashSelector{
		CHash: NewCHash(),
	}
}

// EmptyKeyPolicy hash key为空的策略
type EmptyKeyPolicy int64

// EmptyKeyPolicy
const (
	EmptyKeyRoundRobin EmptyKeyPolicy = iota // 随机分配协程处理
	EmptyKeyIgnore                           // 请求都落在某一个协程处理
)

// CHash 一致性hash
type CHash struct {
	emptyKeyPolicy EmptyKeyPolicy // 一致性hash的key为空时的处理方式
	id             uint64
	items          []string
}

// NewCHash ...
func NewCHash() *CHash {
	return &CHash{
		emptyKeyPolicy: EmptyKeyRoundRobin, // hash key为空时默认退化为轮询模式
		items:          make([]string, 0, 1024),
	}
}

// Select ...
func (u *CHash) Select(key string) (string, error) {
	var c uint64
	if len(key) == 0 && u.emptyKeyPolicy == EmptyKeyRoundRobin {
		c = atomic.AddUint64(&u.id, 1)
	} else {
		c = uint64(crc32.ChecksumIEEE([]byte(key)))
	}

	idx := c % uint64(len(u.items))
	return u.items[idx], nil
}

// AddItem ...
func (u *CHash) AddItem(item string) {
	u.items = append(u.items, item)
}

// IgnoreEmptyKey ...
func (u *CHash) IgnoreEmptyKey() {
	u.emptyKeyPolicy = EmptyKeyIgnore
}

// RoundRobinSelector uid hash 选择器
type RoundRobinSelector struct {
	id  uint64
	elt []string
}

// GetHashKey returns uid
func (u *RoundRobinSelector) GetHashKey(ctx context.Context) string {
	return ""
}

// Select ...
func (u *RoundRobinSelector) Select(key string) (string, error) {
	id := atomic.AddUint64(&u.id, 1)
	return u.elt[id%uint64(len(u.elt))], nil
}

// AddItem ...
func (u *RoundRobinSelector) AddItem(item string) {
	u.elt = append(u.elt, item)
}

// NewRoundRobinSelector returns new RoundRobinSelector
func NewRoundRobinSelector() *RoundRobinSelector {
	return &RoundRobinSelector{}
}
