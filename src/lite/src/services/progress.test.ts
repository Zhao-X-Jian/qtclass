import { describe, it, expect, afterEach, vi } from 'vitest'
import { LEARN_API_BASE_URL } from './content'
import { enrollmentIdOf, getProgress, markLesson, ProgressError } from './progress'

function stubFetch(response: { ok: boolean; status?: number; json?: () => Promise<unknown> }) {
  const mock = vi.fn(async () => ({
    json: async () => ({}),
    ...response,
  }))
  vi.stubGlobal('fetch', mock)
  return mock
}

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('课时进度服务', () => {
  it('读进度：GET 学习云 /enrollments/{id}/progress，带 Bearer', async () => {
    const mock = stubFetch({
      ok: true,
      status: 200,
      json: async () => ({ enrollmentId: 'enr-1', lessons: ['code-01-first'] }),
    })

    const progress = await getProgress('jwt-1', 'enr-1')

    expect(progress).toEqual({ enrollmentId: 'enr-1', lessons: ['code-01-first'] })
    const [url, init] = mock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe(`${LEARN_API_BASE_URL}/enrollments/enr-1/progress`)
    expect(init.method).toBeUndefined()
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer jwt-1')
  })

  it('标记学完：POST 带 lessonSlug 与 status', async () => {
    const mock = stubFetch({
      ok: true,
      status: 200,
      json: async () => ({ enrollmentId: 'enr-1', lessons: ['code-01-first', 'code-02-second'] }),
    })

    const progress = await markLesson('jwt-1', 'enr-1', 'code-02-second', 'done')

    expect(progress?.lessons).toEqual(['code-01-first', 'code-02-second'])
    const [url, init] = mock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe(`${LEARN_API_BASE_URL}/enrollments/enr-1/progress`)
    expect(init.method).toBe('POST')
    expect(init.body).toBe(JSON.stringify({ lessonSlug: 'code-02-second', status: 'done' }))
    expect((init.headers as Record<string, string>)['Content-Type']).toBe('application/json')
  })

  it('撤销完成：status=undo，无正文也不报错', async () => {
    stubFetch({ ok: true, status: 204, json: () => Promise.reject(new Error('no body')) })

    await expect(markLesson('jwt-1', 'enr-1', 'code-01-first', 'undo')).resolves.toBeNull()
  })

  it('标记请求超时会终止等待并提示刷新确认，不让同班写入一直锁住', async () => {
    vi.useFakeTimers()
    let signal: AbortSignal | undefined
    vi.stubGlobal('fetch', vi.fn((_url: string, init?: RequestInit) => new Promise((_resolve, reject) => {
      signal = init?.signal ?? undefined
      signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')))
    })))
    const result = markLesson('jwt-1', 'enr-1', 'code-01-first', 'done').catch((error: unknown) => error)

    await vi.advanceTimersByTimeAsync(20_000)
    expect(signal?.aborted).toBe(true)
    const error = await result
    expect(error).toBeInstanceOf(ProgressError)
    expect((error as ProgressError).message).toMatch(/超时.*刷新/)
    expect(vi.getTimerCount()).toBe(0)
  })

  it('401 提示重新登录、404 提示报名没了、503 提示唤醒', async () => {
    for (const [status, hint] of [
      [401, /重新登录/],
      [404, /报名记录找不到/],
      [503, /正在唤醒/],
    ] as const) {
      stubFetch({ ok: false, status })
      const err = await getProgress('jwt-1', 'enr-1').catch((e: unknown) => e)
      expect(err).toBeInstanceOf(ProgressError)
      expect((err as ProgressError).message).toMatch(hint)
      expect((err as ProgressError).status).toBe(status)
    }
  })

  it('载荷缺 lessons 时报格式错，不拿空清单糊弄页面', async () => {
    stubFetch({ ok: true, status: 200, json: async () => ({ enrollmentId: 'enr-1' }) })

    await expect(getProgress('jwt-1', 'enr-1')).rejects.toThrow(/格式不对/)
  })

  it('报名主键：有 id 用 id，老载荷退回 cohortId', () => {
    expect(enrollmentIdOf({ id: 'enr-1', cohortId: 'demo-programming-1', subject: '', username: '', createdAt: '' })).toBe('enr-1')
    expect(enrollmentIdOf({ cohortId: 'demo-programming-1', subject: '', username: '', createdAt: '' })).toBe('demo-programming-1')
  })
})
