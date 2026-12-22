import { describe, it, expect, afterEach, vi } from 'vitest'
import { LEARN_API_BASE_URL } from './content'
import { EnrollmentError, enrollCohort, listEnrollments } from './enrollments'

function stubFetch(response: { ok: boolean; status?: number; json: () => Promise<unknown> }) {
  const mock = vi.fn(async () => response)
  vi.stubGlobal('fetch', mock)
  return mock
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('报名服务（直连学习云）', () => {
  it('报名打学习云班级路径，带上 Bearer', async () => {
    const mock = stubFetch({
      ok: true,
      status: 201,
      json: async () => ({
        enrollment: { id: 'enr-1', cohortId: 'demo-programming-1', subject: 'user-1', username: 'alice', createdAt: '2026-12-08T00:00:00Z' },
        created: true,
      }),
    })

    const row = await enrollCohort('jwt-1', 'demo-programming-1')

    expect(row.cohortId).toBe('demo-programming-1')
    expect(row.id).toBe('enr-1')
    const [url, init] = mock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe(`${LEARN_API_BASE_URL}/classes/demo-programming-1/enrollments`)
    expect(init.method).toBe('POST')
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer jwt-1')
    expect(init.body).toBe(JSON.stringify({}))
  })

  it('重复报名（200 + created:false）照常当成功', async () => {
    stubFetch({
      ok: true,
      status: 200,
      json: async () => ({ enrollment: { cohortId: 'demo-programming-1', createdAt: '2026-12-01T00:00:00Z' }, created: false }),
    })

    await expect(enrollCohort('jwt-1', 'demo-programming-1')).resolves.toMatchObject({ cohortId: 'demo-programming-1' })
  })

  it('列出我的报名：学习云的 class_id 映射成 cohortId', async () => {
    stubFetch({
      ok: true,
      status: 200,
      json: async () => ({
        enrollments: [
          { id: 7, class_id: 'demo-programming-1', subject: 'user-1', username: 'alice', createdAt: '2026-12-01T00:00:00Z' },
        ],
      }),
    })

    const rows = await listEnrollments('jwt-1')
    expect(rows).toHaveLength(1)
    expect(rows[0]).toMatchObject({ id: '7', cohortId: 'demo-programming-1' })
  })

  it('401 提示重新登录，409 提示不可报，502 提示唤醒', async () => {
    for (const [status, hint] of [
      [401, /重新登录/],
      [409, /不接受报名/],
      [502, /正在唤醒/],
    ] as const) {
      stubFetch({ ok: false, status, json: async () => ({}) })
      const err = await enrollCohort('jwt-1', 'demo-programming-1').catch((e: unknown) => e)
      expect(err).toBeInstanceOf(EnrollmentError)
      expect((err as EnrollmentError).message).toMatch(hint)
      expect((err as EnrollmentError).status).toBe(status)
    }
  })

  it('载荷缺班级 id 时报格式错，不静默成功', async () => {
    stubFetch({ ok: true, status: 200, json: async () => ({}) })

    await expect(enrollCohort('jwt-1', 'demo-programming-1')).rejects.toThrow(/格式不对/)
  })

  it('管理员名单（带 counts）按当前登录人 sub 收窄成自己的报名', async () => {
    const mock = vi.fn(async (url: string) => {
      if (String(url).endsWith('/learners')) {
        return {
          ok: true,
          status: 200,
          json: async () => [
            { id: 'lea-1', user_id: 'sub-other' },
            { id: 'lea-2', user_id: 'sub-1' },
          ],
        }
      }
      return {
        ok: true,
        status: 200,
        json: async () => ({
          counts: { 'demo-programming-1': 2 },
          enrollments: [
            { id: 'demo-programming-1:lea-1', class_id: 'demo-programming-1', learner_id: 'lea-1', username: 'other' },
            { id: 'demo-programming-1:lea-2', class_id: 'demo-programming-1', learner_id: 'lea-2', username: 'alice' },
          ],
        }),
      }
    })
    vi.stubGlobal('fetch', mock)

    const rows = await listEnrollments('jwt-1', 'sub-1')
    expect(rows).toHaveLength(1)
    expect(rows[0]).toMatchObject({ id: 'demo-programming-1:lea-2', cohortId: 'demo-programming-1' })
  })

  it('管理员名单但没找到本人学习者：回空，不把全员名单当我的报名', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (String(url).endsWith('/learners')) {
          return { ok: true, status: 200, json: async () => [{ id: 'lea-1', user_id: 'sub-other' }] }
        }
        return {
          ok: true,
          status: 200,
          json: async () => ({
            counts: { 'demo-programming-1': 1 },
            enrollments: [
              { id: 'demo-programming-1:lea-1', class_id: 'demo-programming-1', learner_id: 'lea-1', username: 'other' },
            ],
          }),
        }
      }),
    )

    await expect(listEnrollments('jwt-1', 'sub-1')).resolves.toEqual([])
  })

  it('管理员名单但登录人 sub 未到：先回空，不痏人名单当我的报名', async () => {
    stubFetch({
      ok: true,
      status: 200,
      json: async () => ({
        counts: { 'demo-programming-1': 1 },
        enrollments: [
          { id: 'demo-programming-1:lea-1', class_id: 'demo-programming-1', learner_id: 'lea-1', username: 'other' },
        ],
      }),
    })

    await expect(listEnrollments('jwt-1')).resolves.toEqual([])
  })
})
