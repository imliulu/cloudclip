package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type RegisterReq struct {
	g.Meta   `path:"/register" method:"post" sm:"用户注册" tags:"用户"`
	Mobile   string `json:"mobile" v:"phone"`
	UserName string `json:"username" v:"required|length:5,20"`
	Password string `json:"password" v:"required|length:6,30"`
	NickName string `json:"nickname"`
}

type RegisterRes struct {
	UserId   string `json:"userId"`
	UserName string `json:"userName"`
}

type LoginReq struct {
	g.Meta   `path:"/login" method:"post" sm:"登录" tags:"用户"`
	UserName string `json:"userName" v:"required"`
	Password string `json:"password" v:"required|length:6,16"`
}

type LoginRes struct {
	Token string `json:"token" dc:"需要在鉴权的接口header中加入Authorization: token"`
}
