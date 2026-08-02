import request from './request'
import type { User } from '@/types'

export interface LoginPayload {
  username: string
  password: string
}

export interface RegisterPayload {
  username: string
  email: string
  password: string
  /** 站点开启邮箱验证时必填 */
  email_code?: string
}

/** 发送注册邮箱验证码（站点开启邮箱验证时可用） */
export async function sendEmailCode(email: string): Promise<void> {
  await request.post('/auth/email-code', { email })
}

export interface LoginResult {
  token: string
  user: User
}

export async function login(payload: LoginPayload): Promise<LoginResult> {
  const res = (await request.post('/auth/login', payload)) as { data: LoginResult }
  return res.data
}

export async function register(payload: RegisterPayload): Promise<LoginResult> {
  const res = (await request.post('/auth/register', payload)) as { data: LoginResult }
  return res.data
}

export async function fetchMe(): Promise<User> {
  const res = (await request.get('/auth/me')) as { data: User }
  return res.data
}

// ---- 二步验证（TOTP）----

export interface TOTPSetup {
  secret: string
  url: string
  issuer: string
  account: string
}

export async function totpSetup(): Promise<TOTPSetup> {
  const res = (await request.post('/me/totp/setup')) as { data: TOTPSetup }
  return res.data
}

export async function totpConfirm(code: string): Promise<void> {
  await request.post('/me/totp/confirm', { code })
}

export async function totpDisable(code: string): Promise<void> {
  await request.post('/me/totp/disable', { code })
}

// 用户名 + 动态验证码免密登录
export async function loginTOTP(username: string, code: string): Promise<LoginResult> {
  const res = (await request.post('/auth/login-totp', { username, code })) as {
    data: LoginResult
  }
  return res.data
}

// Telegram 登录组件回调数据换 token
export async function loginTelegram(payload: Record<string, unknown>): Promise<{ token: string }> {
  const res = (await request.post('/auth/oauth/telegram', payload)) as {
    data: { token: string }
  }
  return res.data
}
