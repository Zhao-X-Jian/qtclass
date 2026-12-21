// 报名服务：班级报名与「我报了哪些班」，直连学习云 qtcloud-learn（报名归学习云，不归 provider）。
// 身份走后端：Bearer 由学习云转 qtcloud-auth 核对，本端不解析 token、不猜用户 id——报名人由服务端回填。
import { LEARN_API_BASE_URL } from './content'

/** 报名记录：学习云实体（本仓只用到列表与报名两个服务端返回形状） */
export interface Enrollment {
  /** 学习云报名记录 id（进度接口按它取；老载荷不带时退回 cohortId，见 progress.ts） */
  id?: string
  subject: string
  username: string
  cohortId: string
  createdAt: string
}

/** 学习云载荷可能用的键名：classId / class_id 与 cohortId 同义 */
type RawEnrollment = {
  id?: string | number
  subject?: string
  username?: string
  cohortId?: string
  classId?: string
  class_id?: string
  createdAt?: string
}

/** 学习云回的报名记录 → 本端形状；缺班级 id 视为载荷不对，不静默成空记录 */
function normalizeEnrollment(raw: RawEnrollment): Enrollment {
  const cohortId = raw.cohortId ?? raw.classId ?? raw.class_id
  if (!cohortId) {
    throw new EnrollmentError('报名数据格式不对')
  }
  return {
    id: raw.id === undefined || raw.id === null ? undefined : String(raw.id),
    subject: raw.subject ?? '',
    username: raw.username ?? '',
    cohortId,
    createdAt: raw.createdAt ?? '',
  }
}

/** 报名异常：未登录、班级不可报、网关不可用等；message 直接可展示 */
export class EnrollmentError extends Error {
  constructor(
    message: string,
    readonly status?: number,
  ) {
    super(message)
  }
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
    throw new EnrollmentError(messageOf(resp.status), resp.status)
  }
  return resp.json()
}

function messageOf(status: number): string {
  switch (status) {
    case 401:
      return '登录已失效，请重新登录'
    case 404:
      return '这个班不存在了，刷新页面看看'
    case 409:
      return '这个班当前不接受报名'
    case 502:
    case 503:
    case 504:
      return '身份服务正在唤醒，稍后再试'
    default:
      return '报名没成功，请稍后再试'
  }
}

/** 我的报名列表（判断「已报名」与「我的班」用） */
export async function listEnrollments(token: string): Promise<Enrollment[]> {
  const body = (await request('/enrollments', token)) as { enrollments?: unknown }
  if (!Array.isArray(body.enrollments)) {
    throw new EnrollmentError('报名数据格式不对')
  }
  return (body.enrollments as RawEnrollment[]).map(normalizeEnrollment)
}

/** 报名一个班（报名自己）：POST /classes/{id}/enrollments；重复报名不报错，服务端返回既有记录 */
export async function enrollCohort(token: string, cohortId: string): Promise<Enrollment> {
  const body = (await request(`/classes/${encodeURIComponent(cohortId)}/enrollments`, token, {
    method: 'POST',
    body: JSON.stringify({}),
  })) as { enrollment?: RawEnrollment } & RawEnrollment
  // 学习云既可能回 { enrollment: {...} }，也可能直接回报名记录本身
  const raw = body.enrollment ?? body
  if (!raw || typeof raw !== 'object') {
    throw new EnrollmentError('报名数据格式不对')
  }
  return normalizeEnrollment(raw)
}
