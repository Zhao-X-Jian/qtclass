// 测试夹具：合成假数据，字段形状照 /content 契约（version 3）；班级与任务进度属学习云数据。
// 内容实体与展示投影在 tests/fixtures/sample-content/cloud/（课程云导出），班级在 learn/（学习云导出），
// 本地众包夹具在 crowd/；示例与 Lite 合成载荷在本目录 fixtures/。
import courses from './fixtures/lite-courses.json'
import cohorts from '../../../../tests/fixtures/sample-content/learn/classes.json'
import examples from './fixtures/examples.json'
import lessons from './fixtures/lessons.json'
import rawTasks from '../../../../tests/fixtures/sample-content/crowd/tasks.json'
import { setContentForTest } from '../services/content'
import type { Content } from '../services/content'
import type { Course } from '../models/course'
import type { Cohort } from '../models/cohort'
import type { Example } from '../models/example'
import type { Lesson } from '../models/lesson'
import type { Task, TaskStatus } from '../models/task'

type RawTask = Task & { status: TaskStatus }

function toTask(raw: RawTask): Task {
  const task: RawTask = { ...raw }
  delete (task as Partial<RawTask>).status
  return task
}

export const testContent: Content = {
  version: 3,
  courses: courses as unknown as Course[],
  cohorts: cohorts as unknown as Cohort[],
  examples: examples as unknown as Example[],
  lessons: lessons as unknown as Lesson[],
  tasks: (rawTasks as unknown as RawTask[]).map(toTask),
  taskProgress: (rawTasks as unknown as RawTask[]).map((task) => ({
    taskSlug: task.slug,
    status: task.status,
  })),
}

/** 装载夹具内容（每个用例渲染前调用） */
export function installContent(): void {
  setContentForTest(testContent)
}
