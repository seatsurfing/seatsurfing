package test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
	// Supported regional locales stay distinct; other UI locales map to a base language.
	res, err := GetEmailTemplatePath(GetEmailTemplatePathResetpassword(), "fr-CA")
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, "email-resetpw.json", filepath.Base(res))
	CheckTestString(t, "fr-CA", filepath.Base(filepath.Dir(res)))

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

func TestFrenchEmailTemplatesRender(t *testing.T) {
	ClearTestDB()
	templates := map[string]func() string{
		"resetpw":                   GetEmailTemplatePathResetpassword,
		"invite-user":               GetEmailTemplatePathInviteUser,
		"confirm-delete-org":        GetEmailTemplatePathConfirmDeleteOrg,
		"change-email":              GetEmailTemplatePathChangeEmailAddress,
		"recurring-booking-created": GetEmailTemplatePathRecurringBookingCreated,
		"booking-created":           GetEmailTemplatePathBookingCreated,
		"booking-updated":           GetEmailTemplatePathBookingUpdated,
		"booking-declined":          GetEmailTemplatePathBookingDeclined,
		"booking-approved":          GetEmailTemplatePathBookingApproved,
		"booking-deleted":           GetEmailTemplatePathBookingDeleted,
		"booking-approval-request":  GetEmailTemplatePathBookingApprovalRequest,
		"booking-reminder":          GetEmailTemplatePathBookingReminder,
		"footer":                    GetEmailTemplatePathFooter,
		"public-booking-confirm":    GetEmailTemplatePathPublicBookingConfirm,
		"public-booking-approved":   GetEmailTemplatePathPublicBookingApproved,
		"public-booking-declined":   GetEmailTemplatePathPublicBookingDeclined,
		"public-booking-deleted":    GetEmailTemplatePathPublicBookingDeleted,
	}
	for name, getter := range templates {
		for _, language := range []string{"fr", "fr-CA"} {
			t.Run(name+"/"+language, func(t *testing.T) {
				catalog := filepath.Join(GetConfig().FilesystemBasePath, "res")
				CheckTestString(t, filepath.Join(catalog, "email-"+name+".json"), getter())
				path, err := GetEmailTemplatePath(getter(), language)
				if err != nil {
					t.Fatal(err)
				}
				CheckTestString(t, filepath.Join(catalog, language, "email-"+name+".json"), path)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if name == "footer" {
					var footer []string
					if err := json.Unmarshal(data, &footer); err != nil {
						t.Fatal(err)
					}
					CheckTestBool(t, true, len(footer) > 0)
				} else {
					template, body, err := GetHTMLMailTemplate(data)
					if err != nil {
						t.Fatal(err)
					}
					CheckStringNotEmpty(t, template.Subject)
					CheckStringNotEmpty(t, body)
				}
			})
		}
	}
}

func TestSendFrenchEmailTemplates(t *testing.T) {
	ClearTestDB()
	for _, test := range []struct{ language, greeting, footer string }{
		{"fr", "Bonjour Template Test,", "Cet e-mail a été envoyé automatiquement"},
		{"fr-CA", "Bonjour Template Test,", "Ce courriel a été envoyé automatiquement"},
	} {
		t.Run(test.language, func(t *testing.T) {
			SendMailMockContent = ""
			err := SendEmail(&MailAddress{Address: "test@example.com"}, GetEmailTemplatePathResetpassword(), test.language,
				map[string]string{"recipientName": "Template Test", "orgDomain": "https://example.com/", "confirmID": "example"})
			if err != nil {
				t.Fatal(err)
			}
			CheckTestBool(t, true, strings.Contains(SendMailMockContent, test.greeting))
			CheckTestBool(t, true, strings.Contains(SendMailMockContent, test.footer))
			CheckTestBool(t, true, strings.Contains(SendMailMockContent, "https://example.com/ui/resetpw/example/"))
			CheckTestBool(t, false, strings.Contains(SendMailMockContent, "{{footer}}"))
			CheckTestBool(t, true, strings.Contains(SendMailMockContent, `lang="`+test.language+`"`))
		})
	}
}

func TestGetEmailTemplatePathRegionalFallback(t *testing.T) {
	ClearTestDB()
	catalog := t.TempDir()
	writeTemplate := func(locale string) string {
		path := filepath.Join(catalog, locale, "email-example.json")
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(`{"subject":"Example"}`), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	template := filepath.Join(catalog, "email-example.json")
	for _, locale := range []string{"en", "fr", "fr-CA"} {
		expected := writeTemplate(locale)
		resolved, err := GetEmailTemplatePath(template, "fr-CA")
		CheckTestIsNil(t, err)
		CheckTestString(t, expected, resolved)
	}
}
