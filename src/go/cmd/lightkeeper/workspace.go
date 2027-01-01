package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"text/tabwriter"
	"time"

	"lightkeeper/internal/model"
	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

func projectSize(ctx context.Context, path string, jsonMode bool) int {
	size, err := project.MeasureFolder(ctx, path)
	if err != nil {
		return fail(1, err.Error())
	}
	if jsonMode {
		return encode(size)
	}
	fmt.Println(size)
	return 0
}

func projectPreference(args []string) int {
	if len(args) > 2 || len(args) == 2 && args[1] == "" {
		return fail(2, usage)
	}
	dir := transport.Home()
	if err := transport.ValidateHome(dir); err != nil {
		return fail(1, err.Error())
	}
	path := "."
	if len(args) == 2 {
		path = args[1]
	}
	op := args[0]
	edit := project.Pin
	if op == "hide" || op == "unhide" {
		edit = project.Hide
	}
	root, err := edit(dir, path, op == "pin" || op == "hide")
	if err != nil {
		return fail(1, err.Error())
	}
	fmt.Println(map[string]string{"pin": "Pinned", "unpin": "Unpinned", "hide": "Hidden", "unhide": "Restored"}[op], root)
	return 0
}

func folders(ctx context.Context, args []string) int {
	dir := transport.Home()
	if err := transport.ValidateHome(dir); err != nil {
		return fail(1, err.Error())
	}
	switch {
	case args[0] == "rescan" || len(args) == 2 && args[1] == "index":
		count, err := project.Index(ctx, dir, args[0] == "rescan")
		if err != nil {
			return fail(1, err.Error())
		}
		fmt.Printf("Indexed %d Git worktrees\n", count)
		return 0
	case len(args) == 3 && (args[1] == "hide" || args[1] == "unhide"):
		if _, err := project.HideFolder(dir, args[2], args[1] == "hide"); err != nil {
			return fail(1, err.Error())
		}
	case len(args) == 3 && (args[1] == "exclude" || args[1] == "include"):
		if _, err := project.Exclude(dir, args[2], args[1] == "exclude"); err != nil {
			return fail(1, err.Error())
		}
	case len(args) == 1:
	case len(args) == 2 && args[1] == "reset":
		if err := project.ResetFolders(dir); err != nil {
			return fail(1, err.Error())
		}
	case len(args) == 3 && (args[1] == "add" || args[1] == "remove"):
		if _, err := project.EditFolder(dir, args[2], args[1] == "add"); err != nil {
			return fail(1, err.Error())
		}
	default:
		return fail(2, usage)
	}
	paths, auto, err := project.Folders(dir)
	if err != nil {
		return fail(1, err.Error())
	}
	excluded, err := project.Exclusions(dir)
	if err != nil {
		return fail(1, err.Error())
	}
	hidden, err := project.HiddenFolders(dir)
	if err != nil {
		return fail(1, err.Error())
	}
	if auto {
		fmt.Println("Automatic search folders")
	} else {
		fmt.Println("Custom search folders")
	}
	if len(paths) == 0 {
		fmt.Println("None · running and pinned projects only")
	}
	for _, path := range paths {
		fmt.Println(path)
	}
	if len(hidden) > 0 {
		fmt.Println("Hidden folders")
		for _, path := range hidden {
			fmt.Println(path)
		}
	}
	if len(excluded) > 0 {
		fmt.Println("Excluded folders")
		for _, path := range excluded {
			fmt.Println(path)
		}
	}
	return 0
}

