import request from './request'
import type { Board, PageResult, Post, Tag, Thread } from '@/types'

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

export interface ThreadPayload {
  board_id: number
  title: string
  content: string
  tags: string[]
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
