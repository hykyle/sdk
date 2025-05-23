package room

import (
	"context"
	"hash/crc32"
	"sync"

	"github.com/kyle-hy/sdk/core/codec"
	"github.com/kyle-hy/sdk/core/pb"
	"github.com/kyle-hy/sdk/core/utils"
	"github.com/kyle-hy/zlog"
	"go.uber.org/atomic"
	"go.uber.org/zap"
)

const containerSize = 128

func zapRU(roomID, uid string) []zap.Field {
	return []zap.Field{
		zap.String("roomID", roomID),
		zap.String("uid", uid),
	}
}

// Manager 房间管理对象
type Manager struct {
	roomContainer []roomEntry // 减少锁竞争
	containerSize int
	moduleName    string       // 房间所属模块名称
	roomCount     atomic.Int64 // 房间计数
}

// NewRoomManager ...
func NewRoomManager(moduleName string) *Manager {
	r := &Manager{
		containerSize: containerSize,
		roomContainer: make([]roomEntry, containerSize),
		moduleName:    moduleName,
	}
	return r
}

// DecodeEnter ...
func (r *Manager) DecodeEnter(unmarshaller codec.Unmarshaller, msg []byte) (interface{}, error) {
	enter := new(pb.EnterRoom)
	err := unmarshaller.Unmarshal(msg, enter)
	return enter, err
}

// HandleEnter 处理进房事件
func (r *Manager) HandleEnter(ctx context.Context) *Room {
	return r.enter(utils.MustGetConnID(ctx), utils.MustGetRoomID(ctx),
		utils.MustGetUID(ctx), utils.MustGetContentType(ctx), utils.MustGetUserAgent(ctx))
}

// DecodeLeave 离开房间事件解码函数
func (r *Manager) DecodeLeave(unmarshaller codec.Unmarshaller, msg []byte) (interface{}, error) {
	enter := new(pb.LeaveRoom)
	err := unmarshaller.Unmarshal(msg, enter)
	return enter, err
}

// HandleLeave 处理出房事件
func (r *Manager) HandleLeave(ctx context.Context) {
	r.leave(utils.MustGetRoomID(ctx), utils.MustGetUID(ctx))
}

// DecodePassthrough 处理房间消息透传
func (r *Manager) DecodePassthrough(unmarshaller codec.Unmarshaller, msg []byte) (interface{}, error) {
	pt := new(pb.Passthrough)
	err := unmarshaller.Unmarshal(msg, pt)
	return pt, err
}

// GetRoom 获取房间，当roomID不存在时，返回空指针
func (r *Manager) GetRoom(roomID string) *Room {
	index := r.hash(roomID)
	entry := &r.roomContainer[index]
	entry.mu.RLock()
	defer entry.mu.RUnlock()
	if room, ok := entry.rooms[roomID]; ok {
		return room
	}
	return nil
}

func (r *Manager) enter(connID, roomID, uid, contentType, userAgent string) *Room {
	zlog.Info("enter room", zapRU(roomID, uid)...)
	index := r.hash(roomID)
	entry := &r.roomContainer[index]
	member := &Member{
		UID:    uid,
		RoomID: roomID,
		ConnID: connID,
	}

	entry.mu.Lock()
	if entry.rooms == nil {
		entry.rooms = make(map[string]*Room)
	}
	room, ok := entry.rooms[roomID]
	if !ok {
		room = NewRoom(roomID)
		room.moduleName = r.moduleName
		entry.rooms[roomID] = room
		r.roomCount.Add(1)
	}
	entry.mu.Unlock()

	room.SetMember(member)
	return room
}

func (r *Manager) leave(roomID, uid string) {
	index := r.hash(roomID)
	entry := &r.roomContainer[index]

	entry.mu.RLock()
	if entry.rooms == nil {
		entry.rooms = make(map[string]*Room)
	}
	room, ok := entry.rooms[roomID]
	entry.mu.RUnlock()
	if !ok {
		return
	}

	zlog.Info("leave room", zapRU(roomID, uid)...)
	left := room.DeleteMember(uid)
	if left == 0 {
		zlog.Info("delete room", zapRU(roomID, uid)...)
		entry.mu.Lock()
		if room.GetMemberCount() == 0 { // 二次查询
			delete(entry.rooms, roomID)
			r.roomCount.Sub(1)
		}
		entry.mu.Unlock()
	}
}

func (r *Manager) hash(id string) int {
	if r.containerSize != 0 {
		return int(crc32.ChecksumIEEE([]byte(id)) % uint32(r.containerSize))
	}
	return 0
}

// Report .
func (r *Manager) Report() map[string]interface{} {
	if r.roomCount.Load() == 0 {
		return nil
	}

	rt := map[string]interface{}{
		"room-count": r.roomCount.Load(),
	}
	return rt
}

