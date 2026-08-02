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
