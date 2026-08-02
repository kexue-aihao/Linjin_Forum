export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  role: 'user' | 'admin'
  status?: 'active' | 'banned'
  bio: string
  thread_count?: number
  post_count?: number
  points?: number
  totp_enabled?: boolean
  created_at: string
}

export interface Board {
  id: number
  name: string
  slug: string
  description: string
  thread_count: number
  post_count: number
  sort_order: number
}

export interface Tag {
  id: number
  name: string
  slug: string
  thread_count?: number
}

export interface PollOption {
  id: number
  poll_id: number
  label: string
  position: number
  vote_count: number
}

export interface Poll {
  id: number
  thread_id: number
  question: string
  max_choices: number
  ends_at?: string | null
  voter_count: number
  ended: boolean
  options?: PollOption[]
  /** 未登录 null；已登录未投票 []；已投票为所选选项 ID */
  my_option_ids?: number[] | null
  created_at: string
}

export interface Thread {
  id: number
  board_id: number
  author_id: number
  title: string
  content: string
  content_html?: string
  is_pinned: boolean
  is_essence: boolean
  is_featured: boolean
  heat_count: number
  view_count: number
  like_count: number
  reply_count: number
  last_replied_at?: string | null
  status: 'normal' | 'locked'
  author?: User
  board?: Board
  tags?: Tag[]
  poll?: Poll | null
  created_at: string
  updated_at: string
}

export interface Post {
  id: number
  thread_id: number
  author_id: number
  parent_id: number
  content: string
  content_html: string
  like_count: number
  author?: User
  replies?: Post[]
  thread_title?: string
  created_at: string
}

export type NotificationType = 'reply' | 'like' | 'message' | 'heat' | 'system'

export interface Notification {
  id: number
  user_id: number
  type: NotificationType
  actor_id: number
  thread_id: number
  post_id: number
  content: string
  is_read: boolean
  actor?: User | null
  thread?: { id: number; title: string } | null
  created_at: string
}

export interface Message {
  id: number
  sender_id: number
  receiver_id: number
  content: string
  is_read: boolean
  sender?: User
  created_at: string
}

export interface Conversation {
  user: User
  last_message: Message
  unread: number
}

export interface PageResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}
