package room

import (
	"sync"
)

var mbrPool = sync.Pool{
	New: func() interface{} {
		return make([]*Member, 0, 32)
	},
}

// getMemberPool 从缓存池获取用户列表切片
func getMemberPool() []*Member {
	mbr, _ := mbrPool.Get().([]*Member)
	return mbr
}

// putMemberPool 将用户列表切片放回缓存池
func putMemberPool(mbr []*Member) {
	mbr = mbr[:0]
	mbrPool.Put(mbr)
}
