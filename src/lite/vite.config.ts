import fs from 'node:fs'
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 环境变量不带 VITE_ 前缀（仓库约定）：构建期把进程环境映射进 import.meta.env，
// quanttide-auth 的 DEFAULT_BASE_URL 从这里取；未注入时正式构建回生产入口。
function injectEnv() {
  return {
    name: 'inject-env',
    config() {
      return {
        define: {
          'import.meta.env.QTCLOUD_AUTH_BASE_URL': JSON.stringify(
            process.env.QTCLOUD_AUTH_BASE_URL ?? '',
          ),
        },
      }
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

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), injectEnv(), buildStamp()],
  build: {
    // 学员用手机打开：微信内置浏览器（X5 内核常见 Chromium 57–84）与老系统 WebView 解析不了
    // 默认 target（baseline-widely-available）留下的 `?.` / `??` / `||=` 等 ES2020+ 语法，
    // 连 ES2018/2019 的 `catch {}`、对象展开也在这批内核里缺席，整包不执行就是白屏。
    // 压到 es2017 让 esbuild 把这些语法降级掉。
    target: 'es2017',
  },
})
