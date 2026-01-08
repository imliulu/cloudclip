<!-- src/views/RoomFiles.vue -->
<template>
  <div class="room-files-container">
    <el-card class="header-card">
      <div class="header">
        <h2>
          <el-icon style="margin-right: 8px"><Document /></el-icon>
          房间 {{ roomId }} 的文件
        </h2>
        <el-button @click="goBack" :icon="Back">返回房间列表</el-button>
      </div>
    </el-card>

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

      <el-alert
        v-if="message"
        :title="message"
        :type="messageType"
        :closable="false"
        style="margin-top: 12px"
      />
    </el-card>

    <el-card class="file-list-card">
      <template #header>
        <div class="card-header">
          <span>
            <el-icon style="margin-right: 8px"><Files /></el-icon>
            本次会话已上传文件
          </span>
          <el-tag v-if="files.length > 0">{{ files.length }} 个文件</el-tag>
        </div>
      </template>

      <template v-if="files.length > 0">
        <el-table :data="files" style="width: 100%" stripe>
          <el-table-column prop="fileName" label="文件名" />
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
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Upload, UploadFilled, Download, Document, Files, Paperclip, Back } from '@element-plus/icons-vue'
import { uploadRoomFile, downloadRoomFile } from '@/api/room'

const route = useRoute()
const router = useRouter()
const roomId = computed(() => route.params.id as string)

const selectedFile = ref<File | null>(null)
const uploading = ref(false)
const message = ref('')
const messageType = ref<'success' | 'error' | 'info'>('info')

// 仅记录本次页面会话中的上传记录
const files = ref<{ fileName: string; url: string }[]>([])

function onFileChange(file: any) {
  selectedFile.value = file.raw
  message.value = ''
}

const goBack = () => {
  router.push({ name: 'RoomList' })
}

async function onUpload() {
  if (!selectedFile.value) {
    message.value = '请先选择一个文件'
    messageType.value = 'error'
    return
  }
  if (!roomId.value) {
    message.value = '房间 ID 为空'
    messageType.value = 'error'
    return
  }

  uploading.value = true
  message.value = ''
  try {
    const res = await uploadRoomFile(roomId.value, selectedFile.value)
    files.value.push(res)
    message.value = `上传成功：${res.fileName}`
    messageType.value = 'success'
    selectedFile.value = null
    ElMessage.success('上传成功')
  } catch (err: any) {
    console.error('上传失败:', err)
    message.value = err.message || '上传失败，请稍后重试'
    messageType.value = 'error'
    ElMessage.error(err.message || '上传失败')
  } finally {
    uploading.value = false
  }
}

async function onDownload(file: { fileName: string; url: string }) {
  try {
    message.value = `正在下载 ${file.fileName}...`
    messageType.value = 'info'
    const blob = await downloadRoomFile(roomId.value, file.fileName)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = file.fileName
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.URL.revokeObjectURL(url)
    message.value = `下载成功：${file.fileName}`
    messageType.value = 'success'
    ElMessage.success('下载成功')
  } catch (err: any) {
    console.error('下载失败:', err)
    message.value = err.message || '下载失败，请稍后重试'
    messageType.value = 'error'
    ElMessage.error(err.message || '下载失败')
  }
}
</script>

<style scoped>
.room-files-container {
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

.upload-card {
  margin-bottom: 20px;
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