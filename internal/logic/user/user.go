package user

import (
	"cloudclip/internal/dao"
	"cloudclip/internal/model"
	"cloudclip/internal/model/do"
	"cloudclip/internal/service"
	"cloudclip/internal/utils"

	"context"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
)

// 供 service 接口使用的入参/出参结构
// （这些可以放到 internal/model 里，这里为了简单放在 logic）

// 符合 gf gen service 的命名规范：s + 大写
type sUser struct{}

func init() {
	service.RegisterUser(&sUser{})
}
func (s *sUser) Register(ctx context.Context, in *model.RegisterInput) (*model.RegisterOutput, error) {
	// 1. 校验账号是否存在
	count, err := dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Username, in.UserName).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("账号已存在")
	}

	// 2. 加密密码（演示用 MD5，你自己生产建议换 bcrypt）
	hashed := gmd5.MustEncrypt(in.Password)
	userID := utils.GenerateID()

	userData := do.Users{
		Id:        userID,
		Mobile:    in.Mobile,
		Username:  in.UserName,
		Password:  hashed,
		IsDeleted: false,
	}
	_, err = dao.Users.Ctx(ctx).Data(userData).Insert()
	if err != nil {
		return nil, err
	}

	return &model.RegisterOutput{
		UserId:   uint64(userID),
		UserName: in.UserName,
	}, nil
}

//func (s *sUser) Login(ctx context.Context, in *model.LoginInput) (*model.LoginOutput, err) {
//
//	token, err := utils.GenerateToken(userID, mobile, username)
//}
