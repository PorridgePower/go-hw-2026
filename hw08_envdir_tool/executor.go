package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// RunCmd runs a command + arguments (cmd) with environment variables from env.
func RunCmd(cmd []string, env Environment) (returnCode int) {
	command := exec.Command(cmd[0], cmd[1:]...)

	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin

	isExist := func(s string) bool {
		name, _, _ := strings.Cut(s, "=")
		_, exists := env[name]
		return exists
	}

	command.Env = slices.DeleteFunc(os.Environ(), isExist)

	for name, envVar := range env {
		if !envVar.NeedRemove {
			command.Env = append(command.Env, fmt.Sprintf("%s=%s", name, envVar.Value))
		}
	}

	// rc := command.Run()
	//
	//	if rc == nil {
	//		return 0
	//	}
	//
	// return rc.(exec.ExitError)

	if err := command.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error start command: %v", err)
		return 1
	}
	if err := command.Wait(); err != nil {
		fmt.Fprintf(os.Stderr, "Error during exec command: %v", err)
		return 1
	}
	rc := command.ProcessState.ExitCode()
	return rc
}
