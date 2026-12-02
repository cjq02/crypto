import { useCallback } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { backByState, getNavState } from '@/utils/navigation'

export function useAppBack(fallback: string) {
  const navigate = useNavigate()
  const location = useLocation()

  return useCallback(() => {
    backByState(navigate, getNavState(location), fallback)
  }, [fallback, location, navigate])
}
