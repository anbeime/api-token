"""TBox (百宝箱) 开放平台凭证同步 - 将 TBox API token 注册到 Gateway"""

from __future__ import annotations

import json
import logging
import time
from pathlib import Path

import requests

from autoteam.config import (
    TBOX_API_KEY,
    TBOX_APP_ID,
    TBOX_BASE_URL,
    TBOX_CONCURRENCY,
    TBOX_GROUP,
    TBOX_NAME,
    TBOX_PRIORITY,
    TBOX_RATE_MULTIPLIER,
    TBOX_USER_ID,
)
from autoteam.textio import read_text, write_text

logger = logging.getLogger(__name__)

_TIMEOUT = 15
_GATEWAY_TOKEN_FILE = Path(__file__).parent.parent.parent / "gateway_token.json"

_EXTRA_MANAGED = "autoteam_managed"
_EXTRA_SOURCE = "autoteam_source"
_EXTRA_KIND = "autoteam_kind"
_EXTRA_LAST_SYNC_AT = "autoteam_last_sync_at"
_EXTRA_TBOX_APP_ID = "tbox_app_id"
_EXTRA_TBOX_USER_ID = "tbox_user_id"

_KIND_TBOX = "tbox"


def _excerpt(text: str | bytes | None, limit: int = 200) -> str:
    value = text.decode("utf-8", errors="ignore") if isinstance(text, bytes) else str(text or "")
    return value.strip().replace("\n", " ")[:limit]


def _gateway_api_base() -> str:
    from autoteam.config import SUB2API_URL

    base = (SUB2API_URL or "").strip().rstrip("/")
    if base.endswith("/api/v1"):
        return base
    if base.endswith("/api"):
        return f"{base}/v1"
    return f"{base}/api/v1"


def _gateway_login() -> str:
    from autoteam.config import SUB2API_EMAIL, SUB2API_PASSWORD

    url = f"{_gateway_api_base()}/auth/login"
    resp = requests.post(
        url,
        json={"email": SUB2API_EMAIL, "password": SUB2API_PASSWORD},
        timeout=_TIMEOUT,
    )
    if resp.status_code != 200:
        raise RuntimeError(f"[TBox] Gateway 登录失败: HTTP {resp.status_code} {_excerpt(resp.text)}")
    payload = resp.json()
    data = payload if isinstance(payload, dict) else {}
    token = (data.get("access_token") or data.get("data", {}).get("access_token") or "").strip()
    if not token:
        raise RuntimeError("[TBox] Gateway 登录成功但未返回 access_token")
    return token


def _request(method: str, path: str, *, token: str | None = None, label: str, **kwargs):
    url = f"{_gateway_api_base()}{path}"
    headers = dict(kwargs.pop("headers", {}) or {})
    if token:
        headers["Authorization"] = f"Bearer {token}"
    resp = requests.request(method, url, headers=headers, timeout=_TIMEOUT, **kwargs)

    try:
        payload = resp.json()
    except Exception as exc:
        raise RuntimeError(f"[TBox] {label}返回非 JSON: {_excerpt(resp.text)}") from exc

    if resp.status_code != 200:
        message = payload.get("message") or payload.get("detail") or _excerpt(resp.text)
        raise RuntimeError(f"[TBox] {label}失败: HTTP {resp.status_code} {message}")

    return payload.get("data") if isinstance(payload, dict) else payload


def _list_gateway_accounts(token: str) -> list[dict]:
    items = []
    page = 1
    while True:
        data = _request(
            "GET",
            "/admin/accounts",
            token=token,
            label="获取账号列表",
            params={"page": page, "page_size": 200, "sort_by": "id", "sort_order": "asc"},
        )
        page_items = data.get("items") if isinstance(data, dict) else None
        if not isinstance(page_items, list):
            break
        items.extend(page_items)
        total = int(data.get("total") or 0) if isinstance(data, dict) else 0
        if not page_items or len(items) >= total:
            break
        page += 1
    return items


def _is_managed(item: dict) -> bool:
    extra = item.get("extra") or {}
    if not isinstance(extra, dict):
        return False
    return bool(extra.get(_EXTRA_MANAGED)) or extra.get(_EXTRA_SOURCE) == "autoteam"


