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

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), injectEnv()],
  build: {
    // 学员用手机打开：微信内置浏览器（X5 内核常见 Chromium 57–84）与老系统 WebView 解析不了
    // 默认 target（baseline-widely-available）留下的 `?.` / `??` / `||=` 等 ES2020+ 语法，
    // 连 ES2018/2019 的 `catch {}`、对象展开也在这批内核里缺席，整包不执行就是白屏。
    // 压到 es2017 让 esbuild 把这些语法降级掉。
    target: 'es2017',
  },
})
