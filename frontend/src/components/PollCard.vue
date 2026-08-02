<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { message } from 'ant-design-vue'
import { votePoll } from '@/api/forum'
import type { Poll } from '@/types'

const props = defineProps<{ poll: Poll; threadId: number; loggedIn: boolean }>()
const emit = defineEmits<{ (e: 'require-login'): void }>()

// 投票成功后接口返回最新数据，用本地副本承接刷新
const poll = ref<Poll>(props.poll)
watch(
  () => props.poll,
  (p) => {
    poll.value = p
  },
)

const selected = ref<number[]>([])
const submitting = ref(false)

const options = computed(() => poll.value.options ?? [])
const voted = computed(() => (poll.value.my_option_ids?.length ?? 0) > 0)
const ended = computed(() => poll.value.ended)
const canVote = computed(() => !voted.value && !ended.value)
const multi = computed(() => poll.value.max_choices > 1)

function percent(count: number) {
  if (!poll.value.voter_count) return 0
  return Math.round((count / poll.value.voter_count) * 100)
}

function isMine(id: number) {
  return poll.value.my_option_ids?.includes(id) ?? false
}

function toggle(id: number) {
  if (!canVote.value) return
  if (!props.loggedIn) {
    emit('require-login')
    return
  }
  if (multi.value) {
    if (selected.value.includes(id)) {
      selected.value = selected.value.filter((x) => x !== id)
    } else if (selected.value.length >= poll.value.max_choices) {
      message.warning(`最多只能选择 ${poll.value.max_choices} 项`)
    } else {
      selected.value = [...selected.value, id]
    }
  } else {
    selected.value = [id]
  }
}

async function submit() {
  if (!selected.value.length) {
    message.warning('请先选择投票选项')
    return
  }
  submitting.value = true
  try {
    poll.value = await votePoll(props.threadId, selected.value)
    selected.value = []
    message.success('投票成功')
  } finally {
    submitting.value = false
  }
}

const deadlineText = computed(() => {
  if (!poll.value.ends_at) return '长期有效'
  const d = new Date(poll.value.ends_at)
  const pad = (n: number) => String(n).padStart(2, '0')
  const s = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
  return ended.value ? `已于 ${s} 截止` : `${s} 截止`
})
</script>

<template>
  <div class="poll-card">
    <div class="poll-head">
      <span class="poll-title">📊 {{ poll.question || '投票' }}</span>
      <a-tag v-if="ended" color="default">已截止</a-tag>
      <a-tag v-else-if="voted" color="success">已投票</a-tag>
    </div>
    <div class="poll-meta">
      {{ multi ? `多选 · 每人最多 ${poll.max_choices} 项` : '单选' }}
      <span class="dot">·</span>{{ poll.voter_count }} 人参与
      <span class="dot">·</span>{{ deadlineText }}
    </div>

    <div class="poll-options">
      <div
        v-for="o in options"
        :key="o.id"
        class="poll-option"
        :class="{
          selectable: canVote && loggedIn,
          selected: selected.includes(o.id),
          mine: isMine(o.id),
        }"
        @click="toggle(o.id)"
      >
        <div class="bar" :style="{ width: percent(o.vote_count) + '%' }" />
        <div class="row">
          <span v-if="canVote && loggedIn" class="pick" :class="{ round: !multi }">
            <span v-if="selected.includes(o.id)" class="pick-on" />
          </span>
          <span class="label">
            {{ o.label }}
            <span v-if="isMine(o.id)" class="mine-mark">✓ 我的选择</span>
          </span>
          <span class="count">{{ o.vote_count }} 票 · {{ percent(o.vote_count) }}%</span>
        </div>
      </div>
    </div>

    <div v-if="canVote" class="poll-foot">
      <a-button
        v-if="loggedIn"
        type="primary"
        size="small"
        :loading="submitting"
        :disabled="!selected.length"
        @click="submit"
      >投票</a-button>
      <a v-else class="login-hint" @click="emit('require-login')">登录后参与投票</a>
    </div>
  </div>
</template>

<style scoped lang="scss">
.poll-card {
  margin: 8px 0 16px;
  padding: 14px 16px;
  border: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  border-radius: 8px;
  background: var(--ant-color-fill-quaternary, #fafafa);
}

.poll-head {
  display: flex;
  align-items: center;
  gap: 8px;

  .poll-title {
    font-size: 15px;
    font-weight: 600;
  }
}

.poll-meta {
  margin-top: 4px;
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);

  .dot {
    margin: 0 6px;
    color: var(--ant-color-text-quaternary, #ccc);
  }
}

.poll-options {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 12px;
}

.poll-option {
  position: relative;
  border: 1px solid var(--ant-color-border-secondary, #eee);
  border-radius: 6px;
  background: var(--ant-color-bg-container, #fff);
  overflow: hidden;

  &.selectable {
    cursor: pointer;

    &:hover {
      border-color: var(--ant-color-primary, #1677ff);
    }
  }

  &.selected {
    border-color: var(--ant-color-primary, #1677ff);
    box-shadow: 0 0 0 1px var(--ant-color-primary, #1677ff) inset;
  }

  &.mine {
    border-color: var(--ant-color-success, #52c41a);
  }

  .bar {
    position: absolute;
    inset: 0 auto 0 0;
    background: var(--ant-color-primary-bg, #e6f4ff);
    transition: width 0.4s ease;
  }

  .row {
    position: relative;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
  }

  .pick {
    flex-shrink: 0;
    width: 16px;
    height: 16px;
    border: 1px solid var(--ant-color-border, #d9d9d9);
    border-radius: 3px;
    background: var(--ant-color-bg-container, #fff);
    display: inline-flex;
    align-items: center;
    justify-content: center;

    &.round {
      border-radius: 50%;
    }

    .pick-on {
      width: 8px;
      height: 8px;
      border-radius: inherit;
      background: var(--ant-color-primary, #1677ff);
    }
  }

  .label {
    flex: 1;
    min-width: 0;
    font-size: 14px;
    word-break: break-all;

    .mine-mark {
      margin-left: 6px;
      font-size: 12px;
      color: var(--ant-color-success, #52c41a);
    }
  }

  .count {
    flex-shrink: 0;
    font-size: 12.5px;
    color: var(--ant-color-text-tertiary, #999);
  }
}

.poll-foot {
  margin-top: 12px;

  .login-hint {
    font-size: 13px;
  }
}
</style>
