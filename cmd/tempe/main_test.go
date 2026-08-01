package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func resetFlags() {
	rootCmd.Flags().VisitAll(func(f *pflag.Flag) {
		f.Value.Set(f.DefValue)
		f.Changed = false
	})

	for _, cmd := range rootCmd.Commands() {
		cmd.Flags().VisitAll(func(f *pflag.Flag) {
			f.Value.Set(f.DefValue)
			f.Changed = false
		})
	}
}

func TestCLI_ServiceCommand(t *testing.T) {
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

	t.Run("InvalidNameArg", func(t *testing.T) {
		buffer := new(bytes.Buffer)
		rootCmd.SetOut(buffer)
		rootCmd.SetErr(buffer)

		resetFlags()

		rootCmd.SetArgs([]string{"service", "-n", "765invalidname"})

		err := rootCmd.Execute()

		out := buffer.String()
		if err == nil && !strings.Contains(out, "Failed to generate") && !strings.Contains(out, "invalid") {
			t.Errorf("expected error or failure log due to invalid component name, got output: %s", out)
		}
	})

	t.Run("ValidCommand_WithDir", func(t *testing.T) {
		tDir := t.TempDir()
		wd, _ := os.Getwd()
		_ = os.Chdir(tDir)
		defer os.Chdir(wd)

		buffer := new(bytes.Buffer)
		rootCmd.SetOut(buffer)
		rootCmd.SetErr(buffer)

		resetFlags()

		subDir := "internal/service"
		rootCmd.SetArgs([]string{"service", "-n", "something", "-d", subDir})

		err := rootCmd.Execute()
		if err != nil {
			t.Fatalf("cli execution failed: %v", err)
		}

		out := buffer.String()
		expectedLog := "Successfully generated something in package service!"
		if !strings.Contains(out, expectedLog) {
			t.Errorf("expected log '%s', got '%s'", expectedLog, out)
		}

		expectedFilename := filepath.Join(tDir, subDir, "something_service.go")
		if _, err := os.Stat(expectedFilename); os.IsNotExist(err) {
			t.Errorf("expected file '%s' was not created via cli command with --dir flag", expectedFilename)
		}
	})

	t.Run("ValidCommand_AllFlagsSet", func(t *testing.T) {
		tDir := t.TempDir()
		wd, _ := os.Getwd()
		_ = os.Chdir(tDir)
		defer os.Chdir(wd)

		buffer := new(bytes.Buffer)
		rootCmd.SetOut(buffer)
		rootCmd.SetErr(buffer)

		resetFlags()

		rootCmd.SetArgs([]string{
			"service",
			"-n", "inventory loan",
			"-p", "inventory_srv",
			"-d", "internal/service",
			"--interface",
		})

		err := rootCmd.Execute()
		if err != nil {
			t.Fatalf("cli execution failed: %v", err)
		}

		expectedFilename := filepath.Join(tDir, "internal/service", "inventoryloan_service.go")
		content, err := os.ReadFile(expectedFilename)
		if err != nil {
			t.Fatalf("expected file '%s' was not created: %v", expectedFilename, err)
		}

		if !strings.Contains(string(content), "package inventory_srv") {
			t.Errorf("expected package 'inventory_srv' in content, got:\n%s", string(content))
		}
		if !strings.Contains(string(content), "InventoryLoanService interface") {
			t.Errorf("expected interface definition in content, got:\n%s", string(content))
		}
	})
}
