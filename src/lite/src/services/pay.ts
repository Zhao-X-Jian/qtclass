// 支付服务：钱包、流水、代金券与课堂消费。身份走后端（Bearer 转 qtclass-provider），
// 账务与定价全在服务端；本端只做展示与发起请求。
import { CONTENT_API_BASE_URL } from './content'

export interface Money {
  amount: number
  currency: string
}

export interface Wallet {
  id: string
  customer_id: string
  balance: Money
  updated_at?: string
}

export interface Transaction {
  id: number
  type: string
  amount: Money
  balance_after: Money
  order_id?: string
  note?: string
  created_at: string
}

export interface Voucher {
  id: number
  amount: Money
  scope: string
  status: string
  expires_at: string
  used_at?: string
  order_id?: string
  channel?: string
  bonus_type?: string
  created_at: string
}

export interface Product {
  id: string
  name?: string
  scope: string
  amount: Money
  active: boolean
}

export class PayError extends Error {
  constructor(
    message: string,
    readonly status?: number,
  ) {
    super(message)
  }
}

function messageOf(status: number): string {
  switch (status) {
    case 400:
      return '请求参数不对'
    case 401:
      return '登录已失效，请重新登录'
    case 403:
      return '没有权限执行该操作'
    case 404:
      return '课程价格未配置'
    case 422:
      return '余额不足'
    case 503:
      return '支付服务暂不可用'
    default:
      return '操作失败，请稍后再试'
  }
}

async function request<T>(path: string, token: string | null, init?: RequestInit): Promise<T> {
  const resp = await fetch(`${CONTENT_API_BASE_URL}${path}`, {
    ...init,
    headers: {
      ...(init?.headers ?? {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
    },
  })
  if (!resp.ok) {
    throw new PayError(messageOf(resp.status), resp.status)
  }
  return (await resp.json()) as T
}

export async function getWallet(token: string): Promise<Wallet> {
  return request<Wallet>('/wallet', token)
}

export async function listTransactions(token: string, limit = 20): Promise<Transaction[]> {
  const body = await request<{ transactions?: Transaction[] }>(
    `/wallet/transactions?limit=${limit}&offset=0`,
    token,
  )
  return body.transactions ?? []
}

export async function listVouchers(token: string): Promise<Voucher[]> {
  const body = await request<{ vouchers?: Voucher[] }>('/wallet/vouchers', token)
  return body.vouchers ?? []
}

export async function getLessonQuote(
  token: string | null,
  input: { course: string; lesson: string; productId?: string },
): Promise<Product> {
  const params = new URLSearchParams()
  if (input.productId) params.set('product_id', input.productId)
  else {
    params.set('course', input.course)
    params.set('lesson', input.lesson)
  }
  return request<Product>(`/learn/quote?${params.toString()}`, token)
}

export async function consumeLesson(
  token: string,
  input: { course: string; lesson: string; productId?: string; orderId?: string },
): Promise<{ id: string; status: string; settle_detail?: unknown[] }> {
  return request(
    '/learn/consume',
    token,
    {
      method: 'POST',
      body: JSON.stringify({
        course: input.course,
        lesson: input.lesson,
        ...(input.productId ? { product_id: input.productId } : {}),
        ...(input.orderId ? { order_id: input.orderId } : {}),
      }),
    },
  )
}

export function formatMoney(money: Money | undefined): string {
  if (!money) return '—'
  return `¥${(money.amount / 100).toFixed(2)}`
}

export function voucherStatusLabel(status: string): string {
  switch (status) {
    case 'issued':
      return '可使用'
    case 'used':
      return '已使用'
    case 'expired':
      return '已过期'
    default:
      return status
  }
}

export function transactionTypeLabel(type: string): string {
  switch (type) {
    case 'recharge':
      return '充值'
    case 'consume':
      return '消费'
    case 'refund':
      return '退款'
    case 'issue':
      return '发券'
    case 'redeem':
      return '核销'
    default:
      return type
  }
}
