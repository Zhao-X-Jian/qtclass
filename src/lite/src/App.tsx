import { BrowserRouter, Navigate, Routes, Route } from 'react-router-dom'
import AppBar from './components/AppBar'
import TabBar from './components/TabBar'
import { AuthProvider } from 'react-quanttide-auth'
import { SWRConfig } from 'swr'
import ContentGate from './components/ContentGate'
import { EnrollmentProvider } from './components/EnrollmentProvider'
import Classroom from './pages/Classroom'
import Learning from './pages/Learning'
import Mine from './pages/Mine'
import Profile from './pages/Profile'
import LessonDetail from './pages/LessonDetail'
import CourseDetail from './pages/CourseDetail'
import Wallet from './pages/Wallet'
import MineFeedback from './pages/MineFeedback'
import { ROUTE_PATHS } from './routes'
import './App.css'

// 路由表单独导出，便于测试
// 实践页与任务详情已下线；旧地址落入未匹配路由，重定向回课程页
export function AppRoutes() {
  return (
    <Routes>
      <Route path={ROUTE_PATHS.classroom} element={<Classroom />} />
      <Route path={ROUTE_PATHS.learning} element={<Learning />} />
      <Route path={ROUTE_PATHS.mine} element={<Mine />} />
      <Route path={ROUTE_PATHS.profile} element={<Profile />} />
      <Route path={ROUTE_PATHS.lessonItem} element={<LessonDetail />} />
      <Route path={ROUTE_PATHS.courseItem} element={<CourseDetail />} />
      <Route path={ROUTE_PATHS.wallet} element={<Wallet />} />
      <Route path={ROUTE_PATHS.mineFeedback} element={<MineFeedback />} />
      <Route path="*" element={<Navigate to={ROUTE_PATHS.classroom} replace />} />
    </Routes>
  )
}

// 每个应用实例独立一份 SWR 缓存：测试重挂载互不影响
const swrConfig = { provider: () => new Map() }

// 外壳：微信式顶栏 + 页签根页底部导航；课时详情与反馈为压入页
// 内容全部来自 qtclass-provider，ContentGate 装载完才渲染页面（骨架 → 失败可重试）
function App() {
  return (
    <SWRConfig value={swrConfig}>
      <AuthProvider>
        <BrowserRouter>
          <EnrollmentProvider>
            <ContentGate>
              <div className="liteApp">
                <AppBar />
                <main className="liteMain">
                  <AppRoutes />
                </main>
                <TabBar />
              </div>
            </ContentGate>
          </EnrollmentProvider>
        </BrowserRouter>
      </AuthProvider>
    </SWRConfig>
  )
}

export default App
