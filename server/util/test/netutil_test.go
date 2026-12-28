package test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

func TestNetutilHttpClientCustomResolver(t *testing.T) {
	os.Setenv("DNS_SERVER", "8.8.8.8")
	GetConfig().ReadConfig()
	client := GetHTTPClientWithCustomDNS(false)
	req, err := http.NewRequest(http.MethodGet, "https://www.google.com", nil)
	CheckTestBool(t, true, err == nil)
	res, err := client.Do(req)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 200, res.StatusCode)
}

func TestNetutilIsBlockedOutboundIP(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254", "100.64.0.1", "0.0.0.0", "0.1.2.3", "::1", "::", "fe80::1", "fd00::1", "::ffff:127.0.0.1", "::ffff:169.254.169.254", "64:ff9b::a00:1", "64:ff9b:1::a00:1", "224.0.0.1"}
	for _, s := range blocked {
		CheckTestBool(t, true, IsBlockedOutboundIP(net.ParseIP(s)))
	}
	allowed := []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111", "::ffff:8.8.8.8"}
	for _, s := range allowed {
		CheckTestBool(t, false, IsBlockedOutboundIP(net.ParseIP(s)))
	}
}

func TestNetutilOutboundHTTPClientBlocksPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = true
	defer func() { GetConfig().BlockPrivateOutbound = false }()

	_, err := GetOutboundHTTPClient().Get(srv.URL)
	CheckTestBool(t, true, errors.Is(err, ErrBlockedOutboundAddress))
}

func TestNetutilOutboundHTTPClientAllowsPrivateWhenDisabled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = false

	res, err := GetOutboundHTTPClient().Get(srv.URL)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, http.StatusOK, res.StatusCode)
	res.Body.Close()
}

func TestNetutilInsecureSkipVerifyClientBlocksPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = true
	defer func() { GetConfig().BlockPrivateOutbound = false }()

	_, err := GetHTTPClientInsecureSkipVerify().Get(srv.URL)
	CheckTestBool(t, true, errors.Is(err, ErrBlockedOutboundAddress))
}

func TestNetutilInsecureSkipVerifyClientAllowsPrivateWhenDisabled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = false

	res, err := GetHTTPClientInsecureSkipVerify().Get(srv.URL)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, http.StatusOK, res.StatusCode)
	res.Body.Close()
}

func TestNetutilClientsLimitRedirects(t *testing.T) {
	newServer := func(tls bool) *httptest.Server {
		var srv *httptest.Server
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, srv.URL, http.StatusFound)
		})
		if tls {
			srv = httptest.NewTLSServer(h)
		} else {
			srv = httptest.NewServer(h)
		}
		return srv
	}
	GetConfig().BlockPrivateOutbound = false

	plain := newServer(false)
	defer plain.Close()
	_, err := GetHTTPClientInsecureSkipVerify().Get(plain.URL)
	CheckTestBool(t, true, err != nil && strings.Contains(err.Error(), "stopped after 5 redirects"))

	secure := newServer(true)
	defer secure.Close()
	client := GetOutboundHTTPClient()
	client.Transport.(*ResponseLimitRoundTripper).Next.(*http.Transport).TLSClientConfig = secure.Client().Transport.(*http.Transport).TLSClientConfig
	_, err = client.Get(secure.URL)
	CheckTestBool(t, true, err != nil && strings.Contains(err.Error(), "stopped after 5 redirects"))
}

