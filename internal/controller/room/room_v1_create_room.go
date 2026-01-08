package room

import (
	"context"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
)

func (c *ControllerV1) CreateRoom(ctx context.Context, req *v1.CreateRoomReq) (res *v1.CreateRoomRes, err error) {
	if req.RoomName == "" {
		return nil, gerror.New("房间名称不能为空")
	}

	err = room.New().Create(ctx, room.CreateInput{
		Name:     req.RoomName,
		Password: req.RoomPassword,
	})
	if err != nil {
		return nil, gerror.Wrap(err, "创建房间失败")
	}

	return &v1.CreateRoomRes{}, nil
}
