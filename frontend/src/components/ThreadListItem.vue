<script setup lang="ts">
import { useRouter } from 'vue-router'
import type { Thread } from '@/types'
import { relativeTime } from '@/utils/time'
import UserAvatar from './UserAvatar.vue'

defineProps<{ thread: Thread; showBoard?: boolean }>()

const router = useRouter()
</script>

<template>
  <div class="thread-item" @click="router.push(`/threads/${thread.id}`)">
    <UserAvatar :user="thread.author" :size="40" />
    <div class="main">
      <div class="title-row">
        <a-tag v-if="thread.is_pinned" color="red" class="flag">置顶</a-tag>
        <a-tag v-if="thread.is_essence" color="gold" class="flag">精华</a-tag>
        <a-tag v-if="thread.is_featured" color="purple" class="flag">🏅 收录</a-tag>
        <a-tag v-if="thread.status === 'locked'" class="flag">🔒</a-tag>
        <a-tag v-if="thread.poll" color="blue" class="flag">📊 投票</a-tag>
        <span class="title">{{ thread.title }}</span>
      </div>
      <div class="meta">
        <span class="author">{{ thread.author?.nickname || thread.author?.username }}</span>
        <span class="dot">·</span>
        <span>{{ relativeTime(thread.last_replied_at || thread.created_at) }}</span>
        <template v-if="showBoard && thread.board">
          <span class="dot">·</span>
          <a-tag
            class="board-tag"
            @click.stop="router.push(`/boards/${thread.board.id}`)"
          >{{ thread.board.name }}</a-tag>
        </template>
        <a-tag
          v-for="t in thread.tags?.slice(0, 3)"
          :key="t.id"
          class="topic-tag"
          @click.stop="router.push({ path: '/', query: { tag: t.name } })"
        >#{{ t.name }}</a-tag>
      </div>
    </div>
    <div class="stats">
      <span v-if="thread.heat_count" title="热度">🔥 {{ thread.heat_count }}</span>
      <span title="回复">💬 {{ thread.reply_count }}</span>
      <span title="点赞">👍 {{ thread.like_count }}</span>
      <span title="浏览">👁 {{ thread.view_count }}</span>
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
  transition: background 0.2s;

  &:hover {
    background: var(--ant-color-fill-quaternary, #fafafa);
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
    flex-shrink: 0;
    margin-inline-end: 0;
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
    font-size: 12px;
    line-height: 18px;
    margin-inline-end: 0;
    cursor: pointer;
  }
}

.stats {
  display: flex;
  gap: 14px;
  flex-shrink: 0;
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);

  @media (max-width: 640px) {
    display: none;
  }
}
</style>
