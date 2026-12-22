// 课堂内容载荷的运行时校验（应用侧契约）。
// 校验深度：顶层对象、版本、四类集合存在性，以及每类元素的必填字段、字段类型、
// 枚举值、嵌套对象与数组结构；课时内容按课程云 LessonContent / Scene / Criterion 校验。
import { LEVELS } from 'quanttide-course'
import {
  ContentError,
  SUPPORTED_CONTENT_VERSION,
  type Content,
} from '../models/content'

type Obj = Record<string, unknown>

function fail(message: string): never {
  throw new ContentError(message, undefined, 'parse')
}

function isObj(value: unknown): value is Obj {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function expectObj(value: unknown, path: string): Obj {
  if (!isObj(value)) fail(`内容载荷字段不合法：${path} 应为对象`)
  return value
}

function expectString(obj: Obj, key: string, path: string): string {
  const value = obj[key]
  if (typeof value !== 'string') fail(`内容载荷字段不合法：${path}.${key} 应为字符串`)
  return value
}

function optionalString(obj: Obj, key: string, path: string): void {
  if (obj[key] !== undefined && typeof obj[key] !== 'string') {
    fail(`内容载荷字段不合法：${path}.${key} 应为字符串`)
  }
}

function expectBoolean(obj: Obj, key: string, path: string): void {
  if (typeof obj[key] !== 'boolean') fail(`内容载荷字段不合法：${path}.${key} 应为布尔值`)
}

function expectNumber(obj: Obj, key: string, path: string): void {
  if (typeof obj[key] !== 'number') fail(`内容载荷字段不合法：${path}.${key} 应为数字`)
}

function optionalNumber(obj: Obj, key: string, path: string): void {
  if (obj[key] !== undefined && typeof obj[key] !== 'number') {
    fail(`内容载荷字段不合法：${path}.${key} 应为数字`)
  }
}

function expectArray(value: unknown, path: string): unknown[] {
  if (!Array.isArray(value)) fail(`内容载荷字段不合法：${path} 应为数组`)
  return value
}

function expectStringArray(obj: Obj, key: string, path: string): void {
  const items = expectArray(obj[key], `${path}.${key}`)
  for (let i = 0; i < items.length; i++) {
    if (typeof items[i] !== 'string') {
      fail(`内容载荷字段不合法：${path}.${key}[${i}] 应为字符串`)
    }
  }
}

function expectEnum<T extends string>(
  obj: Obj,
  key: string,
  allowed: readonly T[],
  path: string,
): T {
  const value = expectString(obj, key, path)
  if (!allowed.includes(value as T)) {
    fail(`内容载荷字段不合法：${path}.${key} 取值不支持（${value}）`)
  }
  return value as T
}

const COHORT_STATUSES = ['recruiting', 'running', 'closed'] as const
const LESSON_STATUSES = ['draft', 'published'] as const
const DIFFICULTIES = ['入门', '进阶', '实训'] as const

function validateCourse(raw: unknown, path: string): void {
  const course = expectObj(raw, path)
  expectString(course, 'id', path)
  optionalString(course, 'sourceCourseId', path)
  expectString(course, 'name', path)
  expectString(course, 'slug', path)
  expectEnum(course, 'track', LEVELS, path)
  expectEnum(course, 'level', DIFFICULTIES, path)
  expectString(course, 'audience', path)
  expectString(course, 'description', path)
  expectStringArray(course, 'modules', path)
  expectBoolean(course, 'online', path)
}

function validateCohort(raw: unknown, path: string): void {
  const cohort = expectObj(raw, path)
  expectString(cohort, 'id', path)
  expectString(cohort, 'course', path)
  expectString(cohort, 'name', path)
  expectEnum(cohort, 'status', COHORT_STATUSES, path)
  for (const key of ['start', 'quota', 'window', 'apply', 'note']) {
    optionalString(cohort, key, path)
  }
  if (cohort.signup !== undefined) {
    const signup = expectObj(cohort.signup, `${path}.signup`)
    expectString(signup, 'label', `${path}.signup`)
    expectString(signup, 'href', `${path}.signup`)
  }
  if (cohort.sections !== undefined) {
    const sections = expectArray(cohort.sections, `${path}.sections`)
    sections.forEach((rawSection, i) => {
      const sectionPath = `${path}.sections[${i}]`
      const section = expectObj(rawSection, sectionPath)
      expectString(section, 'label', sectionPath)
      expectStringArray(section, 'items', sectionPath)
    })
  }
}

function validateExample(raw: unknown, path: string): void {
  const example = expectObj(raw, path)
  for (const key of ['course', 'title', 'action', 'url', 'note']) {
    expectString(example, key, path)
  }
}

function validateBlock(raw: unknown, path: string): void {
  const block = expectObj(raw, path)
  const kind = expectString(block, 'kind', path)
  switch (kind) {
    case 'note': {
      expectString(block, 'label', path)
      expectStringArray(block, 'lines', path)
      return
    }
    case 'copy': {
      expectString(block, 'label', path)
      expectString(block, 'text', path)
      return
    }
    case 'code': {
      optionalString(block, 'label', path)
      const lines = expectArray(block.lines, `${path}.lines`)
      lines.forEach((rawLine, i) => {
        const linePath = `${path}.lines[${i}]`
        const line = expectObj(rawLine, linePath)
        expectString(line, 'text', linePath)
        if (line.tone !== undefined && line.tone !== 'run' && line.tone !== 'ok') {
          fail(`内容载荷字段不合法：${linePath}.tone 取值不支持（${String(line.tone)}）`)
        }
      })
      return
    }
    case 'link': {
      expectString(block, 'label', path)
      expectString(block, 'url', path)
      optionalString(block, 'tip', path)
      return
    }
    case 'image': {
      expectString(block, 'label', path)
      expectString(block, 'src', path)
      expectString(block, 'alt', path)
      optionalString(block, 'tip', path)
      return
    }
    default:
      fail(`内容载荷字段不合法：${path}.kind 不支持（${kind}）`)
  }
}

function validateLessonContent(raw: unknown, path: string): void {
  const content = expectObj(raw, path)
  expectString(content, 'id', path)
  expectString(content, 'courseId', path)
  expectString(content, 'title', path)
  for (const key of ['description', 'status', 'method', 'onFail']) {
    optionalString(content, key, path)
  }
  optionalNumber(content, 'sortOrder', path)
  if (content.criteria !== undefined) {
    expectStringArray(content, 'criteria', path)
  }
}

function validateStep(raw: unknown, path: string): void {
  const step = expectObj(raw, path)
  expectNumber(step, 'order', path)
  expectString(step, 'content', path)
}

function validateFallback(raw: unknown, path: string): void {
  const fallback = expectObj(raw, path)
  expectString(fallback, 'title', path)
  expectString(fallback, 'description', path)
}

function validateChoice(raw: unknown, path: string): void {
  const choice = expectObj(raw, path)
  expectString(choice, 'label', path)
  expectString(choice, 'targetSceneId', path)
}

function validateScene(raw: unknown, path: string): void {
  const scene = expectObj(raw, path)
  expectString(scene, 'id', path)
  expectString(scene, 'lessonId', path)
  optionalString(scene, 'title', path)
  expectString(scene, 'slug', path)
  for (const key of ['videoUrl', 'body', 'verifyTip']) {
    optionalString(scene, key, path)
  }
  if (scene.steps !== undefined) {
    expectArray(scene.steps, `${path}.steps`).forEach((item, i) =>
      validateStep(item, `${path}.steps[${i}]`),
    )
  }
  if (scene.fallback !== undefined) {
    validateFallback(scene.fallback, `${path}.fallback`)
  }
  expectArray(scene.choices, `${path}.choices`).forEach((item, i) =>
    validateChoice(item, `${path}.choices[${i}]`),
  )
  optionalNumber(scene, 'sortOrder', path)
  if (scene.criteria !== undefined) {
    expectStringArray(scene, 'criteria', path)
  }
}

function validateCriterion(raw: unknown, path: string): void {
  const criterion = expectObj(raw, path)
  expectString(criterion, 'id', path)
  expectString(criterion, 'lessonId', path)
  optionalString(criterion, 'sceneId', path)
  expectString(criterion, 'title', path)
  expectString(criterion, 'description', path)
}

function validateLesson(raw: unknown, path: string): void {
  const lesson = expectObj(raw, path)
  expectString(lesson, 'id', path)
  optionalString(lesson, 'sourceLessonId', path)
  expectString(lesson, 'name', path)
  expectString(lesson, 'course', path)
  expectEnum(lesson, 'status', LESSON_STATUSES, path)
  for (const key of ['kicker', 'phase', 'lede', 'tip', 'foot']) {
    optionalString(lesson, key, path)
  }
  optionalNumber(lesson, 'sortOrder', path)
  validateLessonContent(lesson.content, `${path}.content`)
  expectArray(lesson.scenes, `${path}.scenes`).forEach((item, i) =>
    validateScene(item, `${path}.scenes[${i}]`),
  )
  expectArray(lesson.criteria, `${path}.criteria`).forEach((item, i) =>
    validateCriterion(item, `${path}.criteria[${i}]`),
  )
  const steps = expectArray(lesson.steps, `${path}.steps`)
  steps.forEach((rawStep, i) => {
    const stepPath = `${path}.steps[${i}]`
    const step = expectObj(rawStep, stepPath)
    expectNumber(step, 'num', stepPath)
    expectString(step, 'title', stepPath)
    expectString(step, 'do', stepPath)
    const blocks = expectArray(step.blocks, `${stepPath}.blocks`)
    blocks.forEach((block, j) => validateBlock(block, `${stepPath}.blocks[${j}]`))
  })
}

/** 解析课堂内容载荷：版本不认识、集合缺失或元素不合契约就抛 ContentError(kind=parse) */
export function parseContent(body: unknown): Content {
  if (!isObj(body)) {
    fail('内容载荷不是对象')
  }
  if (typeof body.version !== 'number') {
    fail('内容载荷缺 version')
  }
  if (body.version !== SUPPORTED_CONTENT_VERSION) {
    fail(`内容版本 ${body.version} 与本端不兼容（本端支持 ${SUPPORTED_CONTENT_VERSION}）`)
  }
  for (const key of ['courses', 'cohorts', 'examples', 'lessons'] as const) {
    if (!Array.isArray(body[key])) {
      fail(`内容载荷缺 ${key}`)
    }
  }
  expectArray(body.courses, 'courses').forEach((item, i) => validateCourse(item, `courses[${i}]`))
  expectArray(body.cohorts, 'cohorts').forEach((item, i) => validateCohort(item, `cohorts[${i}]`))
  expectArray(body.examples, 'examples').forEach((item, i) =>
    validateExample(item, `examples[${i}]`),
  )
  expectArray(body.lessons, 'lessons').forEach((item, i) => validateLesson(item, `lessons[${i}]`))
  return body as unknown as Content
}
