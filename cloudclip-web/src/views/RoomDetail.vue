<template>
  <div class="room-detail-container">
    <!-- 密码验证对话框 -->
    <el-dialog
      v-model="showPasswordDialog"
      title="加入房间"
      width="400px"
      :close-on-click-modal="false"
      :show-close="false"
    >
      <el-form :model="passwordForm" ref="passwordFormRef">
        <el-form-item label="房间密码">
          <el-input
            v-model="passwordForm.password"
            type="password"
            placeholder="请输入房间密码"
            show-password
            @keyup.enter="handleJoinRoom"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="goBack">取消</el-button>
        <el-button type="primary" @click="handleJoinRoom" :loading="joining">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- 房间内容 -->
    <div v-if="!showPasswordDialog">
      <el-card class="header-card">
        <div class="header">
          <h2>
            <el-icon style="margin-right: 8px"><House /></el-icon>
            房间：{{ roomInfo?.roomName || roomId }}
          </h2>
          <el-button @click="goBack" :icon="Back">返回房间列表</el-button>
        </div>
      </el-card>

      <!-- 标签页 -->
      <el-tabs v-model="activeTab" class="tabs-container">
        <!-- 剪贴板共享 -->
        <el-tab-pane label="剪贴板共享" name="clipboard">
          <el-card>
            <div class="clipboard-section">
              <el-input
                v-model="clipContent"
                type="textarea"
                :rows="4"
                placeholder="请粘贴或输入要共享的文本内容..."
                maxlength="5000"
                show-word-limit
              />
              <el-button
                type="primary"
                @click="handleCreateClip"
                :loading="creating"
                :icon="DocumentAdd"
                style="margin-top: 12px"
              >
                共享内容
              </el-button>
            </div>

            <el-divider />

            <div class="clip-list">
              <h3>共享记录</h3>
              <template v-if="clipList.length > 0">
                <el-card
                  v-for="clip in clipList"
                  :key="clip.id"
                  class="clip-item"
                  shadow="hover"
                >
                  <div class="clip-content">
                    <pre>{{ clip.roomContent }}</pre>
                  </div>
                  <div class="clip-footer">
                    <span class="clip-time">{{ formatDate(clip.createAt) }}</span>
                    <el-button
                      type="primary"
                      size="small"
                      @click="copyToClipboard(clip.roomContent)"
                      :icon="CopyDocument"
                    >
                      复制
                    </el-button>
                  </div>
                </el-card>
              </template>
              <el-empty v-else description="暂无共享内容" />
            </div>
          </el-card>
        </el-tab-pane>

        <!-- 文件共享 -->
        <el-tab-pane label="文件共享" name="files">
          <el-card class="upload-card">
            <div class="upload-section">
              <el-upload
                :auto-upload="false"
                :on-change="onFileChange"
                :show-file-list="false"
                :limit="1"
              >
                <el-button :icon="Upload">选择文件</el-button>
              </el-upload>
              <el-button
                type="primary"
                :disabled="!selectedFile || uploading"
                @click="onUpload"
                :loading="uploading"
                :icon="UploadFilled"
              >
                {{ uploading ? '上传中...' : '上传文件' }}
              </el-button>
              <span v-if="selectedFile" class="file-name">
                <el-icon><Paperclip /></el-icon>
                {{ selectedFile.name }}
              </span>
            </div>
          </el-card>

          <el-card class="file-list-card" style="margin-top: 20px">
            <template #header>
              <div class="card-header">
                <span>
                  <el-icon style="margin-right: 8px"><Files /></el-icon>
                  已上传文件
                </span>
                <el-tag v-if="files.length > 0">{{ files.length }} 个文件</el-tag>
              </div>
            </template>

            <template v-if="files.length > 0">
              <el-table :data="files" style="width: 100%" stripe>
                <el-table-column prop="fileName" label="文件名" />
                <el-table-column label="大小" width="120">
                  <template #default="{ row }">
                    {{ formatFileSize(row.fileSize) }}
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="150" align="center">
                  <template #default="{ row }">
                    <el-button
                      type="primary"
                      size="small"
                      @click="onDownload(row)"
                      :icon="Download"
                    >
                      下载
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </template>
            <el-empty v-else description="暂时还没有上传文件" />
          </el-card>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Upload,
  UploadFilled,
  Download,
  Files,
  Paperclip,
  Back,
  House,
  DocumentAdd,
  CopyDocument,
} from '@element-plus/icons-vue'
import {
  joinRoom,
  getRoomInfo,
  uploadRoomFile,
  downloadRoomFile,
  createClip,
  getClipList,
  getFileList,
} from '@/api/room'

