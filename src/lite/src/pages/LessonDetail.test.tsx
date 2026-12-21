import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { installContent } from '../test/content'

// 课时链路：课堂页出入口 → 课时详情按 name 取到 → 未知名诚实提示
describe('课时详情', () => {
  beforeEach(installContent)
  afterEach(cleanup)

  it('课堂页课程卡导航到课程主页', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    const link = screen.getByRole('link', { name: '示例创意 课程主页' })
    expect(link).toHaveAttribute('href', '/courses/demo-create')
  })

  it('课时详情渲染页眉、分步正文与各类展示块', () => {
    window.history.pushState({}, '', '/lessons/create-01-one')
    render(<App />)
    expect(screen.getByText('阶段一 · 起步')).toBeInTheDocument()
    expect(screen.getByText('示例创意 · 第 1 课')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: '示例创意第一课' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: '第一步：准备材料' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: '第二步：完成作品' })).toBeInTheDocument()
    expect(screen.getAllByText('示例复制文本一').length).toBeGreaterThan(0)
    expect(screen.getAllByRole('button', { name: '复制这句话' }).length).toBeGreaterThan(0)
    expect(screen.getByText('示例结果一')).toBeInTheDocument()
    expect(screen.getByText('示例运行行')).toBeInTheDocument()
    expect(screen.getByText('示例完成行')).toBeInTheDocument()
    expect(screen.getByText('https://demo.example.com/result')).toBeInTheDocument()
    expect(screen.getByText('示例提示')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: '示例对照图' })).toHaveAttribute(
      'src',
      '/lessons/create-01-one/demo-shot.png',
    )
  })

  it('已发布课时按 name 排序，draft 课时不对外', async () => {
    const { publishedLessonsOf } = await import('../models/lesson')
    expect(publishedLessonsOf('demo-create').map((item) => item.name)).toEqual([
      'create-01-one',
      'create-02-two',
      'create-03-three',
      'create-04-four',
    ])
    expect(publishedLessonsOf('demo-office').map((item) => item.name)).toEqual([
      'office-01-one',
      'office-02-two',
    ])
    expect(publishedLessonsOf('demo-office').some((item) => item.name === 'office-99-draft')).toBe(false)
  })

  it('示例实习课时渲染页眉与正文', () => {
    window.history.pushState({}, '', '/lessons/intern-04-week4')
    render(<App />)
    expect(screen.getByRole('heading', { level: 1, name: '第四周：示例任务' })).toBeInTheDocument()
    expect(screen.getByText('示例实习 · 第 4 周')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: '记录示例反馈' })).toBeInTheDocument()
    expect(screen.getAllByText(/示例反馈/).length).toBeGreaterThan(0)
  })

  it('未知课时回课堂', () => {
    window.history.pushState({}, '', '/lessons/no-such')
    render(<App />)
    expect(screen.getByText('课时未找到')).toBeInTheDocument()
  })

  it('通识四门加职业一门进课程主页，按分级展示并标已上线', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(screen.getByRole('heading', { level: 2, name: '通识课程 · 大一' })).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: /课程主页/ })).toHaveLength(5)
    expect(screen.getAllByText('已上线')).toHaveLength(5)
    expect(screen.getByRole('heading', { level: 2, name: '职业课程 · 大四' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '示例实习 课程主页' })).toHaveAttribute(
      'href',
      '/courses/demo-intern',
    )
    expect(screen.queryByText('报名条件')).toBeNull()
    expect(document.querySelectorAll('.moduleList').length).toBe(0)
    // 限额、班级状态这类班级元素已从课程卡撤掉，只在课程详情与学习页出现
    expect(screen.queryByText(/免费 3~5 名/)).toBeNull()
    expect(screen.getByRole('link', { name: '示例创意 课程主页' })).toHaveAttribute(
      'href',
      '/courses/demo-create',
    )
    expect(screen.getByRole('link', { name: '示例办公 课程主页' })).toHaveAttribute(
      'href',
      '/courses/demo-office',
    )
    expect(screen.getByRole('link', { name: '示例编程 课程主页' })).toHaveAttribute(
      'href',
      '/courses/demo-code',
    )
    expect(screen.getByRole('link', { name: '示例写作 课程主页' })).toHaveAttribute(
      'href',
      '/courses/demo-write',
    )
  })

  it('示例办公课时渲染页眉与一键复制指令', () => {
    window.history.pushState({}, '', '/lessons/office-01-one')
    render(<App />)
    expect(screen.getByText('示例办公 · 第 1 课')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: '示例办公第一课' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: '打开示例工具' })).toBeInTheDocument()
    expect(screen.getAllByText('示例办公指令').length).toBeGreaterThan(0)
    expect(screen.getAllByRole('button', { name: '复制这句话' }).length).toBeGreaterThan(0)
  })

  it('不对外课程不进课堂页', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(screen.queryByText('隐藏示例')).toBeNull()
  })

  it('课堂页上架课程顺序：创意 → 办公 → 编程 → 写作 → 实习', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    const cards = screen.getAllByRole('heading', { level: 3 }).map((node) => node.textContent)
    expect(cards).toEqual(['示例创意', '示例办公', '示例编程', '示例写作', '示例实习'])
  })

  it('首课只有下一课入口，末课只有上一课入口', () => {
    window.history.pushState({}, '', '/lessons/code-01-first')
    render(<App />)
    expect(screen.getByRole('link', { name: /下一课/ })).toHaveAttribute(
      'href',
      '/lessons/code-02-second',
    )
    expect(screen.queryByRole('link', { name: /上一课/ })).toBeNull()
    cleanup()

    window.history.pushState({}, '', '/lessons/code-03-third')
    render(<App />)
    expect(screen.getByRole('link', { name: /上一课/ })).toHaveAttribute(
      'href',
      '/lessons/code-02-second',
    )
    expect(screen.queryByRole('link', { name: /下一课/ })).toBeNull()
    cleanup()

    window.history.pushState({}, '', '/lessons/code-02-second')
    render(<App />)
    expect(screen.getByRole('link', { name: /上一课/ })).toHaveAttribute(
      'href',
      '/lessons/code-01-first',
    )
    expect(screen.getByRole('link', { name: /下一课/ })).toHaveAttribute(
      'href',
      '/lessons/code-03-third',
    )
  })

  it('阶段二课时渲染页眉与复制指令', () => {
    window.history.pushState({}, '', '/lessons/code-03-third')
    render(<App />)
    expect(screen.getByText('阶段二')).toBeInTheDocument()
    expect(screen.getByText('示例编程 · 第 3 课')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: '示例编程第三课' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: '复制示例提示词' })).toBeInTheDocument()
    expect(screen.getAllByText('示例编程提示词三').length).toBeGreaterThan(0)
    expect(screen.getAllByRole('button', { name: '复制这句话' }).length).toBeGreaterThan(0)
  })
})
