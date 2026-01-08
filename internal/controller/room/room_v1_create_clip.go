package room

import (
	"context"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
)

func (c *ControllerV1) CreateClip(ctx context.Context, req *v1.CreateClipReq) (res *v1.CreateClipRes, err error) {
	if req.Content == "" {
		return nil, gerror.New("内容不能为空")
	}

	err = room.New().CreateClip(req.RoomID, req.Content)
	if err != nil {
		return nil, gerror.Wrap(err, "创建剪贴板失败")
	}

	return &v1.CreateClipRes{}, nil
}
