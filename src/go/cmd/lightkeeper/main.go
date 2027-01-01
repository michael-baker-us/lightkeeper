package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/charmbracelet/x/term"

	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
	"lightkeeper/internal/tui"
)

func main() { os.Exit(run(os.Args[1:])) }
func fail(code int, msg string) int {
	fmt.Fprintln(os.Stderr, "lightkeeper:", model.Clean(msg))
	return code
}

func problem(e *model.Fault) int {
	code := map[string]int{"invalid_request": 2, "ambiguous": 3, "not_found": 3, "protected": 4, "stale_target": 4, "unavailable": 5}[e.Code]
	if code == 0 {
		code = 1
	}
	return fail(code, e.Message)
}

const usage = `lightkeeper [--read-only | --demo | --demo=stack] [--group] [--full-process] [--hide-protected | --show-protected]
lightkeeper ls [--group | --json] [--hide-protected]
lightkeeper inspect PORT [--target ID] [--json]
lightkeeper {lease PORT 45m | at PORT HH:MM | release PORT | stop PORT} [--target ID --yes]
lightkeeper {projects | git} [--json] [--hide-protected] [--show-hidden]
lightkeeper projects size PATH [--json]
lightkeeper git details PATH [--json]
lightkeeper git fetch PATH REMOTE DESTINATION --yes
lightkeeper {pin | unpin | hide | unhide} [PATH]
lightkeeper files [ai | add PATH... | remove PATH... | pin PATH | unpin PATH] [--json]
lightkeeper files templates [--json]
lightkeeper files create TEMPLATE [NAME] [--json]
lightkeeper ports pins [--json]
lightkeeper ports {pin | unpin} PORT [--target ID] [--json]
lightkeeper rescan
lightkeeper folders [add PATH | remove PATH | exclude PATH | include PATH | reset]
lightkeeper folders {hide | unhide} PATH
lightkeeper doctor
lightkeeper daemon

  Live mode starts the local service automatically.
  --read-only       Start with changes disabled. Press m to toggle live mode.
  Tab cycles Ports, Projects and Files. Press ? for shortcuts.
  --show-protected  Include protected ports in the dashboard. Press h to toggle.
  --hide-protected  Hide protected ports in a listing (the dashboard default).
  --full-process    Show full process names. Press p to toggle.
  --group           Group plain listings by project. The dashboard starts grouped. Press g to toggle.
  --demo=stack      Try a project with ten simulated ports.`

