<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { createThread, fetchBoards, fetchThread, updateThread } from '@/api/forum'
import type { Board } from '@/types'
import { useUserStore } from '@/stores/user'
import MarkdownEditor from '@/components/MarkdownEditor.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const editId = computed(() => (route.params.id ? Number(route.params.id) : 0))
const isEdit = computed(() => editId.value > 0)

const boards = ref<Board[]>([])
const boardId = ref<number | undefined>(
  route.query.board_id ? Number(route.query.board_id) : undefined,
)
const title = ref('')
const content = ref('')
const tags = ref<string[]>([])
const submitting = ref(false)

async function submit() {
  if (!boardId.value) {
    message.warning('请选择版块')
    return
  }
  if (!title.value.trim()) {
    message.warning('请填写标题')
    return
  }
  if (!content.value.trim()) {
    message.warning('请填写内容')
    return
  }
  if (tags.value.length > 8) {
    message.warning('标签最多 8 个')
    return
  }
  submitting.value = true
  try {
    const payload = {
      board_id: boardId.value,
      title: title.value.trim(),
      content: content.value,
      tags: tags.value,
    }
    const t = isEdit.value ? await updateThread(editId.value, payload) : await createThread(payload)
    message.success(isEdit.value ? '已保存' : '发布成功')
    router.push(`/threads/${t.id}`)
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await userStore.loadUser()
  boards.value = await fetchBoards()
  if (isEdit.value) {
    const t = await fetchThread(editId.value)
    if (userStore.user && t.author_id !== userStore.user.id && userStore.user.role !== 'admin') {
      message.error('无权编辑该帖子')
      router.replace(`/threads/${t.id}`)
      return
    }
    boardId.value = t.board_id
    title.value = t.title
    content.value = t.content
    tags.value = t.tags?.map((x) => x.name) ?? []
  }
})
</script>

<template>
  <a-card :title="isEdit ? '编辑帖子' : '发布新帖'" class="editor-card">
    <a-form layout="vertical">
      <a-form-item label="版块" required>
        <a-select
          v-model:value="boardId"
          placeholder="选择版块"
          :options="boards.map((b) => ({ label: b.name, value: b.id }))"
          style="max-width: 300px"
        />
      </a-form-item>
      <a-form-item label="标题" required>
        <a-input
          v-model:value="title"
          placeholder="一句话说明你的主题（最多 200 字）"
          :maxlength="200"
          show-count
        />
      </a-form-item>
      <a-form-item label="内容" required>
        <MarkdownEditor v-model="content" />
      </a-form-item>
      <a-form-item label="标签（最多 8 个，回车添加）">
        <a-select
          v-model:value="tags"
          mode="tags"
          placeholder="如：go、vue、分享"
          :token-separators="[',', ' ']"
          :max-tag-count="8"
          style="width: 100%"
        />
      </a-form-item>
      <a-form-item>
        <a-space>
          <a-button type="primary" :loading="submitting" @click="submit">
            {{ isEdit ? '保存修改' : '发布' }}
          </a-button>
          <a-button @click="router.back()">取消</a-button>
        </a-space>
      </a-form-item>
    </a-form>
  </a-card>
</template>

<style scoped>
.editor-card {
  max-width: 860px;
  margin: 0 auto;
}
</style>
