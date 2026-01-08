package room

import (
	"context"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
)

func (c *ControllerV1) DeleteRoom(ctx context.Context, req *v1.DeleteRoomReq) (res *v1.DeleteRoomRes, err error) {
	err = room.New().Delete(ctx, req.Id)
	if err != nil {
		return nil, gerror.Wrap(err, "删除房间失败")
	}
	return &v1.DeleteRoomRes{}, nil
}
