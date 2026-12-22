import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router-dom'
import { allTasks, statusLabel, taskStatusOf } from '../models/task'
import SubmissionLinkCheck from '../components/SubmissionLinkCheck'
import { ROUTE_PATHS } from '../routes'

// 只认站点与仓库地址：带协议的 URL，或不带协议但带常见顶级域名的域名；
// 相对路径（如 src/lite/ROADMAP.md）不带顶级域名，不会被误判为外链。
// 裸域名分支用「先吃掉一个前导字符」代替负向 lookbehind —— Safari 到 16.4 才支持 lookbehind，
// 更早的 iOS Safari 解析这类正则时直接抛 SyntaxError，整包不执行（手机端白屏）。
const LINK_PATTERN =
  /https?:\/\/[^\s，。；：、（）()]+|(?:^|[^\w/.-])((?:[a-z0-9-]+\.)+(?:com|cn|org|net|io|dev|app|cloud)(?:\/[A-Za-z0-9._~\-/%?#=&+]*)?)/gi

function linkify(text: string): ReactNode[] {
  const nodes: ReactNode[] = []
  let last = 0

  for (const match of text.matchAll(LINK_PATTERN)) {
    // 裸域名分支把前导字符一并吞进 match[0]，真身在捕获组；位置相应往后挪
    const full = match[1] ?? match[0]
    const index = (match.index ?? 0) + (match[0].length - full.length)
    const trailing = full.match(/[.,;:!?]+$/)?.[0] ?? ''
    const raw = full.slice(0, full.length - trailing.length)
    const href = /^https?:\/\//i.test(raw) ? raw : `https://${raw}`

    if (index > last) nodes.push(text.slice(last, index))
    nodes.push(
      <a key={`${index}-${raw}`} href={href} target="_blank" rel="noreferrer">
        {raw}
      </a>,
    )
    if (trailing) nodes.push(trailing)
    last = index + full.length
  }

  if (last < text.length) nodes.push(text.slice(last))
  return nodes
}

// 任务详情：按档案结构逐字段渲染（任务背景 / 任务内容 / 任务输入 / 交付物 / 验收 / 其他）。
// 与库存侧 qtcloud-crowd lite 详情同构，不落 Markdown。提交通道未接通，只读
function TaskDetail() {
  const { slug } = useParams()
  const task = allTasks().find((item) => item.slug === slug) ?? null

  if (!task) {
    return (
      <main>
        <div className="liteNotFound">
          <h2>任务未找到</h2>
          <Link to={ROUTE_PATHS.practice} className="liteLink">
            返回实践
          </Link>
        </div>
      </main>
    )
  }

  const { detail } = task

  return (
    <main>
      <Link to={ROUTE_PATHS.practice} className="backLink">
        ← 任务
      </Link>

      <article className="detailCard">
        <div className="detailHead">
          <h1>{task.title}</h1>
          <span className={`taskStatus ${taskStatusOf(task.slug)}`}>
                      {statusLabel(taskStatusOf(task.slug))}
                    </span>
        </div>

        <p className="detailMetaRow">
          业务：{detail.business} · 状态：{detail.status}
        </p>
        <p className="taskDesc">{task.description}</p>

        <section className="detailSection">
          <h2 className="detailHeading">任务背景</h2>
          <p className="detailPara">{detail.background}</p>
        </section>

        <section className="detailSection">
          <h2 className="detailHeading">任务内容</h2>
          <ol className="detailList">
            {detail.content.map((line) => (
              <li key={line}>{line}</li>
            ))}
          </ol>
        </section>

        <section className="detailSection">
          <h2 className="detailHeading">任务输入</h2>
          <ul className="detailList">
            {detail.inputs.map((line) => (
              <li key={line}>{linkify(line)}</li>
            ))}
          </ul>
        </section>

        <section className="detailSection">
          <h2 className="detailHeading">交付物</h2>
          <p className="detailPara">{detail.deliverable}</p>
          <SubmissionLinkCheck key={task.slug} slug={task.slug} />
        </section>

        <section className="detailSection">
          <h2 className="detailHeading">验收</h2>
          <ul className="checkList">
            {detail.acceptance.map((line) => (
              <li key={line}>
                <span className="checkBox" aria-hidden="true" />
                {line}
              </li>
            ))}
          </ul>
        </section>

        <section className="detailSection">
          <h2 className="detailHeading">其他</h2>
          <ul className="detailList">
            {detail.notes.map((line) => (
              <li key={line}>{line}</li>
            ))}
          </ul>
        </section>

        <p className="submitHint">提交通道接通后开放，当前只读。</p>
      </article>
    </main>
  )
}

export default TaskDetail
