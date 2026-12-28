package test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func sizedJSONBody(size int) []byte {
	prefix := []byte(`{"value":"`)
	suffix := []byte(`"}`)
	return append(append(prefix, bytes.Repeat([]byte("a"), size-len(prefix)-len(suffix))...), suffix...)
}

func TestRequestBodyLimits(t *testing.T) {
	tests := []struct {
		name  string
		path  string
		limit int
	}{
		{name: "public", path: "/auth/passkey/login/finish", limit: 64 * 1024},
		{name: "authenticated", path: "/location/00000000-0000-0000-0000-000000000000/space/bulk", limit: 1024 * 1024},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, tc := range []struct {
				name    string
				size    int
				wantErr bool
			}{
				{name: "atLimit", size: tt.limit},
				{name: "aboveLimit", size: tt.limit + 1, wantErr: true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					req := httptest.NewRequest(http.MethodPost, tt.path, bytes.NewReader(sizedJSONBody(tc.size)))
					var target struct {
						Value string `json:"value"`
					}
					err := UnmarshalBody(req, &target)
					if tc.wantErr && err == nil {
						t.Fatal("expected an error")
					}
					if !tc.wantErr && err != nil {
						t.Fatalf("unexpected error: %v", err)
					}
				})
			}
		})
	}
}

func TestSpaceBulkUpdateListLimits(t *testing.T) {
	item := `{"name":"Space","shape":"rect","fontSize":"normal"}`
	list := strings.TrimSuffix(strings.Repeat(item+",", 65), ",")
	ids := strings.TrimSuffix(strings.Repeat(`"id",`, 65), ",")
	tests := []struct {
		name    string
		payload string
	}{
		{name: "creates", payload: `{"creates":[` + list + `]}`},
		{name: "updates", payload: `{"updates":[` + list + `]}`},
		{name: "deleteIds", payload: `{"deleteIds":[` + ids + `]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/location/00000000-0000-0000-0000-000000000000/space/bulk", strings.NewReader(tt.payload))
			var target SpaceBulkUpdateRequest
			if err := UnmarshalValidateBody(req, &target); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestSpacesBulkUpdateForbiddenBeforeBodyRead(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location, _ := CreateTestLocationAndSpace(org)

	req := NewHTTPRequest(http.MethodPost, "/location/"+location.ID+"/space/bulk", user.ID, iotest.ErrReader(errors.New("read failure")))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusForbidden, res.Code)
}

func TestLocationsUploadLargeFile(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	location, _ := CreateTestLocationAndSpace(org)
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><!--` + strings.Repeat("a", 1024*1024) + `--></svg>`)

	req := NewHTTPRequest(http.MethodPost, "/location/"+location.ID+"/map", admin.ID, bytes.NewReader(data))
	res := ExecuteTestRequest(req)
	CheckTestResponseCode(t, http.StatusNoContent, res.Code)
}
