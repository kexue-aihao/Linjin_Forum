import request from './request'
import type { Board, PageResult, Poll, Post, Tag, Thread } from '@/types'

// ---- 版块 ----

export async function fetchBoards(): Promise<Board[]> {
  const res = (await request.get('/boards')) as { data: Board[] }
  return res.data
}

export async function fetchBoard(id: number): Promise<Board> {
  const res = (await request.get(`/boards/${id}`)) as { data: Board }
  return res.data
}

// ---- 帖子 ----

export interface ThreadQuery {
  page?: number
  page_size?: number
  board_id?: number
  sort?: 'latest' | 'hot'
  tag?: string
}

export async function fetchThreads(params: ThreadQuery = {}): Promise<PageResult<Thread>> {
  const res = (await request.get('/threads', { params })) as { data: PageResult<Thread> }
  return res.data
}

export async function fetchThread(id: number): Promise<Thread> {
  const res = (await request.get(`/threads/${id}`)) as { data: Thread }
  return res.data
}

export interface PollPayload {
  question: string
  options: string[]
  max_choices: number
  /** 0 表示长期有效 */
  duration_days: number
}

export interface ThreadPayload {
  board_id: number
  title: string
  content: string
  tags: string[]
  poll?: PollPayload | null
}

export async function createThread(payload: ThreadPayload): Promise<Thread> {
  const res = (await request.post('/threads', payload)) as { data: Thread }
  return res.data
}

export async function updateThread(id: number, payload: ThreadPayload): Promise<Thread> {
  const res = (await request.put(`/threads/${id}`, payload)) as { data: Thread }
  return res.data
}

export async function deleteThread(id: number): Promise<void> {
  await request.delete(`/threads/${id}`)
}

// ---- 楼层 ----

export async function fetchPosts(
  threadId: number,
  page = 1,
  pageSize = 20,
): Promise<PageResult<Post>> {
  const res = (await request.get(`/posts/threads/${threadId}`, {
    params: { page, page_size: pageSize },
  })) as { data: PageResult<Post> }
  return res.data
}

export async function createPost(threadId: number, content: string, parentId = 0): Promise<Post> {
  const res = (await request.post(`/posts/threads/${threadId}`, {
    content,
    parent_id: parentId,
  })) as { data: Post }
  return res.data
}

export async function deletePost(id: number): Promise<void> {
  await request.delete(`/posts/${id}`)
}

// ---- 投票 ----

export async function votePoll(threadId: number, optionIds: number[]): Promise<Poll> {
  const res = (await request.post(`/threads/${threadId}/vote`, {
    option_ids: optionIds,
  })) as { data: Poll }
  return res.data
}

// ---- 加热 / 签到积分 ----

export interface HeatResult {
  heat_count: number
  points: number
}

export async function heatThread(threadId: number, points: number): Promise<HeatResult> {
  const res = (await request.post(`/threads/${threadId}/heat`, { points })) as {
    data: HeatResult
  }
  return res.data
}

export interface CheckinStatus {
  checked_today: boolean
  today_points: number
  points: number
  total_days: number
}

export async function fetchCheckinStatus(): Promise<CheckinStatus> {
  const res = (await request.get('/me/checkin/status')) as { data: CheckinStatus }
  return res.data
}

export interface CheckinResult {
  points_earned: number
  points: number
  day: string
  total_days: number
}

export async function doCheckin(): Promise<CheckinResult> {
  const res = (await request.post('/me/checkin')) as { data: CheckinResult }
  return res.data
}

// ---- 点赞 ----

export type LikeTarget = 'thread' | 'post'

export interface LikeState {
  liked: boolean
  like_count: number
}

export async function toggleLike(targetType: LikeTarget, targetId: number): Promise<LikeState> {
  const res = (await request.post('/likes/toggle', {
    target_type: targetType,
    target_id: targetId,
  })) as { data: LikeState }
  return res.data
}

export async function fetchLikeStatus(
  targetType: LikeTarget,
  targetId: number,
): Promise<LikeState> {
  const res = (await request.get('/likes/status', {
    params: { target_type: targetType, target_id: targetId },
  })) as { data: LikeState }
  return res.data
}

// ---- 举报 ----

export type ReportTarget = 'thread' | 'post'

export async function submitReport(
  targetType: ReportTarget,
  targetId: number,
  reason: string,
): Promise<void> {
  await request.post('/reports', {
    target_type: targetType,
    target_id: targetId,
    reason,
  })
}

// ---- 搜索 / 标签 ----

export async function searchThreads(q: string, page = 1): Promise<PageResult<Thread>> {
  const res = (await request.get('/search', { params: { q, page } })) as {
    data: PageResult<Thread>
  }
  return res.data
}

export async function fetchTags(): Promise<Tag[]> {
  const res = (await request.get('/tags')) as { data: Tag[] }
  return res.data
}
