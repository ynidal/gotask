package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ynidal/gotask/internal/store"
)

func failExit(message string, err error) {
	fmt.Fprintln(os.Stderr, message, err)
	os.Exit(1)
}

func main() {
	path := flag.String("path", "", "path to json task file")
	flag.Usage = usage
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	taskStore := store.TaskStore{Path: *path}
	err := taskStore.ExecuteCommand(args)
	if err != nil {
		failExit("Error:", err)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `gotask - a tiny task tracker

Usage:
  gotask [-path path_to_file] <command> [options]

Commands:
  add <title...>     add a new task
  list [-all]        list pending tasks (-all includes completed)
  done <id>          mark a task as completed

Options:
  -path string       JSON data file (default: user config dir)
`)
}
