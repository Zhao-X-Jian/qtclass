// 我的：微信式个人页——未登录展示登录卡，点击弹登录窗；已登录展示账号卡，点击进个人信息页。
// 登录态来自 AuthProvider（与顶栏身份条共用），本页只管展示与弹窗。
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from 'react-quanttide-auth'
import LoginDialog from '../components/LoginDialog'
import { useEnrollments } from '../components/enrollmentContext'
import { cohortById, COHORT_STATUS_LABEL } from '../models/cohort'
import { getCourse } from '../models/course'
import { ROUTE_PATHS } from '../routes'

function Mine() {
  const { token, info } = useAuth()
  const { ids: enrolled } = useEnrollments()
  const [loginOpen, setLoginOpen] = useState(false)

  const loggedIn = token !== null
  const displayName = info?.nickname || info?.username || ''

  return (
    <main>
      {loggedIn ? (
        <Link to={ROUTE_PATHS.profile} className="mineUserCard">
          <span className="mineAvatar">{displayName ? displayName[0] : '…'}</span>
          <span className="mineUserText">
            <strong>{displayName || '…'}</strong>
            <small>用户名：{info?.username || '—'}</small>
          </span>
          <span className="mineChevron" aria-hidden="true">
            ›
          </span>
        </Link>
      ) : (
        <button type="button" className="mineLoginCard" onClick={() => setLoginOpen(true)}>
          <span className="mineAvatar">人</span>
          <span className="mineUserText">
            <strong>登录</strong>
            <small>登录后展示账号信息</small>
          </span>
          <span className="mineChevron" aria-hidden="true">
            ›
          </span>
        </button>
      )}

      {loggedIn && enrolled.length > 0 && (
        <div className="mineCard">
          <p className="mineHint">我报的班</p>
          <ul className="mineEnrollList">
            {enrolled.map((id) => {
              const cohort = cohortById(id)
              return (
                <li key={id} className="mineEnrollItem">
                  <span className="mineEnrollName">
                    {cohort ? `${getCourse(cohort.course)?.name ?? cohort.course} · ${cohort.name}` : id}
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
        </div>
      )}

      {loggedIn && (
        <div className="mineCard">
          <Link to={ROUTE_PATHS.wallet} className="liteLink">
            我的钱包（余额、代金券与消费记录）
          </Link>
        </div>
      )}

      <div className="mineCard">
        <Link to={ROUTE_PATHS.mineFeedback} className="liteLink">
          意见反馈
        </Link>
      </div>

      {loginOpen && (
        <LoginDialog onClose={() => setLoginOpen(false)} />
      )}
    </main>
  )
}

export default Mine
