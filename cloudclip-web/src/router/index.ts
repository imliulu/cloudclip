// src/router/index.ts
import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import RoomList from '@/views/RoomList.vue'
import RoomDetail from '@/views/RoomDetail.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'RoomList',
    component: RoomList,
  },
  {
    path: '/room/:id',
    name: 'RoomDetail',
    component: RoomDetail,
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router