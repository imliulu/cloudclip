package room

import (
	"context"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerV1) GetRoomList(ctx context.Context, req *v1.GetRoomListReq) (res *v1.GetRoomListRes, err error) {
	rooms, err := room.New().GetRooms(ctx)
	if err != nil {
		return nil, gerror.Wrap(err, "获取房间列表失败")
	}

	var roomList []*v1.GetRoomRes
	for _, r := range rooms {
		roomList = append(roomList, &v1.GetRoomRes{
			RoomID:   gconv.String(r.Id),
			RoomName: r.RoomName,
			CreateAt: r.CreateAt,
			UpdateAt: r.UpdateAt,
		})
	}

	return &v1.GetRoomListRes{RoomList: roomList}, nil
}
