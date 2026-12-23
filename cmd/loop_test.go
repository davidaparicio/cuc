/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package cmd

import (
	"io"
	"strings"
	"testing"
)

// run executes cuc with args and returns its error.
func run(t *testing.T, args ...string) error {
	t.Helper()
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	rootCmd.SetArgs(args)
	return rootCmd.Execute()
}

func TestLoopUsesBackoff(t *testing.T) {
	t.Cleanup(func() { backoff = Backoff })

	// 0 is invalid, so an error proves that the value is used
	err := run(t, "loop", "--backoff", "0")
	if err == nil || !strings.Contains(err.Error(), "between two checks") {
		t.Errorf("--backoff was ignored, got error: %v", err)
	}
}

func TestArgumentsAreRejected(t *testing.T) {
	for _, command := range []string{"loop", "version"} {
		err := run(t, command, "https://www.example.org/")
		if err == nil || !strings.Contains(err.Error(), "unknown command") {
			t.Errorf("%s accepted an argument, got error: %v", command, err)
		}
	}
}

func TestLoopHasNoVersionFlag(t *testing.T) {
	// --backoff 0 is invalid: loop must not start, even if -v is accepted
	t.Cleanup(func() { backoff = Backoff })
	err := run(t, "loop", "-v", "--backoff", "0")
	if err == nil || !strings.Contains(err.Error(), "unknown shorthand flag") {
		t.Errorf("loop accepted -v, got error: %v", err)
	}
}
