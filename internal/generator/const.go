package generator

import "regexp"

var (
	validNameRegex       = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_\s-]*$`)
	startWithLetterRegex = regexp.MustCompile(`^[a-zA-Z]`)
)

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
