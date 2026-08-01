package generator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type ComponentConfig struct {
	Name          string
	Package       string
	Type          string
	Dir           string
	WithInterface bool
}

func GenerateComponent(cfg ComponentConfig) (string, error) {
	// 1. name validation
	cleanName := strings.TrimSpace(cfg.Name)
	if cleanName == "" {
		return "", errors.New("component name cannot be empty")
	}

	if !validNameRegex.MatchString(cleanName) {
		return "", fmt.Errorf("invalid component name '%s': only alphanumeric, spaces, underscores, and hyphens are allowed", cfg.Name)
	}

	nameTitle := formatPascalCase(cleanName)
	nameRaw := formatCamelCase(nameTitle)

	if nameTitle == "" || !startWithLetterRegex.MatchString(nameTitle) {
		return "", fmt.Errorf("invalid component name '%s': must start with a letter", cfg.Name)
	}

	// 2. type validation
	cleanType := strings.TrimSpace(cfg.Type)
	if cleanType == "" {
		return "", errors.New("component type cannot be empty")
	}

	if !validNameRegex.MatchString(cleanType) {
		return "", fmt.Errorf("invalid component type '%s': only alphanumeric, spaces, underscores, and hyphens are allowed", cfg.Type)
	}

	typeTitle := formatPascalCase(cleanType)
	if typeTitle == "" || !startWithLetterRegex.MatchString(typeTitle) {
		return "", fmt.Errorf("invalid component type '%s': must start with a letter", cfg.Type)
	}
	typeLower := strings.ToLower(typeTitle)

	// 3. package validation
	cleanPkg := strings.ToLower(strings.TrimSpace(cfg.Package))

	if cleanPkg == "" {
		cleanDir := strings.TrimSpace(cfg.Dir)

		if cleanDir != "" {
			cleanPkg = strings.ToLower(filepath.Base(cleanDir))
		} else {
			cleanPkg = strings.ToLower(strings.TrimSpace(cfg.Type))
		}
	}

	if cleanPkg == "" {
		return "", errors.New("package name cannot be empty")
	}

	if goKeywords[cleanPkg] {
		return "", fmt.Errorf("invalid package name '%s': cannot use Go reserved keywords", cfg.Package)
	}

	if !validPackageRegex.MatchString(cleanPkg) {
		return "", fmt.Errorf("invalid package name '%s': must start with a letter and contain only alphanumeric and underscores", cfg.Package)
	}

	// 4. file creation
	fileName := fmt.Sprintf("%s_%s.go", strings.ToLower(nameTitle), typeLower)

	dir := strings.TrimSpace(cfg.Dir)
	if dir == "" {
		dir = "."
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create target directory '%s': %w", dir, err)
	}

	path := filepath.Join(dir, fileName)

	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	t, err := template.New("component-file").Parse(componentFileTemplate)
	if err != nil {
		return "", err
	}

	data := map[string]any{
		"Package":       cleanPkg,
		"NameRaw":       nameRaw,
		"NameTitle":     nameTitle,
		"TypeTitle":     typeTitle,
		"WithInterface": cfg.WithInterface,
	}

	if err := t.Execute(file, data); err != nil {
		return "", fmt.Errorf("failed executing template: %w", err)
	}

	return cleanPkg, nil
}
