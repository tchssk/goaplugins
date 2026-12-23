package attributegetter

import (
	"path/filepath"

	"goa.design/goa/v3/codegen"
	"goa.design/goa/v3/codegen/service"
	"goa.design/goa/v3/eval"
	"goa.design/goa/v3/expr"
)

type (
	MethodData struct {
		BaseType string
		Name     string
		Type     string
	}
)

func init() {
	codegen.RegisterPlugin("attributegetter", "gen", nil, Generate)
}

func Generate(genpkg string, roots []eval.Root, files []*codegen.File) ([]*codegen.File, error) {
	for _, root := range roots {
		r, ok := root.(*expr.RootExpr)
		if !ok {
			continue
		}
		for _, f := range files {
			serviceAttributeGetter(f, r)
		}
	}
	return files, nil
}

func serviceAttributeGetter(f *codegen.File, root *expr.RootExpr) {
	if filepath.Base(f.Path) != "service.go" {
		return
	}
	var svc *expr.ServiceExpr
	for _, section := range f.Section("service") {
		data, ok := section.Data.(*service.Data)
		if !ok {
			return
		}
		svc = root.Service(data.Name)
	}
	if svc == nil {
		return
	}
	for _, section := range f.Section("service-payload") {
		data, ok := section.Data.(*service.MethodData)
		if !ok {
			continue
		}
		method := svc.Method(data.Name)
		if method == nil {
			continue
		}
		appendSections("service-payload-method", f, method.Payload, data.Payload, root.API.Meta)
	}
	for _, section := range f.Section("service-result") {
		data, ok := section.Data.(*service.MethodData)
		if !ok {
			continue
		}
		method := svc.Method(data.Name)
		if method == nil {
			continue
		}
		appendSections("service-result-method", f, method.Result, data.Result, root.API.Meta)
	}
	for _, section := range f.Section("service-user-type") {
		data, ok := section.Data.(*service.UserTypeData)
		if !ok {
			continue
		}
		appendSections("service-user-type-method", f, data.Type.Attribute(), data.VarName, root.API.Meta)
	}
}

func appendSections(sectionName string, f *codegen.File, att *expr.AttributeExpr, baseType string, apiMeta expr.MetaExpr) {
	if !expr.IsObject(att.Type) {
		return
	}
	if err := codegen.WalkMappedAttr(expr.NewMappedAttributeExpr(att), func(name, elem string, required bool, a *expr.AttributeExpr) error {
		if !mustGenerate(a.Meta, apiMeta) {
			return nil
		}
		f.SectionTemplates = append(f.SectionTemplates, &codegen.SectionTemplate{
			Name:   sectionName,
			Source: methodT,
			Data:   buildMethodData(att, name, a, baseType),
		})
		return nil
	}); err != nil {
		return
	}
}

func mustGenerate(metas ...expr.MetaExpr) bool {
	for _, meta := range metas {
		if m, ok := meta["attributegetter:generate"]; ok {
			return len(m) == 0 || m[0] != "false"
		}
	}
	return true
}

func buildMethodData(parent *expr.AttributeExpr, name string, att *expr.AttributeExpr, baseType string) *MethodData {
	scope := codegen.NewNameScope()
	typ := scope.GoTypeName(att)
	if parent.IsPrimitivePointer(name, true) || expr.IsObject(att.Type) {
		typ = "*" + typ
	}
	return &MethodData{
		BaseType: baseType,
		Name:     codegen.GoifyAtt(att, name, true),
		Type:     typ,
	}
}

var methodT = `
func (p *{{ .BaseType }}) Get{{ .Name }}() {{ .Type }} {
	return p.{{ .Name }}
}
`
