package attributegetter_test

import (
	"bytes"
	"go/format"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tchssk/goaplugins/v3/attributegetter"
	"github.com/tchssk/goaplugins/v3/attributegetter/testdata"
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
		Getters []string
	}{
		{"unset", testdata.APIMetaUnsetDSL, []string{
			"func (p *Payload) GetMetaUnset()",
			"func (p *Payload) GetMetaTrue()",
			"func (p *Payload) GetMetaNoValue()",
			"func (p *Payload) GetChild()",
			"func (p *Result) GetMetaUnset()",
			"func (p *Result) GetMetaTrue()",
			"func (p *Result) GetMetaNoValue()",
			"func (p *Child) GetMetaUnset()",
			"func (p *Child) GetMetaTrue()",
			"func (p *Child) GetMetaNoValue()",
		}},
		{"false", testdata.APIMetaFalseDSL, []string{
			"func (p *Payload) GetMetaTrue()",
			"func (p *Payload) GetMetaNoValue()",
			"func (p *Result) GetMetaTrue()",
			"func (p *Result) GetMetaNoValue()",
			"func (p *Child) GetMetaTrue()",
			"func (p *Child) GetMetaNoValue()",
		}},
		{"true", testdata.APIMetaTrueDSL, []string{
			"func (p *Payload) GetMetaUnset()",
			"func (p *Payload) GetMetaTrue()",
			"func (p *Payload) GetMetaNoValue()",
			"func (p *Payload) GetChild()",
			"func (p *Result) GetMetaUnset()",
			"func (p *Result) GetMetaTrue()",
			"func (p *Result) GetMetaNoValue()",
			"func (p *Child) GetMetaUnset()",
			"func (p *Child) GetMetaTrue()",
			"func (p *Child) GetMetaNoValue()",
		}},
	}
	method := regexp.MustCompile(`(?m)^func \(\w+ \*\w+\) \w+\(\)`)
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			assert.Equal(t, c.Getters, method.FindAllString(generateCode(t, c.DSL), -1))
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
	_, err = attributegetter.Generate("", []eval.Root{root}, fs)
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
