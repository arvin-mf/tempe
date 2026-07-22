package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func TestCLI_ServiceCommand(t *testing.T) {
	resetFlags := func() {
		serviceCmd.Flags().VisitAll(func(flag *pflag.Flag) {
			flag.Value.Set(flag.DefValue)
			flag.Changed = false
		})
	}

	t.Run("ValidCommand", func(t *testing.T) {
		tDir := t.TempDir()
		wd, _ := os.Getwd()
		_ = os.Chdir(tDir)
		defer os.Chdir(wd)

		buffer := new(bytes.Buffer)
		rootCmd.SetOut(buffer)
		rootCmd.SetErr(buffer)

		resetFlags()

		rootCmd.SetArgs([]string{"service", "-n", "something"})

		err := rootCmd.Execute()
		if err != nil {
			t.Fatalf("cli execution failed: %v", err)
		}

		out := buffer.String()
		expectedLog := "Successfully generated something in package service!"
		if !strings.Contains(out, expectedLog) {
			t.Errorf("expected log %s, got %s", expectedLog, out)
		}

		expectedFilename := filepath.Join(tDir, "something_service.go")
		if _, err := os.Stat(expectedFilename); os.IsNotExist(err) {
			t.Errorf("expected file '%s' was not created via cli command", expectedFilename)
		}
	})

	t.Run("MissingNameArg", func(t *testing.T) {
		buffer := new(bytes.Buffer)
		rootCmd.SetOut(buffer)
		rootCmd.SetErr(buffer)

		resetFlags()

		rootCmd.SetArgs([]string{"service"})

		err := rootCmd.Execute()
		if err == nil {
			t.Error("expected error due to missing required flag '--name', got nil")
		}
	})
}
