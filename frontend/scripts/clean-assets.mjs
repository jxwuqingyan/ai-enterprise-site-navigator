// 构建前清空整份前端产物目录。
// 该目录已完全由前端构建接管（Go 通过 embed 打包），
// 若只删 assets，vite 在 outDir 位于项目根之外时不会自动清空，
// 多次构建会残留带旧 hash 的文件，导致 HTML 与 chunk 版本错配。
import { rm } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const projectRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
await rm(resolve(projectRoot, 'internal/static/web'), { recursive: true, force: true })