type roomEntry struct {
	rooms map[string]*Room // Key roomID
	mu    sync.RWMutex
}

// Room 房间
type Room struct {
	roomID     string
	moduleName string

	mu       sync.RWMutex
	mbrMap   map[string]*Member // Key UID
	mbrSlice []*Member          // 用户列表副本，提高遍历性能
}

// NewRoom 创建房间
func NewRoom(roomID string) *Room {
	return &Room{
		roomID:   roomID,
		mbrMap:   make(map[string]*Member),
		mbrSlice: make([]*Member, 0),
	}
}

// GetRoomID 获取房间ID
func (r *Room) GetRoomID() string {
	return r.roomID
}

// GetMembers 获取用户列表
func (r *Room) GetMembers() []*Member {
	var out []*Member
	r.mu.RLock()
	out = make([]*Member, len(r.mbrSlice))
	copy(out, r.mbrSlice)
	r.mu.RUnlock()
	return out
}

// SetMember 设置用户信息
func (r *Room) SetMember(m *Member) {
	zlog.Debug("set in room", zapRU(r.roomID, m.UID)...)
	r.mu.Lock()
	if _, ok := r.mbrMap[m.UID]; !ok {
		r.mbrMap[m.UID] = m
		r.mbrSlice = append(r.mbrSlice, m)
	}
	r.mu.Unlock()
}

// GetMember 获取用户信息，不存在时返回false
func (r *Room) GetMember(uid string) (*Member, bool) {
	r.mu.RLock()
	member, ok := r.mbrMap[uid]
	r.mu.RUnlock()
	return member, ok
}

// GetMemberCount 获取房间用户数
func (r *Room) GetMemberCount() int {
	r.mu.RLock()
	count := len(r.mbrMap)
	r.mu.RUnlock()
	return count
}

// WalkMembers 遍历成员并执行do函数
func (r *Room) WalkMembers(do func(string, *Member), exclude map[string]bool) {
	// do 可能存在多重锁嵌套，因此使用member副本遍历
	mbrs := getMemberPool()
	r.mu.RLock()
	if cap(mbrs) < len(r.mbrSlice) {
		mbrs = make([]*Member, 0, len(r.mbrSlice))
	}
	mbrs = append(mbrs, r.mbrSlice...)
	r.mu.RUnlock()

	for _, mbr := range mbrs {
		if _, ok := exclude[mbr.UID]; ok {
			continue
		}
		do(mbr.UID, mbr)
	}

	putMemberPool(mbrs)
}

// DeleteMember 删除用户
func (r *Room) DeleteMember(uid string) int {
	r.mu.Lock()
	if _, ok := r.mbrMap[uid]; ok {
		delete(r.mbrMap, uid)
		r.mbrSlice = deleteMember(r.mbrSlice, uid)
	}
	l := len(r.mbrMap)
	r.mu.Unlock()

	zlog.Debug("delet from room", append(zapRU(r.roomID, uid), zap.Int("left", l))...)
	return l
}

// 移到链表末尾再删除
func deleteMember(mbr []*Member, uid string) []*Member {
	idx := -1
	l := len(mbr)
	for i := 0; i < l; i++ {
		if mbr[i].UID == uid {
			idx = i
			break
		}
	}

	if idx != -1 {
		mbr[idx], mbr[l-1] = mbr[l-1], mbr[idx] // 将要删除的元素与末尾元素调换
		mbr = mbr[:l-1]                         // 剔除末尾元素
	}
	return mbr
}

// SetUserData 存储用户自定义数据
func (r *Room) SetUserData(uid string, userData []byte) bool {
	r.mu.Lock()
	member, ok := r.mbrMap[uid]
	if ok {
		member.UserData = userData
	}
	r.mu.Unlock()
	return ok
}

// SetExtProp 存储用户扩展数据
func (r *Room) SetExtProp(uid, key string, value interface{}) bool {
	r.mu.Lock()
	member, ok := r.mbrMap[uid]
	if ok {
		if member.extProps == nil {
			member.extProps = map[string]interface{}{}
		}
		member.extProps[key] = value
	}
	r.mu.Unlock()
	return ok
}

// GetExtProp 获取用户扩展数据
func (r *Room) GetExtProp(uid, key string) (interface{}, bool) {
	var v interface{}
	r.mu.RLock()
	member, ok := r.mbrMap[uid]
	if ok {
		v, ok = member.extProps[key]
	}
	r.mu.RUnlock()

	return v, ok
}

// Member 成员
type Member struct {
	UID      string
	RoomID   string
	ConnID   string
	UserData []byte                 // 用户进入房间时带的自定义数据，通常用于展示
	extProps map[string]interface{} // 存储用户扩展数据
}
