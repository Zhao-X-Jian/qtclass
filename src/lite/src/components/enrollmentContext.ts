// 报名状态的共享上下文：名单与报名动作的定义在这一处，Provider 在 EnrollmentProvider.tsx。
// 拆两个文件只为过 react-refresh（组件文件只导出组件）。
import { createContext, useContext } from 'react'
import { EnrollmentError, type Enrollment } from '../services/enrollments'

export interface EnrollmentContextValue {
  /** 当前登录态下的报名记录；未登录或名单未取到时为空 */
  rows: Enrollment[]
  /** 已报名的班级 id：课程详情、我的页判断「已报名」用 */
  ids: string[]
  /** 报名一个班；成功后名单即时更新，失败原样抛出（由页面展示提示） */
  enroll: (cohortId: string) => Promise<void>
}

const unavailableEnroll = async () => {
  throw new EnrollmentError('请先登录再报名')
}

/** 无 Provider 时给空名单（单测里单独渲染页面用），报名一律拒绝 */
export const EnrollmentContext = createContext<EnrollmentContextValue>({
  rows: [],
  ids: [],
  enroll: unavailableEnroll,
})

/** 读当前登录态的已报名名单与报名动作 */
export function useEnrollments(): EnrollmentContextValue {
  return useContext(EnrollmentContext)
}
