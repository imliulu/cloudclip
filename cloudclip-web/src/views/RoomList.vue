<template>
  <div class="room-list-container">
    <el-card class="header-card">
      <div class="header">
        <h1>
          <el-icon style="margin-right: 8px"><Folder /></el-icon>
          云剪贴板 - 房间管理
        </h1>
        <el-button type="primary" @click="showCreateDialog = true" :icon="Plus">
          创建房间
        </el-button>
      </div>
    </el-card>

    <el-card class="content-card" v-loading="loading">
      <template v-if="roomList.length > 0">
        <el-table :data="roomList" style="width: 100%" stripe>
          <el-table-column prop="roomId" label="房间ID" width="180" />
          <el-table-column prop="roomName" label="房间名称" />
          <el-table-column prop="createAt" label="创建时间" width="200">
            <template #default="{ row }">
              {{ formatDate(row.createAt) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="280" fixed="right">
            <template #default="{ row }">
              <el-button type="primary" size="small" @click="goToRoom(row.roomId)" :icon="FolderOpened">
                进入房间
              </el-button>
              <el-button type="warning" size="small" @click="handleEdit(row)" :icon="Edit">
                编辑
              </el-button>
              <el-button type="danger" size="small" @click="handleDelete(row)" :icon="Delete">
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>
      <el-empty v-else description="暂无房间，快去创建一个吧！" />
    </el-card>

    <!-- 创建房间对话框 -->
    <el-dialog
      v-model="showCreateDialog"
      title="创建新房间"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form :model="createForm" :rules="rules" ref="createFormRef" label-width="100px">
        <el-form-item label="房间名称" prop="roomName">
          <el-input
            v-model="createForm.roomName"
            placeholder="请输入房间名称"
            clearable
          />
        </el-form-item>
        <el-form-item label="房间密码" prop="roomPassword">
          <el-input
            v-model="createForm.roomPassword"
            type="password"
            placeholder="请输入房间密码（可选）"
            show-password
            clearable
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreateRoom" :loading="creating">
          创建
        </el-button>
      </template>
    </el-dialog>

    <!-- 编辑房间对话框 -->
    <el-dialog
      v-model="showEditDialog"
      title="编辑房间"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form :model="editForm" :rules="rules" ref="editFormRef" label-width="100px">
        <el-form-item label="房间名称" prop="roomName">
          <el-input
            v-model="editForm.roomName"
            placeholder="请输入房间名称"
            clearable
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditDialog = false">取消</el-button>
        <el-button type="primary" @click="handleUpdateRoom" :loading="updating">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox, type FormInstance } from 'element-plus'
import { Plus, Folder, FolderOpened, Edit, Delete } from '@element-plus/icons-vue'
import { createRoom, getRoomList, updateRoom, deleteRoom } from '@/api/room'

const router = useRouter()
const loading = ref(false)
const creating = ref(false)
const updating = ref(false)
const showCreateDialog = ref(false)
const showEditDialog = ref(false)
const createFormRef = ref<FormInstance>()
const editFormRef = ref<FormInstance>()

const roomList = ref<Array<{ roomId: string; roomName: string; createAt: string; updateAt: string }>>([])

const createForm = ref({
  roomName: '',
  roomPassword: '',
})

const editForm = ref({
  roomId: '',
  roomName: '',
})

const rules = {
  roomName: [
    { required: true, message: '请输入房间名称', trigger: 'blur' },
    { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' },
  ],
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

const fetchRoomList = async () => {
  loading.value = true
  try {
    const res = await getRoomList()
    roomList.value = res.RoomList || []
  } catch (err: any) {
    ElMessage.error(err.message || '获取房间列表失败')
  } finally {
    loading.value = false
  }
}

const handleCreateRoom = async () => {
  if (!createFormRef.value) return
  
  await createFormRef.value.validate(async (valid) => {
    if (!valid) return

    creating.value = true
    try {
      await createRoom(createForm.value.roomName, createForm.value.roomPassword)
      ElMessage.success('创建房间成功')
      showCreateDialog.value = false
      createForm.value = { roomName: '', roomPassword: '' }
      createFormRef.value?.resetFields()
      // 刷新列表
      await fetchRoomList()
    } catch (err: any) {
      ElMessage.error(err.message || '创建房间失败')
    } finally {
      creating.value = false
    }
  })
}

const goToRoom = (roomId: string) => {
  router.push({ name: 'RoomDetail', params: { id: roomId } })
}

const handleEdit = (row: any) => {
  editForm.value = {
    roomId: row.roomId,
    roomName: row.roomName,
  }
  showEditDialog.value = true
}

const handleUpdateRoom = async () => {
  if (!editFormRef.value) return
  
  await editFormRef.value.validate(async (valid) => {
    if (!valid) return

    updating.value = true
    try {
      await updateRoom(editForm.value.roomId, editForm.value.roomName)
      ElMessage.success('更新房间成功')
      showEditDialog.value = false
      await fetchRoomList()
    } catch (err: any) {
      ElMessage.error(err.message || '更新房间失败')
    } finally {
      updating.value = false
    }
  })
}

const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除房间 "${row.roomName}" 吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    
    await deleteRoom(row.roomId)
    ElMessage.success('删除房间成功')
    await fetchRoomList()
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error(err.message || '删除房间失败')
    }
  }
}

onMounted(() => {
  fetchRoomList()
})
</script>

<style scoped>
.room-list-container {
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

.header h1 {
  margin: 0;
  font-size: 24px;
  display: flex;
  align-items: center;
}

.content-card {
  min-height: 400px;
}
</style>
