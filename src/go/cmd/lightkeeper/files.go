package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"text/tabwriter"
	"time"

	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

func files(args []string, jsonMode bool) int {
	dir := transport.Home()
	if err := transport.ValidateHome(dir); err != nil {
		return fail(1, err.Error())
	}
	library := jsonMode && len(args) > 0 && args[0] == "library"
	if library {
		args = args[1:]
	}
	aiOnly := len(args) == 1 && args[0] == "ai"
	var created string
	if len(args) == 1 && args[0] == "templates" {
		templates, err := project.MissingTemplates()
		if err != nil {
			return fail(1, err.Error())
		}
		if jsonMode {
			return encode(templates)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 1, 3, ' ', 0)
		fmt.Fprintln(w, "TEMPLATE\tTOOL\tDESTINATION")
		for _, t := range templates {
			path := t.Path
			if t.Suffix != "" {
				path = filepath.Join(path, "<name>"+t.Suffix)
			}
			fmt.Fprintf(w, "%s\t%s\t%s\n", t.ID, t.Tool, path)
		}
		if err := w.Flush(); err != nil {
			return fail(1, err.Error())
		}
		return 0
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "create" {
		var name string
		if len(args) == 3 {
			name = args[2]
		}
		path, err := project.CreateAIFile(args[1], name)
		if err != nil {
			return fail(1, err.Error())
		}
		created = path
		if !jsonMode {
			fmt.Println("Created", path)
			return 0
		}
	} else if len(args) == 2 && (args[0] == "pin" || args[0] == "unpin") {
		if err := project.PinFile(dir, args[1], args[0] == "pin"); err != nil {
			return fail(1, err.Error())
		}
	} else if len(args) > 0 && !aiOnly {
		if len(args) < 2 || (args[0] != "add" && args[0] != "remove") {
			return fail(2, usage)
		}
		if err := project.EditFiles(dir, args[1:], args[0] == "add"); err != nil {
			return fail(1, err.Error())
		}
	}
	items, err := project.DeveloperFiles(dir)
	if err != nil {
		return fail(1, err.Error())
	}
	if library {
		templates, err := project.MissingTemplates()
		if err != nil {
			return fail(1, err.Error())
		}
		return encode(map[string]any{"files": items, "templates": templates, "created": created})
	}
	if aiOnly {
		items = slices.DeleteFunc(items, func(f project.DeveloperFile) bool { return f.Kind == "" })
	}
	if jsonMode {
		return encode(items)
	}
	if len(items) == 0 {
		if aiOnly {
			fmt.Println("No AI tool files found · use lightkeeper files templates")
			return 0
		}
		fmt.Println("No developer files found · use lightkeeper files add PATH")
		return 0
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 3, ' ', 0)
	fmt.Fprintln(w, "SOURCE\tFILE\tTYPE\tSIZE\tMODIFIED\tPATH")
	for _, file := range items {
		label := file.Tool
		if file.Added && file.Tool == "" {
			label = "Added"
		}
		if !file.Available {
			label = "Unavailable"
		}
		if file.Pinned {
			label = "★ " + label
		}
		kind := file.Kind
		if kind == "" {
			kind = "Config"
		}
		modified := "—"
		if file.ModifiedAt != nil {
			modified = time.Unix(*file.ModifiedAt, 0).Format("2006-01-02 15:04")
		}
		size := "—"
		if file.SizeBytes != nil {
			size = project.FormatSize(*file.SizeBytes)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", label, file.Name(), kind, size, modified, file.Path)
	}
	if err := w.Flush(); err != nil {
		return fail(1, err.Error())
	}
	return 0
}
