"""Exercise the compiled program on a real PTY, without any live mutations."""
import fcntl, json, os, pty, select, struct, subprocess, termios, time, signal
binary = "build/lightkeeper"
env = dict(os.environ, NO_COLOR="1", TERM="xterm-256color", LIGHTKEEPER_HOME="/dev/null/no-daemon")
assert json.loads(subprocess.check_output([binary,"--demo","ls","--json"],env=env))["source"]=="demo"
assert b"\033" not in subprocess.check_output([binary],env=env)
grouped=subprocess.check_output([binary,"--demo=stack","ls","--group"],env=env)
assert grouped.count(b"Snowshift")==1 and b"4100-4108, 5173" in grouped and b"582 MiB" in grouped
assert subprocess.check_output([binary,"--demo=stack","--group"],env=env)==grouped
flat=subprocess.check_output([binary,"--demo=stack"],env=env)
assert flat==subprocess.check_output([binary,"--demo=stack","ls"],env=env)
assert flat.count(b"Snowshift")==10 and b"4100-4108" not in flat
filtered=subprocess.check_output([binary,"--demo=stack","ls","--group","--hide-protected"],env=env)
assert b"4100-4108, 5173" in filtered and b"PostgreSQL" not in filtered and b"AirPlay" not in filtered
targets=json.loads(subprocess.check_output([binary,"--demo","ls","--hide-protected","--json"],env=env))["targets"]
assert len(targets)==4 and all(t["protectedReason"] is None for t in targets)
invalid=subprocess.run([binary,"--hide-protected","inspect","5432"],env=env,capture_output=True)
assert invalid.returncode==2 and b"--hide-protected" in invalid.stderr
invalid=subprocess.run([binary,"--demo","ls","--json","--group"],env=env,capture_output=True)
assert invalid.returncode==2 and not invalid.stdout and b"--group" in invalid.stderr
for args in (["--demo"],["stop","5173"],["release","5173"],["daemon"]):
    invalid=subprocess.run([binary,"--read-only",*args],env=env,capture_output=True,timeout=3)
    assert invalid.returncode==2 and not invalid.stdout and b"--read-only" in invalid.stderr
master,slave=pty.openpty()
colors=dict(env,COLORTERM="truecolor")
colors.pop("NO_COLOR")
listing=subprocess.Popen([binary,"--demo","ls","--json"],stdin=slave,stdout=slave,env=colors)
data=b""
while b"\n" not in data:
    assert select.select([master],[],[],3)[0], "missing PTY JSON"
    data+=os.read(master,65536)
