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
        p = subprocess.run([yaf, "--format", "json", *args], cwd=work,
                           stdin=subprocess.DEVNULL, capture_output=True, timeout=40,
                           env=dict(env, YAF_CONFIG=str(cfg)))
        assert p.returncode == code, (args, p.returncode, p.stderr)
        if not code:
            return json.loads(p.stdout)

    for host in dict.fromkeys((local,remote)):
        run("context","create","lab",host,host=host)
        run("context","checkout","lab",host=host)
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
    assert run("apply", "--dry-run")["changed"]
    assert run("projects") == []
    assert run("apply", "-m", "initial", host=remote)["revision"] == 1
    assert not run("apply")["changed"]
    target = ("project","example","target","left")
    rid = run(*target,"start",host=remote)["id"]
    assert run(*target,"status",rid[:8])["id"] == rid
    assert run(*target,"stop",host=remote)["runtime"] == "stopped"
    assert run(*target,"report",rid)["status"] == "absent"
    run(*target,"rm",rid,"-y")
    run("project","example","rm","-y")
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
