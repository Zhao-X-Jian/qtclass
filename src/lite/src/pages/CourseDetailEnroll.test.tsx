import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { installContent } from '../test/content'
import { LEARN_API_BASE_URL } from '../services/content'

const USERINFO = { sub: 'sub-1', username: 'zhangsan', email: 'zhangsan@example.com', nickname: '张三' }
const ENROLL_URL = `${LEARN_API_BASE_URL}/classes/demo-programming-1/enrollments`

/** 按路径分派的 fetch 桩：内容已塞内存，这里只接身份、名单与学习云报名三类请求 */
function stubApi(handlers: { enrollments?: unknown[]; enroll?: () => { status: number; body: unknown } }) {
  const mock = vi.fn(async (url: string) => {
    const path = String(url)
    if (path.endsWith('/userinfo')) {
      return { ok: true, status: 200, json: async () => USERINFO }
    }
    if (path === ENROLL_URL) {
      const res = handlers.enroll?.() ?? { status: 201, body: {} }
      return { ok: res.status < 400, status: res.status, json: async () => res.body }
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
  window.history.pushState({}, '', '/courses/demo-code')
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('课程详情页报名', () => {
  it('未登录给「登录后报名」，点击弹登录窗', async () => {
    stubApi({})
    render(<App />)

    const button = await screen.findByRole('button', { name: '登录后报名' })
    fireEvent.click(button)

    expect(await screen.findByRole('form', { name: '登录量潮账号' })).toBeInTheDocument()
  })

  it('已登录且没报过名：按钮是「报名这个班」，点了变「已报名」，请求打学习云班级路径', async () => {
    login()
    const mock = stubApi({
      enrollments: [],
      enroll: () => ({ status: 201, body: { enrollment: { cohortId: 'demo-programming-1', createdAt: '2026-12-08T00:00:00Z' }, created: true } }),
    })
    render(<App />)

    const button = await screen.findByRole('button', { name: '报名这个班' })
    fireEvent.click(button)

    await waitFor(() => expect(screen.getByText('已报名')).toBeInTheDocument())
    const enrollCall = mock.mock.calls.find(([url]) => String(url) === ENROLL_URL) as unknown as [string, RequestInit]
    expect(enrollCall).toBeTruthy()
    expect(enrollCall[1].method).toBe('POST')
    expect((enrollCall[1].headers as Record<string, string>).Authorization).toBe('Bearer fake-token')
  })

  it('已报过名的人直接看到「已报名」，不出现报名按钮', async () => {
    login()
    stubApi({ enrollments: [{ cohortId: 'demo-programming-1', createdAt: '2026-12-01T00:00:00Z' }] })
    render(<App />)

    await waitFor(() => expect(screen.getByText('已报名')).toBeInTheDocument())
    expect(screen.queryByRole('button', { name: '报名这个班' })).toBeNull()
  })

  it('报名失败给出可读提示，按钮可再按', async () => {
    login()
    stubApi({ enrollments: [], enroll: () => ({ status: 409, body: { error: 'class not open for enrollment' } }) })
    render(<App />)

    fireEvent.click(await screen.findByRole('button', { name: '报名这个班' }))

    expect(await screen.findByText('这个班当前不接受报名')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '报名这个班' })).toBeEnabled()
  })
})
