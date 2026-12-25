import { lazy, Suspense, useEffect, type ReactNode } from 'react'
import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { ConfigProvider, Loading, MessagePlugin } from 'tdesign-react'
import zhConfig from 'tdesign-react/es/locale/zh_CN'
import { AUTH_UNAUTHORIZED_EVENT, getSessionSlot } from '@/api'
import { AuthCallbackPage } from './pages/AuthCallbackPage'
import './App.css'

const GameHubPage = lazy(() =>
  import('./games/GameHubPage').then((m) => ({ default: m.GameHubPage })),
)
const DinoGamePage = lazy(() =>
  import('./games/dino/DinoGamePage').then((m) => ({ default: m.DinoGamePage })),
)
const ManilaLobbyPage = lazy(() =>
  import('./games/manila/ManilaLobbyPage').then((m) => ({ default: m.ManilaLobbyPage })),
)
const ManilaRoomPage = lazy(() =>
  import('./games/manila/ManilaRoomPage').then((m) => ({ default: m.ManilaRoomPage })),
)
const ManilaRulesPage = lazy(() =>
  import('./games/manila/ManilaRulesPage').then((m) => ({ default: m.ManilaRulesPage })),
)
const ManilaBoardPreviewPage = lazy(() =>
  import('./games/manila/ManilaBoardPreviewPage').then((m) => ({
    default: m.ManilaBoardPreviewPage,
  })),
)
const HouzhangLobbyPage = lazy(() =>
  import('./games/houzhang/HouzhangLobbyPage').then((m) => ({ default: m.HouzhangLobbyPage })),
)
const HouzhangRoomPage = lazy(() =>
  import('./games/houzhang/HouzhangRoomPage').then((m) => ({ default: m.HouzhangRoomPage })),
)
const HouzhangRulesPage = lazy(() =>
  import('./games/houzhang/HouzhangRulesPage').then((m) => ({ default: m.HouzhangRulesPage })),
)
const AdminPage = lazy(() =>
  import('./pages/AdminPage').then((m) => ({ default: m.AdminPage })),
)

function SlotBadge() {
  const slot = getSessionSlot()
  if (!slot) return null
  return <div className="game-slot-badge">测试槽：{slot}</div>
}

function AdminChrome() {
  const { pathname } = useLocation()
  useEffect(() => {
    const on = pathname === '/admin' || pathname.startsWith('/admin/')
    document.documentElement.classList.toggle('im-admin-page', on)
    return () => document.documentElement.classList.remove('im-admin-page')
  }, [pathname])
  return null
}

function AuthSessionWatcher() {
  useEffect(() => {
    const onUnauth = (ev: Event) => {
      const toast = (ev as CustomEvent<{ toast?: boolean }>).detail?.toast
      if (toast) MessagePlugin.warning('登录已失效，请重新登录')
    }
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, onUnauth)
    return () => window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, onUnauth)
  }, [])
  return null
}

function RouteFallback() {
  return (
    <div className="game-boot">
      <Loading text="加载中…" />
    </div>
  )
}

function LazyRoute({ children }: { children: ReactNode }) {
  return <Suspense fallback={<RouteFallback />}>{children}</Suspense>
}

export default function App() {
  return (
    <ConfigProvider globalConfig={zhConfig}>
      <BrowserRouter>
        <AdminChrome />
        <AuthSessionWatcher />
        <SlotBadge />
        <Routes>
          <Route
            path="/"
            element={
              <LazyRoute>
                <GameHubPage />
              </LazyRoute>
            }
          />
          <Route path="/auth/callback" element={<AuthCallbackPage />} />
          <Route
            path="/admin"
            element={
              <LazyRoute>
                <AdminPage />
              </LazyRoute>
            }
          />
          <Route
            path="/dinodasher"
            element={
              <LazyRoute>
                <DinoGamePage />
              </LazyRoute>
            }
          />
          <Route path="/dino" element={<Navigate to="/dinodasher" replace />} />
          <Route
            path="/manila"
            element={
              <LazyRoute>
                <ManilaLobbyPage />
              </LazyRoute>
            }
          />
          <Route
            path="/manila/preview"
            element={
              <LazyRoute>
                <ManilaBoardPreviewPage />
              </LazyRoute>
            }
          />
          <Route
            path="/manila/rules"
            element={
              <LazyRoute>
                <ManilaRulesPage />
              </LazyRoute>
            }
          />
          <Route
            path="/manila/r/:code"
            element={
              <LazyRoute>
                <ManilaRoomPage />
              </LazyRoute>
            }
          />
          <Route
            path="/houzhang"
            element={
              <LazyRoute>
                <HouzhangLobbyPage />
              </LazyRoute>
            }
          />
          <Route
            path="/houzhang/rules"
            element={
              <LazyRoute>
                <HouzhangRulesPage />
              </LazyRoute>
            }
          />
          <Route
            path="/houzhang/r/:code"
            element={
              <LazyRoute>
                <HouzhangRoomPage />
              </LazyRoute>
            }
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </ConfigProvider>
  )
}
