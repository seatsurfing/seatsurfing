package test

import (
	"path/filepath"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestGetEmailTemplatePathExists(t *testing.T) {
	res, err := GetEmailTemplatePath(GetEmailTemplatePathResetpassword(), "de")
	CheckStringNotEmpty(t, res)
	CheckTestBool(t, true, err == nil)
}

func TestGetEmailTemplatePathFallback(t *testing.T) {
	res, err := GetEmailTemplatePath(GetEmailTemplatePathResetpassword(), "notexists")
	CheckStringNotEmpty(t, res)
	CheckTestBool(t, true, err == nil)
}

func TestGetEmailTemplatePathNotExists(t *testing.T) {
	path, _ := filepath.Abs("./res/notexisting.txt")
	res, err := GetEmailTemplatePath(path, "en")
	CheckTestString(t, "", res)
	CheckTestBool(t, true, err != nil)
}

func TestGetEmailTemplatePathLocaleMapping(t *testing.T) {
	// UI locales are mapped to their base mail language
	res, err := GetEmailTemplatePath(GetEmailTemplatePathResetpassword(), "fr-CA")
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, "email-resetpw.json", filepath.Base(res))
	CheckTestString(t, "fr", filepath.Base(filepath.Dir(res)))

	res, err = GetEmailTemplatePath(GetEmailTemplatePathResetpassword(), "en-GB")
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, "en", filepath.Base(filepath.Dir(res)))
}

func TestGetEmailTemplatePathAllCatalogueLanguages(t *testing.T) {
	// Every supported mail language must have a complete template set
	for _, lang := range SupportedMailLanguages {
		res, err := GetEmailTemplatePath(GetEmailTemplatePathResetpassword(), lang)
		CheckTestBool(t, true, err == nil)
		CheckTestString(t, lang, filepath.Base(filepath.Dir(res)))

		res, err = GetEmailTemplatePath(GetEmailTemplatePathFooter(), lang)
		CheckTestBool(t, true, err == nil)
		CheckTestString(t, lang, filepath.Base(filepath.Dir(res)))
	}
}

func TestReplaceVarsInTemplate(t *testing.T) {
	template := "Hello {{name}}, your code is {{code}}."
	vars := map[string]string{
		"name": "John <Test>",
		"code": "123456",
	}
	result := ReplaceVarsInTemplate(template, vars)
	expected := "Hello John &lt;Test&gt;, your code is 123456."
	CheckTestString(t, expected, result)

	vars["code"] = ""
	result = ReplaceVarsInTemplate(template, vars)
	expected = "Hello John &lt;Test&gt;, your code is ."
	CheckTestString(t, expected, result)

	vars["name"] = ""
	result = ReplaceVarsInTemplate(template, vars)
	expected = "Hello , your code is ."
	CheckTestString(t, expected, result)
}

func TestReplaceVarsInTemplateConditions(t *testing.T) {
	template := "Hello {{name}}, {{if showCode}}your code is {{code}}{{end}}{{if !showCode}}you don't have a code{{end}}."
	vars := map[string]string{
		"name": "John",
		"code": "123<456>",
	}

	vars["showCode"] = "1"
	result := ReplaceVarsInTemplate(template, vars)
	expected := "Hello John, your code is 123&lt;456&gt;."
	CheckTestString(t, expected, result)

	vars["showCode"] = "0"
	result = ReplaceVarsInTemplate(template, vars)
	expected = "Hello John, you don't have a code."
	CheckTestString(t, expected, result)
}