func workspace(ctx context.Context, s model.Snapshot, gitOnly, jsonMode, showHidden, workspaceMode bool) int {
	wk, err := project.LoadWorkspace(ctx, s, transport.Home(), gitOnly, showHidden)
	if err != nil {
		return fail(1, err.Error())
	}
	if workspaceMode {
		return encode(wk)
	}
	items := slices.DeleteFunc(wk.Projects, func(p project.Project) bool {
		return (!showHidden && p.Hidden) || (gitOnly && p.Git == nil)
	})
	if jsonMode {
		return encode(items)
	}
	if s.Source == "demo" {
		fmt.Println("DEMO · synthetic data")
	}
	if s.Partial {
		fmt.Fprintln(os.Stderr, "Some processes are hidden")
	}
	if len(items) == 0 {
		if !showHidden && (len(wk.Hidden) > 0 || len(wk.HiddenFolders) > 0) {
			fmt.Println("No visible projects · use --show-hidden to include hidden projects")
		} else {
			fmt.Println("No projects · pin a repository with lightkeeper pin PATH")
		}
		return 0
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 3, ' ', 0)
	if gitOnly {
		fmt.Fprintln(w, "PROJECT\tBRANCH\tSTATUS\tSTAGED\tMODIFIED\tUNTRACKED\tUPSTREAM\tAHEAD\tBEHIND\tLAST COMMIT\tWORKTREE")
	} else {
		fmt.Fprintln(w, "PROJECT\tBRANCH\tGIT\tPORTS\tPROCS\tRSS\tDIRECTORY")
	}
	for _, p := range items {
		name := p.Name
		if p.Pinned {
			name += " *"
		}
		if p.Hidden {
			name += " (hidden)"
		}
		branch, status := p.Branch, "—"
		if branch == "" {
			branch = "—"
		}
		if p.Git != nil {
			status = p.Git.Summary()
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t", name, branch, status)
		if gitOnly {
			g := p.Git
			if g.Error != "" {
				fmt.Fprint(w, "—\t—\t—\t—\t—\t—")
			} else {
				fmt.Fprintf(w, "%d\t%d\t%d\t", g.Staged, g.Modified, g.Untracked)
				if g.MissingUpstream {
					fmt.Fprintf(w, "%s (unavailable)\t—\t—", g.Upstream)
				} else if g.Upstream == "" {
					fmt.Fprint(w, "—\t—\t—")
				} else {
					fmt.Fprintf(w, "%s\t%d\t%d", g.Upstream, g.Ahead, g.Behind)
				}
			}
			if c := g.Latest; c != nil {
				fmt.Fprintf(w, "\t%s %s", c.Hash, c.Age(s.At))
			} else {
				fmt.Fprint(w, "\t—")
			}
		} else {
			fmt.Fprintf(w, "%s\t%d\t%s", p.PortList(), p.Processes, p.Memory())
		}
		fmt.Fprintln(w, "\t"+p.Path)
	}
	if err := w.Flush(); err != nil {
		return fail(1, err.Error())
	}
	return 0
}

func gitAction(ctx context.Context, args []string, jsonMode, yes bool) int {
	if len(args) < 2 || args[1] == "" {
		return fail(2, usage)
	}
	root, err := filepath.Abs(args[1])
	if err != nil {
		return fail(2, "Invalid worktree")
	}
	if args[0] == "fetch" && len(args) == 4 && yes && !jsonMode {
		if err := project.Fetch(ctx, root, args[2], args[3]); err != nil {
			return fail(1, err.Error())
		}
		fmt.Println("Fetched", args[2])
		return 0
	}
	if args[0] != "details" || len(args) != 2 || yes {
		return fail(2, usage)
	}
	d, err := project.ReadDetails(ctx, root)
	if err != nil {
		return fail(1, err.Error())
	}
	if jsonMode {
		return encode(d)
	}
	fmt.Println(d.Branch, "·", d.Status.Summary(), "·", d.Status.Sync())
	if r := d.Status.Remote; r != nil {
		fmt.Println(r.Name, r.Destination)
	}
	if d.Total != nil {
		fmt.Printf("Tracked lines  +%d −%d\n", d.Total.Added, d.Total.Removed)
	}
	for _, f := range d.Files {
		fmt.Println(f.Label())
	}
	for _, c := range d.Commits {
		fmt.Printf("%s  %s  ·  %s  ·  %s\n", c.Hash, c.Subject, c.Author, c.Age(time.Now()))
	}
	if d.Warning != "" {
		fmt.Println(d.Warning)
	}
	return 0
}
