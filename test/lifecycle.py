"""Integration with a disposable fixture daemon supplied by the test operator."""
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
import tempfile
import time


def exercise(yaf, root, local, remote, env):
    work = root / "example"
    work.mkdir()
    template = work / "yafuzzer.toml"

    def run(*args, host=local, code=0):
        cfg = root / ("first" if host == local else "second")
        p = subprocess.run([yaf, "--format", "json", "-H", host, *args], cwd=work,
                           stdin=subprocess.DEVNULL, capture_output=True, timeout=40,
                           env=dict(env, YAF_CONFIG=str(cfg)))
        assert p.returncode == code, (args, p.returncode, p.stderr)
        if not code:
            return json.loads(p.stdout)

    run("init")
    run("init", code=2)
    data = b'''version = 1
[project]
name = "example"
sources = ["src"]
[targets.left]
limit = "5m"
corpus = "seeds"
dictionary = "tokens"
[targets.right]
'''
    template.write_bytes(data)
    for folder in ["src", "seeds"]:
        (work / folder).mkdir()
    src = work / "src" / "example"
    src.write_bytes(b"abc")
    (work / "seeds" / "sample").write_bytes(b"abc")
    (work / "tokens").write_bytes(b"tokens")
    run("validate")
    assert run("diff")["missing_objects"] == 2
    assert not run("apply", "--dry-run")["applied"]
    assert run("project", "ls") == []
    first = run("apply", host=remote)
    assert first["applied"] and first["unique_objects"] == 2
    state = first["targets"][0]["state_id"]
    assert run("apply")["missing_objects"] == 0
    src.write_bytes(b"changed")
    assert run("diff")["upload_bytes"] == 7
    a = run("start", "left", "--limit", "0", host=remote)
    try:
        assert a["state_id"] == state and a["limit_seconds"] == 0
        run("run", "start", "left", code=7)
        run("restart", a["id"], code=6)
        run("rm", a["id"], "--yes", code=6)
        b = run("apply", "left")["targets"][0]
        assert b["state_id"] != state and b["revision"] == 2
        assert run("run", "inspect", a["id"])["state_id"] == state
    finally:
        run("run", "stop", a["id"])
    run("start", "left", "--reuse-corpus", code=6)
    newer = run("start", "left")
    try:
        assert newer["limit_seconds"] == 300 and newer["state_id"] == b["state_id"]
    finally:
        run("stop", newer["id"], host=remote)
    src.write_bytes(b"abc")
    assert run("apply", "left")["targets"][0]["revision"] == 3
    run("start", "left", "--reuse-corpus", code=6)
    again = run("restart", a["id"], "--limit", "2m")
    try:
        assert again["state_id"] == state and again["id"] != a["id"]
    finally:
        run("stop", again["id"])
    src.unlink()
    child = run("start", "left", "--reuse-corpus")
    try:
        assert child["parent_run_id"] == again["id"]
    finally:
        run("stop", child["id"])
    run("rm", child["id"], code=2)
    assert run("rm", child["id"], "--yes", host=remote)["removed"]
    assert template.read_bytes() == data


def main():
    yaf, daemon = map(lambda p: str(Path(p).resolve()), sys.argv[1:3])
    with tempfile.TemporaryDirectory(dir="/tmp") as name:
        d = Path(name)
        path = str(d / "api.sock")
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            addr = "127.0.0.1:" + str(sock.getsockname()[1])
        ssh_only = "--ssh" in sys.argv
        if ssh_only:
            addr = ""
        cfg = d / "config.toml"
        cfg.write_text(f'socket="{path}"\ndata_dir="{d}/data"\nlisten="{addr}"\nmax_runs=1\n')
        with subprocess.Popen([daemon, "-config", cfg]) as proc:
            try:
                for _ in range(100):
                    if Path(path).exists():
                        break
                    time.sleep(.05)
                if ssh_only:
                    from ssh import check
                    check(yaf, path, None, [daemon, "system", "dial-stdio", "--socket", path])
                else:
                    exercise(yaf, d, "unix://" + path, "http://" + addr, os.environ)
            finally:
                proc.terminate()
                proc.wait(timeout=20)


if __name__ == "__main__":
    main()
