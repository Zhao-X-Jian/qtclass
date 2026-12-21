// 示例：课程详情页展示投影，随课程云 Course 实体维护。
// course 复用课程云课程键类型。
import type { CourseKey } from 'quanttide-course'
import { currentContent } from '../services/content'

export interface Example {
  course: CourseKey
  title: string
  action: string
  url: string
  note: string
}

export function examplesOf(course: string): Example[] {
  return currentContent().examples.filter((example) => example.course === course)
}
