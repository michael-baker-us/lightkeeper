"""Exercise automatic service startup and retirement using private sockets."""
import fcntl
import json
import os
from pathlib import Path
import pty
import select
import struct
import subprocess
import tempfile
import termios
import time

binary = "./build/portside"


class Dashboard:
    def __init__(self, env, *args):
        self.fd, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 30, 130, 0, 0))
        self.p = subprocess.Popen([binary, *args], env=env, stdin=slave, stdout=slave, stderr=slave)
        os.close(slave)

    def expect(self, marker):
        end = time.monotonic() + 6
        data = b""
        while marker not in data:
            left = end - time.monotonic()
            assert left > 0 and select.select([self.fd], [], [], left)[0], (marker, data[-320:])
            data += os.read(self.fd, 65536)

    def close(self):
        try:
            if self.p.poll() is None:
                os.write(self.fd, b"q")
                # Drain through the alternate-screen exit. A large frame can
                # otherwise fill the PTY buffer and block terminal restoration.
                self.expect(b"\x1b[?1049l")
            assert self.p.wait(timeout=4) == 0
        finally:
            os.close(self.fd)


with tempfile.TemporaryDirectory(dir="/tmp") as root:
    def home(name):
        return dict(os.environ, TERM="xterm-256color", NO_COLOR="1", PORTSIDE_HOME=root + "/" + name)

    def socket(env):
        return Path(env["PORTSIDE_HOME"]) / "portside.sock"

    passive, live = home("passive"), home("live")
    assert subprocess.check_output([binary, "ls", "--json"], env=passive)
    assert subprocess.check_output([binary, "--demo", "ls"], env=passive)
    dashboards = []
    try:
        first = Dashboard(passive, "--read-only", "--hide-protected")
        dashboards.append(first)
        first.expect(b"Direct scan")
        assert not Path(passive["PORTSIDE_HOME"]).exists()
        os.write(first.fd, b"m")
        first.expect(b"LIVE")
        assert socket(passive).is_socket()

        # Two cold starts must converge on the same service. Closing the first
        # terminal must leave the other dashboard's socket and revisions intact.
        for _ in range(2):
            dashboards.append(Dashboard(live))
        for dashboard in dashboards[1:]:
            dashboard.expect(b"LIVE")
        inode = socket(live).stat().st_ino
        dashboards.pop(1).close()
        os.write(dashboards[-1].fd, b"m")
        dashboards[-1].expect(b"READ ONLY")
        os.write(dashboards[-1].fd, b"m")
        dashboards[-1].expect(b"LIVE")
        assert socket(live).stat().st_ino == inode
        for env in [passive, live]:
            snap = json.loads(subprocess.check_output([binary, "ls", "--json"], env=env))
            assert snap["sequence"] > 0 and not snap["partial"]
    finally:
        for dashboard in dashboards:
            dashboard.close()

    deadline = time.monotonic() + 20
    while any(socket(env).exists() for env in (passive, live)):
        assert time.monotonic() < deadline, "idle service did not exit"
        time.sleep(.2)
    print("Single-tab live startup, read-only switch, concurrent reuse and idle exit passed")
