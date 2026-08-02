import request from './request'
import type { Board, PageResult, Post, User } from '@/types'

export interface AdminStats {
  users: number
  threads: number
  posts: number
  boards: number
  new_users: number
  new_threads: number
  pending_reports: number
}

export async function fetchStats(): Promise<AdminStats> {
  const res = (await request.get('/admin/stats')) as { data: AdminStats }
  return res.data
}

// ---- 站点设置 ----

export async function updateSiteSettings(payload: { site_name: string }): Promise<void> {
  await request.put('/admin/settings', payload)
}

// ---- 用户 ----

export async function fetchAdminUsers(page = 1, q = ''): Promise<PageResult<User>> {
  const res = (await request.get('/admin/users', { params: { page, q } })) as {
    data: PageResult<User>
  }
  return res.data
}

export async function setUserStatus(id: number, status: 'active' | 'banned'): Promise<void> {
  await request.post(`/admin/users/${id}/status`, { status })
}

export async function setUserRole(id: number, role: 'user' | 'admin'): Promise<void> {
  await request.post(`/admin/users/${id}/role`, { role })
}

// ---- 版块 ----

export interface BoardPayload {
  name: string
  slug: string
  description: string
  sort_order: number
}

export async function createBoard(payload: BoardPayload): Promise<Board> {
  const res = (await request.post('/admin/boards', payload)) as { data: Board }
  return res.data
}

export async function updateBoard(id: number, payload: BoardPayload): Promise<Board> {
  const res = (await request.put(`/admin/boards/${id}`, payload)) as { data: Board }
  return res.data
}

export async function deleteBoard(id: number): Promise<void> {
  await request.delete(`/admin/boards/${id}`)
}

// ---- 帖子管理（置顶/精华/锁定） ----

export async function setThreadPinned(id: number, pinned: boolean): Promise<void> {
  await request.post(`/admin/threads/${id}/pin`, { pinned })
}

export async function setThreadEssence(id: number, essence: boolean): Promise<void> {
  await request.post(`/admin/threads/${id}/essence`, { essence })
}

export async function setThreadLocked(id: number, locked: boolean): Promise<void> {
  await request.post(`/admin/threads/${id}/lock`, { locked })
}

// ---- 内容审核 ----

export async function fetchAdminPosts(page = 1, q = ''): Promise<PageResult<Post>> {
  const res = (await request.get('/admin/posts', { params: { page, q } })) as {
    data: PageResult<Post>
  }
  return res.data
}

// ---- 标签 ----

export async function deleteTag(id: number): Promise<void> {
  await request.delete(`/admin/tags/${id}`)
}

// ---- 审计规则 ----

export interface AuditRule {
  id: number
  pattern: string
  note: string
  enabled: boolean
  created_at: string
  updated_at: string
}

export async function fetchAuditRules(): Promise<AuditRule[]> {
  const res = (await request.get('/admin/audit-rules')) as { data: AuditRule[] }
  return res.data
}

export interface AuditRulePayload {
  pattern: string
  note: string
  enabled: boolean
}

export async function createAuditRule(payload: AuditRulePayload): Promise<AuditRule> {
  const res = (await request.post('/admin/audit-rules', payload)) as { data: AuditRule }
  return res.data
}

export async function updateAuditRule(id: number, payload: AuditRulePayload): Promise<AuditRule> {
  const res = (await request.put(`/admin/audit-rules/${id}`, payload)) as { data: AuditRule }
  return res.data
}

export async function deleteAuditRule(id: number): Promise<void> {
  await request.delete(`/admin/audit-rules/${id}`)
}

// ---- 举报审核 ----

export interface AdminReport {
  id: number
  reporter_id: number
  target_type: 'thread' | 'post'
  target_id: number
  reason: string
  status: 'pending' | 'resolved' | 'dismissed'
  reporter?: User
  target_title: string
  target_excerpt: string
  target_gone: boolean
  thread_id: number
  created_at: string
}

export async function fetchAdminReports(
  page = 1,
  status: 'pending' | 'resolved' | 'dismissed' | 'all' = 'pending',
): Promise<PageResult<AdminReport>> {
  const res = (await request.get('/admin/reports', { params: { page, status } })) as {
    data: PageResult<AdminReport>
  }
  return res.data
}

export async function resolveReport(id: number, action: 'dismiss' | 'delete'): Promise<void> {
  await request.post(`/admin/reports/${id}/resolve`, { action })
}

