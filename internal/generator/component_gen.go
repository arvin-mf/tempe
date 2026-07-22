package generator

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"text/template"
)

type ComponentConfig struct {
	Name          string
	Package       string
	Type          string
	WithInterface bool
}

func GenerateComponent(cfg ComponentConfig) error {
	cleanName := strings.TrimSpace(cfg.Name)
	if cleanName == "" {
		return errors.New("component name cannot be empty")
	}

	if !validNameRegex.MatchString(cleanName) {
		return fmt.Errorf("invalid component name '%s': only alphanumeric, spaces, underscores, and hyphens are allowed", cfg.Name)
	}

	nameTitle := formatPascalCase(cleanName)
	nameRaw := formatCamelCase(nameTitle)

	if nameTitle == "" || !startWithLetterRegex.MatchString(nameTitle) {
		return fmt.Errorf("invalid component name '%s': must start with a letter", cfg.Name)
	}

	cleanType := strings.TrimSpace(cfg.Type)
	if cleanType == "" {
		return errors.New("component type cannot be empty")
	}

	if !validNameRegex.MatchString(cleanType) {
		return fmt.Errorf("invalid component type '%s': only alphanumeric, spaces, underscores, and hyphens are allowed", cfg.Type)
	}

	typeTitle := formatPascalCase(cleanType)
	if typeTitle == "" || !startWithLetterRegex.MatchString(typeTitle) {
		return fmt.Errorf("invalid component type '%s': must start with a letter", cfg.Type)
	}
	typeLower := strings.ToLower(typeTitle)

	fileName := fmt.Sprintf("%s_%s.go", strings.ToLower(nameTitle), typeLower)

	file, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	t, err := template.New("component-file").Parse(componentFileTemplate)
	if err != nil {
		return err
	}

	data := map[string]any{
		"Package":       cfg.Package,
		"NameRaw":       nameRaw,
		"NameTitle":     nameTitle,
		"TypeTitle":     typeTitle,
		"WithInterface": cfg.WithInterface,
	}

	return t.Execute(file, data)
}
