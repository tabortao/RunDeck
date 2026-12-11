#!/usr/bin/env python
"""Read and edit RunDeck's config.json without opening the interface.

    python apps.py list [--json]
    python apps.py add --name "X" --exe "D:\\x\\python.exe" [--args "-m app serve"]
                      [--dir D:\\x] [--url 127.0.0.1:8000] [--env "A=1;B=2"]
                      [--auto] [--policy never|on-failure|always]
                      [--delay 3] [--max 5]
    python apps.py remove (--id abc123 | --name "X")
    python apps.py show (--id abc123 | --name "X")

RunDeck watches config.json and adopts a change within about two seconds, so
an added app shows up in the list (stopped) while the app is running. Writes
are atomic: a temp file is renamed over the real one.
"""

import argparse
import json
import os
import secrets
import sys
import unicodedata
from pathlib import Path

POLICIES = ("never", "on-failure", "always")


def display_width(text: str) -> int:
    """Width in terminal cells, counting CJK as two."""
    return sum(2 if unicodedata.east_asian_width(c) in "WF" else 1 for c in text)


def pad(text: str, width: int) -> str:
    return text + " " * max(0, width - display_width(text))


def config_path() -> Path:
    base = os.environ.get("RUNDECK_HOME") or os.environ.get("APPDATA")
    if not base:
        sys.exit("RUNDECK_HOME or APPDATA must be set")
    return Path(base) / "RunDeck" / "config.json"


def load() -> dict:
    path = config_path()
    if not path.exists():
        return {"version": 1, "apps": [], "settings": {}}
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as err:
        sys.exit("config.json is not valid JSON (%s): %s" % (path, err))


def save(cfg: dict) -> None:
    path = config_path()
    path.parent.mkdir(parents=True, exist_ok=True)
    if path.exists():
        path.with_suffix(".json.bak").write_bytes(path.read_bytes())
    tmp = path.with_suffix(".json.tmp")
    tmp.write_text(json.dumps(cfg, ensure_ascii=False, indent=2), encoding="utf-8")
    os.replace(tmp, path)


def normalize_url(raw: str) -> str:
    u = (raw or "").strip().strip('"')
    if not u:
        return ""
    if u.lower().startswith(("http://", "https://")):
        return u
    if " " not in u:
        return "http://" + u
    return u


def new_id() -> str:
    return secrets.token_hex(4)


def find_app(cfg: dict, app_id: str, name: str) -> dict:
    for app in cfg.get("apps") or []:
        if app_id and app.get("id") == app_id:
            return app
        if name and app.get("name") == name:
            return app
    target = app_id or name
    sys.exit("no app matches %r" % target)


def cmd_list(args) -> int:
    apps = [a for a in (load().get("apps") or []) if a]
    if args.json:
        print(json.dumps(apps, ensure_ascii=False, indent=2))
        return 0
    if not apps:
        print("no apps yet")
        return 0
    width = max(display_width(a.get("name", "")) for a in apps)
    for a in apps:
        auto = "auto" if a.get("autoStart") else "manual"
        print(
            "%s  %-8s  %-10s  %s"
            % (pad(a.get("name", ""), width), auto, a.get("restartPolicy", "never"), a.get("url", "") or "-")
        )
        print("%s  %s %s" % (" " * width, a.get("exe", ""), a.get("args", "")))
    return 0


def cmd_add(args) -> int:
    exe = Path(args.exe).expanduser()
    if not exe.exists() and not args.allow_missing:
        sys.exit("executable not found: %s (pass --allow-missing to add anyway)" % exe)
    if args.policy not in POLICIES:
        sys.exit("--policy must be one of %s" % ", ".join(POLICIES))

    cfg = load()
    apps = cfg.setdefault("apps", [])
    if any(a and a.get("name") == args.name for a in apps):
        sys.exit("an app named %r already exists (remove it first, or pick another name)" % args.name)

    app = {
        "id": new_id(),
        "name": args.name.strip(),
        "exe": str(exe),
        "args": (args.args or "").strip(),
        "dir": (args.dir or "").strip(),
        "url": normalize_url(args.url),
        "env": (args.env or "").replace(";", "\n").strip(),
        "autoStart": bool(args.auto),
        "restartPolicy": args.policy,
        "restartDelaySec": max(1, int(args.delay)),
        "maxRestarts": max(0, int(args.max)),
    }
    apps.append(app)
    save(cfg)
    print(json.dumps({"ok": True, "app": app, "config": str(config_path())}, ensure_ascii=False))
    return 0


def cmd_remove(args) -> int:
    cfg = load()
    target = find_app(cfg, args.id, args.name)
    cfg["apps"] = [a for a in (cfg.get("apps") or []) if a and a.get("id") != target.get("id")]
    save(cfg)
    print(json.dumps({"ok": True, "removed": target.get("name"), "config": str(config_path())}, ensure_ascii=False))
    return 0


def cmd_show(args) -> int:
    cfg = load()
    print(json.dumps(find_app(cfg, args.id, args.name), ensure_ascii=False, indent=2))
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description="Read and edit RunDeck's config.json")
    sub = parser.add_subparsers(dest="cmd", required=True)

    p = sub.add_parser("list", help="list the apps RunDeck manages")
    p.add_argument("--json", action="store_true")
    p.set_defaults(func=cmd_list)

    p = sub.add_parser("add", help="add an app")
    p.add_argument("--name", required=True)
    p.add_argument("--exe", required=True)
    p.add_argument("--args", default="")
    p.add_argument("--dir", default="")
    p.add_argument("--url", default="")
    p.add_argument("--env", default="", help="KEY=VALUE, separated by semicolons")
    p.add_argument("--auto", action="store_true", help="start with RunDeck")
    p.add_argument("--policy", default="on-failure", choices=POLICIES)
    p.add_argument("--delay", default=3, help="seconds before a restart")
    p.add_argument("--max", default=5, help="restart cap, 0 for no limit")
    p.add_argument("--allow-missing", action="store_true", help="add a path that does not exist yet")
    p.set_defaults(func=cmd_add)

    for name, fn, text in (("remove", cmd_remove, "remove an app"), ("show", cmd_show, "print one app")):
        p = sub.add_parser(name, help=text)
        p.add_argument("--id", default="")
        p.add_argument("--name", default="")
        p.set_defaults(func=fn)

    args = parser.parse_args()
    if args.cmd in ("remove", "show") and not (getattr(args, "id", "") or getattr(args, "name", "")):
        parser.error("%s needs --id or --name" % args.cmd)
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
