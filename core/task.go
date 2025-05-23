package core

import (
	"context"

	"github.com/golang/protobuf/proto"
	"github.com/kyle-hy/sdk/core/room"
	"github.com/kyle-hy/sdk/core/utils"
)

// RoomTaskContext ...
type RoomTaskContext struct {
	ctx    context.Context
	room   *room.Room
	module *ModuleManager
}

// Context 返回标准Context对象
func (c *RoomTaskContext) Context() context.Context {
	return c.ctx
}

// Room 获取房间信息，返回空表明没有进入房间
func (c *RoomTaskContext) Room() *room.Room {
	return c.room
}

// RoomBroadcast 房间内广播接口
func (c *RoomTaskContext) RoomBroadcast(pb proto.Message) error {
	return c.module.Broadcast(utils.MustGetRoomID(c.ctx), pb)
}

// RoomSend 房间内单播接口
func (c *RoomTaskContext) RoomSend(uid string, pb proto.Message) error {
	return c.module.Send(utils.MustGetRoomID(c.ctx), uid, pb)
}

// RoomTaskHandler 房间内任务函数
type RoomTaskHandler func(ctx *RoomTaskContext)

// TaskContext ...
type TaskContext struct {
	ctx context.Context
}

// Context 返回标准Context对象
func (c *TaskContext) Context() context.Context {
	return c.ctx
}

// TaskHandler 模块任务函数
type TaskHandler func(ctx *TaskContext)
