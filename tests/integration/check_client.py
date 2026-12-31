"""Only invoked by the gated cross-client integration harness."""
import os, fcntl, struct, pty, subprocess, termios, select, time, sys
assert os.environ["LIGHTKEEPER_HOME"].startswith("/tmp/ps-")
assert os.environ["LIGHTKEEPER_TEST_CHILD"]
master,slave=pty.openpty()
fcntl.ioctl(slave,termios.TIOCSWINSZ,struct.pack("HHHH",30,100,0,0))
p=subprocess.Popen(["build/lightkeeper","--read-only"],stdin=slave,stdout=slave,stderr=slave,env=dict(os.environ,NO_COLOR="1",TERM="xterm"))
def send(value):
    os.write(master,value)
    deadline=time.monotonic()+.35
    data=b''
    while time.monotonic()<deadline and select.select([master],[],[],max(0,deadline-time.monotonic()))[0]:
        data+=os.read(master,65536)
    return data
try:
    initial=send(b'')
    assert b'READ ONLY' in initial and b'l lease' not in initial, initial[-500:]
    send(b'/'+sys.argv[1].encode())
    send(b'\r')
    assert b'press m' in send(b'x')
    assert b'LIVE' in send(b'm')
    assert b'READ ONLY' in send(b'm')
    assert b'press m' in send(b'r')
    assert b'LIVE' in send(b'm')
    preview=send(b'c18:00')
    assert b'Curfew' in preview and sys.argv[1].encode() in preview
    assert b'Curfew set' in send(b'\r')
finally:
    os.write(master,b'\x03')
    p.wait(timeout=4)
