package user

import (
	"cloudclip/internal/model"
	"cloudclip/internal/service"
	"context"
	"strconv"

	"cloudclip/api/user/v1"
)

func (c *ControllerV1) Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error) {
	out, err := service.User().Register(ctx, &model.RegisterInput{})
	if err != nil {
		return nil, err
	}
	return &v1.RegisterRes{UserName: out.UserName, UserId: strconv.FormatUint(out.UserId, 10)}, nil
}
