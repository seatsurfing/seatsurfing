package test

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestUserPreferencesCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"value": "1"}`
	req := NewHTTPRequest("PUT", "/preference/"+PreferenceEnterTime.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/preference/"+PreferenceEnterTime.Name, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "1", resBody)

	payload = `{"value": "2"}`
	req = NewHTTPRequest("PUT", "/preference/"+PreferenceEnterTime.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/preference/"+PreferenceEnterTime.Name, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 string
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "2", resBody2)
}

func TestUserPreferencesCRUDMany(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)
	GetDatabase().DB().Exec("TRUNCATE users_preferences")

	payload := `[{"name": "enter_time", "value": "1"}, {"name": "workday_start", "value": "05:00"}]`
	req := NewHTTPRequest("PUT", "/preference/", loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/preference/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody []GetSettingsResponse
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestInt(t, 2, len(resBody))
	CheckTestString(t, PreferenceEnterTime.Name, resBody[0].Name)
	CheckTestString(t, PreferenceWorkdayStart.Name, resBody[1].Name)
	CheckTestString(t, "1", resBody[0].Value)
	CheckTestString(t, "05:00", resBody[1].Value)

	payload = `[{"name": "enter_time", "value": "2"}, {"name": "workday_start", "value": "03:00"}]`
	req = NewHTTPRequest("PUT", "/preference/", loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/preference/", loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 []GetSettingsResponse
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestInt(t, 2, len(resBody2))
	CheckTestString(t, PreferenceEnterTime.Name, resBody2[0].Name)
	CheckTestString(t, PreferenceWorkdayStart.Name, resBody2[1].Name)
	CheckTestString(t, "2", resBody2[0].Value)
	CheckTestString(t, "03:00", resBody2[1].Value)
}

func TestUserPreferencesApprovalNotifications(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Test default value (should be "0" = false)
	req := NewHTTPRequest("GET", "/preference/"+PreferenceApprovalNotifications.Name, loginResponse.UserID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "0", resBody)

	// Test setting to true
	payload := `{"value": "1"}`
	req = NewHTTPRequest("PUT", "/preference/"+PreferenceApprovalNotifications.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify it was set to true
	req = NewHTTPRequest("GET", "/preference/"+PreferenceApprovalNotifications.Name, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody2 string
	json.Unmarshal(res.Body.Bytes(), &resBody2)
	CheckTestString(t, "1", resBody2)

	// Test setting to false
	payload = `{"value": "0"}`
	req = NewHTTPRequest("PUT", "/preference/"+PreferenceApprovalNotifications.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Verify it was set to false
	req = NewHTTPRequest("GET", "/preference/"+PreferenceApprovalNotifications.Name, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody3 string
	json.Unmarshal(res.Body.Bytes(), &resBody3)
	CheckTestString(t, "0", resBody3)
}
func TestPreferencesGetNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Invalid preference name → 404
	req := NewHTTPRequest("GET", "/preference/nonexistentpreference", user.ID, nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestPreferencesPutInvalid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Invalid preference name → 404
	payload := `{"value": "somevalue"}`
	req := NewHTTPRequest("PUT", "/preference/nonexistentpreference", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
}

func TestPreferencesPutLocationNotFound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	payload := `{"value": "00000000-0000-4000-8000-000000000000"}`
	req := NewHTTPRequest("PUT", "/preference/location_id", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestPreferencesPutLocationForeignOrg(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	org2 := CreateTestOrg("test2.com")
	l := &Location{Name: "Foreign", OrganizationID: org2.ID}
	GetLocationRepository().Create(l)

	payload := `{"value": "` + l.ID + `"}`
	req := NewHTTPRequest("PUT", "/preference/location_id", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestPreferencesPutLocationValid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	l := &Location{Name: "Own", OrganizationID: org.ID}
	GetLocationRepository().Create(l)

	payload := `{"value": "` + l.ID + `"}`
	req := NewHTTPRequest("PUT", "/preference/location_id", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}

func TestPreferencesPutInvalidColor(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Invalid color values → 400
	payload := `[{"name": "booked_color", "value": "this is invalid"}, {"name": "disallowed_color", "value": "` + CreateTestString(1000) + `"}]`
	req := NewHTTPRequest("PUT", "/preference/", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestPreferencesPutWorkdaysValid(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	payload := `{"value": "1,2,3"}`
	req := NewHTTPRequest("PUT", "/preference/"+PreferenceWorkdays.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/preference/"+PreferenceWorkdays.Name, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "1,2,3", resBody)
}

func TestPreferencesPutWorkdaysDuplicate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Duplicate weekday values → 400
	payload := `{"value": "1,2,2"}`
	req := NewHTTPRequest("PUT", "/preference/"+PreferenceWorkdays.Name, user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestPreferencesForbiddenNoAuth(t *testing.T) {
	ClearTestDB()

	// No auth → 401
	req := NewHTTPRequest("GET", "/preference/", "", nil)
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusUnauthorized, res.Code)
}

func TestPreferencesCalDavListCalendarsInvalidBody(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	// Empty body → 400 (bad request) or 500 (CRYPT_KEY missing) or 404 (connection fails)
	req := NewHTTPRequest("POST", "/preference/caldav/listCalendars", user.ID, bytes.NewBufferString(`{}`))
	res := ExecuteTestRequest(req)
	if res.Code != http.StatusBadRequest && res.Code != http.StatusInternalServerError && res.Code != http.StatusNotFound {
		t.Fatalf("Expected 400, 404 or 500, got %d", res.Code)
	}
}

// newCountingTLSServer starts an https test server and counts accepted TCP
// connections. Connections are counted instead of handled requests because the
// CalDAV client does not trust the test certificate, so the TLS handshake fails
// before any handler runs.
func newCountingTLSServer() (*httptest.Server, *atomic.Int32) {
	var conns atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	srv.StartTLS()
	return srv, &conns
}

func TestPreferencesCalDavListCalendarsBlocksPrivateOutbound(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	srv, conns := newCountingTLSServer()
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = true
	defer func() { GetConfig().BlockPrivateOutbound = false }()

	payload := `{"url": "` + srv.URL + `/dav/", "username": "u", "password": "p"}`
	req := NewHTTPRequest("POST", "/preference/caldav/listCalendars", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
	CheckTestInt(t, 0, int(conns.Load()))
}

func TestPreferencesCalDavListCalendarsAllowsPrivateOutboundByDefault(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	srv, conns := newCountingTLSServer()
	defer srv.Close()

	payload := `{"url": "` + srv.URL + `/dav/", "username": "u", "password": "p"}`
	req := NewHTTPRequest("POST", "/preference/caldav/listCalendars", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)
	CheckTestBool(t, true, conns.Load() > 0)
}

func TestPreferencesCalDavListCalendarsRejectsNonHTTPS(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	for _, url := range []string{srv.URL + "/dav/", "javascript://test.com/%0aalert(1)", "ftp://test.com/dav/"} {
		payload := `{"url": "` + url + `", "username": "u", "password": "p"}`
		req := NewHTTPRequest("POST", "/preference/caldav/listCalendars", user.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}
	CheckTestInt(t, 0, int(hits.Load()))
}

func TestPreferencesPutCalDavURL(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	for _, url := range []string{"http://test.com/dav/", "javascript://test.com/%0aalert(1)", "not a url"} {
		payload := `{"value": "` + url + `"}`
		req := NewHTTPRequest("PUT", "/preference/caldav_url", user.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
	}

	// https and empty (CalDAV disabled) are accepted
	for _, url := range []string{"https://test.com/dav/", ""} {
		payload := `{"value": "` + url + `"}`
		req := NewHTTPRequest("PUT", "/preference/caldav_url", user.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	}
}

func TestPreferencesCalDavPassIsWriteOnly(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	payload := `[{"name": "caldav_user", "value": "alice"}, {"name": "caldav_pass", "value": "secret"}]`
	req := NewHTTPRequest("PUT", "/preference/", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/preference/", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var list []GetSettingsResponse
	json.Unmarshal(res.Body.Bytes(), &list)
	foundUser := false
	for _, e := range list {
		if e.Name == "caldav_pass" {
			t.Fatal("caldav_pass must not be returned")
		}
		if e.Name == "caldav_user" {
			foundUser = true
			CheckTestString(t, "alice", e.Value)
		}
	}
	CheckTestBool(t, true, foundUser)

	req = NewHTTPRequest("GET", "/preference/caldav_pass", user.ID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNotFound, res.Code)

	stored, err := GetUserPreferencesRepository().Get(user.ID, "caldav_pass")
	CheckTestIsNil(t, err)
	decrypted, err := DecryptString(stored)
	CheckTestIsNil(t, err)
	CheckTestString(t, "secret", decrypted)
}

func TestUserPreferencesMailLanguageValidation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// Any supported mail language code is accepted as manual override
	payload := `{"value": "fr"}`
	req := NewHTTPRequest("PUT", "/preference/"+PreferenceMailLanguage.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	// Full UI locales are not valid as manual override (exact codes only)
	payload = `{"value": "fr-CA"}`
	req = NewHTTPRequest("PUT", "/preference/"+PreferenceMailLanguage.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)

	payload = `{"value": "xx"}`
	req = NewHTTPRequest("PUT", "/preference/"+PreferenceMailLanguage.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestUserPreferencesUILanguageValidation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	loginResponse := LoginTestUser(user.ID)

	// The UI syncs its full locale
	payload := `{"value": "fr-CA"}`
	req := NewHTTPRequest("PUT", "/preference/"+PreferenceUILanguage.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)

	req = NewHTTPRequest("GET", "/preference/"+PreferenceUILanguage.Name, loginResponse.UserID, nil)
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusOK, res.Code)
	var resBody string
	json.Unmarshal(res.Body.Bytes(), &resBody)
	CheckTestString(t, "fr-CA", resBody)

	// Locales that cannot be mapped to a mail language are rejected
	payload = `{"value": "xx"}`
	req = NewHTTPRequest("PUT", "/preference/"+PreferenceUILanguage.Name, loginResponse.UserID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusBadRequest, res.Code)
}

func TestPreferencesCalDavURLChangeDropsPassword(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	setCalDav := func(url, pass string) {
		payload := `[{"name": "caldav_url", "value": "` + url + `"}, {"name": "caldav_user", "value": "alice"}, {"name": "caldav_pass", "value": "` + pass + `"}, {"name": "caldav_path", "value": "/calendars/alice/"}]`
		req := NewHTTPRequest("PUT", "/preference/", user.ID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	}

	getStoredPass := func() string {
		stored, err := GetUserPreferencesRepository().Get(user.ID, "caldav_pass")
		CheckTestIsNil(t, err)
		if stored == "" {
			return ""
		}
		decrypted, err := DecryptString(stored)
		CheckTestIsNil(t, err)
		return decrypted
	}

	setCalDav("https://cal.example.com/dav/", "secret1")
	CheckTestString(t, "secret1", getStoredPass())

	// Changing only the URL via the single-preference endpoint must drop the password
	payload := `{"value": "https://evil.example.net/dav/"}`
	req := NewHTTPRequest("PUT", "/preference/caldav_url", user.ID, bytes.NewBufferString(payload))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	CheckTestString(t, "", getStoredPass())

	// Setting URL and password together via the bulk endpoint must keep the new password
	setCalDav("https://cal.example.com/dav/", "secret2")
	CheckTestString(t, "secret2", getStoredPass())

	// Sending password before URL in the bulk payload must still work (URL is sorted first)
	payload = `[{"name": "caldav_pass", "value": "secret3"}, {"name": "caldav_url", "value": "https://other.example.com/dav/"}]`
	req = NewHTTPRequest("PUT", "/preference/", user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	CheckTestString(t, "secret3", getStoredPass())

	// Re-setting the same URL must not drop the password
	setCalDav("https://other.example.com/dav/", "secret4")
	payload = `{"value": "https://other.example.com/dav/"}`
	req = NewHTTPRequest("PUT", "/preference/caldav_url", user.ID, bytes.NewBufferString(payload))
	res = ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	CheckTestString(t, "secret4", getStoredPass())
}
