package room

import (
	"cloudclip/internal/dao"
	"cloudclip/internal/model/do"
	"cloudclip/internal/model/entity"
	"cloudclip/internal/utils"
	"context"
	"time"

	"sync"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

type Room struct{}

func New() *Room {
	return &Room{}
}

type CreateInput struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type UpdateInput struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (u *Room) Create(ctx context.Context, input CreateInput) error {
	_, err := dao.Rooms.Ctx(ctx).Data(do.Rooms{
		Id:           utils.GenerateID(),
		RoomName:     input.Name,
		RoomPassword: input.Password,
		UserId:       0,
		IsDeleted:    0,
	}).Insert()
	if err != nil {
		return err
	}
	return nil
}

func (u *Room) Delete(ctx context.Context, id string) error {
	_, err := dao.Rooms.Ctx(ctx).Where("id", id).Update(do.Rooms{IsDeleted: 1})
	if err != nil {
		return gerror.New(err.Error())
	}
	return nil
}

func (u *Room) Update(ctx context.Context, id string, input UpdateInput) error {
	_, err := dao.Rooms.Ctx(ctx).Where("id", id).Update(do.Rooms{
		RoomName:     input.Name,
		RoomPassword: input.Password,
	})
	if err != nil {
		return gerror.New(err.Error())
	}
	return nil
}

func (u *Room) GetRoom(ctx context.Context, id string) (room *entity.Rooms, err error) {
	room = &entity.Rooms{}
	err = dao.Rooms.Ctx(ctx).Where("id", id).Where("is_deleted", 0).Scan(room)
	if err != nil {
		return nil, err
	}
	return room, nil
}

func (u *Room) GetRooms(ctx context.Context) (rooms []*entity.Rooms, err error) {
	err = dao.Rooms.Ctx(ctx).Where("is_deleted", 0).Scan(&rooms)
	if err != nil {
		return nil, err
	}
	return rooms, nil

}

func (u *Room) JoinRoom(ctx context.Context, RoomId string, RoomPassword string) (err error) {
	room := &entity.Rooms{}
	err = dao.Rooms.Ctx(ctx).Where("id", RoomId).Scan(room)
	if err != nil {
		return err
	}
	// 如果房间设置了密码，则需要验证
	if room.RoomPassword != "" && RoomPassword != room.RoomPassword {
		return gerror.New("密码错误")
	}
	return nil
}

//	type clip struct {
//		Id          int64       `json:"id"           orm:"id"         description:""`
//		RoomId      string      `json:"roomId"       orm:"room_id"    description:""`
//		RoomContent string      `json:"roomContent"  orm:"room_content"  description:""`
//		CreateAt    *gtime.Time `json:"createAt"     orm:"create_at"     description:""`
//		UpdateAt    *gtime.Time `json:"updateAt"     orm:"update_at"     description:""`
//	}
//
//	type ClipList struct {
//		data []clip
//	}
//
//	func NewClipList() *ClipList {
//		return &ClipList{
//			data: make([]clip, 0),
//		}
//	}
//
// // 如果需要访问 data，可以提供以下方法：
//
//	func (c *ClipList) GetData() []clip {
//		return c.data
//	}
//
//	func (c *ClipList) SetData(data []clip) {
//		c.data = data
//	}
//
// var Data = NewClipList()
//
// func (u *Rooms) CreateClip(RoomId string, RoomContent string) {
//
//		Data.SetData()
//		Newclips = append(Newclips, clip{
//			RoomId:      RoomId,
//			RoomContent: RoomContent,
//			CreateAt:    gtime.Now(),
//			UpdateAt:    gtime.Now(),
//		})
//		return
//	}
//
//	func (u *Rooms) GetClips(RoomId string) (res clips) {
//		res = clips
//		return res
//	}
type clip struct {
	Id          int64       `json:"id"           orm:"id"         description:""`
	RoomId      string      `json:"roomId"       orm:"room_id"    description:""`
	RoomContent string      `json:"roomContent"  orm:"room_content"  description:""`
	CreateAt    *gtime.Time `json:"createAt"     orm:"create_at"     description:""`
	UpdateAt    *gtime.Time `json:"updateAt"     orm:"update_at"     description:""`
}

// 修改 ClipList 结构体，添加互斥锁保证并发安全

type ClipList struct {
	data []clip
	mu   sync.RWMutex
}

func NewClipList() *ClipList {
	return &ClipList{
		data: make([]clip, 0),
	}
}

func (c *ClipList) GetData() []clip {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data
}

func (c *ClipList) SetData(data []clip) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = data
}

func (c *ClipList) AppendClip(clip clip) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = append(c.data, clip)
}

// 定义 clips 类型
type clips []clip

var Data = NewClipList()

// CreateClip 创建新的剪贴板内容（内存模式）
// 使用更安全的ID生成方式

func (u *Room) CreateClip(RoomId string, RoomContent string) error {
	if RoomId == "" {
		return gerror.New("房间ID不能为空")
	}
	if RoomContent == "" {
		return gerror.New("内容不能为空")
	}

	newClip := clip{
		Id:          time.Now().UnixNano(),
		RoomId:      RoomId,
		RoomContent: RoomContent,
		CreateAt:    gtime.Now(),
		UpdateAt:    gtime.Now(),
	}

	Data.AppendClip(newClip)
	return nil
}

// GetClips 获取指定房间的剪贴板列表（内存模式）
//
//	func (u *Rooms) GetClips(RoomId string) (res clips) {
//		allClips := Data.GetData()
//		fmt.Println(allClips)
//		// 筛选指定房间的剪贴板
//		for _, clip := range allClips {
//			if clip.RoomId == RoomId {
//				res = append(res, clip)
//			}
//		}
//
//		return res
//	}
func (u *Room) GetClips(RoomId any) (res clips) {
	allClips := Data.GetData()
	// 筛选指定房间的剪贴板
	for _, clip := range allClips {
		if clip.RoomId == RoomId {
			res = append(res, clip)
		}
	}
	return res
}
