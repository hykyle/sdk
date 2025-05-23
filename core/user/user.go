package user

import (
	"hash/crc32"
	"sync"

	"github.com/kyle-hy/sdk/core/sender"
	"github.com/kyle-hy/zlog"
	"go.uber.org/atomic"
	"go.uber.org/zap"
)

const containerSize = 256

// UserMgr 全局的用户管理
var UserMgr *Manager

// InitUserMgr 初始化用户管理模块
func InitUserMgr(multiAgent, multiOnline bool) {
	UserMgr = NewUserManager(multiAgent, multiOnline)
}

// Manager 用户管理对象
type Manager struct {
	userContainer []userEntry // 减少锁竞争
	containerSize int
	userCount     atomic.Int64 // 用户计数
	agentCount    atomic.Int64 // 连接计数
	multiAgent    bool         // 是否允许多端
	multiOnline   bool         // 是否允许多端多登
}

// NewUserManager ...
func NewUserManager(multiAgent, multiOnline bool) *Manager {
	r := &Manager{
		containerSize: containerSize,
		userContainer: make([]userEntry, containerSize),
		multiAgent:    multiAgent,
		multiOnline:   multiOnline,
	}
	return r
}
func (r *Manager) hash(id string) int {
	if r.containerSize != 0 {
		return int(crc32.ChecksumIEEE([]byte(id)) % uint32(r.containerSize))
	}
	return 0
}

// GetUser 获取用户，当UID不存在时，返回空指针
func (r *Manager) GetUser(uid string) (*User, bool) {
	index := r.hash(uid)
	entry := &r.userContainer[index]

	entry.mu.RLock()
	defer entry.mu.RUnlock()

	user, ok := entry.users[uid]
	return user, ok
}

// GetUserAgents 获取用户的Agent列表
func (r *Manager) GetUserAgents(uid string) []*Agent {
	user, ok := r.GetUser(uid)
	if ok {
		return user.Agents()
	}
	return nil
}

// SetUser 添加用户
func (r *Manager) SetUser(uid string, s sender.Sender) *Agent {
	index := r.hash(uid)
	entry := &r.userContainer[index]

	user, ok := entry.GetUser(uid)
	if ok {
		if r.multiOnline {
			// 允许多端多登的情况
			ok := user.SetMultiOnline(s)
			if ok {
				r.agentCount.Add(1)
			}
			return nil
		} else if r.multiAgent {
			// 允许多端单登的情况
			old, isNew := user.SetMultiAgent(s)
			if isNew {
				r.agentCount.Add(1)
			}
			if old != nil {
				zlog.Info("repeated user agent", zap.String("old", old.GetConnID()), zap.String("new", s.GetConnID()),
					zap.String("uid", uid), zap.String("userAgent", s.GetUserAgent()))
			}
			return old
		} else {
			// 只允许一处登录的情况
			old, isNew := user.SetUniqueAgent(s)
			if isNew {
				r.agentCount.Add(1)
			}
			if old != nil {
				zlog.Info("repeated user agent", zap.String("old", old.GetConnID()), zap.String("new", s.GetConnID()),
					zap.String("uid", uid), zap.String("userAgent", s.GetUserAgent()))
			}
			return old
		}
	}

	// 用户不存在
	user = NewUser(uid)
	user.SetMultiOnline(s)
	entry.SetUser(user)
	r.userCount.Add(1)
	r.agentCount.Add(1)
	return nil
}

// DeleteUserAgent 删除连接，连接为空时删除用户并返回true
func (r *Manager) DeleteUserAgent(uid, userAgnet, connID string) (*User, bool) {
	index := r.hash(uid)
	entry := &r.userContainer[index]
	user, ok := entry.GetUser(uid)
	if !ok {
		return nil, false
	}
	if user.DeleteAgent(userAgnet, connID) {
		r.agentCount.Sub(1)
	}
	var ret bool
	if user.AgentCount() == 0 {
		entry.DeleteUser(uid)
		r.userCount.Sub(1)
		ret = true
	}
	return user, ret
}

// Report .
func (r *Manager) Report() map[string]interface{} {
	if r.userCount.Load() == 0 {
		return nil
	}

	rt := map[string]interface{}{
		"user-count":  r.userCount.Load(),
		"agent-count": r.agentCount.Load(),
	}
	return rt
}

type userEntry struct {
	users map[string]*User // Key uid
	mu    sync.RWMutex
}

func (ue *userEntry) GetUser(uid string) (*User, bool) {
	ue.mu.RLock()
	u, ok := ue.users[uid]
	ue.mu.RUnlock()
	return u, ok
}

func (ue *userEntry) SetUser(user *User) {
	ue.mu.Lock()
	if ue.users == nil {
		ue.users = map[string]*User{}
	}
	ue.users[user.UID] = user
	ue.mu.Unlock()
}

func (ue *userEntry) DeleteUser(uid string) {
	ue.mu.Lock()
	if ue.users == nil {
		ue.users = map[string]*User{}
	}
	delete(ue.users, uid)
	ue.mu.Unlock()
}

// Agent 用户连接
type Agent struct {
	sender.Sender
}

// User 房间
type User struct {
	UID           string
	agents        []*Agent            // 三端Agent key userAgent
	moduleRoomIDs map[string][]string // 记录已进入模块的房间列表 key moduleName
	mu            sync.RWMutex
}

// NewUser 构造用户数据
func NewUser(uid string) *User {
	return &User{
		UID:           uid,
		moduleRoomIDs: map[string][]string{},
		agents:        []*Agent{},
	}
}

