import { get, post } from '@/utils/request'
import type { ChangePasswordRequest, LoginRequest, LoginResponse, UserInfo } from '@/types/user.d'

const BASE = '/api/v1/auth'

export function login(data: LoginRequest) {
  return post<LoginResponse>(`${BASE}/login`, data)
}

export function logout() {
  return post(`${BASE}/logout`)
}

export function getProfile() {
  return get<UserInfo>(`${BASE}/me`)
}

export function changePassword(data: ChangePasswordRequest) {
  return post(`${BASE}/change-password`, data)
}
