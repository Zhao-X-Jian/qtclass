#!/usr/bin/env bash
# qtclass 集成验证：provider 内容下发 → 网关形态 → lite 壳渲染，整条链路一遍过
#
# 验什么：
#   1. provider 构建并用合成夹具起服务（GET /healthz、GET /content）
#   2. /content 载荷：version=3、五类集合齐全、课时非空
#   3. 跨域形态：OPTIONS 预检 204 且回显 Origin（浏览器壳能直接取）
#   4. lite 以该 provider 为内容源构建，静态壳不含课程数据
#   5. 无头浏览器渲染：课堂页出现 provider 给的课程名，课程主页出现 provider 给的课时标题
#
# 断言取的是 /content 实际返回值，内容改了不用改脚本。
#
# 用法：
#   ./tests/provider-lite-e2e.sh              # 默认端口 18080 / 14173
#   PORT=19080 LITE_PORT=15173 ./tests/provider-lite-e2e.sh
#   ./tests/provider-lite-e2e.sh --keep-tmp   # 保留日志与截图
#
# 依赖：go、node/npm、python3、curl；渲染断言需要 google-chrome（或缺省跳过该步）

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PORT="${PORT:-18080}"
LITE_PORT="${LITE_PORT:-14173}"
GW_PORT="${GW_PORT:-18085}"
KEEP_TMP=false
for arg in "$@"; do
  case "$arg" in
    --keep-tmp) KEEP_TMP=true ;;
  esac
done

TMP="$(mktemp -d)"
PASS=0
FAIL=0
PROVIDER_PID=""
GATEWAY_PID=""
PREVIEW_PID=""

pass() { PASS=$((PASS + 1)); echo "  PASS  $1"; }
fail() { FAIL=$((FAIL + 1)); echo "  FAIL  $1"; }
step() { echo ""; echo "── $1"; }

cleanup() {
  [ -n "$PREVIEW_PID" ] && kill "$PREVIEW_PID" 2>/dev/null || true
  [ -n "$PROVIDER_PID" ] && kill "$PROVIDER_PID" 2>/dev/null || true
  [ -n "$GATEWAY_PID" ] && kill "$GATEWAY_PID" 2>/dev/null || true
  if [ "$KEEP_TMP" = true ]; then
    echo "临时目录保留：$TMP"
  else
    rm -rf "$TMP"
  fi
}
trap cleanup EXIT

wait_for_http() {
  local url="$1" tries="${2:-40}"
  for _ in $(seq 1 "$tries"); do
    if curl -fsS -m 2 "$url" > /dev/null 2>&1; then return 0; fi
    sleep 0.5
  done
  return 1
}

# ── 1. provider 起服务 ──
step "provider 构建与启动"
(cd "$REPO_ROOT/src/provider" && go build -o "$TMP/provider" ./cmd/server)
(cd "$REPO_ROOT/tests/tools" && go build -o "$TMP/gateway" ./gateway)
"$TMP/gateway" -listen "127.0.0.1:$GW_PORT" -auth "http://127.0.0.1:1" \
  -learn-fixture "$REPO_ROOT/tests/fixtures/sample-content/learn/classes.json" > "$TMP/gateway.log" 2>&1 &
GATEWAY_PID=$!
QTCLASS_CONTENT_DIR="$REPO_ROOT/tests/fixtures/sample-content" \
  QTCLASS_API_BASE_URL="http://127.0.0.1:$GW_PORT" \
  LISTEN_ADDR=":$PORT" "$TMP/provider" > "$TMP/provider.log" 2>&1 &
PROVIDER_PID=$!
wait_for_http "http://127.0.0.1:$GW_PORT/qtcloud-learn/classes" || true

if wait_for_http "http://localhost:$PORT/healthz"; then
  pass "GET /healthz 可用"
else
  fail "provider 未起来（日志：$TMP/provider.log）"
  echo "--- provider.log ---"; cat "$TMP/provider.log" || true
  exit 1
fi

# ── 2. 内容载荷 ──
step "内容载荷 GET /content"
curl -fsS -m 10 "http://localhost:$PORT/content" -o "$TMP/content.json"
if python3 - "$TMP/content.json" << 'PY'
import json, sys

data = json.load(open(sys.argv[1]))
assert data.get("version") == 3, f"version={data.get('version')}"
for key in ("courses", "cohorts", "examples", "lessons"):
    assert isinstance(data.get(key), list) and data[key], f"{key} 缺失或为空"
for gone in ("tasks", "taskProgress"):
    assert gone not in data, f"{gone} 应已随众包任务面下线"
print(f"  version={data['version']} courses={len(data['courses'])} cohorts={len(data['cohorts'])} "
      f"examples={len(data['examples'])} lessons={len(data['lessons'])}")
PY
then
  pass "四类内容齐全且 version=3"
else
  fail "/content 载荷不合契约"
fi

