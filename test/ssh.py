"""Loopback-only OpenSSH integration. Uses ephemeral keys and no agent."""
import getpass
import http.server
import json
import os
from pathlib import Path
import shlex
import shutil
import signal
import socket
import socketserver
import subprocess
import sys
import tempfile
import threading
import time

RUN = "ac33c8af-1111-4444-8444-333333333333"


class Handler(http.server.BaseHTTPRequestHandler):
    def address_string(self):
        return "local"

    def do_POST(self):
        if self.path != "/v1/runs/" + RUN + "/stop" or int(self.headers.get("Content-Length", 0)):
            self.send_error(400)
            return
        self.send_response(200)
        self.end_headers()
        self.wfile.write(json.dumps({"id": RUN, "phase": "finished"}).encode())

    def do_GET(self):
        data = {
            "/v1/version": {"api": "v1", "version": "test"},
            "/v1/runs/" + RUN: {"id": RUN, "phase": "running", "watchdog": {}},
            "/v1/runs/" + RUN + "/result": {"status": "absent", "report": None},
        }
        if self.path not in data:
            self.send_error(404)
            return
        body = json.dumps(data[self.path]).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


def check(yaf, path, run, bridge):
    with tempfile.TemporaryDirectory(dir="/tmp") as name:
        d = Path(name)
        for key in ["host", "user"]:
            subprocess.run(["ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", d/key], check=True)
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        # Only the single expected command is allowed. Never evaluate client text.
        expected = "yafd system dial-stdio --socket " + str(path)
        force = d/"command"
        force.write_text("#!/bin/sh\n[ \"$SSH_ORIGINAL_COMMAND\" = " + shlex.quote(expected)
                         + " ] || exit 29\nexec " + shlex.join(bridge) + "\n")
        force.chmod(0o700)
        config = d/"sshd_config"
        config.write_text(f"""ListenAddress 127.0.0.1
Port {port}
HostKey {d}/host
PidFile {d}/pid
AuthorizedKeysFile {d}/user.pub
StrictModes no
AllowUsers {getpass.getuser()}
AuthenticationMethods publickey
PasswordAuthentication no
DisableForwarding yes
PermitTTY no
ForceCommand {force}
""")
        (d/"client").write_text(f"""Host testlab
  HostName 127.0.0.1
  Port {port}
  IdentityFile {d}/user
  IdentityAgent none
  IdentitiesOnly yes
  BatchMode yes
  UserKnownHostsFile {d}/known
  GlobalKnownHostsFile /dev/null
  StrictHostKeyChecking yes
""")
        ssh = d/"ssh"
        ssh.write_text(f'#!/bin/sh\nexec {shutil.which("ssh")} -F {d}/client "$@"\n')
        ssh.chmod(0o700)
        env = dict(os.environ, PATH=name+":"+os.environ["PATH"], YAF_CONFIG=name+"/cfg",
                   YAF_CONTEXT="", YAF_HOST="")

        def call(*args, code=0):
            p = subprocess.run([yaf, *args], env=env, capture_output=True, timeout=15)
            assert p.returncode == code, (args, p.returncode, p.stderr)
            return p.stdout

        call("context", "create", "local", "--host", "unix://" + str(path))
        call("context", "create", "remote", "--host", "ssh://testlab" + str(path))
        call("context", "use", "remote")
        assert call("context", "show") == b"remote\n"
        with subprocess.Popen([shutil.which("sshd") or "/usr/sbin/sshd", "-D", "-e", "-f", config]) as proc:
            try:
                for _ in range(100):
                    if (d/"pid").exists() or proc.poll() is not None:
                        break
                    time.sleep(0.03)
                assert proc.poll() is None
                if run is None:
                    from lifecycle import exercise
                    pub = (d/"host.pub").read_text()
                    (d/"known").write_text(f"[127.0.0.1]:{port} {pub}")
                    exercise(yaf, d, "unix://" + str(path), "ssh://testlab" + str(path), env)
                    return
                args = ["run", "inspect", run, "--format", "json"]
                call(*args, code=3)
                pub = (d/"host.pub").read_text()
                (d/"known").write_text(f"[127.0.0.1]:{port} {pub}")
                local = json.loads(call("-c", "local", *args))
                remote = json.loads(call(*args))
                assert local["id"] == remote["id"] == run
                for field in ("phase", "runtime", "state_id", "result"):
                    assert local.get(field) == remote.get(field)
                with subprocess.Popen([yaf, "run", "watch", run, "--format", "json"],
                                      env=env, stdout=subprocess.PIPE) as watch:
                    try:
                        import select
                        assert select.select([watch.stdout], [], [], 10)[0]
                        assert json.loads(watch.stdout.readline())["id"] == run
                        watch.send_signal(signal.SIGINT)
                        assert watch.wait(timeout=5) == 130
                    finally:
                        if watch.poll() is None:
                            watch.kill()
                if bridge[0] == sys.executable:
                    for context in ("remote", "local"):
                        stopped = json.loads(call("-c", context, "stop", run, "--format", "json"))
                        assert stopped["phase"] == "finished"
                call("context", "use", "local")
                assert call("context", "show") == b"local\n"
            finally:
                proc.terminate()


if __name__ == "__main__":
    if sys.argv[1] == "relay":
        with socket.socket(socket.AF_UNIX) as s:
            s.connect(sys.argv[2])
            while True:
                data = sys.stdin.buffer.read1(65536)
                if not data:
                    break
                s.sendall(data)
                if b"\r\n\r\n" in data:
                    break
            with s.makefile("rb") as source:
                shutil.copyfileobj(source, sys.stdout.buffer)
    elif len(sys.argv) == 5:
        _, yaf, daemon, path, run = sys.argv
        check(yaf, path, run, [str(Path(daemon).resolve()), "system", "dial-stdio", "--socket", path])
    else:
        with tempfile.TemporaryDirectory(dir="/tmp") as tmp:
            path = tmp + "/api.sock"
            with socketserver.UnixStreamServer(path, Handler) as server:
                threading.Thread(target=server.serve_forever, daemon=True).start()
                try:
                    check(sys.argv[1], path, RUN, [sys.executable, str(Path(__file__).resolve()), "relay", path])
                finally:
                    server.shutdown()
