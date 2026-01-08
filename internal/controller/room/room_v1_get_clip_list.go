package room

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	v1 "cloudclip/api/room/v1"
	"cloudclip/internal/logic/room"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) GetClipList(ctx context.Context, req *v1.GetClipListReq) (res *v1.GetClipListRes, err error) {
	clips := room.New().GetClips(req.Id)
	return &v1.GetClipListRes{
		ClipList: clips,
	}, nil
}

// UploadFile 房间内上传文件
func (c *ControllerV1) UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error) {
	r := g.RequestFromCtx(ctx)
	file := r.GetUploadFile("file")
	if file == nil {
		return nil, gerror.New("上传文件失败")
	}

	// 使用 data/files/{roomId} 目录存储文件
	dir := filepath.Join("data", "files", req.Id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, gerror.Wrap(err, "创建上传目录失败")
	}

	savedPath, err := file.Save(dir)
	if err != nil {
		return nil, gerror.Wrap(err, "保存文件失败")
	}

	fileName := filepath.Base(savedPath)
	url := fmt.Sprintf("/room/%s/file/%s", req.Id, fileName)

	return &v1.UploadFileRes{
		FileName: fileName,
		Url:      url,
	}, nil
}

// DownloadFile 房间内下载文件
func (c *ControllerV1) DownloadFile(ctx context.Context, req *v1.DownloadFileReq) (res *v1.DownloadFileRes, err error) {
	r := g.RequestFromCtx(ctx)
	// 使用 data/files/{roomId} 目录
	filePath := filepath.Join("data", "files", req.Id, req.Name)

	// 验证文件路径，防止路径穿越攻击
	abs, _ := filepath.Abs(filePath)
	baseDir, _ := filepath.Abs(filepath.Join("data", "files", req.Id))
	if !filepath.HasPrefix(abs, baseDir) {
		return nil, gerror.New("非法文件路径")
	}

	r.Response.ServeFile(filePath)
	return nil, nil
}

// GetFileList 获取房间文件列表
func (c *ControllerV1) GetFileList(ctx context.Context, req *v1.GetFileListReq) (res *v1.GetFileListRes, err error) {
	// 使用 data/files/{roomId} 目录
	dir := filepath.Join("data", "files", req.Id)

	// 检查目录是否存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return &v1.GetFileListRes{
			FileList: []v1.FileInfo{},
		}, nil
	}

	// 读取目录下的所有文件
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, gerror.Wrap(err, "读取文件列表失败")
	}

	fileList := make([]v1.FileInfo, 0)
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		fileList = append(fileList, v1.FileInfo{
			FileName: file.Name(),
			FileSize: info.Size(),
			Url:      fmt.Sprintf("/room/%s/file/%s", req.Id, file.Name()),
		})
	}

	return &v1.GetFileListRes{
		FileList: fileList,
	}, nil
}
