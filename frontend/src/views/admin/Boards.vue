<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { message } from 'ant-design-vue'
import { createBoard, deleteBoard, updateBoard } from '@/api/admin'
import { fetchBoards } from '@/api/forum'
import type { Board } from '@/types'

const items = ref<Board[]>([])
const loading = ref(false)

const modalOpen = ref(false)
const editing = ref<Board | null>(null)
const form = reactive({ name: '', slug: '', description: '', sort_order: 0 })
const saving = ref(false)

async function load() {
  loading.value = true
  try {
    items.value = await fetchBoards()
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  Object.assign(form, { name: '', slug: '', description: '', sort_order: 0 })
  modalOpen.value = true
}

function openEdit(b: Board) {
  editing.value = b
  Object.assign(form, {
    name: b.name,
    slug: b.slug,
    description: b.description,
    sort_order: b.sort_order,
  })
  modalOpen.value = true
}

async function save() {
  if (!form.name.trim() || !form.slug.trim()) {
    message.warning('名称与 slug 必填')
    return
  }
  saving.value = true
  try {
    if (editing.value) {
      await updateBoard(editing.value.id, { ...form })
      message.success('已保存')
    } else {
      await createBoard({ ...form })
      message.success('已创建')
    }
    modalOpen.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function remove(b: Board) {
  await deleteBoard(b.id)
  message.success('已删除')
  load()
}

onMounted(load)
</script>

<template>
  <a-card title="版块管理">
    <template #extra>
      <a-button type="primary" @click="openCreate">新建版块</a-button>
    </template>

    <a-table :data-source="items" :loading="loading" :pagination="false" row-key="id" size="middle">
      <a-table-column title="ID" data-index="id" :width="70" />
      <a-table-column title="名称" data-index="name" />
      <a-table-column title="Slug" data-index="slug" />
      <a-table-column title="描述" data-index="description" ellipsis />
      <a-table-column title="主题/回复" :width="110">
        <template #default="{ record }">{{ record.thread_count }} / {{ record.post_count }}</template>
      </a-table-column>
      <a-table-column title="排序" data-index="sort_order" :width="80" />
      <a-table-column title="操作" :width="160">
        <template #default="{ record }">
          <a-space>
            <a-button size="small" @click="openEdit(record)">编辑</a-button>
            <a-popconfirm title="删除该版块？（有帖子的版块无法删除）" @confirm="remove(record)">
              <a-button size="small" danger>删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table-column>
    </a-table>

    <a-modal
      v-model:open="modalOpen"
      :title="editing ? '编辑版块' : '新建版块'"
      :confirm-loading="saving"
      ok-text="保存"
      cancel-text="取消"
      @ok="save"
    >
      <a-form layout="vertical">
        <a-form-item label="名称" required>
          <a-input v-model:value="form.name" :maxlength="32" />
        </a-form-item>
        <a-form-item label="Slug（URL 标识，小写字母/数字/连字符）" required>
          <a-input v-model:value="form.slug" :maxlength="64" />
        </a-form-item>
        <a-form-item label="描述">
          <a-textarea v-model:value="form.description" :maxlength="255" :rows="2" />
        </a-form-item>
        <a-form-item label="排序值（越小越靠前）">
          <a-input-number v-model:value="form.sort_order" :min="0" style="width: 100%" />
        </a-form-item>
      </a-form>
    </a-modal>
  </a-card>
</template>
