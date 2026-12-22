import { describe, it, expect, afterEach, beforeEach } from 'vitest'
import { render, screen, cleanup } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from '../App'
import { installContent, testContent } from '../test/content'
import { setContentForTest } from '../services/content'

function trackHeadings(): (string | null)[] {
  return [...document.querySelectorAll('.trackHead')].map((el) => el.textContent)
}

function courseCards(): string[] {
  return screen
    .getAllByRole('link', { name: /课程主页$/ })
    .map((link) => link.getAttribute('aria-label') ?? '')
}

describe('课程页分级顺序', () => {
  beforeEach(() => {
    installContent()
    window.history.pushState({}, '', '/')
  })
  afterEach(cleanup)

  it('分组按段位固定顺序铺开，不跟随 /content 的课程先后', () => {
    const courses = [...testContent.courses].reverse()
    setContentForTest({ ...testContent, courses })
    render(<App />)
    expect(trackHeadings()).toEqual(['通识课程 · 大一', '职业课程 · 大四'])
  })

  it('领域课程上线时排在通识之后、职业之前', () => {
    const courses = testContent.courses
      .map((course) => (course.id === 'demo-hidden' ? { ...course, online: true } : course))
      .reverse()
    setContentForTest({ ...testContent, courses })
    render(<App />)
    expect(trackHeadings()).toEqual(['通识课程 · 大一', '领域课程 · 大三', '职业课程 · 大四'])
  })

  it('同段内保持 /content 的课程顺序', () => {
    const courses = [...testContent.courses].reverse()
    setContentForTest({ ...testContent, courses })
    render(<App />)
    expect(courseCards()).toEqual([
      '示例写作 课程主页',
      '示例编程 课程主页',
      '示例办公 课程主页',
      '示例创意 课程主页',
      '示例实习 课程主页',
    ])
  })
})
