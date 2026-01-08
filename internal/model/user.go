package model

type RegisterInput struct {
	UserName string
	Password string
	Mobile   string
	NickName string
}
type RegisterOutput struct {
	UserId   uint64
	UserName string
}

type LoginInput struct {
	UserName string
	Password string
}
type LoginOutput struct {
	Token string
}
