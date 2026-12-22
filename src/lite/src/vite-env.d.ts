/// <reference types="vite/client" />

// 构建注入的环境变量：一律不带 VITE_ 前缀（仓库约定），由 vite.config.ts 的 injectEnv
// 把进程环境映射成 import.meta.env 上的同名键；这里只声明本仓用到的那几个。
interface ImportMetaEnv {
  readonly QTCLOUD_AUTH_BASE_URL?: string
  readonly QTCLASS_API_BASE_URL?: string
  readonly QTCLOUD_LEARN_API_BASE_URL?: string
  readonly QTCLOUD_OPERATION_API_BASE_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
