import request from './request'
import type { Conversation, Message, Notification, PageResult, Post, Thread, User } from '@/types'

// ---- 通知 ----

export async function fetchNotifications(
  page = 1,
  unreadOnly = false,
): Promise<PageResult<Notification>> {
  const res = (await request.get('/notifications', {
    params: { page, ...(unreadOnly ? { unread: 1 } : {}) },
  })) as { data: PageResult<Notification> }
  return res.data
}

export async function fetchNotificationUnread(): Promise<number> {
  const res = (await request.get('/notifications/unread-count')) as { data: { count: number } }
  return res.data.count
}

export async function markNotificationsRead(ids?: number[]): Promise<void> {
  await request.post('/notifications/read', ids?.length ? { ids } : { all: true })
}

// ---- 私信 ----

export async function fetchConversations(): Promise<Conversation[]> {
  const res = (await request.get('/messages/conversations')) as { data: Conversation[] }
  return res.data
}

export async function fetchMessageHistory(
  userId: number,
  page = 1,
): Promise<PageResult<Message>> {
  const res = (await request.get(`/messages/with/${userId}`, { params: { page } })) as {
    data: PageResult<Message>
  }
  return res.data
}

export async function sendMessage(userId: number, content: string): Promise<Message> {
  const res = (await request.post(`/messages/to/${userId}`, { content })) as { data: Message }
  return res.data
}

export async function fetchMessageUnread(): Promise<number> {
  const res = (await request.get('/messages/unread-count')) as { data: { count: number } }
  return res.data.count
}

// ---- 用户主页 ----

export interface UserProfile {
  user: User
  like_received: number
}

export async function fetchUserProfile(id: number): Promise<UserProfile> {
  const res = (await request.get(`/users/${id}`)) as { data: UserProfile }
  return res.data
}

export async function fetchUserThreads(id: number, page = 1): Promise<PageResult<Thread>> {
  const res = (await request.get(`/users/${id}/threads`, { params: { page } })) as {
    data: PageResult<Thread>
  }
  return res.data
}

export async function fetchUserPosts(id: number, page = 1): Promise<PageResult<Post>> {
  const res = (await request.get(`/users/${id}/posts`, { params: { page } })) as {
    data: PageResult<Post>
  }
  return res.data
}

export interface ProfilePayload {
  nickname?: string
  avatar?: string
  bio?: string
}

export async function updateProfile(payload: ProfilePayload): Promise<User> {
  const res = (await request.put('/me/profile', payload)) as { data: User }
  return res.data
}

export async function updatePassword(oldPassword: string, newPassword: string): Promise<void> {
  await request.put('/me/password', { old_password: oldPassword, new_password: newPassword })
}
