import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { setContentForTest } from '../services/content'
import { installContent, testContent } from '../test/content'
import TaskDetail from './TaskDetail'

const repo = 'https://github.com/quanttide/qtclass'

function openTask(slug: string) {
  setContentForTest({ ...testContent, tasks: [{ ...testContent.tasks[0], slug }] })
  render(
    <MemoryRouter initialEntries={[`/tasks/${slug}`]}>
      <Routes>
        <Route path="/tasks/:slug" element={<TaskDetail />} />
      </Routes>
    </MemoryRouter>,
  )
}

function paste(value: string) {
  fireEvent.change(screen.getByRole('textbox'), { target: { value } })
}

// 任务输入里的地址识别：不带协议的裸域名也要认，但不能把相对路径当外链
function openTaskWithInputs(inputs: string[]) {
  const base = testContent.tasks[0]
  setContentForTest({
    ...testContent,
    tasks: [
      {
        ...base,
        slug: 'link-demo',
        detail: { ...base.detail, inputs },
      },
    ],
  })
  render(
    <MemoryRouter initialEntries={['/tasks/link-demo']}>
      <Routes>
        <Route path="/tasks/:slug" element={<TaskDetail />} />
      </Routes>
    </MemoryRouter>,
  )
}

afterEach(() => {
  cleanup()
  installContent()
  vi.unstubAllGlobals()
})

describe('交付物链接检查', () => {
  it.each([
    ['proposal-qtclass-site', 'Issue', 'issues', 'pull'],
    ['proposal-qtclass-lite', 'Issue', 'issues', 'pull'],
    ['contribution-qtclass-site', 'PR', 'pull', 'issues'],
    ['contribution-qtclass-lite', 'PR', 'pull', 'issues'],
  ])('%s 只接受对应类型的链接', (slug, kind, right, wrong) => {
    openTask(slug)
    expect(screen.getByRole('textbox', { name: new RegExp(kind) })).toHaveValue('')
    paste(`${repo}/${wrong}/123456`)
    expect(screen.getByText(new RegExp(`这项任务要交 ${kind}`))).toBeInTheDocument()
    expect(screen.queryByText('复制链接')).toBeNull()
    paste(`${repo}/${right}/123456`)
    const scope = slug.endsWith('-site') ? 'Site' : 'Lite'
    expect(screen.getByText(new RegExp(scope + ' 任务'))).toBeInTheDocument()
    expect(screen.getByText('复制链接')).toBeInTheDocument()
    paste('')
    expect(screen.queryByText('复制链接')).toBeNull()
    expect(screen.getByRole('textbox')).toHaveAttribute('aria-invalid', 'false')
  })

  it('任务输入里的地址变成外链，相对路径不误判', () => {
    openTaskWithInputs([
      '示例仓库 https://github.com/quanttide/qtclass 与 qtclass.com.cn/doc',
      '相对路径 src/lite/ROADMAP.md 不算外链',
    ])
    const hrefs = screen
      .getAllByRole('link')
      .map((el) => el.getAttribute('href') ?? '')
      .filter((href) => href.startsWith('https://'))
    expect(hrefs).toEqual([
      'https://github.com/quanttide/qtclass',
      'https://qtclass.com.cn/doc',
    ])
    expect(screen.queryByRole('link', { name: /ROADMAP/ })).toBeNull()
  })

  it('其他任务不显示输入框', () => {
    openTask('sample-task-1')
    expect(screen.queryByRole('textbox')).toBeNull()
  })

  it.each([
    ['https://docs.example.org/docx/abc', '完整的 GitHub 链接'],
    ['https://github.com.example.org/quanttide/qtclass/pull/1', '完整的 GitHub 链接'],
    ['https://github.com/example/other/pull/1', '需要 quanttide/qtclass'],
    [repo, '带编号'],
    [`${repo}/pull/`, '带编号'],
    [`${repo}/pull/0`, '带编号'],
    [`${repo}/pull/123abc`, '带编号'],
  ])('拒绝 %s', (value, message) => {
    openTask('contribution-qtclass-site')
    paste(value)
    expect(screen.getByText(new RegExp(message))).toBeInTheDocument()
    expect(screen.queryByText('复制链接')).toBeNull()
  })

  it('只复制详情地址，不带查询参数和评论锚点，换链接后清除提示', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    openTask('contribution-qtclass-lite')
    paste(`  ${repo}/pull/123456/?from=sample#comment  `)
    fireEvent.click(screen.getByText('复制链接'))
    expect(await screen.findByText(/已复制/)).toBeInTheDocument()
    expect(writeText).toHaveBeenCalledWith(`${repo}/pull/123456`)
    paste(`${repo}/pull/123457`)
    expect(screen.queryByText(/已复制/)).toBeNull()
  })

  it('剪贴板不可用时保留地址供手动复制', async () => {
    vi.stubGlobal('navigator', {})
    openTask('proposal-qtclass-site')
    paste(`${repo}/issues/123456`)
    fireEvent.click(screen.getByText('复制链接'))
    expect(await screen.findByText(/手动复制/)).toBeInTheDocument()
    expect(screen.getByText(`${repo}/issues/123456`)).toBeInTheDocument()
  })
})
