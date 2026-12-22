import fs from 'node:fs'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 环境变量不带 VITE_ 前缀（仓库约定）：构建期把进程环境映射成 import.meta.env 上的同名键，
// 缺省值是空串，由各服务在读取时自己退回默认入口。
const INJECTED_ENV_KEYS = [
  'QTCLOUD_AUTH_BASE_URL',
  'QTCLASS_API_BASE_URL',
  'QTCLOUD_LEARN_API_BASE_URL',
  'QTCLOUD_OPERATION_API_BASE_URL',
] as const

function injectEnv() {
  return {
    name: 'inject-env',
    config() {
      const define: Record<string, string> = {}
      for (const key of INJECTED_ENV_KEYS) {
        define[`import.meta.env.${key}`] = JSON.stringify(process.env[key] ?? '')
      }
      return { define }
    },
  }
}

// 构建戳：写进 index.html 的 meta，启动兜底把它连同内核信息一起吐出来，
// 排障时一眼看出手机跑的是哪一版（也避免「是不是旧缓存」各说各话）。
function buildStamp() {
  let stamp = 'unknown'
  try {
    const pkg = JSON.parse(
      fs.readFileSync(new URL('./package.json', import.meta.url), 'utf8'),
    ) as { name: string; version: string }
    stamp = `${pkg.name}@${pkg.version} · ${new Date().toISOString()}`
  } catch {
    stamp = 'unknown'
  }
  return {
    name: 'build-stamp',
    transformIndexHtml(html: string) {
      return html.replace('__QTCLASS_BUILD__', stamp)
    },
  }
}

// 产物守卫：esbuild 不会帮你降级正则特性，而 Safari 16.4 之前遇到 lookbehind（`(?<=` / `(?<!`）
// 会直接抛 `SyntaxError: Invalid regular expression: invalid group specifier name`，
// 后果是整包不执行——手机上表现为白屏。这类正则只能从源头拿掉，所以卡在构建阶段。
function forbidLookbehindRegex() {
  return {
    name: 'forbid-lookbehind-regex',
    enforce: 'post' as const,
    generateBundle(_options: unknown, bundle: Record<string, unknown>) {
      for (const [file, output] of Object.entries(bundle)) {
        const code = (output as { code?: string }).code
        if (!code) {
          continue
        }
        const at = code.search(/\(\?<[=!]/)
        if (at === -1) {
          continue
        }
        const snippet = code.slice(Math.max(0, at - 60), at + 60).replace(/\s+/g, ' ')
        throw new Error(
          `${file} 含正则 lookbehind（(?<= / (?<!），iOS Safari 16.4 之前解析即抛 SyntaxError、整包不执行。` +
            `改写成「先吃掉一个前导字符 + 捕获组」的写法：…${snippet}…`,
        )
      }
    },
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), injectEnv(), buildStamp(), forbidLookbehindRegex()],
  build: {
    // 学员用手机打开：微信内置浏览器（X5 内核常见 Chromium 57–84）与老系统 WebView 解析不了
    // 默认 target（baseline-widely-available）留下的 `?.` / `??` / `||=` 等 ES2020+ 语法，
    // 连 ES2018/2019 的 `catch {}`、对象展开也在这批内核里缺席，整包不执行就是白屏。
    // 压到 es2017 让 esbuild 把这些语法降级掉。
    target: 'es2017',
  },
})
