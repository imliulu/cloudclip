// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Rooms is the golang structure for table rooms.
type Rooms struct {
	Id           uint64      `json:"id"           orm:"id"            description:""` //
	RoomName     string      `json:"roomName"     orm:"room_name"     description:""` //
	RoomPassword string      `json:"roomPassword" orm:"room_password" description:""` //
	UserId       int64       `json:"userId"       orm:"user_id"       description:""` //
	IsDeleted    int         `json:"isDeleted"    orm:"is_deleted"    description:""` //
	CreateAt     *gtime.Time `json:"createAt"     orm:"create_at"     description:""` //
	UpdateAt     *gtime.Time `json:"updateAt"     orm:"update_at"     description:""` //
}
