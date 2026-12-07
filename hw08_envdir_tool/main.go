package main

import (
	"fmt"
	"os"
)

func main() {
	// $ go-envdir /path/to/env/dir command arg1 arg2
	args := os.Args[1:]
	if len(args) < 2 {
		fmt.Println("Not enough args")
		os.Exit(1)
	}
	envDir := args[0]

	env, err := ReadDir(envDir)
	if err != nil {
		os.Exit(1)
	}
	cmd := args[1:]
	exitCode := RunCmd(cmd, env)
	os.Exit(exitCode)
}
