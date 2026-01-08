package room

import (
	"context"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
)

func (c *ControllerV1) JoinRoom(ctx context.Context, req *v1.JoinRoomReq) (res *v1.JoinRoomRes, err error) {
	// 验证房间密码
	err = room.New().JoinRoom(ctx, req.Id, req.RoomPassword)
	if err != nil {
		return nil, gerror.Wrap(err, "加入房间失败")
	}

	return &v1.JoinRoomRes{
		Status: "success",
	}, nil
}
