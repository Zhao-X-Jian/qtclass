// 学习页：报名之后的事都在这。
// 一个学员可能同时报了几个班（AI编程 / AI办公 / AI创意 / AI写作 / 生产实习），所以按班逐条列：
// 每个班自己的进度、自己的待续课时、自己的标记动作，不拿「最近一条报名」代表全部。
// 报名名单来自 EnrollmentProvider（学习云 /enrollments）；课时进度走 services/progress.ts，
// 以 SWR 按「登录态 + 报名 id」缓存——换班、退出、换号自然换 key；
// 班级名与课时清单来自 provider 下发的内容快照（models/cohort.ts、models/lesson.ts）。
import { useCallback, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import useSWR from 'swr'
import { useAuth } from 'react-quanttide-auth'
import { useEnrollments } from '../components/enrollmentContext'
import { cohortById, COHORT_STATUS_LABEL } from '../models/cohort'
import { getCourse } from '../models/course'
import { publishedLessonsOf } from '../models/lesson'
import { allTasks, statusLabel, taskStatusOf, TASK_STATUSES, type TaskStatus } from '../models/task'
import {
  enrollmentIdOf,
  getProgress,
  markLesson,
  ProgressError,
  type EnrollmentProgress,
} from '../services/progress'
import type { Enrollment } from '../services/enrollments'
import { coursePath, lessonPath, ROUTE_PATHS, taskItemPath } from '../routes'

/** 我该做的事：还没交完的任务（已交等验收与已通过的都不再列） */
const OPEN_TASK_STATUS: TaskStatus[] = ['todo', 'doing', 'returned']

/** 一个班最多先列几个待续课时：AI编程一期有 16 个课时，全铺出来会把页面撑爆 */
const PENDING_LIMIT = 3

/** 报名顺序：最近报的排前面（老载荷没有 createdAt，退回原序） */
function newestFirst(rows: Enrollment[]): Enrollment[] {
  return [...rows].sort((a, b) => createdAtOf(b) - createdAtOf(a))
}

function createdAtOf(row: Enrollment): number {
  const at = Date.parse(row.createdAt)
  return Number.isNaN(at) ? 0 : at
}

// 一个班一块：课程 / 期次 / 状态 + 进度条 + 待续课时（含标记学完）。
// 每个班各持一份进度缓存与标记状态，班与班之间互不串。
function ClassPlan({ enrollment }: { enrollment: Enrollment }) {
  const { token } = useAuth()
  const id = enrollmentIdOf(enrollment)
  const cohort = cohortById(enrollment.cohortId)
  const course = cohort ? getCourse(cohort.course) : undefined

  const progressKey = token ? `learning:progress:${token}:${id}` : null
  const {
    data: progress,
    error: progressError,
    mutate: putProgress,
  } = useSWR<EnrollmentProgress>(
    progressKey,
    () => getProgress(token as string, id),
    { revalidateOnFocus: false, shouldRetryOnError: false },
  )

  const [marking, setMarking] = useState<string | null>(null)
  const [markError, setMarkError] = useState<string | null>(null)

  const doneLessons = useMemo(() => progress?.lessons ?? [], [progress])
  // 只认本期课时清单里的完成项：服务端多记的课时不会把「还剩」算成负数
  const lessons = cohort ? publishedLessonsOf(cohort.course) : []
  const doneInCourse = lessons.filter((lesson) => doneLessons.includes(lesson.name))
  const pendingLessons = lessons.filter((lesson) => !doneLessons.includes(lesson.name))
  const shownLessons = pendingLessons.slice(0, PENDING_LIMIT)
  const hiddenCount = pendingLessons.length - shownLessons.length

  const markDone = useCallback(
    async (lessonSlug: string) => {
      if (!token) return
      const before: EnrollmentProgress = { enrollmentId: id, lessons: doneLessons }
      const after: EnrollmentProgress = { enrollmentId: id, lessons: [...doneLessons, lessonSlug] }

      setMarking(lessonSlug)
      setMarkError(null)
      // 先把课时移出待续清单：慢网下也要立刻看见反馈；失败再滚回服务端已知进度
      void putProgress(after, { revalidate: false })
      try {
        const updated = await markLesson(token, id, lessonSlug, 'done')
        // 服务端回进度就以服务端为准；只回空正文时保留本地这条，下次刷新自然校正
        if (updated) void putProgress(updated, { revalidate: false })
      } catch (err) {
        void putProgress(before, { revalidate: false })
        setMarkError(err instanceof ProgressError ? err.message : '进度没更新成功，请稍后再试')
      } finally {
        setMarking(null)
      }
    },
    [token, id, doneLessons, putProgress],
  )

  return (
    <li className="learningCohortItem learningCohortPlan">
      <div className="learningCohortHead">
        <span className="learningCohortText">
          <strong>{course?.name ?? (cohort ? cohort.course : '课程信息还没下发')}</strong>
          <small>{cohort?.name ?? enrollment.cohortId}</small>
        </span>
        {cohort && (
          <span className={`cohortBadge ${cohort.status}`}>{COHORT_STATUS_LABEL[cohort.status]}</span>
        )}
      </div>

      <p className="learningSummary">
        已完成 {doneInCourse.length} 个课时，还剩 {pendingLessons.length} 个
      </p>
      {lessons.length > 0 && (
        <div
          className="learningProgress"
          role="progressbar"
          aria-label={`${course?.name ?? '本期'}课时进度`}
          aria-valuemin={0}
          aria-valuemax={lessons.length}
          aria-valuenow={doneInCourse.length}
        >
          <span
            className="learningProgressFill"
            style={{ width: `${Math.round((doneInCourse.length / lessons.length) * 100)}%` }}
          />
        </div>
      )}

      {/* 进度读不到不挡页面：按「全未学」显示，并说明这不是真实进度 */}
      {progressError && <p className="learningEmpty">进度暂时读不到，先按未学显示</p>}
      {markError && <p className="liteError">{markError}</p>}

      {lessons.length === 0 ? (
        <p className="learningEmpty">这一期的课时还没上架</p>
      ) : pendingLessons.length === 0 ? (
        <p className="learningEmpty">
          这一期的课时都学完了，去 <Link to={ROUTE_PATHS.practice}>实践页</Link> 接个任务
        </p>
      ) : (
        <>
          <ul className="learningLessonList">
            {shownLessons.map((lesson) => (
              <li key={lesson.name} className="learningLessonItem">
                <Link to={lessonPath(lesson.name)} className="learningLessonLink">
                  {lesson.content.title}
                </Link>
                <button
                  type="button"
                  className="learningLessonButton"
                  disabled={marking === lesson.name}
                  onClick={() => void markDone(lesson.name)}
                >
                  {marking === lesson.name ? '标记中…' : '标记学完'}
                </button>
              </li>
            ))}
          </ul>
          {hiddenCount > 0 && course && (
            <p className="learningMore">
              还有 {hiddenCount} 个待上，去{' '}
              <Link to={coursePath(course.slug)}>{course.name}课程主页</Link> 看全部
            </p>
          )}
        </>
      )}
    </li>
  )
}

function Learning() {
  const { token } = useAuth()
  // 名单与报名动作同源（EnrollmentProvider）：报名在课程详情写进名单，这里立刻接得住
  const { rows } = useEnrollments()
  const enrollments = useMemo(() => newestFirst(rows), [rows])

  // 任务进展：未交完的排在前面（待做 → 进行 → 退回），同类按任务短名稳定排序
  const tasks = allTasks()
  const openTasks = tasks
    .filter((task) => OPEN_TASK_STATUS.includes(taskStatusOf(task.slug)))
    .sort(
      (a, b) =>
        OPEN_TASK_STATUS.indexOf(taskStatusOf(a.slug)) - OPEN_TASK_STATUS.indexOf(taskStatusOf(b.slug)) ||
        a.slug.localeCompare(b.slug),
    )
  const statusSummary = TASK_STATUSES.map((status) => ({
    label: status.label,
    count: tasks.filter((task) => taskStatusOf(task.slug) === status.key).length,
  }))
    .filter((entry) => entry.count > 0)
    .map((entry) => `${entry.label} ${entry.count}`)
    .join(' · ')

  return (
    <main>
      <section className="courseSection" aria-labelledby="learning-title">
        <div className="sectionHead">
          <div>
            <p>Learning</p>
            <h2 id="learning-title">学习</h2>
          </div>
          <Link to={ROUTE_PATHS.classroom} className="sectionAction">
            去课程页
          </Link>
        </div>

        {/* 我的班：一个班一块，各自的进度与待续课时 */}
        <h2 className="trackHead">我的班</h2>
        {enrollments.length === 0 ? (
          <p className="learningEmpty">
            {token ? (
              <>
                还没报名，去 <Link to={ROUTE_PATHS.classroom}>课程页</Link> 选一期
              </>
            ) : (
              <>
                登录后这里列出你报的班，去 <Link to={ROUTE_PATHS.mine}>我的</Link> 登录
              </>
            )}
          </p>
        ) : (
          <ul className="learningCohortList">
            {enrollments.map((row) => (
              <ClassPlan key={enrollmentIdOf(row)} enrollment={row} />
            ))}
          </ul>
        )}

        {/* 我该做的事 */}
        <h2 className="trackHead">我该做的事</h2>
        {statusSummary && <p className="learningSummary">{statusSummary}</p>}
        {openTasks.length === 0 ? (
          <p className="learningEmpty">
            任务都交完了，等验收结果；想找新任务去 <Link to={ROUTE_PATHS.practice}>实践页</Link>
          </p>
        ) : (
          <div className="learnGrid">
            {openTasks.map((task) => (
              <Link
                key={task.slug}
                to={taskItemPath(task.slug)}
                className="learnCard"
                aria-label={`${task.title} 任务详情`}
              >
                <div className="courseTop">
                  <h3>{task.title}</h3>
                  <span className={`taskStatus ${taskStatusOf(task.slug)}`}>
                    {statusLabel(taskStatusOf(task.slug))}
                  </span>
                </div>
                <p className="summary">{task.description}</p>
                <span className="courseHomeLink" aria-hidden="true">
                  任务详情 ›
                </span>
              </Link>
            ))}
          </div>
        )}
      </section>
    </main>
  )
}

export default Learning