# ── 3. 跨域形态 ──
step "跨域预检（浏览器壳直连的前提）"
CORS_HEADERS="$(curl -s -m 10 -X OPTIONS \
  -H "Origin: http://localhost:$LITE_PORT" \
  -H "Access-Control-Request-Method: GET" \
  -H "Access-Control-Request-Headers: authorization" \
  -D - -o /dev/null "http://localhost:$PORT/content")"
if echo "$CORS_HEADERS" | grep -qi "204"; then pass "OPTIONS 预检 204"; else fail "OPTIONS 预检未返回 204"; fi
if echo "$CORS_HEADERS" | grep -qi "access-control-allow-origin: http://localhost:$LITE_PORT"; then
  pass "回显 Origin"
else
  fail "未回显 Origin"
fi
if echo "$CORS_HEADERS" | grep -qi "authorization"; then pass "允许 Authorization 头"; else fail "未允许 Authorization 头"; fi

# ── 4. lite 构建（内容源指向本 provider）──
step "lite 构建"
if [ ! -d "$REPO_ROOT/src/lite/node_modules" ]; then
  (cd "$REPO_ROOT/src/lite" && npm ci)
fi
(cd "$REPO_ROOT/src/lite" && VITE_QTCLASS_API_BASE_URL="http://localhost:$PORT" npm run build > "$TMP/build.log" 2>&1)
if [ -f "$REPO_ROOT/src/lite/dist/index.html" ]; then
  pass "构建产物就位"
else
  fail "构建产物缺失（日志：$TMP/build.log）"
  cat "$TMP/build.log" || true
  exit 1
fi

JS_BUNDLE="$(ls "$REPO_ROOT"/src/lite/dist/assets/index-*.js | head -1)"
if grep -q "http://localhost:$PORT" "$JS_BUNDLE"; then pass "内容源地址已注入产物"; else fail "产物未带内容源地址"; fi
if grep -q "sample-studio-course" "$JS_BUNDLE"; then
  fail "产物仍打包课程数据（壳没洗干净）"
else
  pass "产物不含课程数据（壳无静态内容）"
fi

# ── 5. 渲染：壳 + provider 数据 ──
step "无头浏览器渲染"
CHROME=""
for candidate in google-chrome chromium chromium-browser; do
  if command -v "$candidate" > /dev/null 2>&1; then CHROME="$candidate"; break; fi
done

if [ -z "$CHROME" ]; then
  echo "  SKIP  未装 chrome，渲染断言跳过"
else
  (cd "$REPO_ROOT/src/lite" && ./node_modules/.bin/vite preview --port "$LITE_PORT" --strictPort > "$TMP/preview.log" 2>&1) &
  PREVIEW_PID=$!
  if wait_for_http "http://localhost:$LITE_PORT/"; then
    pass "静态壳服务可用"
  else
    fail "静态壳未起来（日志：$TMP/preview.log）"
  fi

  read -r COURSE_NAME COURSE_SLUG LESSON_TITLE <<< "$(python3 - "$TMP/content.json" << 'PY'
import json, sys

data = json.load(open(sys.argv[1]))
lesson = data["lessons"][0]
print(data["courses"][0]["name"], data["courses"][0]["slug"], lesson["content"]["title"])
PY
)"

  DOM_CLASSROOM="$("$CHROME" --headless=new --disable-gpu --no-sandbox --virtual-time-budget=8000 \
    --dump-dom "http://localhost:$LITE_PORT/classroom" 2>/dev/null || true)"
  if echo "$DOM_CLASSROOM" | grep -qF "$COURSE_NAME"; then
    pass "课堂页渲染出 provider 的课程名（$COURSE_NAME）"
  else
    fail "课堂页没渲染出课程名（$COURSE_NAME）"
  fi
  if echo "$DOM_CLASSROOM" | grep -qF "正在加载课程内容"; then
    fail "课堂页卡在骨架"
  else
    pass "课堂页未卡在骨架"
  fi

  DOM_COURSE="$("$CHROME" --headless=new --disable-gpu --no-sandbox --virtual-time-budget=8000 \
    --dump-dom "http://localhost:$LITE_PORT/courses/$COURSE_SLUG" 2>/dev/null || true)"
  if echo "$DOM_COURSE" | grep -qF "$LESSON_TITLE"; then
    pass "课程主页渲染出 provider 的课时标题"
  else
    fail "课程主页没渲染出课时标题（$LESSON_TITLE）"
  fi

  if [ "$KEEP_TMP" = true ]; then
    "$CHROME" --headless=new --disable-gpu --no-sandbox --hide-scrollbars \
      --window-size=390,1600 --virtual-time-budget=8000 \
      --screenshot="$TMP/classroom.png" "http://localhost:$LITE_PORT/classroom" 2>/dev/null || true
  fi
fi

# ── 汇总 ──
step "结果"
echo "  PASS $PASS  FAIL $FAIL"
if [ "$FAIL" -gt 0 ]; then
  exit 1
fi
echo "  集成链路通过：provider 内容 → 壳渲染"
