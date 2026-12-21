// 路由路径与链接地址的唯一来源
export const ROUTE_PATHS = {
  classroom: '/',
  learning: '/learning',
  practice: '/practice',
  mine: '/mine',
  profile: '/mine/profile',
  wallet: '/mine/wallet',
  taskItem: '/tasks/:slug',
  lessonItem: '/lessons/:name',
  courseItem: '/courses/:slug',
  feedback: '/feedback',
  mineFeedback: '/mine/feedback',
} as const

// 底部导航四个页签（顺序即导航顺序：课程、学习、实践、我的）
export const TABS = [
  { path: ROUTE_PATHS.classroom, label: '课程', icon: 'classroom' },
  { path: ROUTE_PATHS.learning, label: '学习', icon: 'learning' },
  { path: ROUTE_PATHS.practice, label: '实践', icon: 'practice' },
  { path: ROUTE_PATHS.mine, label: '我的', icon: 'mine' },
] as const

export type TabIcon = (typeof TABS)[number]['icon']

// 页签根路径显示底部导航；个人信息、钱包、意见反馈、任务详情、课时详情、课程主页与反馈为压入页，按微信惯例隐藏页签
const TAB_PATHS: string[] = [
  ROUTE_PATHS.classroom,
  ROUTE_PATHS.learning,
  ROUTE_PATHS.practice,
  ROUTE_PATHS.mine,
]

export function isTabPath(pathname: string): boolean {
  return TAB_PATHS.includes(pathname)
}

export function taskItemPath(slug: string): string {
  return `/tasks/${slug}`
}

export function lessonPath(name: string): string {
  return `/lessons/${name}`
}

export function coursePath(slug: string): string {
  return `/courses/${slug}`
}
