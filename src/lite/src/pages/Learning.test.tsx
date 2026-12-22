import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor, within } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { installContent } from '../test/content'
import { LEARN_API_BASE_URL } from '../services/content'

const USERINFO = { sub: 'sub-1', username: 'zhangsan', email: 'zhangsan@example.com', nickname: '张三' }

/** 一条报名记录：班级取夹具里真实存在的期次 */
function enrollment(id: string, cohortId: string, createdAt: string) {
  return { id, cohortId, subject: 'sub-1', username: 'zhangsan', createdAt }
}

const CODE = enrollment('enr-code', 'demo-programming-1', '2026-12-08T00:00:00Z')
const OFFICE = enrollment('enr-office', 'demo-office-1', '2026-12-09T00:00:00Z')
const INTERN = enrollment('enr-intern', 'demo-intern-1', '2026-12-10T00:00:00Z')

/** 按路径分派的 fetch 桩：身份、报名名单、学习云课时进度三类请求 */
function stubApi(handlers: {
  enrollments?: unknown[]
  /** 管理员名单响应带的各班报名数；给了就按管理员名单形状回 */
  counts?: Record<string, number>
  /** 学习云 /learners（管理员视图的 Learner 带 user_id） */
  learners?: unknown[]
  /** 报名 id → 已完成课时清单 */
  lessons?: Record<string, string[]>
  progressStatus?: number
  markStatus?: number
  markBody?: unknown
}) {
  const mock = vi.fn(async (url: string, init?: RequestInit) => {
    const path = String(url)
    if (path.endsWith('/userinfo')) {
      return { ok: true, status: 200, json: async () => USERINFO }
    }
    const progress = path.match(new RegExp(`${LEARN_API_BASE_URL}/enrollments/(.+)/progress`))
    if (progress) {
      const id = decodeURIComponent(progress[1])
      if (init?.method === 'POST') {
        const status = handlers.markStatus ?? 200
        return {
          ok: status < 400,
          status,
          json: async () => handlers.markBody ?? { enrollmentId: id, lessons: handlers.lessons?.[id] ?? [] },
        }
      }
      const status = handlers.progressStatus ?? 200
      return {
        ok: status < 400,
        status,
        json: async () => ({ enrollmentId: id, lessons: handlers.lessons?.[id] ?? [] }),
      }
    }
    if (path.endsWith('/enrollments')) {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          enrollments: handlers.enrollments ?? [],
          ...(handlers.counts ? { counts: handlers.counts } : {}),
        }),
      }
    }
    if (path.endsWith('/learners')) {
      return { ok: true, status: 200, json: async () => handlers.learners ?? [] }
    }
    throw new Error(`未预期的请求：${path}`)
  })
  vi.stubGlobal('fetch', mock)
  return mock
}

function login() {
  localStorage.setItem('quanttide-auth-jwt', 'fake-token')
}

