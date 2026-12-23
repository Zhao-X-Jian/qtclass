// 课时进度服务：报名之后的「学过哪些课时」归学习云，直连 qtcloud-learn。
// 契约：GET /enrollments/{id}/progress 回 { enrollmentId, lessons[] }；
// POST 同路径带 { lessonSlug, status: 'done' | 'undo' } 标记学完或撤销。
// 本端只做请求与错误映射，已完成清单的事实源在服务端。
import { LEARN_API_BASE_URL } from './content'
import type { Enrollment } from './enrollments'

/** 标记动作：done = 学完，undo = 撤销完成 */
export type LessonProgressStatus = 'done' | 'undo'

/** 一个报名的课时进度：enrollmentId + 已完成的课时短名 */
export interface EnrollmentProgress {
  enrollmentId: string
  lessons: string[]
}

/** 进度异常：未登录、报名不存在、网关不可用等；message 直接可展示 */
export class ProgressError extends Error {
  constructor(
    message: string,
    readonly status?: number,
  ) {
    super(message)
  }
}

/** 报名记录的学习云主键：载荷带 id 时用它，老载荷只带班级 id 时按班取 */
export function enrollmentIdOf(row: Enrollment): string {
  return row.id ?? row.cohortId
}

async function request(path: string, token: string, init?: RequestInit): Promise<unknown> {
  const resp = await fetch(`${LEARN_API_BASE_URL}${path}`, {
    ...init,
    headers: {
      ...(init?.headers ?? {}),
      Authorization: `Bearer ${token}`,
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
    },
  })
  if (!resp.ok) {
    throw new ProgressError(messageOf(resp.status), resp.status)
  }
  try {
    return await resp.json()
  } catch {
    // 写明「撤销」这类无正文的成功响应不当作失败
    return {}
  }
}

function messageOf(status: number): string {
  switch (status) {
    case 401:
      return '登录已失效，请重新登录'
    case 404:
      return '这条报名记录找不到了，刷新页面看看'
    case 409:
      return '这个课时状态已经变了，刷新后再试'
    case 502:
    case 503:
    case 504:
      return '学习云正在唤醒，稍后再试'
    default:
      return '进度没更新成功，请稍后再试'
  }
}

/** 读某个报名已完成的课时；载荷缺 lessons 视为格式不对，不静默成「全未学」 */
export async function getProgress(token: string, enrollmentId: string): Promise<EnrollmentProgress> {
  const body = (await request(`/enrollments/${encodeURIComponent(enrollmentId)}/progress`, token)) as {
    enrollmentId?: unknown
    lessons?: unknown
  }
  if (!Array.isArray(body.lessons)) {
    throw new ProgressError('进度数据格式不对')
  }
  return {
    enrollmentId: typeof body.enrollmentId === 'string' ? body.enrollmentId : enrollmentId,
    lessons: body.lessons.map(String),
  }
}

/** 标记课时学完 / 撤销完成；服务端回进度载荷时顺带带回最新已完成清单 */
export async function markLesson(
  token: string,
  enrollmentId: string,
  lessonSlug: string,
  status: LessonProgressStatus,
): Promise<EnrollmentProgress | null> {
  // 同班标记串行期间必须有退出路径；超时不代表服务端一定未写入，提示刷新确认。
  const controller = new AbortController()
  const timeout = window.setTimeout(() => controller.abort(), 20_000)
  try {
    const body = (await request(`/enrollments/${encodeURIComponent(enrollmentId)}/progress`, token, {
      method: 'POST',
      body: JSON.stringify({ lessonSlug, status }),
      signal: controller.signal,
    })) as { enrollmentId?: unknown; lessons?: unknown }
    if (controller.signal.aborted) throw new ProgressError('进度更新超时，请刷新确认后再试')
    if (!Array.isArray(body.lessons)) {
      return null
    }
    return {
      enrollmentId: typeof body.enrollmentId === 'string' ? body.enrollmentId : enrollmentId,
      lessons: body.lessons.map(String),
    }
  } catch (error) {
    if (controller.signal.aborted) throw new ProgressError('进度更新超时，请刷新确认后再试')
    throw error
  } finally {
    window.clearTimeout(timeout)
  }
}
