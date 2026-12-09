"""Local live bridge between Hermes and the NEXUS agency front-end.

Reads Hermes' SQLite state and gateway state, then exposes a JSON snapshot and
a Server-Sent Events stream on localhost only. Standard library only, so it
runs with the Python bundled inside tools/hermes/data/tools.

Usage:
    python agency/server/live.py
    HERMES_LIVE_PORT=8790 python agency/server/live.py
"""

from __future__ import annotations

import json
import os
import sqlite3
import sys
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", ".."))
HERMES_HOME = os.environ.get(
    "HERMES_HOME", os.path.join(ROOT, "tools", "hermes", "data")
)
DB_PATH = os.environ.get(
    "HERMES_STATE_DB", os.path.join(HERMES_HOME, "state.db")
)
GATEWAY_STATE_PATH = os.path.join(HERMES_HOME, "gateway_state.json")
HOST = os.environ.get("HERMES_LIVE_HOST", "127.0.0.1")
PORT = int(os.environ.get("HERMES_LIVE_PORT", "8790"))

ALLOWED_ORIGINS = {
    "http://127.0.0.1:5173",
    "http://localhost:5173",
    "http://127.0.0.1:4173",
    "http://localhost:4173",
}
ACTIVE_WINDOW = 180.0
TOOL_WINDOW = 150.0

ROLE_BY_NODE = {
    "core": "Hermes",
    "fast": "Fast",
    "architect": "Architect",
    "research": "Research",
    "reviewer": "Reviewer",
    "telegram": "Telegram",
    "toolbox": "Toolbox",
    "nous": "Nous Portal",
    "codex": "OpenAI Codex",
}

NODE_IDS = [
    "core",
    "nous",
    "codex",
    "architect",
    "research",
    "fast",
    "reviewer",
    "telegram",
    "toolbox",
]


def node_for(model: str | None, source: str | None) -> str:
    m = (model or "").lower()
    if "stepfun" in m:
        return "fast"
    if "tencent" in m:
        return "architect"
    if "meituan" in m or "longcat" in m:
        return "research"
    if "upstage" in m or "solar" in m:
        return "reviewer"
    if source == "telegram":
        return "telegram"
    return "core"


def clean(text: object, limit: int = 170) -> str:
    if text is None:
        return ""
    if not isinstance(text, str):
        try:
            text = json.dumps(text, ensure_ascii=False)
        except Exception:  # noqa: BLE001
            text = str(text)
    text = " ".join(text.split())
    return text[:limit] + ("..." if len(text) > limit else "")


def tool_detail(raw: str | None) -> str:
    if not raw:
        return ""
    try:
        data = json.loads(raw)
    except Exception:  # noqa: BLE001
        return clean(raw)
    if not isinstance(data, dict):
        return clean(data)
    for key in ("error", "message", "output", "stdout", "content", "result"):
        value = data.get(key)
        if value:
            detail = clean(value)
            code = data.get("exit_code")
            if code not in (None, 0):
                detail = f"{detail} (exit {code})"
            return detail
    return clean(data)


def connect() -> sqlite3.Connection:
    conn = sqlite3.connect(
        "file:" + DB_PATH + "?mode=ro", uri=True, timeout=2.0
    )
    conn.row_factory = sqlite3.Row
    conn.execute("PRAGMA busy_timeout=1500")
    return conn


def read_gateway() -> dict:
    info = {
        "online": False,
        "state": "unknown",
        "pid": None,
        "telegram": "unknown",
        "activeAgents": 0,
        "updatedAt": None,
        "heartbeatAt": None,
    }
    try:
        with open(GATEWAY_STATE_PATH, "r", encoding="utf-8") as handle:
            state = json.load(handle)
        info["state"] = state.get("gateway_state") or "unknown"
        info["pid"] = state.get("pid")
        info["activeAgents"] = state.get("active_agents") or 0
        info["updatedAt"] = state.get("updated_at")
        telegram = (state.get("platforms") or {}).get("telegram") or {}
        info["telegram"] = telegram.get("state") or "unknown"
    except Exception:  # noqa: BLE001
        pass

    try:
        conn = connect()
        try:
            row = conn.execute(
                "select pid, last_heartbeat from gateway_heartbeats "
                "order by last_heartbeat desc limit 1"
            ).fetchone()
        finally:
            conn.close()
        if row:
            beat = float(row["last_heartbeat"])
            info["heartbeatAt"] = beat
            info["pid"] = row["pid"]
            info["online"] = (time.time() - beat) < 90
    except Exception:  # noqa: BLE001
        pass

    return info


