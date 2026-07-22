package generator

import "regexp"

var (
	validNameRegex       = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_\s-]*$`)
	validPackageRegex    = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	startWithLetterRegex = regexp.MustCompile(`^[a-zA-Z]`)
)

var goKeywords = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true, "default": true, "defer": true, "else": true, "fallthrough": true,
	"for": true, "func": true, "go": true, "goto": true, "if": true,
	"import": true, "interface": true, "map": true, "package": true,
	"range": true, "return": true, "select": true, "struct": true,
	"switch": true, "type": true, "var": true,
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
