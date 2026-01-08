package room

import (
	"context"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerV1) UpdateRoom(ctx context.Context, req *v1.UpdateRoomReq) (res *v1.UpdateRoomRes, err error) {
	if req.RoomName == "" {
		return nil, gerror.New("房间名称不能为空")
	}

	err = room.New().Update(ctx, req.Id, room.UpdateInput{
		Name:     req.RoomName,
		Password: "", // 如果需要更新密码，可以从请求中获取
	})
	if err != nil {
		return nil, gerror.Wrap(err, "更新房间失败")
	}

	// 获取更新后的房间信息
	updatedRoom, err := room.New().GetRoom(ctx, req.Id)
	if err != nil {
		return nil, gerror.Wrap(err, "获取房间信息失败")
	}

	return &v1.UpdateRoomRes{
		RoomID:   gconv.String(updatedRoom.Id),
		RoomName: updatedRoom.RoomName,
		CreateAt: updatedRoom.CreateAt,
		UpdateAt: updatedRoom.UpdateAt,
	}, nil
}
