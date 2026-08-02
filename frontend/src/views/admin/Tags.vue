<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { deleteTag } from '@/api/admin'
import { fetchTags } from '@/api/forum'
import type { Tag } from '@/types'

const items = ref<Tag[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    items.value = await fetchTags()
  } finally {
    loading.value = false
  }
}

async function remove(t: Tag) {
  await deleteTag(t.id)
  message.success('已删除')
  load()
}

onMounted(load)
</script>

<template>
  <a-card title="标签管理">
    <a-table :data-source="items" :loading="loading" :pagination="false" row-key="id" size="middle">
      <a-table-column title="ID" data-index="id" :width="70" />
      <a-table-column title="标签" data-index="name">
        <template #default="{ record }">
          <a-tag>#{{ record.name }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column title="Slug" data-index="slug" />
      <a-table-column title="使用次数" data-index="thread_count" :width="110" />
      <a-table-column title="操作" :width="90">
        <template #default="{ record }">
          <a-popconfirm title="删除该标签？（将从所有帖子移除）" @confirm="remove(record)">
            <a-button size="small" danger>删除</a-button>
          </a-popconfirm>
        </template>
      </a-table-column>
    </a-table>
  </a-card>
</template>
