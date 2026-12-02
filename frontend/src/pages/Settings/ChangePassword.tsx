import { useState } from 'react'
import { NavBar, Card, Input, Button, Toast } from 'antd-mobile'
import { useNavigate } from 'react-router-dom'
import { changePassword } from '@/api/auth.api'
import { useAuthStore } from '@/stores/authStore'
import { useAppBack } from '@/hooks/useAppBack'

export default function ChangePassword() {
  const navigate = useNavigate()
  const goBack = useAppBack('/settings')
  const clearAuth = useAuthStore((s) => s.clearAuth)
  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [loading, setLoading] = useState(false)

  const onSubmit = async () => {
    if (oldPassword.length < 6) {
      Toast.show({ content: '旧密码至少 6 位' })
      return
    }
    if (newPassword.length < 6) {
      Toast.show({ content: '新密码至少 6 位' })
      return
    }
    if (newPassword !== confirmPassword) {
      Toast.show({ content: '两次输入的新密码不一致' })
      return
    }
    setLoading(true)
    try {
      await changePassword({ oldPassword, newPassword })
      Toast.show({ content: '密码修改成功，请重新登录' })
      clearAuth()
      localStorage.removeItem('token')
      navigate('/auth', { replace: true })
    } catch (e) {
      Toast.show({ content: (e as Error).message })
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <NavBar onBack={goBack}>修改密码</NavBar>
      <div style={{ minHeight: 'calc(100vh - 45px)', padding: 16, background: '#f5f7f6' }}>
        <Card style={{ borderRadius: 18 }}>
          <div style={{ display: 'grid', gap: 14 }}>
            <div>
              <div style={{ marginBottom: 8, fontSize: 13, fontWeight: 600, color: '#334155' }}>旧密码</div>
              <Input
                type="password"
                placeholder="请输入当前密码"
                value={oldPassword}
                onChange={setOldPassword}
                clearable
              />
            </div>
            <div>
              <div style={{ marginBottom: 8, fontSize: 13, fontWeight: 600, color: '#334155' }}>新密码</div>
              <Input
                type="password"
                placeholder="请输入新密码"
                value={newPassword}
                onChange={setNewPassword}
                clearable
              />
            </div>
            <div>
              <div style={{ marginBottom: 8, fontSize: 13, fontWeight: 600, color: '#334155' }}>确认新密码</div>
              <Input
                type="password"
                placeholder="请再次输入新密码"
                value={confirmPassword}
                onChange={setConfirmPassword}
                clearable
              />
            </div>
          </div>
        </Card>

        <div style={{ marginTop: 16, display: 'grid', gap: 12 }}>
          <Button block onClick={goBack}>
            取消
          </Button>
          <Button block color="primary" loading={loading} onClick={onSubmit}>
            保存新密码
          </Button>
        </div>
      </div>
    </>
  )
}
