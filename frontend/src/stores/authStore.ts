import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { UserInfo } from '@/types/user.d'

interface AuthState {
  token: string | null
  user: UserInfo | null
  setAuth: (token: string, user: UserInfo) => void
  setUser: (user: UserInfo) => void
  renewToken: (token: string) => void
  clearAuth: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: null,
      user: null,
      setAuth: (token, user) => {
        if (typeof localStorage !== 'undefined') localStorage.setItem('token', token)
        set({ token, user })
      },
      setUser: (user) => {
        set({ user })
      },
      renewToken: (token) => {
        if (typeof localStorage !== 'undefined') localStorage.setItem('token', token)
        set({ token })
      },
      clearAuth: () => {
        if (typeof localStorage !== 'undefined') localStorage.removeItem('token')
        set({ token: null, user: null })
      },
    }),
    { name: 'auth' },
  ),
)
