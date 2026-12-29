package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"syscall"
)

// RunCmd runs a command + arguments (cmd) with environment variables from env.
func RunCmd(cmd []string, env Environment) (returnCode int) {
	if len(cmd) == 0 {
		return 1
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	command := exec.CommandContext(ctx, cmd[0], cmd[1:]...) //nolint:gosec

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

	if err := command.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error start command: %v\n", err)
		return 1
	}
	if err := command.Wait(); err != nil {
		fmt.Fprintf(os.Stderr, "Error during exec command: %v\n", err)
	}
	rc := command.ProcessState.ExitCode()
	return rc
}
