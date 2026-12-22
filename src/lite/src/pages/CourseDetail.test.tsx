import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { installContent } from '../test/content'

// 课程主页链路：卡片进得来 → 介绍/课时/班级三节都在 → 未开班不出班级节 → 未知名诚实提示
describe('课程主页', () => {
  beforeEach(installContent)
  afterEach(cleanup)

  it('课时按阶段分组：两段的出两段，单段的也标阶段', () => {
    window.history.pushState({}, '', '/courses/demo-create')
    render(<App />)
    const phases = document.querySelectorAll('.lessonPhase')
    expect(Array.from(phases).map((node) => node.textContent)).toEqual([
      '阶段一 · 起步',
      '阶段二 · 进阶',
    ])
    expect(document.querySelectorAll('.lessonLink').length).toBe(4)

    cleanup()
    window.history.pushState({}, '', '/courses/demo-code')
    render(<App />)
    expect(Array.from(document.querySelectorAll('.lessonPhase')).map((n) => n.textContent)).toEqual([
      '阶段一',
      '阶段二',
    ])

    cleanup()
    window.history.pushState({}, '', '/courses/demo-intern')
    render(<App />)
    expect(Array.from(document.querySelectorAll('.lessonPhase')).map((n) => n.textContent)).toEqual([
      '阶段一 · 四周',
    ])
    expect(document.querySelectorAll('.lessonLink').length).toBe(4)
  })

  it('单阶段课程也标阶段，draft 课时不对外', () => {
    for (const [slug, count] of [['/courses/demo-office', 2], ['/courses/demo-write', 2]] as const) {
      window.history.pushState({}, '', slug)
      render(<App />)
      expect(Array.from(document.querySelectorAll('.lessonPhase')).map((n) => n.textContent)).toEqual([
        '阶段一',
      ])
      expect(document.querySelectorAll('.lessonLink').length).toBe(count)
      cleanup()
    }
    window.history.pushState({}, '', '/courses/demo-office')
    render(<App />)
    expect(screen.queryByText('草稿课时')).toBeNull()
  })

  it('课时页页眉显示所属阶段', () => {
    window.history.pushState({}, '', '/lessons/create-03-three')
    render(<App />)
    expect(screen.getByText('阶段二 · 进阶')).toBeInTheDocument()
    expect(screen.getByText('示例创意 · 第 3 课')).toBeInTheDocument()
  })

  it('招生中班级渲染课时与班级要素，报名走学习云报名入口', () => {
    window.history.pushState({}, '', '/courses/demo-code')
    render(<App />)
    expect(screen.getByRole('heading', { level: 1, name: '示例编程' })).toBeInTheDocument()
    expect(screen.getByText('课时')).toBeInTheDocument()
    expect(screen.getByText('班级')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /示例编程第一课/ })).toHaveAttribute(
      'href',
      '/lessons/code-01-first',
    )
    expect(screen.getByRole('heading', { level: 2, name: '首期' })).toBeInTheDocument()
    expect(screen.getByText('招生中')).toBeInTheDocument()
    expect(screen.getByText(/免费 3~5 名/)).toBeInTheDocument()
    expect(screen.queryByText('开班')).toBeNull()
    expect(screen.getByText(/每月 1 日起开放/)).toBeInTheDocument()
    expect(screen.queryByText(/报名条件/)).toBeNull()
    expect(screen.queryByText(/按第 1 课交成品/)).toBeNull()
    expect(screen.queryByText('课程介绍')).toBeNull()
    expect(screen.getByRole('button', { name: /报名/ })).toBeInTheDocument()
  })

  it('已下线课程落到未找到', () => {
    window.history.pushState({}, '', '/courses/no-such-course')
    render(<App />)
    expect(screen.getByText('课程未找到')).toBeInTheDocument()
  })

  it('招生中班级无事实字段时只出状态与入口', () => {
    window.history.pushState({}, '', '/courses/demo-office')
    render(<App />)
    expect(screen.getByRole('heading', { level: 1, name: '示例办公' })).toBeInTheDocument()
    expect(screen.getByText('招生中')).toBeInTheDocument()
    expect(screen.getByText('开班')).toBeInTheDocument()
    expect(screen.getByText('示例开班日')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /报名/ })).toBeInTheDocument()
    expect(screen.queryByText('示例')).toBeNull()
  })

  it('官方示例两条只在有示例的课程出现', () => {
    window.history.pushState({}, '', '/courses/demo-code')
    render(<App />)
    expect(screen.getByText('示例')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /试玩游戏/ })).toHaveAttribute(
      'href',
      'https://demo.example.com/game',
    )
    expect(screen.getByRole('link', { name: /查看宣传页/ })).toHaveAttribute(
      'href',
      'https://demo.example.com/catalog',
    )
  })

  it('进行中班级渲染学习管理分组：组织与晋升、结课与证明、交作业', () => {
    window.history.pushState({}, '', '/courses/demo-intern')
    render(<App />)
    expect(screen.getByRole('heading', { level: 1, name: '示例实习' })).toBeInTheDocument()
    expect(screen.getByText('进行中')).toBeInTheDocument()
    expect(screen.getByText('示例开班日')).toBeInTheDocument()
    expect(screen.getByText('组织与晋升')).toBeInTheDocument()
    expect(screen.getByText(/示例晋升路径/)).toBeInTheDocument()
    expect(screen.getByText('结课与证明')).toBeInTheDocument()
    expect(screen.getByText('交作业')).toBeInTheDocument()
    expect(screen.getByText(/示例作业要求/)).toBeInTheDocument()
    const lessons = screen.getAllByRole('link', { name: /第[一二三四]周/ }).map((n) => n.textContent)
    expect(lessons.map((name) => name?.slice(0, 3))).toEqual(['第一周', '第二周', '第三周', '第四周'])
    expect(screen.getByText('课程安排')).toBeInTheDocument()
    expect(screen.getByText(/第 1 周 示例安排/)).toBeInTheDocument()
  })

  it('未知课程回课堂', () => {
    window.history.pushState({}, '', '/courses/no-such')
    render(<App />)
    expect(screen.getByText('课程未找到')).toBeInTheDocument()
  })
})
