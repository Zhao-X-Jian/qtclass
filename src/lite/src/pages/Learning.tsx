// 学习页：报名之后的事都在这——我的班、待续的课时、我该做的事。
// 报名与课时进度直连学习云（services/enrollments.ts、services/progress.ts）；
// 班级名与课时清单来自 provider 下发的内容快照（models/cohort.ts、models/lesson.ts）；
// 「我该做的事」只做任务进展摘要，任务货架与详情仍在实践页。
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import { useEnrollments } from '../components/enrollmentContext'
import { cohortById, COHORT_STATUS_LABEL } from '../models/cohort'
import { getCourse } from '../models/course'
import { publishedLessonsOf } from '../models/lesson'
import { allTasks, statusLabel, taskStatusOf, TASK_STATUSES, type TaskStatus } from '../models/task'
import { enrollmentIdOf, getProgress, markLesson, ProgressError, type EnrollmentProgress } from '../services/progress'
import { lessonPath, ROUTE_PATHS, taskItemPath } from '../routes'

/** 我该做的事：还没交完的任务（已交等验收与已通过的都不再列） */
const OPEN_TASK_STATUS: TaskStatus[] = ['todo', 'doing', 'returned']

function Learning() {
  const { token } = useAuth()
  // 名单与报名动作同源（EnrollmentProvider）：报名在课程详情写进名单，这里立刻接得住
  const { rows } = useEnrollments()
  // 当前班：学习云按报名先后返回，取最近报的那一期
  const current = rows[0]
  const currentId = current ? enrollmentIdOf(current) : undefined
  const currentCohort = current ? cohortById(current.cohortId) : undefined
  const currentCourse = currentCohort ? getCourse(currentCohort.course) : undefined

  // 进度与它属于哪条报名一起存：换班、退出时旧进度自动作废，不在 effect 里清状态
  const [snapshot, setSnapshot] = useState<{
    key: string | null
    progress: EnrollmentProgress | null
    hint: string | null
  }>({ key: null, progress: null, hint: null })
  const [marking, setMarking] = useState<string | null>(null)
  const [markError, setMarkError] = useState<string | null>(null)

  // 进度随登录态与当前班刷新；读不到不挡页面，按「全未学」显示并给一句提示
  useEffect(() => {
    if (!token || !currentId) return
    let alive = true
    void getProgress(token, currentId).then(
      (value) => {
        if (alive) setSnapshot({ key: currentId, progress: value, hint: null })
      },
      () => {
        if (alive) setSnapshot({ key: currentId, progress: null, hint: '进度暂时读不到，先按未学显示' })
      },
    )
    return () => {
      alive = false
    }
  }, [token, currentId])

  const progress = snapshot.key === currentId ? snapshot.progress : null
  const progressHint = snapshot.key === currentId ? snapshot.hint : null

  const doneLessons = progress?.lessons ?? []
  const pendingLessons = (currentCohort ? publishedLessonsOf(currentCohort.course) : []).filter(
    (lesson) => !doneLessons.includes(lesson.name),
  )

  const markDone = async (lessonSlug: string) => {
    if (!token || !currentId) return
    setMarking(lessonSlug)
    setMarkError(null)
    try {
      const updated = await markLesson(token, currentId, lessonSlug, 'done')
      // 服务端回进度就用服务端的；只回空正文时在本地补上这条，刷新后被服务端校正
      setSnapshot({
        key: currentId,
        progress: updated ?? { enrollmentId: currentId, lessons: [...doneLessons, lessonSlug] },
        hint: null,
      })
    } catch (err) {
      setMarkError(err instanceof ProgressError ? err.message : '进度没更新成功，请稍后再试')
    } finally {
      setMarking(null)
    }
  }

  const tasks = [...allTasks()].sort((a, b) => a.slug.localeCompare(b.slug))
  const openTasks = tasks.filter((task) => OPEN_TASK_STATUS.includes(taskStatusOf(task.slug)))
  const statusSummary = TASK_STATUSES.map(
    (status) => `${status.label} ${tasks.filter((task) => taskStatusOf(task.slug) === status.key).length}`,
  ).join(' · ')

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

        {/* 我的班 */}
        <h2 className="trackHead">我的班</h2>
        {rows.length === 0 ? (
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
            {rows.map((row) => {
              const cohort = cohortById(row.cohortId)
              const course = cohort ? getCourse(cohort.course) : undefined
              return (
                <li key={enrollmentIdOf(row)} className="learningCohortItem">
                  <span className="learningCohortText">
                    <strong>{cohort?.name ?? row.cohortId}</strong>
                    <small>{course?.name ?? (cohort ? cohort.course : '课程信息还没下发')}</small>
                  </span>
                  {cohort && (
                    <span className={`cohortBadge ${cohort.status}`}>
                      {COHORT_STATUS_LABEL[cohort.status]}
                    </span>
                  )}
                </li>
              )
            })}
          </ul>
        )}

        {/* 待续的课时 */}
        <h2 className="trackHead">待续的课时</h2>
        {!current ? (
          <p className="learningEmpty">报名后这里列出待上的课时</p>
        ) : (
          <>
            <p className="learningSummary">
              {currentCourse?.name ?? current.cohortId} 这一期：已完成 {doneLessons.length} 个课时，还剩{' '}
              {pendingLessons.length} 个
            </p>
            {progressHint && <p className="learningEmpty">{progressHint}</p>}
            {markError && <p className="liteError">{markError}</p>}
            {pendingLessons.length === 0 ? (
              <p className="learningEmpty">
                这一期的课时都学完了，去 <Link to={ROUTE_PATHS.practice}>实践页</Link> 接个任务
              </p>
            ) : (
              <ul className="learningLessonList">
                {pendingLessons.map((lesson) => (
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
            )}
          </>
        )}

        {/* 我该做的事 */}
        <h2 className="trackHead">我该做的事</h2>
        <p className="learningSummary">{statusSummary}</p>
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
