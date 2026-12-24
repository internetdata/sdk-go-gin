// What Gin's ClientIP reads off a real connection, which DefaultIPSelector takes.

package internetdatagin_test

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	internetdatagin "github.com/internetdata/sdk-go-gin/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

// A proxy such as HAProxy writes its own X-Forwarded-For on a second line. Gin
// 1.11.0 read the first line alone, so a visitor's forged line was looked up
// through a proxy the app had named as trusted.
func TestASecondForwardedForLineFromATrustedProxyIsRead(t *testing.T) {
	api := newAPI(t, freeAnswer(t))
	mw, err := internetdatagin.New(internetdatagin.Options{Options: middleware.Options[*gin.Context]{
		Client: api.client(t),
	}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := gin.New()
	if err := engine.SetTrustedProxies([]string{"127.0.0.1"}); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	engine.Use(mw)
	engine.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	request, err := http.NewRequest(http.MethodGet, server.URL+"/", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	request.Header.Add("X-Forwarded-For", "6.6.6.6")
	request.Header.Add("X-Forwarded-For", "8.8.4.4")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	response.Body.Close()
	if got := api.addresses(); !slices.Equal(got, []string{"8.8.4.4"}) {
		t.Errorf("asked about %v, want the trusted proxy's line, [8.8.4.4]", got)
	}
}

// Over a Unix socket, Gin from 1.12.0 reads forwarding headers whatever
// SetTrustedProxies says, and answers "<nil>" where there is none: that is no
// address, so nothing is looked up and the middleware says so.
func TestAUnixSocketWithNoForwardingHeaderHasNoAddress(t *testing.T) {
	api := newAPI(t, freeAnswer(t))
	logs := &recorder{}
	mw, err := internetdatagin.New(internetdatagin.Options{Options: middleware.Options[*gin.Context]{
		Client: api.client(t),
		Logger: slog.New(logs),
	}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := gin.New()
	if err := engine.SetTrustedProxies(nil); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	engine.Use(mw)
	var lookup *middleware.Lookup
	engine.GET("/", func(c *gin.Context) { lookup = internetdatagin.FromContext(c) })

	// A short path: a Unix socket's is bounded near 100 bytes.
	dir, err := os.MkdirTemp("", "gin")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "s")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: engine}}
	server.Start()
	t.Cleanup(server.Close)
	client := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		},
	}}
	ask := func(forwarded string) {
		t.Helper()
		request, err := http.NewRequest(http.MethodGet, "http://unix/", nil)
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		if forwarded != "" {
			request.Header.Set("X-Forwarded-For", forwarded)
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("Do: %v", err)
		}
		response.Body.Close()
	}

	ask("")
	if lookup == nil || lookup.IP != "" || lookup.Err == nil || !strings.Contains(lookup.Err.Error(), "no client address") {
		t.Errorf("attached %+v, want no client address", lookup)
	}
	if warned := logs.seen(); len(warned) != 1 || !strings.Contains(warned[0], "could not resolve a client address") {
		t.Errorf("warned %q, want that no address was resolved", warned)
	}
	if asked := api.addresses(); len(asked) != 0 {
		t.Errorf("asked about %v, want nothing", asked)
	}

	// The proxy on the socket is believed, though no proxy is trusted, and of
	// its list the entry it added is taken, not the one the visitor wrote.
	ask("6.6.6.6, 8.8.4.4")
	if asked := api.addresses(); !slices.Equal(asked, []string{"8.8.4.4"}) {
		t.Errorf("asked about %v, want [8.8.4.4]", asked)
	}

	// Gin's default trusts every entry, so it takes the visitor's.
	if err := engine.SetTrustedProxies([]string{"0.0.0.0/0", "::/0"}); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
	ask("9.9.9.9, 8.8.4.4")
	if asked := api.addresses(); !slices.Equal(asked, []string{"8.8.4.4", "9.9.9.9"}) {
		t.Errorf("asked about %v, want the left-most, 9.9.9.9, last", asked)
	}
}
