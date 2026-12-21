"""端到端测试的「栈控」：起停身份云 / 本地网关 / provider / lite 静态站。

对应原 ``tests/lib/stack.sh``。设计约定保持不变：

- 端口被占用直接报错，不「就着」已有进程跑——否则断言会打到上一次残留的
  进程上，结果看着是绿的，其实测的不是刚构建的东西；
- 身份云必须是真源码构建的二进制：注册场景要真签发 JWT、真回 ``sub``，
  桩替不掉这两件事。
"""

from __future__ import annotations

import os
import socket
import subprocess
import time
from pathlib import Path

import requests

TESTS_ROOT = Path(__file__).resolve().parent
QTCLASS_ROOT = TESTS_ROOT.parent
TOOLS_DIR = TESTS_ROOT / "tools"

AUTH_PORT = int(os.environ.get("E2E_AUTH_PORT", "18090"))
GW_PORT = int(os.environ.get("E2E_GW_PORT", "18080"))
PROV_PORT = int(os.environ.get("E2E_PROV_PORT", "18081"))
LITE_PORT = int(os.environ.get("E2E_LITE_PORT", "18096"))

ADMIN_PASSWORD = os.environ.get("E2E_ADMIN_PASSWORD", "admin123")

AUTH_URL = f"http://127.0.0.1:{AUTH_PORT}"
GW_URL = f"http://127.0.0.1:{GW_PORT}"
PROV_URL = f"http://127.0.0.1:{PROV_PORT}"
LITE_URL = f"http://127.0.0.1:{LITE_PORT}"


def auth_src() -> Path:
    """身份云 provider 源码目录；``QTCLOUD_AUTH_SRC`` 可覆盖。"""
    env = os.environ.get("QTCLOUD_AUTH_SRC")
    if env:
        return Path(env)
    # qtclass 在 <root>/domains/quanttide-course/apps/qtclass，故上溯四级到 <root>
    return QTCLASS_ROOT.parents[3] / "domains/quanttide-auth/apps/qtcloud-auth/src/provider"


def _port_in_use(port: int) -> bool:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.settimeout(0.3)
        return sock.connect_ex(("127.0.0.1", port)) == 0


def require_free_port(port: int, who: str) -> None:
    if _port_in_use(port):
        raise RuntimeError(
            f"端口 {port} 已被占用（{who}）。可能有上次没停的进程——先停掉再跑：\n"
            f"  ss -ltnp | grep :{port}"
        )


def wait_http(url: str, tries: int = 60) -> bool:
    """只认「连得上」：不看状态码，因为 /userinfo 这类端点无凭据时本就是 401。"""
    for _ in range(tries):
        try:
            requests.get(url, timeout=2)
            return True
        except requests.RequestException:
            time.sleep(0.5)
    return False


