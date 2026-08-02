<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { message as antMessage } from 'ant-design-vue'
import { useUserStore } from '@/stores/user'
import {
  fetchConversations,
  fetchMessageHistory,
  fetchUserProfile,
  sendMessage,
} from '@/api/social'
import type { Conversation, Message, User } from '@/types'
import { relativeTime } from '@/utils/time'
import UserAvatar from '@/components/UserAvatar.vue'

const route = useRoute()
const userStore = useUserStore()

const conversations = ref<Conversation[]>([])
const activeUser = ref<User | null>(null)
const history = ref<Message[]>([])
const draft = ref('')
const sending = ref(false)
const loadingList = ref(false)
const loadingChat = ref(false)
const chatBox = ref<HTMLElement | null>(null)

const meId = computed(() => userStore.user?.id ?? 0)

async function loadConversations() {
  loadingList.value = true
  try {
    conversations.value = await fetchConversations()
  } finally {
    loadingList.value = false
  }
}

async function openChat(u: User) {
  activeUser.value = u
  loadingChat.value = true
  try {
    const res = await fetchMessageHistory(u.id)
    // 接口倒序返回，聊天窗按时间正序展示
    history.value = [...res.items].reverse()
    const conv = conversations.value.find((c) => c.user.id === u.id)
    if (conv) conv.unread = 0
    await nextTick()
    chatBox.value?.scrollTo({ top: chatBox.value.scrollHeight })
  } finally {
    loadingChat.value = false
  }
}

async function send() {
  const content = draft.value.trim()
  if (!content || !activeUser.value) return
  sending.value = true
  try {
    const msg = await sendMessage(activeUser.value.id, content)
    history.value.push(msg)
    draft.value = ''
    await nextTick()
    chatBox.value?.scrollTo({ top: chatBox.value.scrollHeight, behavior: 'smooth' })
    loadConversations()
  } finally {
    sending.value = false
  }
}

onMounted(async () => {
  await userStore.loadUser()
  await loadConversations()

  // 支持 /messages?with=<userId> 直接打开会话
  const withId = Number(route.query.with || 0)
  if (withId > 0) {
    const existing = conversations.value.find((c) => c.user.id === withId)
    if (existing) {
      openChat(existing.user)
    } else {
      try {
        const p = await fetchUserProfile(withId)
        openChat(p.user)
      } catch {
        antMessage.error('用户不存在')
      }
    }
  } else if (conversations.value.length) {
    openChat(conversations.value[0].user)
  }
})
</script>

<template>
  <a-card title="私信" :body-style="{ padding: 0 }">
    <div class="messenger">
      <div class="conv-list">
        <a-spin :spinning="loadingList">
          <div
            v-for="c in conversations"
            :key="c.user.id"
            class="conv"
            :class="{ active: activeUser?.id === c.user.id }"
            @click="openChat(c.user)"
          >
            <a-badge :count="c.unread" :offset="[-4, 4]">
              <UserAvatar :user="c.user" :size="40" :link="false" />
            </a-badge>
            <div class="conv-main">
              <div class="conv-name">{{ c.user.nickname || c.user.username }}</div>
              <div class="conv-last">{{ c.last_message.content }}</div>
            </div>
            <div class="conv-time">{{ relativeTime(c.last_message.created_at) }}</div>
          </div>
          <a-empty
            v-if="!conversations.length && !loadingList"
            description="暂无会话"
            style="padding: 40px 0"
          />
        </a-spin>
      </div>

      <div class="chat">
        <template v-if="activeUser">
          <div class="chat-head">
            {{ activeUser.nickname || activeUser.username }}
          </div>
          <div ref="chatBox" class="chat-body">
            <a-spin :spinning="loadingChat">
              <div
                v-for="m in history"
                :key="m.id"
                class="bubble-row"
                :class="{ mine: m.sender_id === meId }"
              >
                <div class="bubble">{{ m.content }}</div>
              </div>
              <a-empty
                v-if="!history.length && !loadingChat"
                description="打个招呼吧"
                style="padding: 40px 0"
              />
            </a-spin>
          </div>
          <div class="chat-input">
            <a-textarea
              v-model:value="draft"
              placeholder="输入消息，Enter 发送"
              :auto-size="{ minRows: 1, maxRows: 4 }"
              :maxlength="2000"
              @keydown.enter.exact.prevent="send"
            />
            <a-button type="primary" :loading="sending" @click="send">发送</a-button>
          </div>
        </template>
        <div v-else class="chat-placeholder">
          <a-empty description="选择一个会话开始聊天" />
        </div>
      </div>
    </div>
  </a-card>
</template>

<style scoped lang="scss">
.messenger {
  display: flex;
  height: 560px;
}

.conv-list {
  width: 260px;
  flex-shrink: 0;
  border-right: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  overflow-y: auto;

  @media (max-width: 640px) {
    width: 120px;
  }
}

.conv {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px;
  cursor: pointer;

  &:hover,
  &.active {
    background: var(--ant-color-fill-quaternary, #fafafa);
  }

  .conv-main {
    flex: 1;
    min-width: 0;
  }

  .conv-name {
    font-weight: 500;
    font-size: 14px;
  }

  .conv-last {
    font-size: 12px;
    color: var(--ant-color-text-tertiary, #999);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .conv-time {
    font-size: 11px;
    color: var(--ant-color-text-quaternary, #ccc);
    flex-shrink: 0;

    @media (max-width: 640px) {
      display: none;
    }
  }
}

.chat {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.chat-head {
  padding: 12px 16px;
  font-weight: 600;
  border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);
}

.chat-body {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}

.bubble-row {
  display: flex;
  margin-bottom: 10px;

  &.mine {
    justify-content: flex-end;

    .bubble {
      background: var(--ant-color-primary, #1677ff);
      color: #fff;
    }
  }
}

.bubble {
  max-width: 70%;
  padding: 8px 14px;
  border-radius: 14px;
  background: var(--ant-color-fill-tertiary, #f0f0f0);
  font-size: 14px;
  line-height: 1.6;
  word-break: break-word;
  white-space: pre-wrap;
}

.chat-input {
  display: flex;
  gap: 8px;
  align-items: flex-end;
  padding: 12px 16px;
  border-top: 1px solid var(--ant-color-border-secondary, #f0f0f0);
}

.chat-placeholder {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
