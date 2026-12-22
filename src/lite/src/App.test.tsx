import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { render, screen, cleanup, fireEvent } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from './App'
import { installContent } from './test/content'

// 冒烟：三个页签与压入页必须渲染可用。白屏（坏 import、渲染期崩溃、内容定位失败）会在这里失败
// 实践页与任务面已下线：旧地址 /practice、/tasks/:slug、/feedback 一律重定向回课程页
describe('页面渲染冒烟', () => {
  beforeEach(installContent)
  const routes = [
    { path: '/', text: '示例创意' },
    { path: '/learning', text: '我的班' },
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

  it('未知路径重定向到课程页', () => {
    window.history.pushState({}, '', '/whatever')
    render(<App />)
    expect(screen.getAllByText('示例创意').length).toBeGreaterThan(0)
  })

  it('已下线的实践页、任务详情与反馈页重定向到课程页', () => {
    for (const path of ['/practice', '/tasks/sample-task-1', '/feedback']) {
      window.history.pushState({}, '', path)
      render(<App />)
      expect(screen.getAllByText('示例创意').length).toBeGreaterThan(0)
      cleanup()
    }
  })

  it('顶栏标题与底部三页签（课程 → 学习 → 我的）', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(screen.getByRole('heading', { name: '量潮课堂' })).toBeInTheDocument()
    const nav = screen.getByRole('navigation', { name: '主导航' })
    expect(nav).toBeInTheDocument()
    for (const label of ['课程', '学习', '我的']) {
      expect(screen.getAllByText(label).length).toBeGreaterThan(0)
    }
    expect(nav.querySelectorAll('.tabItem')).toHaveLength(3)
    expect(screen.queryByText('实践')).toBeNull()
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
    window.history.pushState({}, '', '/courses/demo-create')
    render(<App />)
    expect(screen.queryByRole('navigation', { name: '主导航' })).toBeNull()
  })
})

describe('课堂页卡片骨架', () => {
  it('课堂页是 learnGrid 卡片', () => {
    window.history.pushState({}, '', '/')
    render(<App />)
    expect(document.querySelectorAll('.learnGrid').length).toBeGreaterThan(0)
    expect(document.querySelectorAll('.learnCard').length).toBeGreaterThan(0)
    expect(screen.getByText('Courses')).toBeInTheDocument()
  })
})

afterEach(cleanup)
