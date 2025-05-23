package core

// RoomController 用户自定义房间控制器接口
type RoomController interface {
	OnEnter(ctx *Context, op *EnterRoom) error
	OnLeave(ctx *Context, op *LeaveRoom) error
}

type internalRoomController struct {
	RoomController
}

func newInternalRoomController(roomController RoomController) *internalRoomController {
	return &internalRoomController{RoomController: roomController}
}

func (c *internalRoomController) OnEnter(ctx *CtxParam, op *EnterRoom) error {
	return c.RoomController.OnEnter(&Context{ctx}, &EnterRoom{ExtraStr: op.ExtraStr, ExtraBytes: op.ExtraBytes})
}

func (c *internalRoomController) OnLeave(ctx *CtxParam, op *LeaveRoom) error {
	return c.RoomController.OnLeave(&Context{ctx}, &LeaveRoom{
		ExtraStr:        op.ExtraStr,
		ExtraBytes:      op.ExtraBytes,
		LeaveRoomReason: op.LeaveRoomReason,
	})
}