def read_sessions(now: float) -> list[dict]:
    conn = connect()
    try:
        rows = conn.execute(
            """
            select id, source, title, model, message_count, tool_call_count,
                   input_tokens, output_tokens, parent_session_id,
                   last_activity_at, last_activity_description
            from sessions
            where archived = 0
            order by last_activity_at desc
            limit 48
            """
        ).fetchall()
    finally:
        conn.close()

    sessions = []
    for row in rows:
        last = float(row["last_activity_at"] or 0)
        model = row["model"]
        node = node_for(model, row["source"])
        sessions.append(
            {
                "id": row["id"],
                "source": row["source"],
                "title": row["title"] or "Sesión sin título",
                "model": model,
                "node": node,
                "role": ROLE_BY_NODE.get(node, "Hermes"),
                "messages": row["message_count"] or 0,
                "toolCalls": row["tool_call_count"] or 0,
                "tokensIn": row["input_tokens"] or 0,
                "tokensOut": row["output_tokens"] or 0,
                "parentId": row["parent_session_id"],
                "lastAt": last,
                "activity": row["last_activity_description"] or "",
                "active": (now - last) < ACTIVE_WINDOW,
            }
        )
    return sessions


def read_events(limit: int = 26) -> list[dict]:
    conn = connect()
    try:
        rows = conn.execute(
            """
            select m.id, m.session_id, m.role, m.tool_name, m.content,
                   m.timestamp, s.model, s.source
            from messages m
            left join sessions s on s.id = m.session_id
            order by m.timestamp desc
            limit ?
            """,
            (limit,),
        ).fetchall()
    finally:
        conn.close()

    events = []
    for row in rows:
        role = row["role"]
        model = row["model"]
        node = node_for(model, row["source"])
        content = row["content"]
        tool = row["tool_name"]

        if role == "tool":
            kind = "tool"
            label = tool or "tool"
            detail = tool_detail(content)
        elif role == "user":
            kind = "prompt"
            label = "Prompt"
            detail = clean(content)
        elif role == "assistant":
            if content and content.strip():
                kind = "reply"
                label = "Respuesta"
                detail = clean(content)
            else:
                kind = "thinking"
                label = "Razonando"
                detail = ""
        elif role == "system":
            kind = "system"
            label = "Sistema"
            detail = clean(content)
        else:
            kind = "system"
            label = role or "evento"
            detail = clean(content)

        events.append(
            {
                "id": f"m{row['id']}",
                "sessionId": row["session_id"],
                "node": node,
                "role": ROLE_BY_NODE.get(node, "Hermes"),
                "kind": kind,
                "label": label,
                "tool": tool,
                "detail": detail,
                "at": float(row["timestamp"] or 0),
            }
        )
    return events


def read_delegations(limit: int = 8) -> list[dict]:
    conn = connect()
    try:
        rows = conn.execute(
            """
            select delegation_id, parent_session_id, state, dispatched_at,
                   completed_at, updated_at, task_json
            from async_delegations
            order by updated_at desc
            limit ?
            """,
            (limit,),
        ).fetchall()
    finally:
        conn.close()

    items = []
    for row in rows:
        task = {}
        try:
            task = json.loads(row["task_json"] or "{}")
        except Exception:  # noqa: BLE001
            task = {}
        goals = task.get("goals") or []
        goal = task.get("goal") or (goals[0] if goals else "")
        items.append(
            {
                "id": row["delegation_id"],
                "state": row["state"],
                "goal": clean(goal, 200),
                "goals": len(goals),
                "parentId": row["parent_session_id"],
                "dispatchedAt": float(row["dispatched_at"] or 0),
                "completedAt": (
                    float(row["completed_at"]) if row["completed_at"] else None
                ),
                "updatedAt": float(row["updated_at"] or 0),
            }
        )
    return items


def read_usage(limit: int = 8) -> list[dict]:
    conn = connect()
    try:
        rows = conn.execute(
            """
            select model,
                   sum(api_call_count) as calls,
                   sum(input_tokens) as tokens_in,
                   sum(output_tokens) as tokens_out,
                   max(last_seen) as last_seen
            from session_model_usage
            group by model
            order by last_seen desc
            limit ?
            """,
            (limit,),
        ).fetchall()
    finally:
        conn.close()

    usage = []
    for row in rows:
        node = node_for(row["model"], None)
        usage.append(
            {
                "model": row["model"],
                "node": node,
                "role": ROLE_BY_NODE.get(node, "Hermes"),
                "calls": row["calls"] or 0,
                "tokensIn": row["tokens_in"] or 0,
                "tokensOut": row["tokens_out"] or 0,
                "lastAt": float(row["last_seen"] or 0),
            }
        )
    return usage


