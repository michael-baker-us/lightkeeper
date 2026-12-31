package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	"github.com/charmbracelet/x/term"

	"portside/internal/demo"
	"portside/internal/model"
	"portside/internal/tui"
)

func main() { os.Exit(run(os.Args[1:])) }
func fail(code int, msg string) int {
	fmt.Fprintln(os.Stderr, "portside:", model.Clean(msg))
	return code
}

func problem(e *model.Fault) int {
	code := map[string]int{"invalid_request": 2, "ambiguous": 3, "not_found": 3, "protected": 4, "stale_target": 4, "unavailable": 5}[e.Code]
	if code == 0 {
		code = 1
	}
	return fail(code, e.Message)
}

const usage = "portside [--demo] [ls [--json] | inspect PORT [--target ID]]\nportside {lease PORT 45m | at PORT HH:MM | release PORT | stop PORT} [--target ID --yes]\nportside daemon"

func run(args []string) int {
	interactive := term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd()) && os.Getenv("TERM") != "dumb"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var sim *demo.Demo
	var yes, jsonMode bool
	var id string
	var rest []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--yes":
			yes = true
		case "--demo":
			sim = demo.New()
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
	if len(rest) > 0 && sim == nil && !jsonMode {
		switch rest[0] {
		case "daemon":
			if len(args) == 1 {
				return daemon()
			}
		case "at", "lease", "release", "stop":
			return mutate(rest, id, yes, interactive)
		}
	}
	if yes {
		return fail(2, usage)
	}
	if len(rest) == 0 && interactive && !jsonMode && id == "" {
		if err := tui.Run(ctx, sim, read, write); err != nil {
			return fail(1, err.Error())
		}
		return 0
	}
	if len(rest) == 0 {
		rest = []string{"ls"}
	}
	p := 0
	switch rest[0] {
	case "ls":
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
		s, _, e = read(ctx)
		if e != nil {
			return fail(1, e.Error())
		}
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
		fmt.Printf("%s  %s  [%s]\nTarget    %s\nProcess   %s · PID %d · up %s · %s\nCommand   %s\nDirectory %s\nWorktree  %s\nBranch    %s\nTCP       %s\nSchedule  %s · %s\n", t.Owner, t.Scope(), s.Source, t.ID, t.Executable, t.PID, t.Uptime(now), t.Memory(), t.Exec(), model.Value(t.CWD), model.Value(t.Root), model.Value(t.Branch), t.Addresses(), t.Schedule.Mode, t.Limit(now))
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
	if s.Notice != "" {
		fmt.Fprintln(os.Stderr, s.Notice)
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 3, ' ', 0)
	fmt.Fprintln(w, "PORT\tOWNER\tPROCESS\tPID\tBRANCH\tRSS\tSTOP")
	for _, row := range tui.Rows(s, "", 0) {
		t := row.Target
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\t%s\t%s\n", row.Port, t.Owner, t.Executable, t.PID, model.Value(t.Branch), t.Memory(), t.Label(now))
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
