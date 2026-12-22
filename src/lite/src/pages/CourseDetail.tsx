import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import LoginDialog from '../components/LoginDialog'
import { getCourse } from '../models/course'
import { publishedLessonsOf, type Lesson } from '../models/lesson'
import { cohortsOf, COHORT_STATUS_LABEL } from '../models/cohort'
import { examplesOf } from '../models/example'
import { EnrollmentError } from '../services/enrollments'
import { useEnrollments } from '../components/enrollmentContext'
import { lessonPath, ROUTE_PATHS } from '../routes'

// 课程主页：简介 + 课时列表 + 班级信息（招生中的班可报名）。压入页，隐藏页签
function CourseDetail() {
  const { slug } = useParams()
  const { token } = useAuth()
  const [loginOpen, setLoginOpen] = useState(false)
  // 已报名名单住在 EnrollmentProvider（与课堂卡、我的页同一份），本页只管报名动作与提示
  const { ids: enrolled, enroll: enrollIn } = useEnrollments()
  const [enrolling, setEnrolling] = useState<string | null>(null)
  const [enrollError, setEnrollError] = useState<string | null>(null)

  const enroll = async (cohortId: string) => {
    if (!token) {
      setLoginOpen(true)
      return
    }
    setEnrolling(cohortId)
    setEnrollError(null)
    try {
      await enrollIn(cohortId)
    } catch (err) {
      setEnrollError(err instanceof EnrollmentError ? err.message : '报名没成功，请稍后再试')
    } finally {
      setEnrolling(null)
    }
  }

  const course = slug ? getCourse(slug) : undefined

  if (!course) {
    return (
      <main>
        <div className="liteNotFound">
          <h2>课程未找到</h2>
          <Link to={ROUTE_PATHS.classroom} className="liteLink">
            返回课堂
          </Link>
        </div>
      </main>
    )
  }

  // 课时按阶段分组：连续同一阶段归一组，不分阶段的课时单独成行不带头
  const lessonGroups: { phase?: string; items: Lesson[] }[] = []
  for (const lesson of publishedLessonsOf(course.slug)) {
    const last = lessonGroups[lessonGroups.length - 1]
    if (last && last.phase === lesson.phase) last.items.push(lesson)
    else lessonGroups.push({ phase: lesson.phase, items: [lesson] })
  }
  const cohorts = cohortsOf(course.slug)
  const examples = examplesOf(course.slug)

  return (
    <main>
      <header className="lessonHero">
        <span className="lessonKicker">
          {course.track} · {course.level}
        </span>
        <h1>{course.name}</h1>
        <p>{course.description}</p>
      </header>

      <article className="taskBody">
        {lessonGroups.length > 0 && (
          <section className="lessonList" aria-label="课时">
            <p className="lessonListTitle">课时</p>
            {lessonGroups.map((group) => (
              <div key={group.phase ?? 'none'} className="lessonGroup">
                {group.phase && <p className="lessonPhase">{group.phase}</p>}
                {group.items.map((lesson) => (
                  <Link key={lesson.name} to={lessonPath(lesson.name)} className="lessonLink">
                    <span>{lesson.content.title}</span>
                    <span aria-hidden="true">›</span>
                  </Link>
                ))}
              </div>
            ))}
          </section>
        )}

        {cohorts.length > 0 && (
          <section className="cohortList" aria-label="班级">
            <p className="lessonListTitle">班级</p>
            {enrollError && <p className="liteError">{enrollError}</p>}
            {cohorts.map((cohort) => (
              <div key={cohort.id} className="cohortRow">
                <div className="cohortTop">
                  <h2>{cohort.name}</h2>
                  <span className={`cohortStatus ${cohort.status}`}>
                    {COHORT_STATUS_LABEL[cohort.status]}
                  </span>
                </div>
                {cohort.start && (
                  <p className="cohortField">
                    <span className="cohortFieldLabel">开班</span>
                    {cohort.start}
                  </p>
                )}
                {cohort.quota && (
                  <p className="cohortField">
                    <span className="cohortFieldLabel">限额</span>
                    {cohort.quota}
                  </p>
                )}
                {cohort.window && (
                  <p className="cohortField">
                    <span className="cohortFieldLabel">报名窗口</span>
                    {cohort.window}
                  </p>
                )}
                {cohort.status === 'recruiting' &&
                  (enrolled.includes(cohort.id) ? (
                    <p className="cohortEnrolled">已报名</p>
                  ) : (
                    <button
                      type="button"
                      className="cohortEnrollButton"
                      disabled={enrolling === cohort.id}
                      onClick={() => void enroll(cohort.id)}
                    >
                      {enrolling === cohort.id ? '报名中…' : token ? '报名这个班' : '登录后报名'}
                    </button>
                  ))}
                {cohort.note && <p className="cohortMeta">{cohort.note}</p>}
                {cohort.sections?.map((section) => (
                  <div key={section.label} className="cohortSection">
                    <p className="cohortSectionLabel">{section.label}</p>
                    <ul className="cohortSectionList">
                      {section.items.map((item) => (
                        <li key={item}>{item}</li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
            ))}
          </section>
        )}

        {examples.length > 0 && (
          <section className="exampleList" aria-label="示例">
            <p className="lessonListTitle">示例</p>
            {examples.map((example) => (
              <a
                key={example.url}
                className="exampleLink"
                href={example.url}
                target="_blank"
                rel="noreferrer"
              >
                <span className="exampleText">
                  <span className="exampleTitle">{example.title}</span>
                  <span className="exampleNote">{example.note}</span>
                </span>
                <span className="exampleAction">{example.action} ›</span>
              </a>
            ))}
          </section>
        )}
      </article>

      {loginOpen && <LoginDialog onClose={() => setLoginOpen(false)} />}
    </main>
  )
}

export default CourseDetail