const route = useRoute()
const router = useRouter()
const roomId = computed(() => route.params.id as string)

const showPasswordDialog = ref(true)
const joining = ref(false)
const passwordForm = ref({ password: '' })

const activeTab = ref('clipboard')
const roomInfo = ref<any>(null)

// 剪贴板相关
const clipContent = ref('')
const creating = ref(false)
const clipList = ref<Array<{ id: number; roomId: string; roomContent: string; createAt: string }>>([])

// 文件相关
const selectedFile = ref<File | null>(null)
const uploading = ref(false)
const files = ref<Array<{ fileName: string; fileSize: number; url: string }>>([])

const goBack = () => {
  router.push({ name: 'RoomList' })
}

const handleJoinRoom = async () => {
  joining.value = true
  try {
    await joinRoom(roomId.value, passwordForm.value.password)
    showPasswordDialog.value = false
    await loadRoomInfo()
    await loadClipList()
    await loadFileList()
  } catch (err: any) {
    ElMessage.error(err.message || '密码错误或加入房间失败')
  } finally {
    joining.value = false
  }
}

const loadRoomInfo = async () => {
  try {
    roomInfo.value = await getRoomInfo(roomId.value)
  } catch (err) {
    console.error('获取房间信息失败:', err)
  }
}

const loadClipList = async () => {
  try {
    const res = await getClipList(roomId.value)
    clipList.value = res.ClipList || []
  } catch (err: any) {
    console.error('获取剪贴板列表失败:', err)
  }
}

const loadFileList = async () => {
  try {
    const res = await getFileList(roomId.value)
    files.value = res.fileList || []
  } catch (err: any) {
    console.error('获取文件列表失败:', err)
  }
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const handleCreateClip = async () => {
  if (!clipContent.value.trim()) {
    ElMessage.warning('请输入要共享的内容')
    return
  }

  creating.value = true
  try {
    await createClip(roomId.value, clipContent.value)
    ElMessage.success('共享成功')
    clipContent.value = ''
    await loadClipList()
  } catch (err: any) {
    ElMessage.error(err.message || '共享失败')
  } finally {
    creating.value = false
  }
}

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制到剪贴板')
  } catch (err) {
    ElMessage.error('复制失败，请手动复制')
  }
}

// 文件上传相关
function onFileChange(file: any) {
  selectedFile.value = file.raw
}

async function onUpload() {
  if (!selectedFile.value) {
    ElMessage.warning('请先选择一个文件')
    return
  }

  uploading.value = true
  try {
    await uploadRoomFile(roomId.value, selectedFile.value)
    ElMessage.success('上传成功')
    selectedFile.value = null
    await loadFileList() // 重新加载文件列表
  } catch (err: any) {
    console.error('上传失败:', err)
    ElMessage.error(err.message || '上传失败')
  } finally {
    uploading.value = false
  }
}

async function onDownload(file: { fileName: string; url: string }) {
  try {
    const blob = await downloadRoomFile(roomId.value, file.fileName)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = file.fileName
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.URL.revokeObjectURL(url)
    ElMessage.success('下载成功')
  } catch (err: any) {
    console.error('下载失败:', err)
    ElMessage.error(err.message || '下载失败')
  }
}

const formatFileSize = (bytes: number) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

onMounted(() => {
  // 页面加载时显示密码对话框
})
</script>

<style scoped>
.room-detail-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.header-card {
  margin-bottom: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header h2 {
  margin: 0;
  font-size: 20px;
  display: flex;
  align-items: center;
}

.tabs-container {
  background: white;
  padding: 20px;
  border-radius: 4px;
}

.clipboard-section {
  margin-bottom: 20px;
}

.clip-list {
  margin-top: 20px;
}

.clip-list h3 {
  margin-bottom: 16px;
  font-size: 16px;
}

.clip-item {
  margin-bottom: 12px;
}

.clip-content {
  margin-bottom: 12px;
}

.clip-content pre {
  white-space: pre-wrap;
  word-wrap: break-word;
  margin: 0;
  font-family: inherit;
  color: #303133;
}

.clip-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: 8px;
  border-top: 1px solid #ebeef5;
}

.clip-time {
  font-size: 12px;
  color: #909399;
}

.upload-section {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.file-name {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #606266;
  font-size: 14px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header span {
  display: flex;
  align-items: center;
  font-weight: 500;
}
</style>