func run(args []string) int {
	interactive := term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd()) && os.Getenv("TERM") != "dumb"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var sim *demo.Demo
	var yes, jsonMode, showHidden, workspaceMode, showProtected bool
	var options tui.Options
	var id string
	var rest []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--yes":
			yes = true
		case "--read-only":
			options.ReadOnly = true
		case "--show-protected":
			showProtected = true
		case "--hide-protected":
			options.HideProtected = true
		case "--full-process":
			options.FullProcess = true
		case "--group":
			options.Grouped = true
		case "--demo=stack":
			sim = demo.Stack()
		case "--demo":
			sim = demo.New()
		case "--show-hidden":
			showHidden = true
		case "--workspace":
			workspaceMode = true
		case "--json":
			jsonMode = true
		case "--target":
			i++
			if i >= len(args) || args[i] == "" {
				return fail(2, usage)
			}
			id = args[i]
		case "-h", "--help":
			fmt.Println(usage)
			return 0
		default:
			rest = append(rest, args[i])
		}
	}
	if showProtected && (len(rest) != 0 || options.HideProtected || jsonMode || !interactive) {
		return fail(2, "--show-protected is for the interactive dashboard only and conflicts with --hide-protected")
	}
	if (showHidden || workspaceMode) && (len(rest) != 1 || (rest[0] != "projects" && rest[0] != "git") || workspaceMode && !jsonMode) {
		return fail(2, usage)
	}
	if options.ReadOnly && (sim != nil || jsonMode || yes || id != "" || len(rest) != 0) {
		return fail(2, "--read-only is for the real dashboard only")
	}
	if options.HideProtected && len(rest) > 0 && rest[0] != "ls" && rest[0] != "projects" && rest[0] != "git" {
		return fail(2, "--hide-protected is available for the dashboard, ls, projects and git only")
	}
	if options.FullProcess && (jsonMode || len(rest) > 0 && rest[0] != "ls") {
		return fail(2, "--full-process is available for the dashboard and plain ls only")
	}
	if options.Grouped && (jsonMode || len(rest) > 0 && rest[0] != "ls") {
		return fail(2, "--group is available for the dashboard and plain ls only")
	}
	if len(rest) == 3 && rest[0] == "projects" && rest[1] == "size" && sim == nil && !yes && id == "" && !options.HideProtected {
		return projectSize(ctx, rest[2], jsonMode)
	}
	if len(rest) > 0 && rest[0] == "ports" && sim == nil && !yes {
		return portPreferences(ctx, rest[1:], id, jsonMode)
	}
	if len(rest) > 0 && rest[0] == "files" {
		if sim != nil || yes || id != "" {
			return fail(2, usage)
		}
		return files(rest[1:], jsonMode)
	}
	if len(rest) > 1 && rest[0] == "git" && sim == nil && id == "" && !options.HideProtected {
		return gitAction(ctx, rest[1:], jsonMode, yes)
	}
	if len(rest) > 0 && sim == nil && !jsonMode {
		switch rest[0] {
		case "rescan":
			if len(args) == 1 {
				return folders(ctx, rest)
			}
			return fail(2, usage)
		case "folders":
			if !yes && id == "" {
				return folders(ctx, rest)
			}
			return fail(2, usage)
		case "pin", "unpin", "hide", "unhide":
			if !yes && id == "" {
				return projectPreference(rest)
			}
			return fail(2, usage)
		case "doctor":
			if len(args) == 1 {
				return doctor(ctx, os.Stdout)
			}
			return fail(2, usage)
		case "daemon":
			if len(args) == 1 {
				return daemon(0)
			}
			if len(args) == 2 && args[1] == "--on-demand" {
				return daemon(15 * time.Second)
			}
		case "at", "lease", "release", "stop":
			return mutate(ctx, rest, id, yes, interactive)
		}
	}
	if yes {
		return fail(2, usage)
	}
	if len(rest) == 0 && interactive && !jsonMode && id == "" {
		options.Grouped = true
		options.HideProtected = !showProtected
		if err := tui.Run(ctx, sim, read, write, options); err != nil {
			return fail(1, err.Error())
		}
		return 0
	}
	if len(rest) == 0 {
		rest = []string{"ls"}
	}
	p := 0
	switch rest[0] {
	case "ls", "projects", "git":
		if len(rest) != 1 || id != "" {
			return fail(2, usage)
		}
	case "inspect":
		if len(rest) != 2 {
			return fail(2, usage)
		}
		p, _ = strconv.Atoi(rest[1])
		if p < 1 || p > 65535 {
			return fail(2, "Invalid port")
		}
	default:
		return fail(2, usage)
	}
	var s model.Snapshot
	if sim != nil {
		s = sim.S
	} else {
		var e error
		s, _, e = read(ctx, false)
		if e != nil {
			return fail(1, e.Error())
		}
	}
	if options.HideProtected {
		s = s.WithoutProtected()
	}
	if rest[0] == "projects" || rest[0] == "git" {
		return workspace(ctx, s, rest[0] == "git", jsonMode, showHidden, workspaceMode)
	}
	now := s.At.In(s.Location())
	if p != 0 {
		t, e := s.Resolve(p, id)
		if e != nil {
			return problem(e)
		}
		if jsonMode {
			return encode(t)
		}
		binding := "Loopback only"
		if t.NetworkBound(p) {
			binding = "May be reachable from the network"
		}
		fmt.Printf("%s  %s  [%s]\nTarget    %s\nProcess   %s · PID %d · up %s · %s\nCommand   %s\nDirectory %s\nWorktree  %s\nBranch    %s\nTCP       %s\nBinding   :%d · %s\nSchedule  %s · %s\n", t.Owner, t.Scope(), s.Source, t.ID, t.Executable, t.PID, t.Uptime(now), t.Memory(), t.Exec(), model.Value(t.CWD), model.Value(t.Root), model.Value(t.Branch), t.Addresses(), p, binding, t.Schedule.Mode, t.Limit(now))
		return 0
	}
	if jsonMode {
		return encode(s)
	}
	if s.Source == "demo" {
		fmt.Println("DEMO · synthetic data")
	}
	if s.Partial {
		fmt.Fprintln(os.Stderr, "Some processes are hidden")
	}
	for _, stop := range s.Stopping {
		fmt.Fprintln(os.Stderr, "Stopping", stop.Owner, stop.Scope, "· checking exit")
	}
	if s.Notice != "" {
		fmt.Fprintln(os.Stderr, s.Notice)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 3, ' ', 0)
	if options.Grouped {
		fmt.Fprintln(w, "PROJECT\tPORTS\tPROCS\tRSS\tTIMED\tPROTECTED\tNEXT IN\tWORKTREE")
		for _, row := range tui.GroupedRows(s) {
			ports, procs, timed, protected := strconv.Itoa(row.Port), 1, 0, 0
			if row.Schedule.Deadline != nil {
				timed++
			}
			if row.Protected != nil {
				protected++
			}
			if g := row.Group; g != nil {
				ports, procs, timed, protected = g.PortList(), g.Processes, g.Timed, g.Protected
			}
			next := "—"
			if d := row.Schedule.Deadline; d != nil {
				next = model.Left(d.Sub(now))
			}
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%d\t%d\t%s\t%s\n", row.Owner, ports, procs, row.Memory(), timed, protected, next, model.Value(row.Root))
		}
	} else {
		fmt.Fprintln(w, "PORT\tOWNER\tPROCESS\tPID\tBRANCH\tRSS\tUPTIME\tSTOP\tBIND")
		for _, row := range tui.Rows(s) {
			t := row.Target
			binding := "Local"
			if t.NetworkBound(row.Port) {
				binding = "Network"
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\n", row.Port, t.Owner, t.Executable, t.PID, model.Value(t.Branch), t.Memory(), t.ShortUptime(now), t.Label(now), binding)
		}
	}
	if err := w.Flush(); err != nil {
		return fail(1, err.Error())
	}
	return 0
}

func encode(v any) int {
	if e := json.NewEncoder(os.Stdout).Encode(v); e != nil {
		return fail(1, e.Error())
	}
	return 0
}
