import { useEffect, useLayoutEffect } from 'react'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { getProfile } from '@/api/auth.api'
import { useAuthStore } from '@/stores/authStore'

export default function App() {
  const token = useAuthStore((s) => s.token)
  const setUser = useAuthStore((s) => s.setUser)
  const navigate = useNavigate()
  const location = useLocation()

  useEffect(() => {
    if (!token) return
    let cancelled = false
    getProfile()
      .then((res) => {
        if (!cancelled && res.data) setUser(res.data)
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [token, setUser])

  useEffect(() => {
    const isAuth = location.pathname.startsWith('/auth')
    if (!token && !isAuth) {
      navigate('/auth', { replace: true })
    } else if (token && isAuth) {
      navigate('/crypto', { replace: true })
    }
  }, [token, location.pathname, navigate])

  useLayoutEffect(() => {
    window.scrollTo({ top: 0, left: 0, behavior: 'auto' })
    document.documentElement.scrollTo({ top: 0, left: 0, behavior: 'auto' })
    document.body.scrollTo({ top: 0, left: 0, behavior: 'auto' })
  }, [location.key])

  return <Outlet />
}
