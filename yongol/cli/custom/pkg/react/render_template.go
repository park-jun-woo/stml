//ff:func feature=react type=generator control=sequence
//ff:what renderTemplate — templates/<name>.tmpl 하나를 값으로 채운다(json 함수: JS 글자 리터럴)
package react

import (
	"bytes"
	"fmt"
	"text/template"
)

// renderTemplate executes templates/<name>.tmpl with data.
func renderTemplate(name string, data templateData) ([]byte, error) {
	src, err := templateFS.ReadFile("templates/" + name + ".tmpl")
	if err != nil {
		return nil, fmt.Errorf("template %s: %w", name, err)
	}
	tmpl, err := template.New(name).Funcs(template.FuncMap{"json": jsString}).Parse(string(src))
	if err != nil {
		return nil, fmt.Errorf("template %s: %w", name, err)
	}
	var b bytes.Buffer
	if err := tmpl.Execute(&b, data); err != nil {
		return nil, fmt.Errorf("template %s: %w", name, err)
	}
	return b.Bytes(), nil
}
