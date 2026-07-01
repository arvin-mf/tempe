package generator

import (
	"fmt"
	"os"
	"strings"
	"text/template"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type ComponentConfig struct {
	Name          string
	Package       string
	Type          string
	WithInterface bool
}

const componentFileTemplate = `package {{.Package}}
{{if .WithInterface}}
type {{.NameTitle}}{{.TypeTitle}} interface {
	// now code!
}

type {{.NameRaw}}{{.TypeTitle}} struct {
	// keep going!
}

func New{{.NameTitle}}{{.TypeTitle}}() {{.NameTitle}}{{.TypeTitle}} {
	return &{{.NameRaw}}{{.TypeTitle}}{}
}
{{else}}
type {{.NameTitle}}{{.TypeTitle}} struct {
	// now code!
}

func New{{.NameTitle}}{{.TypeTitle}}() *{{.NameTitle}}{{.TypeTitle}} {
	return &{{.NameTitle}}{{.TypeTitle}}{}
}
{{end}}
`

func GenerateComponent(cfg ComponentConfig) error {
	caser := cases.Title(language.English)

	nameTitle := caser.String(cfg.Name)
	typeLower := strings.ToLower(cfg.Type)
	typeTitle := caser.String(typeLower)

	fileName := fmt.Sprintf("%s_%s.go", strings.ToLower(cfg.Name), typeLower)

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
		"NameRaw":       cfg.Name,
		"NameTitle":     nameTitle,
		"TypeTitle":     typeTitle,
		"WithInterface": cfg.WithInterface,
	}

	return t.Execute(file, data)
}
