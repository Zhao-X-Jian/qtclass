import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { render, screen, cleanup, fireEvent } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from './App'
import { installContent, testContent } from './test/content'
import { setContentForTest } from './services/content'

// 冒烟：四个页签与压入页必须渲染可用。白屏（坏 import、渲染期崩溃、内容定位失败）会在这里失败
// 两把尺标签体系已转至 qtcloud-crowd lite，本仓不再有筛选器与任务书 Markdown
describe('页面渲染冒烟', () => {
  beforeEach(installContent)
  const routes = [
    { path: '/practice', text: '示例任务一' },
    { path: '/tasks/sample-task-1', text: '示例任务一' },
    { path: '/tasks/sample-task-5', text: '示例任务五' },
    { path: '/tasks/sample-task-1', text: '任务背景' },
    { path: '/', text: '示例创意' },
    { path: '/learning', text: '待续的课时' },
    { path: '/courses/demo-create', text: '阶段一 · 起步' },
    { path: '/mine', text: '登录后展示账号信息' },
    { path: '/mine/feedback', text: '登录后提交反馈' },
  ]

  for (const { path, text } of routes) {
    it(`渲染 ${path}（${text}）`, () => {
      window.history.pushState({}, '', path)
      render(<App />)
      expect(screen.getAllByText(text).length).toBeGreaterThan(0)
    })
  }

  it('反馈页逐任务展示评语位', () => {
    window.history.pushState({}, '', '/feedback')
    render(<App />)
    expect(screen.getAllByText(/尚无评语/).length).toBe(testContent.tasks.length)
  })

  it('未知任务回实践', () => {
    window.history.pushState({}, '', '/tasks/no-such')
    render(<App />)
    expect(screen.getByText('任务未找到')).toBeInTheDocument()
  })

  it('未知路径重定向到课程页', () => {
    window.history.pushState({}, '', '/whatever')
    render(<App />)
    expect(screen.getAllByText('示例创意').length).toBeGreaterThan(0)
  })

  it('顶栏标题与底部四页签（课程 → 学习 → 实践 → 我的）', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(screen.getByRole('heading', { name: '量潮课堂' })).toBeInTheDocument()
    const nav = screen.getByRole('navigation', { name: '主导航' })
    expect(nav).toBeInTheDocument()
    for (const label of ['课程', '学习', '实践', '我的']) {
      expect(screen.getAllByText(label).length).toBeGreaterThan(0)
    }
    expect(nav.querySelectorAll('.tabItem')).toHaveLength(4)
  })

  it('深链直达课时：返回回到所属课程主页', async () => {
    window.history.pushState({}, '', '/lessons/create-01-one')
    render(<App />)
    fireEvent.click(screen.getByRole('button', { name: '返回' }))
    expect(await screen.findByRole('heading', { level: 1, name: '示例创意' })).toBeInTheDocument()
    expect(screen.getByText('课时')).toBeInTheDocument()
  })

  it('从课程主页进课时：网页返回仍回到课程主页', async () => {
    window.history.pushState({}, '', '/courses/demo-create')
    render(<App />)
    fireEvent.click(screen.getByRole('link', { name: /示例创意第一课/ }))
    expect(await screen.findByRole('heading', { level: 1, name: '示例创意第一课' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '返回' }))
    expect(await screen.findByRole('heading', { level: 1, name: '示例创意' })).toBeInTheDocument()
  })

  it('压入页隐藏底部导航', () => {
    window.history.pushState({}, '', '/tasks/sample-task-1')
    render(<App />)
    expect(screen.queryByRole('navigation', { name: '主导航' })).toBeNull()
  })

  it('实践页无筛选器（标签体系已转出），任务全部在架', () => {
    window.history.pushState({}, '', '/practice')
    render(<App />)
    expect(screen.queryByRole('group', { name: '需求的精确程度' })).toBeNull()
    expect(screen.queryByRole('group', { name: '验收标准的开放程度' })).toBeNull()
    expect(document.querySelectorAll('.learnCard').length).toBe(testContent.tasks.length)
    expect(screen.queryByText(/货架当前为空/)).toBeNull()
  })
})

