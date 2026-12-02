export interface UserInfo {
  id: number
  username: string
  isAdmin?: boolean
}

export interface LoginResponse {
  token: string
  user: UserInfo
}

export interface LoginRequest {
  username: string
  password: string
}

export interface ChangePasswordRequest {
  oldPassword: string
  newPassword: string
}
