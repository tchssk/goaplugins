package attributesetter_test

import (
	"bytes"
	"go/format"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tchssk/goaplugins/v3/attributesetter"
	"github.com/tchssk/goaplugins/v3/attributesetter/testdata"
	"goa.design/goa/v3/codegen"
	"goa.design/goa/v3/codegen/service"
	"goa.design/goa/v3/eval"
	"goa.design/goa/v3/expr"
)

func TestService(t *testing.T) {
	cases := []struct {
		Name string
		DSL  func()
		Code string
	}{
		{"single service", testdata.SingleServiceDSL, testdata.SimpleCode},
		{"service with collection", testdata.ServiceWithCollectionDSL, testdata.ServiceWithCollectionCode},
		{"service with default", testdata.ServiceWithDefaultDSL, testdata.ServiceWithDefaultCode},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Code, generateCode(t, c.DSL))
		})
	}
}

func TestAPIMeta(t *testing.T) {
	cases := []struct {
		Name    string
		DSL     func()
		Setters []string
	}{
		{"unset", testdata.APIMetaUnsetDSL, []string{
			"func (p *Payload) SetMetaUnset(v *string)",
			"func (p *Payload) SetMetaTrue(v *string)",
			"func (p *Payload) SetMetaNoValue(v *string)",
			"func (p *Payload) SetChild(v *Child)",
			"func (p *Result) SetMetaUnset(v *string)",
			"func (p *Result) SetMetaTrue(v *string)",
			"func (p *Result) SetMetaNoValue(v *string)",
			"func (p *Child) SetMetaUnset(v *string)",
			"func (p *Child) SetMetaTrue(v *string)",
			"func (p *Child) SetMetaNoValue(v *string)",
		}},
		{"false", testdata.APIMetaFalseDSL, []string{
			"func (p *Payload) SetMetaTrue(v *string)",
			"func (p *Payload) SetMetaNoValue(v *string)",
			"func (p *Result) SetMetaTrue(v *string)",
			"func (p *Result) SetMetaNoValue(v *string)",
			"func (p *Child) SetMetaTrue(v *string)",
			"func (p *Child) SetMetaNoValue(v *string)",
		}},
		{"true", testdata.APIMetaTrueDSL, []string{
			"func (p *Payload) SetMetaUnset(v *string)",
			"func (p *Payload) SetMetaTrue(v *string)",
			"func (p *Payload) SetMetaNoValue(v *string)",
			"func (p *Payload) SetChild(v *Child)",
			"func (p *Result) SetMetaUnset(v *string)",
			"func (p *Result) SetMetaTrue(v *string)",
			"func (p *Result) SetMetaNoValue(v *string)",
			"func (p *Child) SetMetaUnset(v *string)",
			"func (p *Child) SetMetaTrue(v *string)",
			"func (p *Child) SetMetaNoValue(v *string)",
		}},
	}
	method := regexp.MustCompile(`(?m)^func \(\w+ \*\w+\) \w+\(v [^)]+\)`)
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Setters, method.FindAllString(generateCode(t, c.DSL), -1))
		})
	}
}

func generateCode(t *testing.T, dsl func()) string {
	t.Helper()
	root := codegen.RunDSL(t, dsl)
	require.Len(t, root.Services, 1)
	generation, err := codegen.NewGeneration("goa.design/goa/example", []eval.Root{root})
	require.NoError(t, err)
	plan, err := service.NewPlan(root, generation, expr.NewExampleGenerator(root.API.RandomizerFactory))
	require.NoError(t, err)
	require.NoError(t, generation.Freeze())
	require.NoError(t, plan.Link())
	fs, err := service.Files(plan)
	require.NoError(t, err)
	require.NotNil(t, fs)
	_, err = attributesetter.Generate("", []eval.Root{root}, fs)
	require.NoError(t, err)
	buf := new(bytes.Buffer)
	for _, f := range fs {
		if filepath.Base(f.Path) != "service.go" {
			continue
		}
		for _, s := range f.SectionTemplates[1:] {
			require.NoError(t, s.Write(buf))
		}
	}
	bs, err := format.Source(buf.Bytes())
	require.NoError(t, err)
	return string(bs)
}