def read_session_detail(session_id: str) -> dict | None:
    conn = connect()
    try:
        row = conn.execute(
            """
            select id, source, title, model, message_count, tool_call_count,
                   input_tokens, output_tokens, parent_session_id,
                   last_activity_at, last_activity_description,
                   started_at, ended_at
            from sessions where id = ?
            """,
            (session_id,),
        ).fetchone()
        if not row:
            return None

        messages = conn.execute(
            """
            select id, role, tool_name, content, timestamp, token_count
            from messages
            where session_id = ?
            order by timestamp desc
            limit 60
            """,
            (session_id,),
        ).fetchall()
    finally:
        conn.close()

    now = time.time()
    node = node_for(row["model"], row["source"])
    last = float(row["last_activity_at"] or 0)

    timeline = []
    for message in messages:
        role = message["role"]
        content = message["content"]
        tool = message["tool_name"]
        if role == "tool":
            kind = "tool"
            label = tool or "tool"
            detail = tool_detail(content)
        elif role == "user":
            kind = "prompt"
            label = "Prompt"
            detail = clean(content, 700)
        elif role == "assistant":
            if content and content.strip():
                kind = "reply"
                label = "Respuesta"
                detail = clean(content, 700)
            else:
                kind = "thinking"
                label = "Razonando"
                detail = ""
        else:
            kind = "system"
            label = role or "sistema"
            detail = clean(content, 700)
        timeline.append(
            {
                "id": f"m{message['id']}",
                "kind": kind,
                "label": label,
                "tool": tool,
                "detail": detail,
                "at": float(message["timestamp"] or 0),
                "tokens": message["token_count"],
            }
        )

    return {
        "session": {
            "id": row["id"],
            "source": row["source"],
            "title": row["title"] or "Sesión sin título",
            "model": row["model"],
            "node": node,
            "role": ROLE_BY_NODE.get(node, "Hermes"),
            "messages": row["message_count"] or 0,
            "toolCalls": row["tool_call_count"] or 0,
            "tokensIn": row["input_tokens"] or 0,
            "tokensOut": row["output_tokens"] or 0,
            "parentId": row["parent_session_id"],
            "lastAt": last,
            "activity": row["last_activity_description"] or "",
            "active": (now - last) < ACTIVE_WINDOW,
        },
        "messages": timeline,
    }


def build_activity(
    sessions: list[dict], events: list[dict], now: float
) -> dict:
    activity = {
        node: {"active": False, "lastTool": None, "lastAt": None, "events": 0}
        for node in NODE_IDS
    }
    latest_tool: dict[str, tuple[float, str]] = {}

    for event in events:
        node = event["node"]
        if now - event["at"] > TOOL_WINDOW:
            continue
        activity[node]["events"] = activity[node].get("events", 0) + 1
        if event["kind"] == "tool" and event["tool"]:
            prev = latest_tool.get(node)
            if not prev or event["at"] > prev[0]:
                latest_tool[node] = (event["at"], event["tool"])

    active_sessions = [s for s in sessions if s["active"]]
    for session in active_sessions:
        node = session["node"]
        activity[node]["active"] = True
        activity[node]["lastAt"] = session["lastAt"]
        if node in latest_tool:
            activity[node]["lastTool"] = latest_tool[node][1]

    if any(session["source"] == "subagent" for session in active_sessions):
        activity["nous"]["active"] = True
    if active_sessions:
        activity["core"]["active"] = True
        activity["codex"]["active"] = activity["codex"]["active"] or any(
            session["node"] == "core" for session in active_sessions
        )

    tool_events = [
        event
        for event in events
        if event["kind"] == "tool" and (now - event["at"]) < TOOL_WINDOW
    ]
    if tool_events:
        activity["toolbox"]["active"] = True
        activity["toolbox"]["lastTool"] = tool_events[0]["tool"]
        activity["toolbox"]["lastAt"] = tool_events[0]["at"]

    telegram_sessions = [
        session for session in active_sessions if session["source"] == "telegram"
    ]
    if telegram_sessions:
        activity["telegram"]["active"] = True
        activity["telegram"]["lastAt"] = telegram_sessions[0]["lastAt"]

    if latest_tool.get("fast"):
        activity["fast"]["lastTool"] = latest_tool["fast"][1]
    return activity


