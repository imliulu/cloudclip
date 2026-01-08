// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure for table users.
type Users struct {
	Id        int64       `json:"id"        orm:"id"         description:""` //
	Mobile    string      `json:"mobile"    orm:"mobile"     description:""` //
	Username  string      `json:"username"  orm:"username"   description:""` //
	Password  string      `json:"password"  orm:"password"   description:""` //
	CreateAt  *gtime.Time `json:"createAt"  orm:"create_at"  description:""` //
	UpdateAt  *gtime.Time `json:"updateAt"  orm:"update_at"  description:""` //
	IsDeleted int         `json:"isDeleted" orm:"is_deleted" description:""` //
}