def _resolve_tbox_group_ids(token: str, group_spec: str | None = None) -> list[int]:
    spec = str(group_spec if group_spec is not None else TBOX_GROUP or "").strip()
    if not spec:
        return []

    data = _request("GET", "/admin/groups/all", token=token, label="获取分组列表")
    groups = data if isinstance(data, list) else []

    by_name = {}
    for g in groups:
        if isinstance(g, dict):
            name = str(g.get("name") or "").strip().lower()
            if name:
                by_name[name] = g

    parts = [p.strip() for p in spec.replace("，", ",").split(",") if p.strip()]
    resolved = []
    seen = set()
    for part in parts:
        g = by_name.get(part.lower())
        if not isinstance(g, dict):
            logger.warning("[TBox] 未找到分组: %s", part)
            continue
        try:
            gid = int(g.get("id") or 0)
        except (TypeError, ValueError):
            continue
        if gid > 0 and gid not in seen:
            seen.add(gid)
            resolved.append(gid)
    return resolved


def verify_tbox_config() -> bool:
    if not TBOX_API_KEY:
        logger.warning("[TBox] 未配置 TBOX_API_KEY")
        return False
    return True


def sync_to_gateway():
    """将 TBox 凭证注册/更新到 Gateway"""
    from autoteam.config import SUB2API_URL

    if not SUB2API_URL:
        logger.warning("[TBox] 未配置 SUB2API_URL，跳过同步")
        return {"skipped": True, "reason": "SUB2API_URL 未配置"}

    if not TBOX_API_KEY:
        logger.warning("[TBox] 未配置 TBOX_API_KEY，跳过同步")
        return {"skipped": True, "reason": "TBOX_API_KEY 未配置"}

    token = _gateway_login()
    group_ids = _resolve_tbox_group_ids(token)
    remote_accounts = _list_gateway_accounts(token)

    tbox_managed = [a for a in remote_accounts if _is_managed(a) and a.get("name") == TBOX_NAME]

    credentials = {
        "api_key": TBOX_API_KEY,
        "base_url": TBOX_BASE_URL,
    }
    extra = {
        _EXTRA_MANAGED: True,
        _EXTRA_SOURCE: "autoteam",
        _EXTRA_KIND: _KIND_TBOX,
        _EXTRA_LAST_SYNC_AT: int(time.time()),
    }
    if TBOX_APP_ID:
        extra[_EXTRA_TBOX_APP_ID] = TBOX_APP_ID
    if TBOX_USER_ID:
        extra[_EXTRA_TBOX_USER_ID] = TBOX_USER_ID

    payload = {
        "name": TBOX_NAME,
        "platform": "openai",
        "type": "upstream",
        "credentials": credentials,
        "extra": extra,
        "concurrency": TBOX_CONCURRENCY,
        "priority": TBOX_PRIORITY,
        "rate_multiplier": TBOX_RATE_MULTIPLIER,
    }
    if group_ids:
        payload["group_ids"] = group_ids

    if tbox_managed:
        existing = tbox_managed[0]
        merged_extra = dict(existing.get("extra") or {})
        merged_extra.update(extra)
        merged_credentials = dict(existing.get("credentials") or {})
        merged_credentials.update(credentials)
        _request(
            "PUT",
            f"/admin/accounts/{existing['id']}",
            token=token,
            label="更新 TBox 账号",
            json={
                "name": TBOX_NAME,
                "credentials": merged_credentials,
                "extra": merged_extra,
                "concurrency": TBOX_CONCURRENCY,
                "priority": TBOX_PRIORITY,
                "rate_multiplier": TBOX_RATE_MULTIPLIER,
            },
        )
        logger.info("[TBox] 已更新 Gateway 中的 TBox 账号 (id=%s)", existing.get("id"))
        result = {"action": "updated", "account_id": existing.get("id")}
    else:
        created = _request("POST", "/admin/accounts", token=token, label="创建 TBox 账号", json=payload)
        account_id = created.get("id") if isinstance(created, dict) else None
        logger.info("[TBox] 已在 Gateway 中创建 TBox 账号 (id=%s)", account_id)
        result = {"action": "created", "account_id": account_id}

    _save_gateway_token(token)
    return result


def _save_gateway_token(token: str):
    data = {"token": token, "updated_at": int(time.time())}
    write_text(_GATEWAY_TOKEN_FILE, json.dumps(data, indent=2))


def _load_gateway_token() -> str | None:
    if not _GATEWAY_TOKEN_FILE.exists():
        return None
    try:
        data = json.loads(read_text(_GATEWAY_TOKEN_FILE))
        return (data.get("token") or "").strip() or None
    except Exception:
        return None
