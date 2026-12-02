import { NavBar, List, Toast, Dialog } from 'antd-mobile'
import { useNavigate } from 'react-router-dom'
import { logout } from '@/api/auth.api'
import { useAuthStore } from '@/stores/authStore'
import { useAppBack } from '@/hooks/useAppBack'

export default function Settings() {
  const goBack = useAppBack('/crypto')
  const navigate = useNavigate()
  const username = useAuthStore((s) => s.user?.username)
  const clearAuth = useAuthStore((s) => s.clearAuth)

  const onLogout = () => {
    Dialog.confirm({
      content: '确定退出登录？',
      onConfirm: async () => {
        try {
          await logout()
        } catch {
          // ignore network error on logout
        }
        clearAuth()
        Toast.show({ content: '已退出登录' })
        navigate('/auth', { replace: true })
      },
    })
  }

  return (
    <>
      <NavBar onBack={goBack}>设置</NavBar>
      <div className="page-with-nav" style={{ padding: 16, background: '#f5f7f6' }}>
        <List header="账号">
          <List.Item extra={username || '-'}>当前账号</List.Item>
          <List.Item onClick={() => navigate('/settings/change-password')}>修改密码</List.Item>
        </List>

        <div style={{ height: 12 }} />

        <List header="行情分析">
          <List.Item onClick={() => navigate('/settings/ai-models')}>AI 模型配置</List.Item>
        </List>

        <div style={{ height: 12 }} />

        <List>
          <List.Item onClick={onLogout} style={{ color: '#dc2626', justifyContent: 'center' }}>
            退出登录
          </List.Item>
        </List>
      </div>
    </>
  )
}