beforeEach(() => {
  localStorage.clear()
  installContent()
  window.history.pushState({}, '', '/learning')
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('学习页', () => {
  it('未登录：我的班给空态，不请求进度', async () => {
    const mock = stubApi({})
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: '学习' })).toBeInTheDocument()
    expect(screen.getByText(/登录后这里列出你报的班/)).toBeInTheDocument()
    expect(mock.mock.calls.some(([url]) => String(url).endsWith('/progress'))).toBe(false)
  })

  it('登录但没报名：空态写人话——还没报名，去课程页选一期', async () => {
    login()
    stubApi({ enrollments: [] })
    render(<App />)

    expect(await screen.findByText(/还没报名/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '课程页' })).toHaveAttribute('href', '/')
  })

  it('一个班一块：列出未学完的课时，并给已是完成数的说明', async () => {
    login()
    stubApi({ enrollments: [CODE], lessons: { 'enr-code': ['code-01-first'] } })
    render(<App />)

    expect(await screen.findByText('示例编程')).toBeInTheDocument()
    expect(screen.getByText('首期')).toBeInTheDocument()
    // 已学完的 code-01-first 不在待续清单里（等进度载荷回来）
    await waitFor(() => expect(screen.queryByText('示例编程第一课')).toBeNull())
    expect(screen.getByText('示例编程第二课')).toBeInTheDocument()
    expect(screen.getByText('示例编程第三课')).toBeInTheDocument()
    expect(screen.getByText(/已完成 1 个课时，还剩 2 个/)).toBeInTheDocument()
    const bar = screen.getByRole('progressbar')
    expect(bar).toHaveAttribute('aria-valuenow', '1')
    expect(bar).toHaveAttribute('aria-valuemax', '3')
  })

  it('报了多个班：每班各自一块，进度按各自报名取，不互相顶替', async () => {
    login()
    const mock = stubApi({
      enrollments: [CODE, OFFICE],
      lessons: { 'enr-code': ['code-01-first'], 'enr-office': [] },
    })
    render(<App />)

    // 两门课都出现，各自的待续课时也在
    expect(await screen.findByText('示例办公')).toBeInTheDocument()
    expect(screen.getByText('示例编程')).toBeInTheDocument()
    expect(screen.getByText('示例办公第一课')).toBeInTheDocument()
    expect(await screen.findByText('示例编程第二课')).toBeInTheDocument()

    // 两个班的进度各取各的：示例编程已完成 1，示例办公一课时未学
    await waitFor(() => expect(screen.queryByText('示例编程第一课')).toBeNull())
    expect(screen.getByText(/已完成 1 个课时，还剩 2 个/)).toBeInTheDocument()
    expect(screen.getByText(/已完成 0 个课时，还剩 2 个/)).toBeInTheDocument()

    const progressCalls = mock.mock.calls
      .map(([url]) => String(url))
      .filter((url) => url.endsWith('/progress'))
    expect(progressCalls.some((url) => url.includes('enr-code'))).toBe(true)
    expect(progressCalls.some((url) => url.includes('enr-office'))).toBe(true)
  })

  it('待续课时超过三个：先列三个，其余给课程主页', async () => {
    login()
    // 生产实习一期有四个课时
    stubApi({ enrollments: [INTERN], lessons: {} })
    render(<App />)

    expect(await screen.findByText('第一周：示例任务')).toBeInTheDocument()
    expect(screen.getByText('第三周：示例任务')).toBeInTheDocument()
    expect(screen.queryByText('第四周：示例任务')).toBeNull()
    expect(screen.getByText(/还有 1 个待上/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '示例实习课程主页' })).toHaveAttribute(
      'href',
      '/courses/demo-intern',
    )
  })

  it('标记学完：POST 学习云进度接口，课时移出待续清单', async () => {
    login()
    const mock = stubApi({ enrollments: [CODE], lessons: { 'enr-code': ['code-01-first'] } })
    render(<App />)

    const row = (await screen.findByText('示例编程第二课')).closest('.learningLessonItem') as HTMLElement
    fireEvent.click(within(row).getByRole('button', { name: '标记学完' }))

    await waitFor(() => expect(screen.queryByText('示例编程第二课')).toBeNull())
    const post = mock.mock.calls.find(
      ([url, init]) => String(url) === `${LEARN_API_BASE_URL}/enrollments/enr-code/progress` && (init as RequestInit)?.method === 'POST',
    ) as unknown as [string, RequestInit]
    expect(post[1].body).toBe(JSON.stringify({ lessonSlug: 'code-02-second', status: 'done' }))
  })

  it('标记失败：课时回到待续清单，并给出错误提示', async () => {
    login()
    stubApi({ enrollments: [CODE], lessons: { 'enr-code': ['code-01-first'] }, markStatus: 500 })
    render(<App />)

    const row = (await screen.findByText('示例编程第二课')).closest('.learningLessonItem') as HTMLElement
    fireEvent.click(within(row).getByRole('button', { name: '标记学完' }))

    expect(await screen.findByText(/进度没更新成功/)).toBeInTheDocument()
    expect(await screen.findByText('示例编程第二课')).toBeInTheDocument()
    expect(screen.getByText(/已完成 1 个课时，还剩 2 个/)).toBeInTheDocument()
  })

  it('管理员账号拿到全员名单：学习页只陈列当前登录人自己的报名', async () => {
    login()
    // 管理员令牌下学习云回全员名单（带 counts）；别人的报名不是「我的班」
    const roster = [
      { id: 'demo-programming-1:learner-01-lijiehan', class_id: 'demo-programming-1', learner_id: 'learner-01-lijiehan', username: '李婕菡' },
      { id: 'demo-programming-1:learner-02-liuyueyun', class_id: 'demo-programming-1', learner_id: 'learner-02-liuyueyun', username: '刘玥鋆' },
      { id: 'demo-office-1:learner-01-lijiehan', class_id: 'demo-office-1', learner_id: 'learner-01-lijiehan', username: '李婕菡' },
      { id: 'demo-programming-1:lea-own', class_id: 'demo-programming-1', learner_id: 'lea-own', username: 'zhangsan' },
    ]
    stubApi({
      counts: { 'demo-programming-1': 3, 'demo-office-1': 1 },
      enrollments: roster,
      learners: [
        { id: 'learner-01-lijiehan', user_id: 'sub-other' },
        { id: 'lea-own', user_id: 'sub-1' },
      ],
      lessons: {},
    })
    render(<App />)

    expect(await screen.findByText('示例编程')).toBeInTheDocument()
    expect(screen.getAllByText('首期')).toHaveLength(1)
    expect(screen.queryByText('示例办公')).toBeNull()
  })

  it('管理员账号还没建档：学习页按还没报名显示，不铺别人名单', async () => {
    login()
    stubApi({
      counts: { 'demo-programming-1': 1 },
      enrollments: [
        { id: 'demo-programming-1:learner-01-lijiehan', class_id: 'demo-programming-1', learner_id: 'learner-01-lijiehan', username: '李婕菡' },
      ],
      learners: [{ id: 'learner-01-lijiehan', user_id: 'sub-other' }],
      lessons: {},
    })
    render(<App />)

    expect(await screen.findByText(/还没报名/)).toBeInTheDocument()
    expect(screen.queryByText('示例编程')).toBeNull()
  })

  it('进度读不到时给提示，不假装全学完了', async () => {
    login()
    stubApi({ enrollments: [CODE], progressStatus: 503 })
    render(<App />)

    expect(await screen.findByText(/进度暂时读不到/)).toBeInTheDocument()
    expect(screen.getByText('示例编程第一课')).toBeInTheDocument()
  })
})
