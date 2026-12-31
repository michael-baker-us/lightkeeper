package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

func files(args []string, jsonMode bool) int {
	dir := transport.Home()
	if err := transport.ValidateHome(dir); err != nil {
		return fail(1, err.Error())
	}
	if len(args) == 2 && (args[0] == "pin" || args[0] == "unpin") {
		if err := project.PinFile(dir, args[1], args[0] == "pin"); err != nil {
			return fail(1, err.Error())
		}
	} else if len(args) > 0 {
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
	if jsonMode {
		return encode(items)
	}
	if len(items) == 0 {
		fmt.Println("No developer files found · use lightkeeper files add PATH")
		return 0
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 3, ' ', 0)
	fmt.Fprintln(w, "SOURCE\tPATH")
	for _, file := range items {
		label := file.Tool
		if file.Added {
			label = "Added"
		}
		if !file.Available {
			label = "Unavailable"
		}
		if file.Pinned {
			label = "★ " + label
		}
		fmt.Fprintf(w, "%s\t%s\n", label, file.Path)
	}
	if err := w.Flush(); err != nil {
		return fail(1, err.Error())
	}
	return 0
}
