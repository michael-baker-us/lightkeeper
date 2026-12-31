"""Exercise the compiled program on a real PTY, without any live mutations."""
import fcntl, json, os, pty, select, struct, subprocess, termios, time, signal
binary = "build/portside"
env = dict(os.environ, NO_COLOR="1", TERM="xterm-256color", PORTSIDE_HOME="/dev/null/no-daemon")
assert json.loads(subprocess.check_output([binary,"--demo","ls","--json"],env=env))["source"]=="demo"
assert b"\033" not in subprocess.check_output([binary],env=env)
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
    p=subprocess.Popen([binary,"--demo"],stdin=slave,stdout=slave,stderr=slave,env=env)
    def read(delay=.14):
        data=b''
        end=time.monotonic()+delay
        while time.monotonic()<end and select.select([master],[],[],max(0,end-time.monotonic()))[0]:
            data+=os.read(master,65536)
        return data
    def send(keys):
        os.write(master,keys)
        return read()
    start=read(.45)
    assert b"Snowshift" in start and b"\x1b[?1049h" in start and b"38;2" not in start,start[:200]
    if finish==b'q':
        assert b"Find" in send(b"/snow")
        send(b"\x1b")
        send(b"/5173")
        send(b"\r")
        send(b"\x1b")
        assert b"memory" in send(b"s")
        send(b"j")
        send(b"k")
        size(24,80)
        p.send_signal(signal.SIGWINCH)
        assert b"Snowshift" in read(.25)
        send(b"l45m")
        result=send(b"\r")
        assert b"45" in result and b"Lease set" in result
        send(b"c18:00")
        assert b"18:00" in send(b"\r")
        assert b"No limit" in send(b"r")
        send(b"x")
        send(b"n")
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
print("PTY interactions, resize, interrupt and restoration passed")
