/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package cmd

import (
	"io"
	"os"
	"testing"

	"github.com/davidaparicio/cuc/internal"
)

var versionOutput = "Client: CUC - Community\n" +
	"Version: 	v0.0.1-SNAPSHOT\n" +
	"Git commit: 	54a8d74ea3cf6fdcadfac10ee4a4f2553d4562f6q\n" +
	"Built: 		Thu Jan  1 01:00:00 CET 1970\n"

func TestVersionCMD(t *testing.T) {
	// https://stackoverflow.com/a/23205902
	tests := []internal.Test{
		/*{
			Title:          "print short version",
			Cmd:            rootCmd,
			Args:           []string{"-v"},
			ExpectedStdout: versionOutput,
		},
		{
			Title:          "print long version",
			Cmd:            rootCmd,
			Args:           []string{"--version"},
			ExpectedStdout: versionOutput,
		},*/
		{
			Title:          "print command version",
			Cmd:            rootCmd,
			Args:           []string{"version"},
			ExpectedStdout: versionOutput,
		},
	}
	internal.ExecuteSuite(t, tests)
}

func TestVersionGoesToStdout(t *testing.T) {
	stdout := os.Stdout
	t.Cleanup(func() { os.Stdout = stdout })
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	rootCmd.SetOut(nil) // the default, unlike in the other tests
	rootCmd.SetArgs([]string{versionCmd.Name()})
	err = rootCmd.Execute()
	w.Close()
	if err != nil {
		t.Fatal(err)
	}

	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != versionOutput {
		t.Errorf("unexpected stdout: %q", got)
	}
}
