import { useNavigate } from 'react-router-dom'
import { Form, Input, Button, Toast } from 'antd-mobile'
import { login } from '@/api/auth.api'
import { useAuthStore } from '@/stores/authStore'
import './Auth.css'

export default function Auth() {
  const navigate = useNavigate()
  const setAuth = useAuthStore((s) => s.setAuth)

  const onFinish = async (values: { username: string; password: string }) => {
    try {
      const res = await login({ username: values.username, password: values.password })
      if (res.data?.token && res.data?.user) {
        setAuth(res.data.token, res.data.user)
        navigate('/crypto', { replace: true })
      }
    } catch (e) {
      Toast.show({ content: (e as Error).message })
    }
  }

  return (
    <div className="relative min-h-[calc(100vh)] overflow-hidden bg-[linear-gradient(180deg,#f8fbff_0%,#eef4ff_42%,#e7f4f3_100%)] px-4 pt-6 pb-8">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute top-[-120px] left-[-80px] h-[420px] w-[420px] animate-[float-orb-1_12s_ease-in-out_infinite_alternate] rounded-full bg-[linear-gradient(135deg,#6ea8fe,#1677ff)] opacity-45 blur-[80px]"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute right-[-60px] bottom-[-60px] h-[360px] w-[360px] animate-[float-orb-2_14s_ease-in-out_infinite_alternate] rounded-full bg-[linear-gradient(135deg,#7cf5e2,#21b8a4)] opacity-45 blur-[80px]"
      />

      <div className="relative z-10 mx-auto w-full max-w-md">
        <div className="px-1.5 pt-5 pb-4 text-center">
          <div className="inline-flex items-center gap-1.5 text-[13px] font-medium tracking-[0.18em] text-[rgba(22,60,120,0.55)]">
            <span className="inline-flex h-6 w-6 items-center justify-center rounded-lg bg-[linear-gradient(135deg,#0f766e,#14b8a6)] text-[13px] font-bold text-white shadow-[0_10px_24px_rgba(15,118,110,0.25)]">
              币
            </span>
            币价提醒
          </div>

          <div className="mt-3.5 bg-[linear-gradient(135deg,#0b1220_0%,#1a3a6c_100%)] bg-clip-text text-[30px] font-black tracking-[-0.01em] text-transparent">
            欢迎回来
          </div>

          <div className="mt-2.5 text-sm leading-7 text-[rgba(22,50,90,0.58)]">
            登录后管理资产、提醒与行情分析
          </div>
        </div>

        <div className="auth-card relative z-10 mt-1.5 box-border w-full rounded-[20px] border border-[rgba(255,255,255,0.9)] bg-[rgba(255,255,255,0.85)] px-[18px] pt-5 pb-[18px] shadow-[0_4px_12px_rgba(10,20,60,0.04),0_16px_56px_rgba(10,20,60,0.08)] backdrop-blur-[20px]">
          <Form
            layout="horizontal"
            onFinish={onFinish}
            footer={
              <div className="pt-1">
                <Button block type="submit" color="primary" size="large">
                  登录
                </Button>
              </div>
            }
          >
            <Form.Item
              name="username"
              label="用户名"
              rules={[{ required: true, message: '请输入用户名' }]}
            >
              <Input autoComplete="username" placeholder="请输入用户名" clearable />
            </Form.Item>

            <Form.Item
              name="password"
              label="密码"
              rules={[{ required: true, message: '请输入密码' }]}
            >
              <Input autoComplete="current-password" type="password" placeholder="请输入密码" clearable />
            </Form.Item>
          </Form>
        </div>

        <div className="relative z-10 mt-5 text-center text-xs leading-6 text-[rgba(15,35,70,0.40)]">
          本系统为独立私有服务，仅限授权账号使用。
        </div>
      </div>
    </div>
  )
}