class Stack:
    """一次会话内的完整本地栈。"""

    def __init__(self, work: Path):
        self.work = Path(work)
        for sub in ("pids", "logs", "bin"):
            (self.work / sub).mkdir(parents=True, exist_ok=True)
        (self.work / "store").mkdir(parents=True, exist_ok=True)
        self._procs: dict[str, subprocess.Popen] = {}

    # ── 落点 ──

    @property
    def store_path(self) -> Path:
        return self.work / "store" / "enrollments.json"

    def log_path(self, name: str) -> Path:
        return self.work / "logs" / f"{name}.log"

    def _spawn(self, name: str, argv: list[str], cwd: Path | None = None, env: dict | None = None) -> None:
        log = open(self.log_path(name), "ab")
        merged = {**os.environ, **(env or {})}
        self._procs[name] = subprocess.Popen(
            argv,
            cwd=str(cwd) if cwd else None,
            env=merged,
            stdout=log,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )

    def _build(self, argv: list[str], cwd: Path, env: dict | None = None) -> None:
        with open(self.log_path("build"), "ab") as log:
            subprocess.run(
                argv,
                cwd=str(cwd),
                env={**os.environ, **(env or {})},
                stdout=log,
                stderr=subprocess.STDOUT,
                check=True,
            )

    def _wait(self, name: str, url: str) -> None:
        if wait_http(url):
            return
        tail = ""
        try:
            tail = self.log_path(name).read_text(errors="replace")[-800:]
        except OSError:
            pass
        raise RuntimeError(f"{name} 没起来，日志 {self.log_path(name)}：\n{tail}")

    # ── 构建 ──

    def build(self) -> None:
        src = auth_src()
        if not (src / "go.mod").is_file():
            raise RuntimeError(
                f"找不到身份云源码：{src}\n"
                "用 QTCLOUD_AUTH_SRC=/path/to/qtcloud-auth/src/provider 指定。\n"
                "为什么必须真身份云：注册场景要真签发 JWT、真回 sub，桩替不掉这两件事。"
            )
        self._build(["go", "build", "-o", str(self.work / "bin" / "qtcloud-auth"), "./cmd/server"], src)
        self._build(["go", "build", "-o", str(self.work / "bin" / "gateway"), "./gateway"], TOOLS_DIR)
        self._build(
            ["go", "build", "-o", str(self.work / "bin" / "qtclass-provider"), "./cmd/server"],
            QTCLASS_ROOT / "src" / "provider",
        )

    def build_lite(self) -> None:
        """构建 lite。必须把两个基址指到本地栈——否则产物打的是线上接口，
        页面只会报「内容加载失败」，而测试看起来像前端坏了。

        两个变量的前缀不一样，是仓库约定而非笔误：内容基址读
        ``VITE_QTCLASS_API_BASE_URL``，身份基址读 ``QTCLOUD_AUTH_BASE_URL``
        （见 src/lite/vite.config.ts 的 injectEnv），传错了不会报错，
        只会让登录态静默失效。
        """
        lite = QTCLASS_ROOT / "src" / "lite"
        if not (lite / "node_modules").is_dir():
            self._build(["npm", "ci"], lite)
        self._build(
            ["npm", "run", "build"],
            lite,
            env={
                "VITE_QTCLASS_API_BASE_URL": PROV_URL,
                "QTCLOUD_AUTH_BASE_URL": f"{GW_URL}/qtcloud-auth",
            },
        )

    # ── 启停 ──

    def start(self) -> None:
        self.build()

        require_free_port(AUTH_PORT, "身份云")
        pem = self.work / "auth-key.pem"
        if not pem.is_file():
            subprocess.run(
                ["openssl", "genpkey", "-algorithm", "RSA", "-pkeyopt", "rsa_keygen_bits:2048", "-out", str(pem)],
                check=True,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
            )
        import base64

        self._spawn(
            "auth",
            [str(self.work / "bin" / "qtcloud-auth")],
            env={
                "DB_SQLITE_DSN": ":memory:",
                "LISTEN_ADDR": f"127.0.0.1:{AUTH_PORT}",
                "JWT_PRIVATE_KEY": base64.b64encode(pem.read_bytes()).decode(),
                "ADMIN_PASSWORD": ADMIN_PASSWORD,
            },
        )
        self._wait("auth", f"{AUTH_URL}/userinfo")

        require_free_port(GW_PORT, "本地网关")
        self._spawn(
            "gateway",
            [
                str(self.work / "bin" / "gateway"),
                "-listen", f"127.0.0.1:{GW_PORT}",
                "-auth", AUTH_URL,
                "-learn-fixture", str(QTCLASS_ROOT / "tests" / "fixtures" / "sample-content" / "learn" / "classes.json"),
            ],
        )
        self._wait("gateway", f"{GW_URL}/qtcloud-auth/userinfo")

        self.start_provider()

    def start_provider(self) -> None:
        require_free_port(PROV_PORT, "qtclass-provider")
        self._spawn(
            "provider",
            [str(self.work / "bin" / "qtclass-provider")],
            env={
                "QTCLASS_API_BASE_URL": GW_URL,
                "LISTEN_ADDR": f"127.0.0.1:{PROV_PORT}",
                "QTCLASS_CONTENT_DIR": str(QTCLASS_ROOT / "tests" / "fixtures" / "sample-content"),
            },
        )
        self._wait("provider", f"{PROV_URL}/healthz")

    def restart_provider(self) -> None:
        self.stop("provider")
        self.start_provider()

    def start_lite(self) -> None:
        """起 lite 静态站。已起则直接返回——多个浏览器场景共用一个站。"""
        if "static" in self._procs and self._procs["static"].poll() is None:
            return
        self.build_lite()
        require_free_port(LITE_PORT, "lite 静态站")
        self._build(["go", "build", "-o", str(self.work / "bin" / "static"), "./static"], TOOLS_DIR)
        self._spawn(
            "static",
            [
                str(self.work / "bin" / "static"),
                "-listen", f"127.0.0.1:{LITE_PORT}",
                "-dir", str(QTCLASS_ROOT / "src" / "lite" / "dist"),
            ],
        )
        self._wait("static", f"{LITE_URL}/")

    def stop(self, name: str) -> None:
        proc = self._procs.pop(name, None)
        if proc is None or proc.poll() is not None:
            return
        proc.terminate()
        try:
            proc.wait(timeout=4)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait(timeout=4)

    def stop_all(self) -> None:
        for name in list(self._procs):
            self.stop(name)

    def status(self) -> dict[str, str]:
        return {
            name: ("在跑" if proc.poll() is None else "已退出")
            for name, proc in self._procs.items()
        }
