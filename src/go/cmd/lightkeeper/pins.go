package main

import (
	"context"
	"fmt"
	"strconv"

	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

func portPreferences(ctx context.Context, args []string, id string, jsonMode bool) int {
	dir := transport.Home()
	if err := transport.ValidateHome(dir); err != nil {
		return fail(1, err.Error())
	}
	if len(args) == 2 && (args[0] == "pin" || args[0] == "unpin") {
		port, err := strconv.Atoi(args[1])
		if err != nil || port < 1 || port > 65535 {
			return fail(2, "Invalid port")
		}
		s, _, err := read(ctx, false)
		if err != nil {
			return fail(1, err.Error())
		}
		target, fault := s.Resolve(port, id)
		if fault != nil {
			return problem(fault)
		}
		if err := project.PinPort(dir, project.ListenerPin(target, port), args[0] == "pin"); err != nil {
			return fail(1, err.Error())
		}
	} else if len(args) != 1 || args[0] != "pins" || id != "" {
		return fail(2, usage)
	}
	pins, err := project.PortPins(dir)
	if err != nil {
		return fail(1, err.Error())
	}
	if jsonMode {
		return encode(pins)
	}
	for _, p := range pins {
		name := p.Project
		if name == "" {
			name = p.Directory + " · " + p.Executable
		}
		fmt.Printf(":%d  %s\n", p.Port, name)
	}
	return 0
}
