// Copyright (C) 2026 Siddharth H
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// Firegate-Power - Helper binary operating at root level for reboot and poweroff.
// chown root:firegate and chmod 4750

package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: firegate-power <reboot|poweroff>")
		os.Exit(1)
	}
	
	action := os.Args[1]
	if action != "reboot" && action != "poweroff" {
		fmt.Printf("Invalid command: %s. Use 'reboot' or 'poweroff'.\n", action)
		os.Exit(1)
	}
	
	if err := syscall.Setreuid(0,0); err != nil {
		fmt.Fprintf(os.Stderr, "Privilege error: %v\n", err)
		os.Exit(1)
	}
	
	cmd := exec.Command("/sbin/" + action)
	cmd.Env = []string{"PATH=/sbin:/bin:/usr/sbin:/usr/bin"}
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to %s: %v\n", action, err)
		os.Exit(1)
	}
}
