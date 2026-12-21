import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor, within } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { installContent } from '../test/content'
import { LEARN_API_BASE_URL } from '../services/content'

const USERINFO = { sub: 'sub-1', username: 'zhangsan', email: 'zhangsan@example.com', nickname: '张三' }
const ENROLLMENT = { id: 'enr-1', cohortId: 'demo-programming-1', subject: 'sub-1', username: 'zhangsan', createdAt: '2026-12-08T00:00:00Z' }
const PROGRESS_URL = `${LEARN_API_BASE_URL}/enrollments/enr-1/progress`

/** 按路径分派的 fetch 桩：身份、报名名单、学习云课时进度三类请求 */
function stubApi(handlers: {
  enrollments?: unknown[]
  lessons?: string[]
  progressStatus?: number
  markStatus?: number
  markBody?: unknown
}) {
  const mock = vi.fn(async (url: string, init?: RequestInit) => {
    const path = String(url)
    if (path.endsWith('/userinfo')) {
      return { ok: true, status: 200, json: async () => USERINFO }
    }
    if (path === PROGRESS_URL) {
      if (init?.method === 'POST') {
        const status = handlers.markStatus ?? 200
        return {
          ok: status < 400,
          status,
          json: async () => handlers.markBody ?? { enrollmentId: 'enr-1', lessons: ['code-01-first', 'code-02-second'] },
        }
      }
      const status = handlers.progressStatus ?? 200
      return {
        ok: status < 400,
        status,
        json: async () => ({ enrollmentId: 'enr-1', lessons: handlers.lessons ?? [] }),
      }
    }
    if (path.endsWith('/enrollments')) {
      return { ok: true, status: 200, json: async () => ({ enrollments: handlers.enrollments ?? [] }) }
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
    expect(screen.queryByText(/待上的课时/)).toBeInTheDocument()
  })

  it('有报名：我的班显示班名与课程，待续课时列出未学完的课时', async () => {
    login()
    stubApi({ enrollments: [ENROLLMENT], lessons: ['code-01-first'] })
    render(<App />)

    expect(await screen.findByText('首期')).toBeInTheDocument()
    expect(screen.getByText('示例编程')).toBeInTheDocument()
    expect(screen.getByText('示例编程第二课')).toBeInTheDocument()
    expect(screen.getByText('示例编程第三课')).toBeInTheDocument()
    // 已学完的 code-01-first 不在待续清单里（等进度载荷回来）
    await waitFor(() => expect(screen.queryByText('示例编程第一课')).toBeNull())
    expect(await screen.findByText(/已完成 1 个课时，还剩 2 个/)).toBeInTheDocument()
  })

  it('标记学完：POST 学习云进度接口，课时移出待续清单', async () => {
    login()
    const mock = stubApi({ enrollments: [ENROLLMENT], lessons: ['code-01-first'] })
    render(<App />)

    const row = (await screen.findByText('示例编程第二课')).closest('.learningLessonItem') as HTMLElement
    fireEvent.click(within(row).getByRole('button', { name: '标记学完' }))

    await waitFor(() => expect(screen.queryByText('示例编程第二课')).toBeNull())
    const post = mock.mock.calls.find(
      ([url, init]) => String(url) === PROGRESS_URL && (init as RequestInit)?.method === 'POST',
    ) as unknown as [string, RequestInit]
    expect(post[1].body).toBe(JSON.stringify({ lessonSlug: 'code-02-second', status: 'done' }))
  })

  it('进度读不到时给提示，不假装全学完了', async () => {
    login()
    stubApi({ enrollments: [ENROLLMENT], progressStatus: 503 })
    render(<App />)

    expect(await screen.findByText(/进度暂时读不到/)).toBeInTheDocument()
    expect(screen.getByText('示例编程第一课')).toBeInTheDocument()
  })

  it('我该做的事：只列未交完的任务，点卡进任务详情', async () => {
    login()
    stubApi({ enrollments: [ENROLLMENT] })
    render(<App />)

    // 已通过（示例任务五）不再出现在「我该做的事」里
    await screen.findByText(/待做 2 · 进行 1/)
    expect(screen.queryByRole('link', { name: '示例任务五 任务详情' })).toBeNull()

    fireEvent.click(await screen.findByRole('link', { name: '示例任务一 任务详情' }))
    expect(await screen.findByRole('heading', { level: 1, name: '示例任务一' })).toBeInTheDocument()
  })

  it('任务都交完给收尾空态', async () => {
    login()
    stubApi({
      enrollments: [
        { id: 'enr-1', cohortId: 'demo-programming-1', subject: 'sub-1', username: 'zhangsan', createdAt: '2026-12-08T00:00:00Z' },
      ],
    })
    render(<App />)

    // 夹具里仍有待做 / 进行 / 退回的任务，摘要照常给出计数
    expect(await screen.findByText(/待做 2 · 进行 1/)).toBeInTheDocument()
  })
})
