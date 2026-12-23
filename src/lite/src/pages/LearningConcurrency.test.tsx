import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter } from 'react-router-dom'
import { SWRConfig } from 'swr'
import Learning from './Learning'
import { installContent } from '../test/content'
import { LEARN_API_BASE_URL } from '../services/content'

const session = vi.hoisted(() => ({ token: 'synthetic-token-a' }))
const roster = vi.hoisted(() => ({
  rows: [{ id: 'enr-code', cohortId: 'demo-programming-1', subject: 'demo-user', username: 'demo-user', createdAt: '' }],
}))

vi.mock('react-quanttide-auth', () => ({ useAuth: () => session }))
vi.mock('../components/enrollmentContext', () => ({ useEnrollments: () => roster }))

interface PendingMark {
  enrollmentId: string
  lessonSlug: string
  signal: AbortSignal | null | undefined
  reply: (lessons: string[], status?: number) => void
}

function stubProgress() {
  const marks: PendingMark[] = []
  const mock = vi.fn(async (input: unknown, init?: RequestInit) => {
    const match = String(input).match(/\/enrollments\/([^/]+)\/progress$/)
    if (!match || !String(input).startsWith(LEARN_API_BASE_URL)) {
      throw new Error(`Unexpected request: ${String(input)}`)
    }
    const enrollmentId = decodeURIComponent(match[1])
    if (init?.method === 'POST') {
      const body = JSON.parse(String(init.body)) as { lessonSlug: string; status: string }
      expect(body.status).toBe('done')
      return new Promise((resolve, reject) => {
        const signal = init.signal
        const abort = () => reject(new DOMException('aborted', 'AbortError'))
        if (signal?.aborted) {
          abort()
          return
        }
        signal?.addEventListener('abort', abort, { once: true })
        marks.push({
          enrollmentId,
          lessonSlug: body.lessonSlug,
          signal,
          reply: (lessons, status = 200) => {
            signal?.removeEventListener('abort', abort)
            resolve({
              ok: status < 400,
              status,
              json: async () => ({ enrollmentId, lessons }),
            })
          },
        })
      })
    }
    return { ok: true, status: 200, json: async () => ({ enrollmentId, lessons: [] }) }
  })
  vi.stubGlobal('fetch', mock)
  return { marks, mock }
}

function mountLearning() {
  const cache = new Map()
  return render(<Learning />, {
    wrapper: ({ children }) => (
      <SWRConfig value={{ provider: () => cache }}>
        <MemoryRouter>{children}</MemoryRouter>
      </SWRConfig>
    ),
  })
}

function markButton(title: string) {
  const row = screen.getByText(title).closest('li') as HTMLElement
  return within(row).getByRole('button')
}

