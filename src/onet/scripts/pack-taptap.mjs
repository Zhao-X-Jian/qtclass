// 打 TapTap H5 包：zip 根下只能有一个游戏文件夹，index.html 在该文件夹第一层（平台硬要求，
// 与直觉的平铺相反）。游戏本体仍是 src/index.html 单文件，这里只做搬运。
//
//   node scripts/pack-taptap.mjs            版本号取当天日期 V-YYYYMMDD
//   node scripts/pack-taptap.mjs v0.1.0     指定版本号
//
// 搬运时把构建期开关表 QT_FLAGS 里的 ads 打开，并注入 TAPTAP_REWARDED_AD_UNIT_ID：
// 广告位 id 属账号数据，不进仓库。没填 id 时注入空串，运行期退回演示位，玩法不受影响。
// 本目录迁入 qtclass 后不含部署 workflow；缺 id 时退回演示位，发布前需另行检查。
import { execFileSync } from 'node:child_process'
import { cpSync, mkdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'

const ROOT = resolve(import.meta.dirname, '..')
const NAME = 'qtgame-onet'
const version = (process.argv[2] || `V-${new Date().toISOString().slice(0, 10).replaceAll('-', '')}`).trim()
const adUnitId = (process.env.TAPTAP_REWARDED_AD_UNIT_ID || '').trim()

const dist = join(ROOT, 'dist-taptap')
const game = join(dist, NAME)
rmSync(dist, { recursive: true, force: true })
mkdirSync(game, { recursive: true })

// 注入点：src/index.html 里的默认开关表。整串替换成带广告位的表，源码本身不动。
const ANCHOR = 'window.QT_FLAGS = window.QT_FLAGS || {"ads":false,"adUnitId":""};'
const injected = `window.QT_FLAGS = {"ads":true,"adUnitId":${JSON.stringify(adUnitId)}};`
const srcHtml = readFileSync(join(ROOT, 'src/index.html'), 'utf8')
if (!srcHtml.includes(ANCHOR)) {
  console.error('src/index.html 里没找到 QT_FLAGS 注入点，打包中止')
  process.exit(1)
}
writeFileSync(join(game, 'index.html'), srcHtml.replace(ANCHOR, injected))

const zip = join(ROOT, `${NAME}-taptap-${version}.zip`)
rmSync(zip, { force: true })
try {
  execFileSync('zip', ['-q', '-r', zip, NAME, '-x', '*.DS_Store'], { cwd: dist, stdio: 'inherit' })
} catch (e) {
  console.error(`zip 命令不可用（${e.message}），请手动：cd ${dist} && zip -r ../${NAME}-taptap-${version}.zip ${NAME}`)
  process.exit(1)
}

console.log(`包 → ${zip}`)
console.log(`  ${(statSync(zip).size / 1024).toFixed(0)} KB，根下只有一个 ${NAME}/ 文件夹`)
console.log(`  广告：${adUnitId ? '真实广告位已注入' : '未注入广告位 id，运行期退回演示位'}`)
console.log(execFileSync('unzip', ['-l', zip]).toString().split('\n').slice(0, 6).join('\n'))
