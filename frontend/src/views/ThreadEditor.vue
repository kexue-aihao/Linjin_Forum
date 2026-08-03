<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { BarChartOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons-vue'
import { createThread, fetchBoards, fetchThread, updateThread, type PollPayload } from '@/api/forum'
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

// ---- 投票（仅发帖时可添加，创建后不可修改）----
const enablePoll = ref(false)
const pollQuestion = ref('')
const pollOptions = ref<string[]>(['', ''])
const pollMaxChoices = ref(1)
const pollDurationDays = ref(0)
const hasExistingPoll = ref(false)

function addPollOption() {
  if (pollOptions.value.length >= 20) {
    message.warning('投票选项最多 20 个')
    return
  }
  pollOptions.value.push('')
}

function removePollOption(idx: number) {
  if (pollOptions.value.length <= 2) {
    message.warning('投票至少需要 2 个选项')
    return
  }
  pollOptions.value.splice(idx, 1)
}

function buildPollPayload(): PollPayload | null | undefined {
  if (isEdit.value || !enablePoll.value) return undefined
  const options = pollOptions.value.map((o) => o.trim()).filter((o) => o !== '')
  if (options.length < 2) {
    message.warning('投票至少需要填写 2 个选项')
    return null
  }
  if (new Set(options).size !== options.length) {
    message.warning('投票选项不能重复')
    return null
  }
  const maxChoices = Math.min(Math.max(pollMaxChoices.value || 1, 1), options.length)
  return {
    question: pollQuestion.value.trim(),
    options,
    max_choices: maxChoices,
    duration_days: pollDurationDays.value || 0,
  }
}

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
  const poll = buildPollPayload()
  if (poll === null) return
  submitting.value = true
  try {
    const payload = {
      board_id: boardId.value,
      title: title.value.trim(),
      content: content.value,
      tags: tags.value,
      poll,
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
    hasExistingPoll.value = !!t.poll
  }
})
</script>

<template>
  <div class="editor-page">
    <div class="editor-intro">
      <div class="eyebrow">社区创作</div>
      <h1>{{ isEdit ? '编辑帖子' : '发布新帖' }}</h1>
      <p>把想法写清楚，方便更多人参与讨论。</p>
    </div>
    <a-card :bordered="true" class="editor-card">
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

      <a-form-item v-if="isEdit && hasExistingPoll">
        <a-alert type="info" show-icon message="本帖包含投票，投票内容创建后不可修改" />
      </a-form-item>
      <template v-else-if="!isEdit">
        <a-form-item>
          <a-space>
            <a-switch v-model:checked="enablePoll" />
            <span><BarChartOutlined /> 添加投票</span>
          </a-space>
        </a-form-item>
        <a-form-item v-if="enablePoll" class="poll-builder-item">
          <div class="poll-builder">
            <a-input
              v-model:value="pollQuestion"
              placeholder="投票主题（可留空，默认展示为「投票」）"
              :maxlength="200"
              class="poll-question"
            />
            <div v-for="(_, idx) in pollOptions" :key="idx" class="poll-option-row">
              <a-input
                v-model:value="pollOptions[idx]"
                :placeholder="`选项 ${idx + 1}`"
                :maxlength="100"
              />
              <a-button
                type="text"
                danger
                :disabled="pollOptions.length <= 2"
                @click="removePollOption(idx)"
              ><DeleteOutlined /></a-button>
            </div>
            <a-button
              type="dashed"
              block
              :disabled="pollOptions.length >= 20"
              @click="addPollOption"
            ><PlusOutlined /> 添加选项（{{ pollOptions.length }}/20）</a-button>
            <div class="poll-config">
              <span>
                每人最多可选
                <a-input-number
                  v-model:value="pollMaxChoices"
                  :min="1"
                  :max="Math.max(pollOptions.length, 1)"
                  size="small"
                />
                项
              </span>
              <span>
                投票期限
                <a-input-number
                  v-model:value="pollDurationDays"
                  :min="0"
                  :max="365"
                  size="small"
                />
                天（0 表示长期有效）
              </span>
            </div>
            <a-typography-text type="secondary" class="poll-tip">
              投票随帖子一起发布，发布后不可修改；每位用户仅可投票一次。
            </a-typography-text>
          </div>
        </a-form-item>
      </template>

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
  </div>
</template>

<style scoped lang="scss">
.editor-page {
  max-width: 860px;
  margin: 0 auto;
}

.editor-intro {
  margin: 4px 0 18px;

  .eyebrow {
    color: var(--ant-color-primary);
    font-size: 12px;
    font-weight: 600;
    letter-spacing: 0.08em;
  }

  h1 {
    margin: 6px 0 4px;
    font-size: 26px;
    line-height: 1.25;
    letter-spacing: -0.3px;
  }

  p {
    margin: 0;
    color: var(--ant-color-text-secondary);
    font-size: 14px;
  }
}

.editor-card {
  :deep(.ant-card-body) {
    padding: 24px;
  }
}

.poll-builder {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px;
  border: 1px solid var(--ant-color-border, #d8d1c6);
  border-radius: 7px;
  background: var(--ant-color-fill-quaternary, #f2eee8);
}

.poll-option-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.poll-config {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 24px;
  font-size: 13px;
  align-items: center;
}

.poll-tip {
  font-size: 12.5px;
}

@media (max-width: 640px) {
  .editor-card {
    :deep(.ant-card-body) {
      padding: 16px;
    }
  }

  .editor-intro h1 {
    font-size: 23px;
  }

  .poll-config {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
