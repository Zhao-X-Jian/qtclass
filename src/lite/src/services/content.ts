// 内容服务：课堂 Lite 只留壳，课程、班级、示例、课时、任务由 qtclass-provider 下发。
// 本仓保留内存缓存、装载与载荷校验；字段归属见 models/content.ts。
import {
  ContentError,
  SUPPORTED_CONTENT_VERSION,
  type Content,
  type ContentErrorKind,
} from '../models/content'
import { parseContent } from './contentValidation'

/** 内容基址：qtclass-provider（`GET /content`），构建注入 `VITE_QTCLASS_API_BASE_URL` */
export const CONTENT_API_BASE_URL: string =
  import.meta.env.VITE_QTCLASS_API_BASE_URL ?? 'http://localhost:8080'

/** 学习云基址：报名、报名名单与课时进度直连 qtcloud-learn，缺省取内容基址同域名下的 `/qtcloud-learn` */
function learnBaseFrom(contentBase: string): string {
  try {
    return `${new URL(contentBase).origin}/qtcloud-learn`
  } catch {
    return 'https://api.quanttide.com/qtcloud-learn'
  }
}

export const LEARN_API_BASE_URL: string =
  import.meta.env.VITE_QTCLOUD_LEARN_API_BASE_URL ?? learnBaseFrom(CONTENT_API_BASE_URL)

export { ContentError, SUPPORTED_CONTENT_VERSION }
export type { Content, ContentErrorKind }

let loaded: Content | null = null
let inflight: Promise<Content> | null = null

/** 已装载的内容；页面在 ContentGate 之后调用，未装载即编程错误 */
export function currentContent(): Content {
  if (!loaded) {
    throw new Error('内容尚未装载：页面必须在 ContentGate 内渲染')
  }
  return loaded
}

/** 内容是否已装载（闸门据此跳过骨架，测试据此同步渲染） */
export function hasContent(): boolean {
  return loaded !== null
}

/** 测试清场：把内存内容与在途请求一起清掉，用例之间互不影响 */
export function resetContentForTest(): void {
  loaded = null
  inflight = null
}

/** 测试注入：绕过网络，直接给夹具内容 */
export function setContentForTest(content: Content): void {
  loaded = content
  inflight = null
}

async function fetchContent(): Promise<Content> {
  let resp: Response
  try {
    resp = await fetch(`${CONTENT_API_BASE_URL}/content`, {
      headers: { Accept: 'application/json' },
    })
  } catch (error) {
    const message = error instanceof Error && error.message ? error.message : '内容服务不可用'
    throw new ContentError(message, undefined, 'network')
  }
  if (!resp.ok) {
    throw new ContentError('内容加载失败', resp.status, 'http')
  }
  let body: unknown
  try {
    body = await resp.json()
  } catch {
    throw new ContentError('内容载荷不是合法 JSON', undefined, 'parse')
  }
  return parseContent(body)
}

/** 装载内容：并发调用合并成一次请求，装好后复用 */
export function loadContent(): Promise<Content> {
  if (loaded) {
    return Promise.resolve(loaded)
  }
  if (!inflight) {
    inflight = fetchContent()
      .then((content) => {
        loaded = content
        return content
      })
      .finally(() => {
        inflight = null
      })
  }
  return inflight
}

/** 重试入口：清掉内存内容与在途请求，重新拉取 */
export function reloadContent(): Promise<Content> {
  loaded = null
  inflight = null
  return loadContent()
}
