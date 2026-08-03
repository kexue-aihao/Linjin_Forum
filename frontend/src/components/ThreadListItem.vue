<script setup lang="ts">
import { useRouter } from 'vue-router'
import {
  BarChartOutlined,
  EyeOutlined,
  FireOutlined,
  LikeOutlined,
  LockOutlined,
  MessageOutlined,
  TrophyOutlined,
} from '@ant-design/icons-vue'
import type { Thread } from '@/types'
import { relativeTime } from '@/utils/time'
import UserAvatar from './UserAvatar.vue'

defineProps<{ thread: Thread; showBoard?: boolean }>()

const router = useRouter()
</script>

<template>
  <div
    class="thread-item"
    role="link"
    tabindex="0"
    :aria-label="`打开帖子：${thread.title}`"
    @click="router.push(`/threads/${thread.id}`)"
    @keydown.enter="router.push(`/threads/${thread.id}`)"
    @keydown.space.prevent="router.push(`/threads/${thread.id}`)"
  >
    <UserAvatar :user="thread.author" :size="40" />
    <div class="main">
      <div class="title-row">
        <span v-if="thread.is_pinned" class="flag flag-primary">置顶</span>
        <span v-if="thread.is_essence" class="flag">精华</span>
        <span v-if="thread.is_featured" class="flag"><TrophyOutlined /> 收录</span>
        <span v-if="thread.status === 'locked'" class="flag"><LockOutlined /> 锁定</span>
        <span v-if="thread.poll" class="flag"><BarChartOutlined /> 投票</span>
        <span class="title">{{ thread.title }}</span>
      </div>
      <div class="meta">
        <span class="author">{{ thread.author?.nickname || thread.author?.username }}</span>
        <span class="dot">·</span>
        <span>{{ relativeTime(thread.last_replied_at || thread.created_at) }}</span>
        <template v-if="showBoard && thread.board">
          <span class="dot">·</span>
          <button
            type="button"
            class="inline-label board-tag"
            @click.stop="router.push(`/boards/${thread.board.id}`)"
          >{{ thread.board.name }}</button>
        </template>
        <button
          v-for="t in thread.tags?.slice(0, 3)"
          :key="t.id"
          type="button"
          class="inline-label topic-tag"
          @click.stop="router.push({ path: '/', query: { tag: t.name } })"
        >#{{ t.name }}</button>
      </div>
    </div>
    <div class="stats">
      <span v-if="thread.heat_count" title="热度"><FireOutlined /> {{ thread.heat_count }}</span>
      <span title="回复"><MessageOutlined /> {{ thread.reply_count }}</span>
      <span title="点赞"><LikeOutlined /> {{ thread.like_count }}</span>
      <span title="浏览"><EyeOutlined /> {{ thread.view_count }}</span>
    </div>
  </div>
</template>

<style scoped lang="scss">
.thread-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  cursor: pointer;
  transition: background-color 0.16s ease;

  &:hover {
    background: var(--ant-color-fill-quaternary, #f2eee8);
  }

  &:focus-visible {
    outline: 2px solid var(--ant-color-primary);
    outline-offset: -2px;
  }

  &:last-child {
    border-bottom: none;
  }
}

.main {
  flex: 1;
  min-width: 0;
}

.title-row {
  display: flex;
  align-items: center;
  gap: 4px;

  .flag {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    flex-shrink: 0;
    padding: 2px 5px;
    border: 1px solid var(--ant-color-border);
    border-radius: 5px;
    color: var(--ant-color-text-secondary);
    font-size: 11px;
    line-height: 16px;

    &.flag-primary {
      color: var(--ant-color-primary);
      border-color: color-mix(in srgb, var(--ant-color-primary) 35%, var(--ant-color-border));
      background: var(--ant-color-primary-bg);
    }
  }

  .title {
    font-size: 15px;
    font-weight: 500;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);

  .dot {
    color: var(--ant-color-text-quaternary, #ccc);
  }

  .board-tag,
  .topic-tag {
    cursor: pointer;
  }
}

.inline-label {
  appearance: none;
  border: 0;
  padding: 0;
  background: transparent;
  color: inherit;
  font: inherit;
}

.board-tag {
  color: var(--ant-color-text-secondary);
  font-weight: 500;
}

.topic-tag {
  color: var(--ant-color-primary);
}

.stats {
  display: flex;
  gap: 14px;
  flex-shrink: 0;
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);

  span {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  @media (max-width: 640px) {
    gap: 8px;
    font-size: 12px;

    span:nth-child(n + 3) {
      display: none;
    }
  }
}

@media (max-width: 640px) {
  .thread-item {
    align-items: flex-start;
    padding: 14px 12px;
  }

  .title-row {
    align-items: flex-start;

    .title {
      display: -webkit-box;
      white-space: normal;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
    }
  }

  .meta {
    flex-wrap: wrap;
  }
}
</style>
