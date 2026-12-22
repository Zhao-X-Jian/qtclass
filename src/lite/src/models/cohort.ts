// 班级：学习云实体。
// 由 qtclass-provider 随 /content 下发（来自学习云 Class）；course 复用课程云课程键类型。
// 报名入口只有一条：学习云报名（`POST /classes/{id}/enrollments`），页面不再展示外部 signup 链接。
import type { CourseKey } from 'quanttide-course'
import { currentContent } from '../services/content'

export type CohortStatus = 'recruiting' | 'running' | 'closed'

export interface Cohort {
  id: string
  /** 关联课程键（课程云 Course.name / 课堂课程 slug） */
  course: CourseKey
  name: string
  status: CohortStatus
  start?: string
  quota?: string
  window?: string
  apply?: string
  note?: string
  sections?: { label: string; items: string[] }[]
}

export const COHORT_STATUS_LABEL: Record<CohortStatus, string> = {
  recruiting: '招生中',
  running: '进行中',
  closed: '已结课',
}

export function allCohorts(): Cohort[] {
  return currentContent().cohorts
}

export function cohortsOf(courseSlug: string): Cohort[] {
  return allCohorts().filter((item) => item.course === courseSlug)
}

export function cohortById(id: string): Cohort | undefined {
  return allCohorts().find((item) => item.id === id)
}
