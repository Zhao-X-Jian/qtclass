import { Link, matchPath, useLocation, useNavigate } from 'react-router-dom'
import { ROUTE_PATHS, coursePath, isTabPath } from '../routes'
import { useAuth } from 'react-quanttide-auth'
import { allCourses } from '../models/course'
import { getLesson } from '../models/lesson'

// 顶部 AppBar（微信式）：页签根页居中标题；压入页（详情/反馈）左侧返回——
// 有历史可退则弹栈；深链直达课时则回所属课程主页，其余压入页回所属页签根页（我的下压入页回我的，其余回课程页）。
// 右侧身份条：未登录给「登录」，已登录给头像字，都只跳「我的」页，不在顶栏做登录窗
function AppBar() {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const onTab = isTabPath(pathname)
  const { token, info } = useAuth()

  const goBack = () => {
    if ((window.history.state?.idx ?? 0) > 0) {
      navigate(-1)
      return
    }
    const lessonMatch = matchPath(ROUTE_PATHS.lessonItem, pathname)
    const lessonName = lessonMatch?.params.name
    const lesson = lessonName ? getLesson(lessonName) : undefined
    const course = lesson ? allCourses().find((item) => item.slug === lesson.course) : undefined
    if (course) {
      navigate(coursePath(course.slug))
      return
    }
    navigate(pathname.startsWith('/mine') ? ROUTE_PATHS.mine : ROUTE_PATHS.classroom)
  }

  return (
    <header className="appBar">
      {onTab ? (
        <span className="appBarSlot" aria-hidden="true" />
      ) : (
        <button type="button" className="appBarBack" aria-label="返回" onClick={goBack}>
          <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
            <path
              d="M15 5l-7 7 7 7"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.8"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        </button>
      )}
      <h1 className="appBarTitle">量潮课堂</h1>
      <Link to={ROUTE_PATHS.mine} className="appBarMe" aria-label={token ? '我的' : '登录'}>
        {token ? (
          <span className="appBarAvatar">
            {info ? (info.nickname || info.username || '人')[0] : '…'}
          </span>
        ) : (
          <span className="appBarLoginText">登录</span>
        )}
      </Link>
    </header>
  )
}

export default AppBar
