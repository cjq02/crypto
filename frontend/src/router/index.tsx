import { createBrowserRouter, Navigate } from 'react-router-dom'
import App from '@/App'

const router = createBrowserRouter([
  {
    path: '/',
    element: <App />,
    children: [
      { index: true, element: <Navigate to="/crypto" replace /> },
      {
        path: 'auth',
        lazy: () => import('@/pages/Auth/Auth').then((m) => ({ Component: m.default })),
      },
      {
        path: 'crypto',
        lazy: () => import('@/pages/crypto/Crypto').then((m) => ({ Component: m.default })),
      },
      {
        path: 'crypto/kline',
        lazy: () => import('@/pages/crypto/CryptoKlinePage').then((m) => ({ Component: m.default })),
      },
      {
        path: 'crypto/rules',
        lazy: () => import('@/pages/crypto/CryptoGroupRulesPage').then((m) => ({ Component: m.default })),
      },
      {
        path: 'crypto/list',
        lazy: () => import('@/pages/crypto/CryptoAssetList').then((m) => ({ Component: m.default })),
      },
      {
        path: 'settings',
        lazy: () => import('@/pages/Settings/Settings').then((m) => ({ Component: m.default })),
      },
      {
        path: 'settings/change-password',
        lazy: () => import('@/pages/Settings/ChangePassword').then((m) => ({ Component: m.default })),
      },
      {
        path: 'settings/ai-models',
        lazy: () => import('@/pages/Settings/AIModelConfig').then((m) => ({ Component: m.default })),
      },
      { path: '*', element: <Navigate to="/crypto" replace /> },
    ],
  },
])

export default router
