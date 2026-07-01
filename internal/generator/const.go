package generator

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
