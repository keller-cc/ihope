/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_CHAT_ORIGIN?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
