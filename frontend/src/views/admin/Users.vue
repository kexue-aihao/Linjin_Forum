<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { fetchAdminUsers, setUserRole, setUserStatus } from '@/api/admin'
import type { User } from '@/types'
import { useUserStore } from '@/stores/user'
import { relativeTime } from '@/utils/time'

const userStore = useUserStore()

const items = ref<User[]>([])
const total = ref(0)
const page = ref(1)
const keyword = ref('')
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await fetchAdminUsers(page.value, keyword.value.trim())
    items.value = res.items
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function toggleBan(u: User) {
  const next = u.status === 'banned' ? 'active' : 'banned'
  await setUserStatus(u.id, next)
  message.success(next === 'banned' ? '已封禁' : '已解封')
  load()
}

async function toggleRole(u: User) {
  const next = u.role === 'admin' ? 'user' : 'admin'
  await setUserRole(u.id, next)
  message.success(`已设为${next === 'admin' ? '管理员' : '普通用户'}`)
  load()
}

function search() {
  page.value = 1
  load()
}

function changePage(p: number) {
  page.value = p
  load()
}

onMounted(load)
</script>

<template>
  <a-card title="用户管理">
    <template #extra>
      <a-input-search
        v-model:value="keyword"
        placeholder="搜索用户名/昵称"
        style="width: 220px"
        @search="search"
      />
    </template>

    <a-table
      :data-source="items"
      :loading="loading"
      :pagination="{ current: page, total, pageSize: 20, showSizeChanger: false, onChange: changePage }"
      row-key="id"
      size="middle"
    >
      <a-table-column title="ID" data-index="id" :width="70" />
      <a-table-column title="用户名" data-index="username" />
      <a-table-column title="昵称" data-index="nickname" />
      <a-table-column title="角色" :width="100">
        <template #default="{ record }">
          <a-tag :color="record.role === 'admin' ? 'volcano' : undefined">
            {{ record.role === 'admin' ? '管理员' : '用户' }}
          </a-tag>
        </template>
      </a-table-column>
      <a-table-column title="状态" :width="90">
        <template #default="{ record }">
          <a-tag :color="record.status === 'banned' ? 'red' : 'green'">
            {{ record.status === 'banned' ? '封禁' : '正常' }}
          </a-tag>
        </template>
      </a-table-column>
      <a-table-column title="主题/回复" :width="110">
        <template #default="{ record }">{{ record.thread_count }} / {{ record.post_count }}</template>
      </a-table-column>
      <a-table-column title="注册时间" :width="120">
        <template #default="{ record }">{{ relativeTime(record.created_at) }}</template>
      </a-table-column>
      <a-table-column title="操作" :width="200">
        <template #default="{ record }">
          <a-space v-if="record.id !== userStore.user?.id">
            <a-popconfirm
              :title="record.status === 'banned' ? '解封该用户？' : '封禁该用户？'"
              @confirm="toggleBan(record)"
            >
              <a-button size="small" :danger="record.status !== 'banned'">
                {{ record.status === 'banned' ? '解封' : '封禁' }}
              </a-button>
            </a-popconfirm>
            <a-popconfirm
              :title="record.role === 'admin' ? '取消管理员？' : '设为管理员？'"
              @confirm="toggleRole(record)"
            >
              <a-button size="small">
                {{ record.role === 'admin' ? '取消管理' : '设为管理' }}
              </a-button>
            </a-popconfirm>
          </a-space>
          <a-tag v-else>当前账号</a-tag>
        </template>
      </a-table-column>
    </a-table>
  </a-card>
</template>
