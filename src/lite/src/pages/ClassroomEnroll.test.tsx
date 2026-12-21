import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor, within } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { installContent } from '../test/content'

const USERINFO = { sub: 'sub-1', username: 'zhangsan', email: 'zhangsan@example.com', nickname: '张三' }

/** 按路径分派的 fetch 桩：内容已塞内存，这里只接身份与报名两类请求 */
function stubApi(handlers: { enrollments?: unknown[]; enroll?: () => { status: number; body: unknown } }) {
  const mock = vi.fn(async (url: string) => {
    const path = String(url)
    if (path.endsWith('/userinfo')) {
      return { ok: true, status: 200, json: async () => USERINFO }
    }
    if (path.endsWith('/classes/demo-programming-1/enrollments')) {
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
  window.history.pushState({}, '', '/')
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('课程页只放课程信息（班级元素已迁到学习页）', () => {
  it('课程卡只留课名、简介、分级与上线状态', async () => {
    stubApi({})
    render(<App />)

    const card = await screen.findByRole('link', { name: '示例编程 课程主页' })
    expect(within(card).getByRole('heading', { level: 3, name: '示例编程' })).toBeInTheDocument()
    expect(within(card).getByText('已上线')).toBeInTheDocument()
    expect(within(card).getByText('入门')).toBeInTheDocument()
    // 班级行（期名、班级状态、限额）与「已报名」徒标都不在课程卡上
    expect(within(card).queryByText('已报名')).toBeNull()
    expect(within(card).queryByText('首期')).toBeNull()
    expect(within(card).queryByText('招生中')).toBeNull()
  })

  it('报名入口是一枚「去报名」，点了落到学习页', async () => {
    stubApi({})
    render(<App />)

    const entry = await screen.findByRole('link', { name: '去报名' })
    expect(entry).toHaveAttribute('href', '/learning')
    fireEvent.click(entry)

    expect(await screen.findByRole('heading', { level: 2, name: '学习' })).toBeInTheDocument()
    expect(await screen.findByText(/登录后这里列出你报的班/)).toBeInTheDocument()
  })

  it('未登录：不请求报名名单，卡上也没有「已报名」', async () => {
    const mock = stubApi({})
    render(<App />)

    await screen.findByRole('link', { name: '示例编程 课程主页' })
    expect(screen.queryByText('已报名')).toBeNull()
    expect(mock.mock.calls.some(([url]) => String(url).endsWith('/enrollments'))).toBe(false)
  })

  it('已登录且报过名：名单照拉，但课程卡不再显示「已报名」', async () => {
    login()
    const mock = stubApi({ enrollments: [{ cohortId: 'demo-programming-1', createdAt: '2026-12-08T00:00:00Z' }] })
    render(<App />)

    const card = await screen.findByRole('link', { name: '示例编程 课程主页' })
    await waitFor(() =>
      expect(mock.mock.calls.some(([url]) => String(url).endsWith('/enrollments'))).toBe(true),
    )
    expect(within(card).queryByText('已报名')).toBeNull()
  })
})
