// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package room

import (
	"context"

	"cloudclip/api/room/v1"
)

type IRoomV1 interface {
	CreateRoom(ctx context.Context, req *v1.CreateRoomReq) (res *v1.CreateRoomRes, err error)
	DeleteRoom(ctx context.Context, req *v1.DeleteRoomReq) (res *v1.DeleteRoomRes, err error)
	GetRoom(ctx context.Context, req *v1.GetRoomReq) (res *v1.GetRoomRes, err error)
	UpdateRoom(ctx context.Context, req *v1.UpdateRoomReq) (res *v1.UpdateRoomRes, err error)
	GetRoomList(ctx context.Context, req *v1.GetRoomListReq) (res *v1.GetRoomListRes, err error)
	JoinRoom(ctx context.Context, req *v1.JoinRoomReq) (res *v1.JoinRoomRes, err error)
	CreateClip(ctx context.Context, req *v1.CreateClipReq) (res *v1.CreateClipRes, err error)
	GetClipList(ctx context.Context, req *v1.GetClipListReq) (res *v1.GetClipListRes, err error)
}
