package test

import (
	"compress/gzip"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

// newCalDAVTestServer answers CalDAV discovery requests with a valid
// multistatus response. When oversized is true, the response carries a
// gzip-compressed XML comment that decompresses to more than
// MaxOutboundResponseBytes while staying small on the wire.
func newCalDAVTestServer(t *testing.T, oversized bool) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PROPFIND" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<d:multistatus xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav">
  <d:response>
    <d:href>%s</d:href>
    <d:propstat>
      <d:prop>
        <d:current-user-principal><d:href>/principal/</d:href></d:current-user-principal>
        <c:calendar-home-set><d:href>/calendars/</d:href></c:calendar-home-set>
      </d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
</d:multistatus>`, r.URL.Path)
		if oversized {
			padding := strings.Repeat("a", MaxOutboundResponseBytes+1)
			body = strings.Replace(body, "</d:multistatus>", "<!--"+padding+"--></d:multistatus>", 1)
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusMultiStatus)
		gz := gzip.NewWriter(w)
		gz.Write([]byte(body))
		gz.Close()
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCalDAVClientConnectSuccess(t *testing.T) {
	GetConfig().BlockPrivateOutbound = false
	srv := newCalDAVTestServer(t, false)

	client := &CalDAVClient{}
	err := client.Connect(srv.URL, "user", "pass")
	CheckTestBool(t, true, err == nil)
}

func TestCalDAVClientConnectOversizedResponse(t *testing.T) {
	GetConfig().BlockPrivateOutbound = false
	srv := newCalDAVTestServer(t, true)

	client := &CalDAVClient{}
	err := client.Connect(srv.URL, "user", "pass")
	CheckTestBool(t, true, err != nil)
	CheckTestBool(t, true, errors.Is(err, ErrResponseTooLarge))
}
