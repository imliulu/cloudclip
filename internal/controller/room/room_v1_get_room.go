package room

import (
	"context"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerV1) GetRoom(ctx context.Context, req *v1.GetRoomReq) (res *v1.GetRoomRes, err error) {
	r, err := room.New().GetRoom(ctx, req.Id)
	if err != nil {
		return nil, gerror.Wrap(err, "获取房间信息失败")
	}

	return &v1.GetRoomRes{
		RoomID:   gconv.String(r.Id),
		RoomName: r.RoomName,
		CreateAt: r.CreateAt,
		UpdateAt: r.UpdateAt,
	}, nil
}
