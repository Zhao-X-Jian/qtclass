// 报名状态的单一落点：登录后问一次学习云「我报了哪些班」，报名成功即时并入。
// 课程详情、学习页、「我的」页共用同一份名单——报名写进去，页面就得接得住
// （12-08 实测反馈「点完报名其他页面没看到变化」的正面修复）。
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useAuth } from 'react-quanttide-auth'
import { EnrollmentContext, type EnrollmentContextValue } from './enrollmentContext'
import { EnrollmentError, enrollCohort, listEnrollments, type Enrollment } from '../services/enrollments'

export function EnrollmentProvider({ children }: { children: ReactNode }) {
  const { token, info } = useAuth()
  const sub = info?.sub
  // 名单与它属于哪个登录态一起存：换号 / 退出时旧名单自动作废，不用在 effect 里清状态
  const [roster, setRoster] = useState<{ token: string | null; rows: Enrollment[] }>({
    token: null,
    rows: [],
  })

  // 名单随登录态刷新：登录、退出、换号都重新问一次学习云，不在本地记「已报名」。
  // 等身份信息到齐（sub）再拉：管理员名单要靠 sub 收窄成自己的报名，
  // 也避开「先拉一次无 sub 的空名单把刚报的名冲掉」的竞态。
  useEffect(() => {
    if (!token || !sub) return
    let alive = true
    void listEnrollments(token, sub).then(
      (rows) => {
        if (!alive) return
        setRoster((prev) => {
          // 列表请求在途时点过报名：本地已并入的那条不能被旧列表冲掉
          if (prev.token !== token) return { token, rows }
          const extra = prev.rows.filter((item) => !rows.some((row) => row.cohortId === item.cohortId))
          return { token, rows: [...rows, ...extra] }
        })
      },
      () => {
        // 名单拉不到不挡页面：各页按未报名渲染，按下报名按钮时服务端还会再校验一次
        if (!alive) return
        setRoster((prev) => (prev.token === token ? prev : { token, rows: [] }))
      },
    )
    return () => {
      alive = false
    }
  }, [token, sub])

  const enroll = useCallback(
    async (cohortId: string) => {
      if (!token) throw new EnrollmentError('请先登录再报名')
      const row = await enrollCohort(token, cohortId)
      setRoster((prev) => {
        const rows = prev.token === token ? prev.rows : []
        const already = rows.some((item) => item.cohortId === cohortId)
        return { token, rows: already ? rows : [...rows, row] }
      })
    },
    [token],
  )

  const value = useMemo<EnrollmentContextValue>(() => {
    const rows = roster.token === token ? roster.rows : []
    return { rows, ids: rows.map((row) => row.cohortId), enroll }
  }, [roster, token, enroll])

  return <EnrollmentContext.Provider value={value}>{children}</EnrollmentContext.Provider>
}