// 实践与课堂同构：都是 sectionHead + learnGrid + learnCard 卡片
describe('实践页与课堂页 UI 统一', () => {
  it('实践页是 learnGrid 卡片', () => {
    window.history.pushState({}, '', '/practice')
    render(<App />)
    expect(document.querySelectorAll('.learnGrid').length).toBe(1)
    expect(document.querySelectorAll('.learnCard').length).toBe(testContent.tasks.length)
    expect(screen.getByRole('heading', { name: '任务' })).toBeInTheDocument()
    expect(screen.getByText('Practice')).toBeInTheDocument()
  })

  it('实践页只列具体任务，不出类别与两把尺', () => {
    window.history.pushState({}, '', '/practice')
    render(<App />)
    for (const word of [/类别/, /模糊/, /半精确/, /封闭/, /半开放/]) {
      expect(screen.queryByText(word)).toBeNull()
    }
    expect(screen.getAllByRole('heading', { level: 3 })).toHaveLength(testContent.tasks.length)
  })

  it('课堂页同为 learnGrid 卡片', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(document.querySelectorAll('.learnGrid').length).toBeGreaterThan(0)
    expect(document.querySelectorAll('.learnCard').length).toBeGreaterThan(0)
    expect(screen.getByText('Courses')).toBeInTheDocument()
  })

  it('实践卡片压入详情，卡片带入口行', () => {
    window.history.pushState({}, '', '/practice')
    render(<App />)
    const card = screen.getByRole('link', { name: '示例任务一 任务详情' })
    expect(card).toHaveClass('learnCard')
    expect(card).toHaveTextContent('任务详情 ›')
  })

  it('反馈页卡片与课堂/实践共用 learnCard + courseTop 骨架', () => {
    window.history.pushState({}, '', '/feedback')
    render(<App />)
    const cards = document.querySelectorAll('.learnCard.feedbackCard')
    expect(cards).toHaveLength(testContent.tasks.length)
    for (const card of cards) {
      expect(card.querySelector('.courseTop')).not.toBeNull()
    }
  })
})

// 任务详情：按档案结构逐字段渲染，与库存侧同构，不落 Markdown
describe('任务详情', () => {
  function openDetail() {
    window.history.pushState({}, '', '/tasks/sample-task-1')
    render(<App />)
  }

  it('六个章节齐全', () => {
    openDetail()
    expect(screen.getByRole('heading', { level: 1, name: '示例任务一' })).toBeInTheDocument()
    for (const heading of ['任务背景', '任务内容', '任务输入', '交付物', '验收', '其他']) {
      expect(screen.getByRole('heading', { level: 2, name: heading })).toBeInTheDocument()
    }
    expect(screen.getByText('业务：示例业务 · 状态：待认领')).toBeInTheDocument()
    expect(screen.queryByText(/类别：/)).toBeNull()
    expect(screen.getByText('示例任务一背景')).toBeInTheDocument()
    expect(screen.getByText('示例任务一内容')).toBeInTheDocument()
    expect(screen.getByText('示例任务一交付物')).toBeInTheDocument()
    expect(screen.getByText(/提交通道接通后开放/)).toBeInTheDocument()
  })

  it('不落 Markdown：无原始标记与未定义字段', () => {
    openDetail()
    expect(screen.queryByText(/^## /)).toBeNull()
    expect(screen.queryByText(/^- 业务/m)).toBeNull()
    expect(screen.queryByText(/代金券/)).toBeNull()
    expect(screen.queryByText(/Issue 认领/)).toBeNull()
    expect(screen.queryByText(/四维打分/)).toBeNull()
  })

  it('带返回入口', () => {
    openDetail()
    expect(screen.getByRole('link', { name: '← 任务' })).toBeInTheDocument()
  })

  it('任务输入里的站点与仓库地址可点开，相对路径保持纯文本', () => {
    setContentForTest({
      version: 3,
      courses: [],
      cohorts: [],
      examples: [],
      lessons: [],
      tasks: [
        {
          slug: 'demo-task',
          title: '演示任务',
          description: '演示任务摘要',
          detail: {
            business: '演示业务',
            status: '待认领',
            background: '演示背景',
            content: ['演示内容'],
            inputs: [
              '站点：demo.example.com（公开可访问）',
              '仓库：code.example.com/demo/repo',
              '对照材料：src/demo/README.md',
            ],
            deliverable: '演示交付物',
            acceptance: ['演示验收'],
            notes: ['演示备注'],
          },
        },
      ],
      taskProgress: [{ taskSlug: 'demo-task', status: 'todo' }],
    })
    window.history.pushState({}, '', '/tasks/demo-task')
    render(<App />)
    const site = screen.getByRole('link', { name: 'demo.example.com' })
    expect(site).toHaveAttribute('href', 'https://demo.example.com')
    expect(site).toHaveAttribute('target', '_blank')
    expect(site).toHaveAttribute('rel', 'noreferrer')
    const repo = screen.getByRole('link', { name: 'code.example.com/demo/repo' })
    expect(repo).toHaveAttribute('href', 'https://code.example.com/demo/repo')
    expect(repo).toHaveAttribute('target', '_blank')
    expect(screen.getAllByText(/src\/demo\/README\.md/).length).toBeGreaterThan(0)
    expect(screen.queryByRole('link', { name: /README\.md/ })).toBeNull()
  })
})

afterEach(cleanup)
