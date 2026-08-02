<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { fetchAdminPosts } from '@/api/admin'
import { deletePost } from '@/api/forum'
import type { Post } from '@/types'
import { relativeTime } from '@/utils/time'

const router = useRouter()

const items = ref<Post[]>([])
const total = ref(0)
const page = ref(1)
const keyword = ref('')
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await fetchAdminPosts(page.value, keyword.value.trim())
    items.value = res.items
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function remove(p: Post) {
  await deletePost(p.id)
  message.success('已删除')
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
  <a-card title="内容审核（最新回复）">
    <template #extra>
      <a-input-search
        v-model:value="keyword"
        placeholder="搜索回复内容"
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
      <a-table-column title="内容" data-index="content" ellipsis />
      <a-table-column title="作者" :width="130">
        <template #default="{ record }">{{ record.author?.username }}</template>
      </a-table-column>
      <a-table-column title="所属帖子" :width="200">
        <template #default="{ record }">
          <a @click="router.push(`/threads/${record.thread_id}`)">{{ record.thread_title }}</a>
        </template>
      </a-table-column>
      <a-table-column title="时间" :width="110">
        <template #default="{ record }">{{ relativeTime(record.created_at) }}</template>
      </a-table-column>
      <a-table-column title="操作" :width="90">
        <template #default="{ record }">
          <a-popconfirm title="删除该回复？" @confirm="remove(record)">
            <a-button size="small" danger>删除</a-button>
          </a-popconfirm>
        </template>
      </a-table-column>
    </a-table>
  </a-card>
</template>
