import { describe, it, expect, afterEach } from 'vitest'
import { setContentForTest, resetContentForTest } from '../services/content'
import type { Content } from '../models/content'
import { allLessons } from './lesson'
import type { Lesson } from './lesson'

function lessonOf(name: string, sortOrder?: number): Lesson {
  return {
    id: name,
    name,
    course: 'demo-order',
    status: 'published',
    sortOrder,
    content: { id: name, courseId: 'demo-order', title: name, status: 'published', criteria: [] },
    scenes: [],
    criteria: [],
    steps: [],
  } as unknown as Lesson
}

function install(lessons: Lesson[]): void {
  setContentForTest({
    version: 3,
    courses: [],
    cohorts: [],
    examples: [],
    lessons,
  } as unknown as Content)
}

describe('课时顺序', () => {
  afterEach(resetContentForTest)

  it('按课程阶段下发的 sortOrder 排，不按短名字母序', () => {
    // 短名字母序是 aa-first / zz-last，阶段顺序相反
    install([lessonOf('zz-last', 0), lessonOf('aa-first', 1)])
    expect(allLessons().map((item) => item.name)).toEqual(['zz-last', 'aa-first'])
  })

  it('载荷不带 sortOrder 时退回短名排序，兼容旧载荷', () => {
    install([lessonOf('zz-last'), lessonOf('aa-first')])
    expect(allLessons().map((item) => item.name)).toEqual(['aa-first', 'zz-last'])
  })
})
