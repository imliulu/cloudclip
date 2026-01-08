// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Rooms is the golang structure of table rooms for DAO operations like Where/Data.
type Rooms struct {
	g.Meta       `orm:"table:rooms, do:true"`
	Id           interface{} //
	RoomName     interface{} //
	RoomPassword interface{} //
	UserId       interface{} //
	IsDeleted    interface{} //
	CreateAt     *gtime.Time //
	UpdateAt     *gtime.Time //
}