beforeEach(() => {
  session.token = 'synthetic-token-a'
  roster.rows = [{ id: 'enr-code', cohortId: 'demo-programming-1', subject: 'demo-user', username: 'demo-user', createdAt: '' }]
  installContent()
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('学习页标记完成的并发边界', () => {
  it('同班前一次响应到达前不发送下一次标记，完成后仍可继续标记', async () => {
    const { marks } = stubProgress()
    mountLearning()
    await screen.findByText('示例编程第一课')
    await act(async () => {})

    fireEvent.click(markButton('示例编程第一课'))
    await waitFor(() => expect(marks).toHaveLength(1))
    await waitFor(() => expect(screen.queryByText('示例编程第一课')).toBeNull())

    const second = markButton('示例编程第二课')
    fireEvent.click(second)
    expect(marks).toHaveLength(1)
    expect(second).toBeDisabled()

    await act(async () => { marks[0].reply(['code-01-first']) })
    await waitFor(() => expect(second).toBeEnabled())
    fireEvent.click(second)
    await waitFor(() => expect(marks).toHaveLength(2))
    expect(marks[1].lessonSlug).toBe('code-02-second')
    await act(async () => { marks[1].reply(['code-01-first', 'code-02-second']) })

    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '2')
    expect(screen.queryByText('示例编程第二课')).toBeNull()
  })

  it('同一轮渲染内连续点击也只发送一个同班请求', async () => {
    const { marks } = stubProgress()
    mountLearning()
    await screen.findByText('示例编程第一课')
    await act(async () => {})
    const first = markButton('示例编程第一课')
    const second = markButton('示例编程第二课')

    act(() => {
      first.dispatchEvent(new MouseEvent('click', { bubbles: true }))
      second.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    })
    expect(marks).toHaveLength(1)
    await act(async () => { marks[0].reply(['code-01-first']) })
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '1')
  })

  it('一次标记失败后保留此前成功的进度，并允许重试', async () => {
    const { marks } = stubProgress()
    mountLearning()
    await screen.findByText('示例编程第一课')
    await act(async () => {})
    fireEvent.click(markButton('示例编程第一课'))
    await act(async () => { marks[0].reply(['code-01-first']) })
    await waitFor(() => expect(markButton('示例编程第二课')).toBeEnabled())

    fireEvent.click(markButton('示例编程第二课'))
    await act(async () => { marks[1].reply([], 500) })
    expect(await screen.findByText(/进度没更新成功/)).toBeInTheDocument()
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '1')
    expect(screen.queryByText('示例编程第一课')).toBeNull()
    expect(markButton('示例编程第二课')).toBeEnabled()

    fireEvent.click(markButton('示例编程第二课'))
    await waitFor(() => expect(marks).toHaveLength(3))
    await act(async () => { marks[2].reply(['code-01-first', 'code-02-second']) })
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '2')
    expect(screen.queryByText(/进度没更新成功/)).toBeNull()
  })

  it('不同班可以同时标记，完成响应互不覆盖', async () => {
    roster.rows.push({ id: 'enr-office', cohortId: 'demo-office-1', subject: 'demo-user', username: 'demo-user', createdAt: '' })
    const { marks } = stubProgress()
    mountLearning()
    await screen.findByText('示例编程第一课')
    await screen.findByText('示例办公第一课')
    await act(async () => {})

    fireEvent.click(markButton('示例编程第一课'))
    expect(markButton('示例办公第一课')).toBeEnabled()
    fireEvent.click(markButton('示例办公第一课'))
    expect(marks.map((mark) => mark.enrollmentId)).toEqual(['enr-code', 'enr-office'])
    await act(async () => { marks[1].reply(['office-01-one']) })
    expect(screen.getByRole('progressbar', { name: '示例办公课时进度' })).toHaveAttribute('aria-valuenow', '1')
    expect(markButton('示例编程第二课')).toBeDisabled()
    await act(async () => { marks[0].reply(['code-01-first']) })
    expect(screen.getByRole('progressbar', { name: '示例编程课时进度' })).toHaveAttribute('aria-valuenow', '1')
    expect(screen.getByRole('progressbar', { name: '示例办公课时进度' })).toHaveAttribute('aria-valuenow', '1')
  })

  it('离开学习页再回来时，同班仍等待原来的标记完成', async () => {
    const { marks } = stubProgress()
    const view = mountLearning()
    await screen.findByText('示例编程第一课')
    await act(async () => {})
    fireEvent.click(markButton('示例编程第一课'))
    await waitFor(() => expect(marks).toHaveLength(1))

    view.rerender(<></>)
    view.rerender(<Learning />)
    await screen.findByText('示例编程第二课')
    const second = markButton('示例编程第二课')
    expect(second).toBeDisabled()
    fireEvent.click(second)
    expect(marks).toHaveLength(1)

    await act(async () => { marks[0].reply(['code-01-first']) })
    await waitFor(() => expect(second).toBeEnabled())
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '1')
  })

  it('页面重挂后超时仍提示刷新确认，重试开始时清除旧提示', async () => {
    const { marks } = stubProgress()
    const view = mountLearning()
    await screen.findByText('示例编程第一课')
    await act(async () => {})
    vi.useFakeTimers()

    fireEvent.click(markButton('示例编程第一课'))
    expect(marks).toHaveLength(1)
    expect(marks[0].signal?.aborted).toBe(false)
    view.rerender(<></>)
    view.rerender(<Learning />)
    expect(markButton('示例编程第二课')).toBeDisabled()

    await act(async () => { await vi.advanceTimersByTimeAsync(20_000) })
    expect(marks[0].signal?.aborted).toBe(true)
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '0')
    expect(markButton('示例编程第一课')).toBeEnabled()
    expect(screen.getByText('进度更新超时，请刷新确认后再试')).toBeInTheDocument()

    fireEvent.click(markButton('示例编程第一课'))
    expect(marks).toHaveLength(2)
    expect(screen.queryByText('进度更新超时，请刷新确认后再试')).toBeNull()
    expect(markButton('示例编程第二课')).toBeDisabled()
    await act(async () => { marks[1].reply(['code-01-first']) })
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '1')
  })

  it.each(['登录态', '报名'] as const)('%s改变后旧请求的错误只保留在原会话报名中', async (changed) => {
    const { marks, mock } = stubProgress()
    const view = mountLearning()
    await screen.findByText('示例编程第一课')
    await act(async () => {})
    fireEvent.click(markButton('示例编程第一课'))
    expect(marks).toHaveLength(1)

    if (changed === '登录态') session.token = 'synthetic-token-b'
    else roster.rows = [{ ...roster.rows[0], id: 'enr-code-new' }]
    view.rerender(<Learning />)
    await waitFor(() => expect(mock.mock.calls.filter(([, init]) => init?.method !== 'POST')).toHaveLength(2))
    await act(async () => { marks[0].reply([], 500) })
    expect(screen.queryByText('进度没更新成功，请稍后再试')).toBeNull()
    expect(markButton('示例编程第一课')).toBeEnabled()
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '0')

    session.token = 'synthetic-token-a'
    roster.rows = [{ ...roster.rows[0], id: 'enr-code' }]
    view.rerender(<Learning />)
    expect(screen.getByText('进度没更新成功，请稍后再试')).toBeInTheDocument()
    expect(markButton('示例编程第一课')).toBeEnabled()
  })

  it('登录态改变后旧请求不能覆盖新会话进度或继续锁住按钮', async () => {
    const { marks, mock } = stubProgress()
    const view = mountLearning()
    await screen.findByText('示例编程第一课')
    await act(async () => {})
    fireEvent.click(markButton('示例编程第一课'))
    await waitFor(() => expect(marks).toHaveLength(1))

    session.token = 'synthetic-token-b'
    view.rerender(<Learning />)
    await waitFor(() => expect(mock.mock.calls.filter(([, init]) => init?.method !== 'POST')).toHaveLength(2))
    await screen.findByText('示例编程第一课')
    expect(markButton('示例编程第一课')).toBeEnabled()

    await act(async () => { marks[0].reply(['code-01-first']) })
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '0')
    expect(screen.getByText('示例编程第一课')).toBeInTheDocument()
  })
})
