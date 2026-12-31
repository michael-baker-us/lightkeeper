"""Measure local builds, using a new empty service directory and no mutations."""
import fcntl
import json
import os
import pty
import statistics
import struct
import subprocess
import tempfile
import termios
import threading
import time
from pathlib import Path

CLI = "build/lightkeeper"
APP = "build/Lightkeeper.app/Contents/MacOS/Lightkeeper"


def latency(env):
    samples = []
    for _ in range(16):
        start = time.perf_counter()
        raw = subprocess.check_output([CLI, "ls", "--json"], env=env)
        samples.append((time.perf_counter() - start) * 1000)
    snapshot = json.loads(raw)
    ports = {e["port"] for t in snapshot["targets"] for e in t["endpoints"]}
    print(f'{len(snapshot["targets"])} owners, {len(ports)} ports, sequence {snapshot["sequence"]}')
    print(f"median {statistics.median(samples):.2f} ms, max {max(samples):.2f} ms", flush=True)


def sample(processes, title, seconds):
    args = ["ps", "-p", ",".join(str(p.pid) for p in processes), "-o", "pid,rss,time,comm"]
    print(f"{title} · {seconds}s", flush=True)
    for delay in (0, seconds):
        time.sleep(delay)
        for process in processes:
            if process.poll() is not None:
                raise RuntimeError(f"{title} process {process.pid} exited with {process.returncode}")
        subprocess.run(args, check=True)


def drain(fd):
    try:
        while os.read(fd, 65536):
            pass
    except OSError:
        pass


with tempfile.TemporaryDirectory(prefix="ps-", dir="/tmp") as directory:
    env = dict(os.environ, LIGHTKEEPER_HOME=directory, TERM="xterm-256color", COLORTERM="truecolor")
    env.pop("NO_COLOR", None)
    print("Direct discovery")
    latency(env)
    service = subprocess.Popen([CLI, "daemon"], env=env)
    try:
        time.sleep(1)
        assert Path(directory, "portside.sock").is_socket()
        sample([service], "No UI", 31)
        subprocess.check_output([CLI, "ls"], env=env)
        print("Cached")
        latency(env)
        master, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 30, 100, 0, 0))
        tui = subprocess.Popen([CLI], stdin=slave, stdout=slave, stderr=slave, env=env)
        os.close(slave)
        threading.Thread(target=drain, args=(master,), daemon=True).start()
        try:
            time.sleep(2)
            sample([service, tui], "TUI", 12)
        finally:
            os.write(master, b"q")
            tui.wait(timeout=5)
            os.close(master)
        app = subprocess.Popen([APP], env=env)
        try:
            time.sleep(3)
            sample([service, app], "Native launch", 22)
        finally:
            app.terminate()
            app.wait()
    finally:
        service.terminate()
        service.wait()
