package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func usage() {
	fmt.Fprintf(os.Stderr, `usage:
  goterm server -p <port> <command>
  goterm <host:port>
`)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
	}

	if args[0] == "server" {
		port := 0
		shell := ""
		for i := 1; i < len(args); i++ {
			if args[i] == "-p" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					fmt.Fprintf(os.Stderr, "invalid port: %s\n", args[i+1])
					os.Exit(1)
				}
				port = p
				i++
			} else {
				shell = args[i]
			}
		}
		if port == 0 || shell == "" {
			usage()
		}
		if err := startServer(port, shell); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	addr := args[0]
	if !strings.Contains(addr, ":") {
		usage()
	}
	if err := runClient(addr); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