assert listing.wait(timeout=3)==0
assert b"\033" not in data and json.loads(data)["source"]=="demo"
os.close(master)
os.close(slave)
for finish in (b'q',b'\x03',signal.SIGINT):
    master,slave=pty.openpty()
    before=termios.tcgetattr(slave)
    def size(h,w):
        fcntl.ioctl(slave,termios.TIOCSWINSZ,struct.pack("HHHH",h,w,0,0))
    size(30,100)
    stack=finish==b'\x03'
    args=["--demo=stack","--full-process","--show-protected"] if stack else ["--demo"]
    offline=finish==signal.SIGINT
    if offline: args=["--read-only","--group","--full-process"]
    p=subprocess.Popen([binary,*args],stdin=slave,stdout=slave,stderr=slave,env=env)
    def read(delay=.14):
        data=b''
        end=time.monotonic()+delay
        while time.monotonic()<end and select.select([master],[],[],max(0,end-time.monotonic()))[0]:
            data+=os.read(master,65536)
        # ED 2 can push the dashboard into iTerm2 history. ED 3 would
        # remove existing shell history along with it.
        assert b"\x1b[2J" not in data and b"\x1b[3J" not in data
        return data
    def send(keys):
        os.write(master,keys)
        return read()
    start=read(.45)
    assert b"\x1b[?1049h" in start and b"38;2" not in start,start[:200]
    if offline:
        assert b"READ ONLY" in start and b"Direct scan" in start and b"l lease" not in start
        retry=send(b"m")+read(.35)
        assert b"Read only" in retry and b"LIVE" not in retry and b"l lease" not in retry
    else:
        assert b"Snowshift" in start
    if stack:
        assert b"by project" in start and b"10 ports" in start
        projects=send(b"\t")
        assert b"Projects" in projects and b"Developer" in projects and b"folder" in projects
        assert "changes↓".encode() in projects
        inspection=send(b"d")
        assert b"Git details" in inspection and b"Recent commits" in inspection
        assert b"Projects" in send(b"d")
        assert b"last activity" in send(b"s")
        send(b"S")
        assert b"activity" in send(b"g")
        assert b"collapse" in send(b"\x1b[D")
        assert b"snowshift" in send(b"\x1b[C")
        assert b"Running" in send(b"F")
        assert b"Changed" in send(b"F")
        assert b"Pinned" in send(b"F")
        files=send(b"\t")
        assert b"Files" in files and b"name" in files
        assert b"Find" in send(b"/npm")
        send(b"\r")
        assert b"folder" in send(b"s")
        send(b"S")
        assert b"source" in send(b"g")
        assert b"Configs" in send(b"F")
        assert b"AI Tools" in send(b"F")
        assert b"Detected" in send(b"F")
        assert b"by project" in send(b"\t")
        assert b"expand" in send(b"G")
        assert b"Select a port" in send(b"x")
        unfolded=send(b"\r")
        assert b":4100" in unfolded and b"snowshift-background-worker-service" in unfolded
        assert b"names" in send(b"p")
        # Bubble Tea only repaints the suffix after the unchanged prefix.
        assert b"worker-service" in send(b"p")
        send(b"j")
        assert b"expand" in send(b"\x1b[D")
        assert b"group" in send(b"g")
    if finish==b'q':
        assert b"show protected" in start and b"4 ports" in start and b"PostgreSQL" not in start
        assert "★".encode() in send(b"P")
        send(b"P")
        assert b"PostgreSQL" in send(b"h")
        assert b"Find" in send(b"/snow")
        send(b"\x1b")
        send(b"/5173")
        send(b"\r")
        send(b"\x1b")
        assert b"memory" in send(b"s")
        send(b"j")
        send(b"k")
        # A resize signal with unchanged geometry must leave the current
        # frame alone, including while the clock updates.
        p.send_signal(signal.SIGWINCH)
        unchanged=read(1.2)
        assert b"LIGHTKEEPER" not in unchanged and b"\x1b[?1049" not in unchanged
        size(24,80)
        p.send_signal(signal.SIGWINCH)
        resized=read(.25)
        assert b"LIGHTKEEPER" in resized and b"Snowshift" in resized
        assert b"\x1b[?1049" not in resized
        # During a fast shrink, an in-flight repaint may now be taller
        # than the window. Full repaints must not scroll at the bottom.
        repaint=resized[resized.index(b"LIGHTKEEPER"):resized.index(b"q quit")]
        assert b"\n" not in repaint
        send(b"l45m")
        result=send(b"\r")
        assert b"45" in result and b"Lease set" in result
        send(b"c18:00")
        assert b"18:00" in send(b"\r")
        assert b"No limit" in send(b"r")
        send(b"x")
        send(b"n")
        send(b"x")
        progress=send(b"y")
        assert b"Stopping" in progress and "━".encode() in progress and b"Up to" not in progress,progress[-300:]
    if isinstance(finish,bytes): os.write(master,finish)
    else: p.send_signal(finish)
    end=read(.4)
    p.wait(timeout=3)
    assert b"\x1b[?1049l" in end and b"\x1b[?25h" in end,end[-200:]
    after=termios.tcgetattr(slave)
    # Darwin sets the transient PENDIN bit on return to canonical mode.
    after[3] &= ~termios.PENDIN
    assert after==before,(finish,after,before)
    os.close(master)
    os.close(slave)
print("PTY interactions, in-place redraws, resize, interrupt and restoration passed")