// SetMultiOnline 设置多端多登的agent,各端允许多登
func (m *User) SetMultiOnline(s sender.Sender) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 先查询旧的
	for _, a := range m.agents {
		if a.GetConnID() == s.GetConnID() {
			return false
		}
	}

	m.agents = append(m.agents, &Agent{Sender: s})
	return true
}

// SetMultiAgent 设置多端的agent,一端只允许一个登录
func (m *User) SetMultiAgent(s sender.Sender) (old *Agent, isnew bool) {
	idx := -1
	agent := &Agent{
		Sender: s,
	}

	// 先查询旧的
	m.mu.Lock()
	for i, a := range m.agents {
		if a.GetUserAgent() == s.GetUserAgent() {
			idx = i
			old = a
			break
		}
	}
	// userAgent已存在则替换
	if idx == -1 {
		m.agents = append(m.agents, agent)
	} else {
		m.agents[idx] = agent
	}
	m.mu.Unlock()

	// 是新连接则替换并返回旧的agent
	if old != nil {
		if old.GetConnID() == s.GetConnID() {
			return nil, false
		}
		return old, true
	}
	return nil, true
}

// SetUniqueAgent 设置唯一一端的agent
// 若已存在旧的则替换并返回旧的sender
func (m *User) SetUniqueAgent(s sender.Sender) (old *Agent, isnew bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 记录旧的agent
	if len(m.agents) > 0 {
		old = m.agents[0]
		m.agents[0] = &Agent{s}
	} else {
		m.agents = append(m.agents, &Agent{s})
	}

	// 是新连接则替换并返回旧的agent
	if old != nil {
		if old.GetConnID() == s.GetConnID() {
			return nil, false
		}
		return old, true
	}
	return nil, true
}

// GetAgent 获取指定端的Agent
func (m *User) GetAgent(userAgent string) []*Agent {
	m.mu.RLock()
	defer m.mu.RUnlock()

	as := []*Agent{}
	for _, a := range m.agents {
		if a.GetUserAgent() == userAgent {
			as = append(as, a)
		}
	}
	return as
}

// DeleteAgent 删除指定端的Agent
func (m *User) DeleteAgent(userAgent, connID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	for idx, a := range m.agents {
		if a.GetUserAgent() == userAgent && a.GetConnID() == connID {
			m.agents = append(m.agents[:idx], m.agents[idx+1:]...)
			return true
		}
	}
	return false
}

// AgentCount 获取sender数量
func (m *User) AgentCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.agents)
}

// Agents 获取Agent列表
func (m *User) Agents() []*Agent {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ss := []*Agent{}
	for _, s := range m.agents {
		ss = append(ss, s)
	}
	return ss
}

// Options ...
type Options struct {
	includes map[string]struct{}
	excludes map[string]struct{}
}

// NewOptions .
func NewOptions() *Options {
	eo := &Options{
		includes: map[string]struct{}{},
		excludes: map[string]struct{}{},
	}
	return eo
}

// Option ...
type Option func(opt *Options)

// Include 包含单个id
func Include(id string) Option {
	return func(opt *Options) {
		if len(id) == 0 {
			return
		}
		opt.includes[id] = struct{}{}
	}
}

// Exclude 忽略单个id
func Exclude(id string) Option {
	return func(opt *Options) {
		if len(id) == 0 {
			return
		}
		opt.excludes[id] = struct{}{}
	}
}

// IncludeList 包含列表
func IncludeList(ids []string) Option {
	return func(opt *Options) {
		if len(ids) == 0 {
			return
		}
		for _, id := range ids {
			if len(id) == 0 {
				continue
			}
			opt.includes[id] = struct{}{}
		}
	}
}

// ExcludeList 忽略列表
func ExcludeList(ids []string) Option {
	return func(opt *Options) {
		if len(ids) == 0 {
			return
		}
		for _, id := range ids {
			if len(id) == 0 {
				continue
			}
			opt.excludes[id] = struct{}{}
		}
	}
}

// WalkAgents 遍历用户所有agent
func (m *User) WalkAgents(do func(agent *Agent), opts ...Option) {
	option := Options{
		includes: map[string]struct{}{},
		excludes: map[string]struct{}{},
	}
	for _, o := range opts {
		o(&option)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, s := range m.agents {
		if len(option.includes) > 0 {
			if _, ok := option.includes[s.GetConnID()]; !ok {
				continue
			}
		} else if len(option.excludes) > 0 {
			if _, ok := option.excludes[s.GetConnID()]; ok {
				continue
			}
		}

		do(s)
	}
}

// SetModuleRoomID 记录已进入模块的房间ID
func (m *User) SetModuleRoomID(moduleName, roomID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	roomIDs := m.moduleRoomIDs[moduleName]
	for _, rm := range roomIDs {
		if rm == roomID {
			return
		}
	}
	m.moduleRoomIDs[moduleName] = append(roomIDs, roomID)
	zlog.Debug("user in rooms of module", zap.String("uid", m.UID), zap.Reflect("rooms", m.moduleRoomIDs))
}

// DeleteModuleRoomID 清除进入模块的房间ID
func (m *User) DeleteModuleRoomID(moduleName, roomID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	roomIDs := m.moduleRoomIDs[moduleName]
	for idx, rm := range roomIDs {
		if rm == roomID {
			roomIDs = append(roomIDs[:idx], roomIDs[idx+1:]...)
			m.moduleRoomIDs[moduleName] = roomIDs
			return
		}
	}
}

// GetAllModuleRoomID 清除进入模块的房间ID
func (m *User) GetAllModuleRoomID() map[string][]string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	mr := map[string][]string{}
	for m, ids := range m.moduleRoomIDs {
		c := make([]string, len(ids), len(ids))
		copy(c, ids)
		mr[m] = c
	}
	return mr
}
