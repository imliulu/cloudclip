package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type CreateRoomReq struct {
	g.Meta       `path:"/" method:"post" sm:"创建一个房间" tags:"房间"`
	RoomName     string `json:"roomName"`
	RoomPassword string `json:"roomPassword"`
}

type CreateRoomRes struct {
}

type DeleteRoomReq struct {
	g.Meta `path:"/{id}" method:"delete" sm:"删除一个房间" tags:"房间"`
	Id     string `json:"id" in:"path" v:"required"`
}
type DeleteRoomRes struct {
}

type GetRoomReq struct {
	g.Meta   `path:"/{id}" method:"get" sm:"获取一个房间信息" tags:"房间"`
	Id       string `json:"id" in:"path" v:"required"`
	RoomID   uint   `json:"roomId"`
	RoomName string `json:"roomName"`
}
type GetRoomRes struct {
	RoomID   string      `json:"roomId"`
	RoomName string      `json:"roomName"`
	CreateAt *gtime.Time `json:"createAt"`
	UpdateAt *gtime.Time `json:"updateAt"`
}
type UpdateRoomReq struct {
	g.Meta   `path:"/{id}" method:"put" sm:"更新一个房间信息" tags:"房间"`
	Id       string `json:"id" in:"path" v:"required"`
	RoomID   uint   `json:"roomID"`
	RoomName string `json:"roomName"`
}
type UpdateRoomRes struct {
	RoomID   string      `json:"roomID"`
	RoomName string      `json:"roomName"`
	CreateAt *gtime.Time `json:"createAt"`
	UpdateAt *gtime.Time `json:"updateAt"`
}

type GetRoomListReq struct {
	g.Meta `path:"/" method:"get" sm:"获取所有房间信息列表" tags:"房间"`
}
type GetRoomListRes struct {
	RoomList []*GetRoomRes
}

type JoinRoomReq struct {
	g.Meta       `path:"/{id}/join" method:"post" sm:"加入一个房间" tags:"房间"`
	Id           string `json:"id" in:"path" dc:"房间ID"`
	RoomPassword string `json:"roomPassword" dc:"房间密码（可选）"` // 密码可选
}
type JoinRoomRes struct {
	Status string `json:"status"`
}

type CreateClipReq struct {
	g.Meta   `path:"/{id}/clip" method:"post" sm:"创建一个剪切板" tags:"剪切板"`
	RoomID   string `json:"roomID"`
	Content  string `json:"content"`
	CreateAt *gtime.Time
}

type CreateClipRes struct {
}

type GetClipReq struct {
}

type GetClipRes struct {
}

type GetClipListReq struct {
	g.Meta `path:"/{id}/clip" method:"get" sm:"获取所有剪切板信息列表" tags:"剪切板"`
	Id     string `json:"id" in:"path" v:"required" dc:"房间ID"`
}

type GetClipListRes struct {
	ClipList interface{}
}

// 获取房间文件列表
type GetFileListReq struct {
	g.Meta `path:"/{id}/files" method:"get" sm:"获取房间文件列表" tags:"文件"`
	Id     string `json:"id" in:"path" v:"required" dc:"房间ID"`
}

type GetFileListRes struct {
	FileList []FileInfo `json:"fileList"`
}

type FileInfo struct {
	FileName string `json:"fileName"`
	FileSize int64  `json:"fileSize"`
	Url      string `json:"url"`
}

type UploadFileReq struct {
	g.Meta `path:"/{id}/file" method:"post" sm:"上传文件" tags:"文件"`
	Id     string `json:"id" in:"path" v:"required"`
}

type UploadFileRes struct {
	FileName string `json:"fileName"`
	Url      string `json:"url"`
}

type DownloadFileReq struct {
	g.Meta `path:"/{id}/file/{name}" method:"get" sm:"下载文件" tags:"文件"`
	Id     string `json:"id" in:"path" v:"required"`
	Name   string `json:"name" in:"path" v:"required"`
}

type DownloadFileRes struct {
}