// TestNetutilNoUnguardedHTTPClients makes sure new outbound HTTP calls do not bypass
// the BLOCK_PRIVATE_OUTBOUND protection by using a bare http client. Requests to
// user-controlled destinations must use GetOutboundHTTPClient() or
// GetHTTPClientInsecureSkipVerify(). Add a file to the allowlist only if its
// destination is fixed or comes from server configuration.
func TestNetutilNoUnguardedHTTPClients(t *testing.T) {
	allowed := map[string]bool{
		"util/netutil.go":      true, // defines the guarded clients
		"util/check-update.go": true, // fixed update check URL
		"util/sendmail-acs.go": true, // host from server config
		"app/app.go":           true, // dev UI proxy target from server config
	}
	patterns := []string{"http.Client{", "http.DefaultClient", "http.Get(", "http.Post(", "http.PostForm(", "http.Head("}
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == "test" || d.Name() == "testutil" || d.Name() == "perftest" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") || allowed[rel] {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, p := range patterns {
			if strings.Contains(string(content), p) {
				t.Errorf("%s uses %q; use GetOutboundHTTPClient() or GetHTTPClientInsecureSkipVerify() instead", rel, p)
			}
		}
		return nil
	})
	CheckTestBool(t, true, err == nil)
}

func TestNetutilOutboundHTTPClientLimitsResponseSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(bytes.Repeat([]byte("a"), MaxOutboundResponseBytes+1))
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = false

	res, err := GetOutboundHTTPClient().Get(srv.URL)
	CheckTestBool(t, true, err == nil)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	CheckTestBool(t, true, errors.Is(err, ErrResponseTooLarge))
	CheckTestInt(t, MaxOutboundResponseBytes, len(body))
}

func TestNetutilOutboundHTTPClientLimitsDecompressedResponseSize(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	gz.Write(bytes.Repeat([]byte("a"), MaxOutboundResponseBytes+1))
	gz.Close()
	CheckTestBool(t, true, buf.Len() < MaxOutboundResponseBytes)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		w.Write(buf.Bytes())
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = false

	res, err := GetOutboundHTTPClient().Get(srv.URL)
	CheckTestBool(t, true, err == nil)
	defer res.Body.Close()
	CheckTestBool(t, true, res.Uncompressed)
	body, err := io.ReadAll(res.Body)
	CheckTestBool(t, true, errors.Is(err, ErrResponseTooLarge))
	CheckTestInt(t, MaxOutboundResponseBytes, len(body))
}

func TestNetutilOutboundHTTPClientResponseSizeExactLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(bytes.Repeat([]byte("a"), MaxOutboundResponseBytes))
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = false

	res, err := GetOutboundHTTPClient().Get(srv.URL)
	CheckTestBool(t, true, err == nil)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, MaxOutboundResponseBytes, len(body))
}

func TestNetutilOutboundHTTPClientSmallResponse(t *testing.T) {
	content := []byte("small response body")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(content)
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = false

	res, err := GetOutboundHTTPClient().Get(srv.URL)
	CheckTestBool(t, true, err == nil)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, string(content), string(body))
}

func TestNetutilInsecureSkipVerifyClientLimitsResponseSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(bytes.Repeat([]byte("a"), MaxOutboundResponseBytes+1))
	}))
	defer srv.Close()
	GetConfig().BlockPrivateOutbound = false

	res, err := GetHTTPClientInsecureSkipVerify().Get(srv.URL)
	CheckTestBool(t, true, err == nil)
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	CheckTestBool(t, true, errors.Is(err, ErrResponseTooLarge))
	CheckTestInt(t, MaxOutboundResponseBytes, len(body))
}

func TestNetutilOutboundHTTPClientRejectsHTTPSToHTTPRedirect(t *testing.T) {
	var plainHits int
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		plainHits++
		w.WriteHeader(http.StatusOK)
	}))
	defer plain.Close()
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	defer secure.Close()
	GetConfig().BlockPrivateOutbound = false

	client := GetOutboundHTTPClient()
	client.Transport.(*ResponseLimitRoundTripper).Next.(*http.Transport).TLSClientConfig = secure.Client().Transport.(*http.Transport).TLSClientConfig
	req, _ := http.NewRequest("GET", secure.URL, nil)
	req.Header.Set("Authorization", "Bearer secret")
	_, err := client.Do(req)
	CheckTestBool(t, true, errors.Is(err, ErrInsecureRedirect))
	CheckTestInt(t, 0, plainHits)
}
