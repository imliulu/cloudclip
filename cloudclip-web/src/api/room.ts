// src/api/room.ts
import axios, { AxiosError } from 'axios'

// 后端基础地址，支持环境变量配置
const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8001/api/v1',
  timeout: 30000, // 30秒超时
})

// 响应拦截器：处理 GoFrame 标准响应格式
http.interceptors.response.use(
  (response) => {
    // GoFrame 使用 ghttp.MiddlewareHandlerResponse 会包装响应为 {code, message, data}
    const res = response.data
    if (res && typeof res === 'object' && 'code' in res) {
      // 标准响应格式
      if (res.code === 0) {
        // 成功，返回 data 部分
        return { ...response, data: res.data }
      } else {
        // 业务错误
        throw new Error(res.message || '请求失败')
      }
    }
    // 直接返回原始响应（如文件下载）
    return response
  },
  (error: AxiosError) => {
    // 网络错误或HTTP错误
    const message = error.response?.data
      ? typeof error.response.data === 'object' && 'message' in error.response.data
        ? (error.response.data as any).message
        : '请求失败'
      : error.message || '网络错误'
    return Promise.reject(new Error(message))
  }
)

// 上传文件到某个房间
export async function uploadRoomFile(roomId: string, file: File) {
  const formData = new FormData()
  formData.append('file', file) // 字段名必须是 file，对应后端 r.GetUploadFile("file")

  const res = await http.post(`/room/${roomId}/file`, formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  })
  // 后端返回 UploadFileRes: { fileName, url }
  return res.data as { fileName: string; url: string }
}

// 下载房间中的文件（返回一个 Blob）
export async function downloadRoomFile(roomId: string, fileName: string) {
  const res = await http.get(`/room/${roomId}/file/${fileName}`, {
    responseType: 'blob',
  })
  return res.data as Blob
}

// 创建房间
export async function createRoom(roomName: string, roomPassword: string) {
  const res = await http.post('/room/', {
    roomName,
    roomPassword,
  })
  return res.data
}

// 获取房间列表
export async function getRoomList() {
  const res = await http.get('/room/')
  // 后端返回 RoomList（大写 R）
  return res.data as { RoomList: Array<{ roomId: string; roomName: string; createAt: string; updateAt: string }> }
}

// 获取房间信息
export async function getRoomInfo(roomId: string) {
  const res = await http.get(`/room/${roomId}`)
  return res.data as { roomId: string; roomName: string; createAt: string; updateAt: string }
}

// 加入房间
export async function joinRoom(roomId: string, roomPassword: string) {
  const res = await http.post(`/room/${roomId}/join/`, {
    roomPassword,
  })
  return res.data
}

// 更新房间
export async function updateRoom(roomId: string, roomName: string) {
  const res = await http.put(`/room/${roomId}`, {
    roomName,
  })
  return res.data as { roomID: string; roomName: string; createAt: string; updateAt: string }
}

// 删除房间
export async function deleteRoom(roomId: string) {
  const res = await http.delete(`/room/${roomId}`)
  return res.data
}

// 创建剪贴板
export async function createClip(roomId: string, content: string) {
  const res = await http.post(`/room/${roomId}/clip`, {
    roomID: roomId,
    content,
  })
  return res.data
}

// 获取剪贴板列表
export async function getClipList(roomId: string) {
  const res = await http.get(`/room/${roomId}/clip`)
  // 后端返回 ClipList（大写 C）
  return res.data as { ClipList: Array<{ id: number; roomId: string; roomContent: string; createAt: string }> }
}

// 获取房间文件列表
export async function getFileList(roomId: string) {
  const res = await http.get(`/room/${roomId}/files`)
  return res.data as { fileList: Array<{ fileName: string; fileSize: number; url: string }> }
}