import { describe, it, expect, afterEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'

// 班级详情：正文来自宣传册静态副本，未知 slug 有回到课堂的出口
describe('班级详情页', () => {
  it('渲染公告正文与返回链接', () => {
    window.history.pushState({}, '', '/classroom/vibe-coding')
    render(<App />)
    expect(
      screen.getByRole('heading', { level: 1, name: '量潮课堂AI编程招生公告' }),
    ).toBeInTheDocument()
    expect(screen.queryByText(/class@quanttide\.com/)).toBeNull()
    expect(screen.getByRole('link', { name: /返回课堂/ })).toHaveAttribute('href', '/classroom')
    expect(screen.getByRole('link', { name: /量潮课堂Lite/ })).toHaveAttribute(
      'href',
      'https://lite.class.quanttide.com/courses/vibe-coding',
    )
    expect(screen.getByText(/第一个作品/)).toBeInTheDocument()
    expect(screen.getByText(/复用：换个壳/)).toBeInTheDocument()
    expect(screen.queryByText(/Phase 1/)).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: '量潮模拟经营游戏' })).toHaveAttribute(
      'href',
      'https://tycoon.game.quanttide.com',
    )
  })

  it('已结束的 AI 编程班页面明确标出本期已结束', () => {
    window.history.pushState({}, '', '/classroom/vibe-coding')
    render(<App />)
    expect(screen.getByText(/本期（12 月第 1 期）报名与课程已结束/)).toBeInTheDocument()
    expect(screen.getByText(/暂停报名/)).toBeInTheDocument()
  })

  it('AI 办公班申请指向第 1 课广告对照卡', () => {
    window.history.pushState({}, '', '/classroom/vibe-working-free')
    render(<App />)
    expect(screen.getByRole('link', { name: /扒同类的广告怎么放/ })).toHaveAttribute(
      'href',
      'https://lite.class.quanttide.com/lessons/work-1-ad-teardown',
    )
    expect(screen.getAllByText(/广告对照卡/).length).toBeGreaterThan(0)
  })

  it('未知班级显示内容未找到', () => {
    window.history.pushState({}, '', '/classroom/not-a-course')
    render(<App />)
    expect(screen.getByRole('heading', { name: '内容未找到' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '返回课堂' })).toHaveAttribute('href', '/classroom')
  })
})

afterEach(cleanup)
