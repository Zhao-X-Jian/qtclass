/**
 * 反馈服务：把学员的一段原话交给产品运营云。
 *
 * 数据源：POST /qtcloud-operation/feedbacks。凭据是 qtcloud-auth 签发的 token，服务端核对，
 * 本端不解析；business/product 是平台层标记，qtclass 的反馈都落在这对标签上。
 */
const DEFAULT_BASE_URL = 'https://api.quanttide.com/qtcloud-operation'

/** qtclass 的平台层标记（划分范围未定，先按现有平台记录的口径） */
export const FEEDBACK_TAGS = { business: 'qtclass', product: 'qtclass' } as const

/** 产品运营云网关：默认生产；需要指别处时构建注入 QTCLOUD_OPERATION_API_BASE_URL */
export function operationApiBase(): string {
  const fromEnv = import.meta.env.QTCLOUD_OPERATION_API_BASE_URL
  const base = fromEnv && fromEnv.trim() ? fromEnv.trim() : DEFAULT_BASE_URL
  return base.replace(/\/+$/, '')
}

/** 反馈异常：message 可直接展示 */
export class FeedbackError extends Error {
  constructor(
    message: string,
    readonly status?: number,
  ) {
    super(message)
  }
}

export interface FeedbackTags {
  business?: string
  product?: string
}

/** 提交一条反馈；正文一字不改交给服务端 */
export async function submitFeedback(
  token: string,
  content: string,
  tags: FeedbackTags = {},
): Promise<void> {
  let resp: Response
  try {
    resp = await fetch(`${operationApiBase()}/feedbacks`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({ content, ...tags }),
    })
  } catch {
    throw new FeedbackError('网络不通，反馈没提交成功')
  }
  if (!resp.ok) {
    throw new FeedbackError(messageOf(resp.status), resp.status)
  }
}

function messageOf(status: number): string {
  switch (status) {
    case 400:
      return '反馈正文不能为空'
    case 401:
      return '登录已失效，请重新登录'
    case 502:
    case 503:
    case 504:
      return '反馈服务正在唤醒，稍后再试'
    default:
      return '反馈没提交成功，请稍后再试'
  }
}