def snapshot() -> dict:
    now = time.time()
    gateway = read_gateway()
    sessions = read_sessions(now)
    events = read_events()
    delegations = read_delegations()
    usage = read_usage()
    activity = build_activity(sessions, events, now)
    active_sessions = [s for s in sessions if s["active"]]
    return {
        "generatedAt": now,
        "gateway": gateway,
        "sessions": sessions,
        "activeSessions": active_sessions,
        "events": events,
        "delegations": delegations,
        "usage": usage,
        "activity": activity,
    }


class Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def _cors(self) -> None:
        origin = self.headers.get("Origin")
        if origin in ALLOWED_ORIGINS:
            self.send_header("Access-Control-Allow-Origin", origin)
            self.send_header("Vary", "Origin")
        self.send_header("Access-Control-Allow-Methods", "GET, OPTIONS")
        self.send_header(
            "Access-Control-Allow-Headers", "Content-Type, Last-Event-ID"
        )

    def do_OPTIONS(self) -> None:  # noqa: N802
        self.send_response(204)
        self._cors()
        self.send_header("Content-Length", "0")
        self.end_headers()

    def do_GET(self) -> None:  # noqa: N802
        path = urlparse(self.path).path
        if path == "/api/health":
            self._json({"ok": True, "db": os.path.exists(DB_PATH)})
        elif path == "/api/snapshot":
            try:
                self._json(snapshot())
            except Exception as exc:  # noqa: BLE001
                self._json({"error": str(exc)}, status=500)
        elif path == "/api/session":
            session_id = (parse_qs(urlparse(self.path).query).get("id") or [""])[0]
            if not session_id:
                self._json({"error": "missing id"}, status=400)
                return
            try:
                detail = read_session_detail(session_id)
            except Exception as exc:  # noqa: BLE001
                self._json({"error": str(exc)}, status=500)
                return
            if not detail:
                self._json({"error": "session not found"}, status=404)
            else:
                self._json(detail)
        elif path == "/api/events":
            self._stream()
        else:
            self._json({"error": "not found"}, status=404)

    def _json(self, payload: dict, status: int = 200) -> None:
        body = json.dumps(payload, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self._cors()
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Cache-Control", "no-store")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _stream(self) -> None:
        self.send_response(200)
        self._cors()
        self.send_header("Content-Type", "text/event-stream; charset=utf-8")
        self.send_header("Cache-Control", "no-cache, no-transform")
        self.send_header("Connection", "keep-alive")
        self.send_header("X-Accel-Buffering", "no")
        self.end_headers()

        last_payload = None
        last_ping = time.time()
        try:
            while True:
                try:
                    data = snapshot()
                    payload = json.dumps(
                        data, ensure_ascii=False, separators=(",", ":")
                    )
                except Exception as exc:  # noqa: BLE001
                    payload = json.dumps({"error": str(exc)})

                if payload != last_payload:
                    chunk = f"event: snapshot\ndata: {payload}\n\n"
                    self.wfile.write(chunk.encode("utf-8"))
                    self.wfile.flush()
                    last_payload = payload
                    last_ping = time.time()
                elif time.time() - last_ping > 12:
                    self.wfile.write(b": ping\n\n")
                    self.wfile.flush()
                    last_ping = time.time()

                time.sleep(1.5)
        except (BrokenPipeError, ConnectionResetError, ConnectionAbortedError):
            return

    def log_message(self, fmt: str, *args: object) -> None:
        return

    def handle_one_request(self) -> None:
        try:
            super().handle_one_request()
        except (
            ConnectionResetError,
            ConnectionAbortedError,
            BrokenPipeError,
        ):
            self.close_connection = True


def main() -> None:
    if not os.path.exists(DB_PATH):
        print(f"[live] state.db not found at {DB_PATH}", file=sys.stderr)
        return
    try:
        sys.stdout.reconfigure(encoding="utf-8")
    except Exception:  # noqa: BLE001
        pass
    server = ThreadingHTTPServer((HOST, PORT), Handler)
    server.daemon_threads = True
    print(f"[live] Hermes bridge on http://{HOST}:{PORT}")
    print(f"[live] state.db: {DB_PATH}")
    print("[live] endpoints: /api/health  /api/snapshot  /api/events (SSE)")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()


if __name__ == "__main__":
    main()
