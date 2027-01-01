package discovery

/*
#include <libproc.h>
#include <sys/proc_info.h>
#include <string.h>
static int details(int pid,struct proc_bsdinfo *bsd, char *path,char *cwd, uint64_t *rss) {
 struct proc_taskinfo task;
 struct proc_vnodepathinfo vp;
 if(proc_pidinfo(pid,PROC_PIDTBSDINFO,0,bsd,sizeof(*bsd))!=sizeof(*bsd))return 0;
 if(proc_pidpath(pid,path,PROC_PIDPATHINFO_MAXSIZE)<=0)path[0]=0;
 if(proc_pidinfo(pid,PROC_PIDVNODEPATHINFO,0,&vp,sizeof(vp))==sizeof(vp))
 strlcpy(cwd,vp.pvi_cdir.vip_path,MAXPATHLEN);
 if(proc_pidinfo(pid,PROC_PIDTASKINFO,0,&task,sizeof(task))==sizeof(task)){*rss=task.pti_resident_size;return 2;}
 return 1;
}
*/
import "C"
import (
	"context"
	"crypto/sha256"
	"fmt"
	"golang.org/x/sys/unix"
	"lightkeeper/internal/model"
	"lightkeeper/internal/project"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

var boot, _ = unix.Sysctl("kern.bootsessionuuid")

func digest(v ...any) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%#v", v)))) }
func inspect(ctx context.Context, o owner) model.Target {
	var b C.struct_proc_bsdinfo
	var path [C.PROC_PIDPATHINFO_MAXSIZE]C.char
	var cwd [C.MAXPATHLEN]C.char
	var rss C.uint64_t
	quality := C.details(C.int(o.pid), &b, &path[0], &cwd[0], &rss)
	exe, dir := C.GoString(&path[0]), C.GoString(&cwd[0])
	name := o.name
	if exe != "" {
		name = model.Clean(filepath.Base(exe))
	}
	t := model.Target{Executable: name, PID: o.pid, Revision: 1, Endpoints: o.endpoints, CWD: model.Optional(dir), Schedule: model.Schedule{Mode: "none"}}
	if quality == 2 {
		t.RSS = model.Ptr(uint64(rss))
	}
	if b.pbi_start_tvsec > 0 {
		t.Started = model.Ptr(time.Unix(int64(b.pbi_start_tvsec), int64(b.pbi_start_tvusec)*1000).UTC())
	}
	t.ID = digest(boot, o.pid, o.uid, uint64(b.pbi_start_tvsec), uint64(b.pbi_start_tvusec), exe)[:32]
	root, branch := project.Resolve(dir)
	t.Root = model.Optional(root)
	t.Branch = model.Optional(branch)
	reason := "shared"
	lower := strings.ToLower(name)
	switch {
	case o.pid <= 1 || o.pid == os.Getpid() || strings.HasPrefix(exe, "/System/") || strings.HasPrefix(exe, "/usr/libexec/") || lower == "controlcenter" || lower == "lightkeeper" || lower == "portside":
		reason = "system"
	case o.uid != os.Geteuid() || o.uid == 0:
		reason = "foreign"
	case quality == 0 || int(b.pbi_uid) != o.uid || int(b.pbi_ruid) != o.uid || int(b.pbi_pid) != o.pid || boot == "" || exe == "" || t.Started == nil:
		reason = "identity_unknown"
	case lower == "postgres" || lower == "mysqld" || lower == "redis-server" || lower == "mongod" || lower == "mariadbd":
		reason = "database"
	case strings.Contains(exe, ".app/") && !strings.HasPrefix(lower, "python"), strings.Contains(strings.ToLower(exe), "docker"), b.pbi_ppid <= 1:
	case dir == "" || dir == "/":
		reason = "identity_unknown"
	case lower == "node" || strings.HasPrefix(lower, "python"):
		// Only recognize specific server entry points. ps receives a PID, never
		// user arguments. Do not request the environment or retain its output.
		raw, warn, e := run(ctx, 16384, "/bin/ps", "-ww", "-p", strconv.Itoa(o.pid), "-o", "command=")
		if e == nil && !warn {
			t.Command = development(lower, strings.Fields(string(raw)), dir)
			if t.Command != "" {
				reason = ""
				t.Web = t.Command == "python -m http.server" || strings.HasPrefix(t.Command, "node ·")
			}
		}
	}
	t.Protected = model.Optional(reason)
	t.Owner, t.ApplicationID = listenerIdentity(t, exe)
	t.Fingerprint = digest(t.ID, dir, root, t.Command, uint32(b.pbi_ppid), reason)
	return t
}

// A recognized development server can run inside a bundle such as Python.app.
// Keep the runtime in Executable and use the project or folder as its owner.
func listenerIdentity(t model.Target, exe string) (owner, applicationID string) {
	if t.Protected != nil {
		// Nested helpers have their own bundles. Use the outer installation
		// path to distinguish apps with identical names without exporting it.
		if app, _, ok := strings.Cut(exe, ".app/"); ok && app != "" {
			return model.Clean(filepath.Base(app)), digest("app", app)[:32]
		}
	}
	if t.Root != nil {
		return filepath.Base(*t.Root), ""
	}
	if t.Protected == nil && t.CWD != nil && *t.CWD != "/" {
		return filepath.Base(*t.CWD), ""
	}
	return t.Executable, ""
}

func development(name string, args []string, dir string) string {
	if len(args) < 2 {
		return ""
	}
	if strings.HasPrefix(name, "python") && len(args) >= 3 && args[1] == "-m" && args[2] == "http.server" {
		return "python -m http.server"
	}
	if name != "node" {
		return ""
	}
	script := args[1]
	if !filepath.IsAbs(script) {
		script = filepath.Join(dir, script)
	}
	if !strings.HasPrefix(filepath.Clean(script), dir+"/") {
		return ""
	}
	switch {
	case strings.HasSuffix(script, "/node_modules/.bin/vite"), strings.HasSuffix(script, "/vite/bin/vite.js"):
		return "node · Vite"
	case strings.HasSuffix(script, "/node_modules/.bin/next") && len(args) > 2 && args[2] == "dev":
		return "node · Next.js dev"
	case filepath.Base(script) == "server.js" || filepath.Base(script) == "server.mjs" || filepath.Base(script) == "server.cjs":
		if s, e := os.Stat(script); e == nil && s.Mode().IsRegular() {
			return "node " + filepath.Base(script)
		}
	}
	return ""
}
func SameProcess(pid int, started time.Time) bool {
	var b C.struct_proc_bsdinfo
	return C.proc_pidinfo(C.int(pid), C.PROC_PIDTBSDINFO, 0, unsafe.Pointer(&b), C.int(C.sizeof_struct_proc_bsdinfo)) == C.sizeof_struct_proc_bsdinfo && started.Equal(time.Unix(int64(b.pbi_start_tvsec), int64(b.pbi_start_tvusec)*1000))
}

// Terminate minimizes the final race by checking this PID again after the
// service's full scan. Darwin has no atomic compare-and-signal operation.
func Terminate(t model.Target) error {
	denied := fmt.Errorf("identity could not be verified")
	if t.PID <= 1 || t.PID == os.Getpid() || t.Protected != nil || t.Started == nil || t.Fingerprint == "" {
		return denied
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	raw, warn, err := run(ctx, 1<<20, "/usr/sbin/lsof", "-nP", "-a", "-p", strconv.Itoa(t.PID), "-iTCP", "-sTCP:LISTEN", "-F0pcuftn")
	if warn || err != nil {
		return denied
	}
	items, bad := parse(raw)
	if bad || len(items) != 1 || items[0].pid != t.PID || !slices.Equal(items[0].endpoints, t.Endpoints) {
		return denied
	}
	fresh := inspect(ctx, items[0])
	bootNow, err := unix.Sysctl("kern.bootsessionuuid")
	if err != nil || bootNow != boot || fresh.ID != t.ID || fresh.Fingerprint != t.Fingerprint || fresh.Protected != nil || !SameProcess(t.PID, *t.Started) {
		return denied
	}
	return unix.Kill(t.PID, unix.SIGTERM)
}
