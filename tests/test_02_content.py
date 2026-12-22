"""场景 02 · 内容契约（匿名可读）。

不依赖 01——内容本来就是公开的，匿名读不到才是 bug。
断言取实际返回值，不写死条数：内容改了测试不用跟着改。
"""

from __future__ import annotations

import requests


def test_content_is_anonymous(http: requests.Session, prov: str) -> None:
    """GET /content 可匿名取。"""
    resp = http.get(f"{prov}/content", timeout=20)
    assert resp.status_code == 200, resp.text[:300]


def test_content_contract(http: requests.Session, prov: str, content: dict) -> None:
    """四类内容齐全、version=3、有招生中的班；众包任务面已下线（不再下发 tasks / taskProgress）。"""
    assert content.get("version") == 3, f"version={content.get('version')}"
    for key in ("courses", "cohorts", "examples", "lessons"):
        assert isinstance(content.get(key), list) and content[key], f"{key} 缺失或为空"
    for gone in ("tasks", "taskProgress"):
        assert gone not in content, f"{gone} 应已随众包任务面下线"
    recruiting = [c for c in content["cohorts"] if c.get("status") == "recruiting"]
    assert recruiting, "没有招生中的班，报名场景无从谈起"


def test_other_public_endpoints(http: requests.Session, prov: str) -> None:
    """/cohorts、/courses、/healthz 同样匿名可读；/tasks 已下线（404）。"""
    for path in ("/cohorts", "/courses", "/healthz"):
        resp = http.get(f"{prov}{path}", timeout=20)
        assert resp.status_code == 200, f"GET {path} 期望 200，实得 {resp.status_code}"
    gone = http.get(f"{prov}/tasks", timeout=20)
    assert gone.status_code == 404, f"GET /tasks 期望 404，实得 {gone.status_code}"


def test_preflight_returns_204(http: requests.Session, prov: str, lite: str) -> None:
    """浏览器带 Authorization 前必先问一次 OPTIONS；不处理会被前端误判成未登录。"""
    resp = http.options(
        f"{prov}/enroll",
        headers={
            "Origin": lite,
            "Access-Control-Request-Method": "POST",
            "Access-Control-Request-Headers": "authorization",
        },
        timeout=20,
    )
    assert resp.status_code == 204, f"预检期望 204，实得 {resp.status_code}"


def test_preflight_allows_authorization_header(
    http: requests.Session, prov: str, lite: str
) -> None:
    """预检必须显式放行 Authorization 头，否则浏览器不会真发请求。"""
    resp = http.options(
        f"{prov}/enroll",
        headers={
            "Origin": lite,
            "Access-Control-Request-Method": "POST",
            "Access-Control-Request-Headers": "authorization",
        },
        timeout=20,
    )
    allowed = resp.headers.get("Access-Control-Allow-Headers", "")
    assert "authorization" in allowed.lower(), (
        f"预检未允许 Authorization 头，实得 {allowed!r}"
    )
