// gin's ClientIP reads no IPv6 zone and answers "" for a peer that has one, as
// one on a local link does.

package internetdatagin_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	internetdatagin "github.com/internetdata/sdk-go-gin/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

func TestAPeerWithAZoneIsReadFromTheConnection(t *testing.T) {
	selectors := map[string]middleware.IPSelector[*gin.Context]{
		"by default":                nil,
		"DefaultIPSelector":         internetdatagin.DefaultIPSelector,
		"a header that is absent":   internetdatagin.HeaderIPSelector("CF-Connecting-IP"),
		"no X-Forwarded-For at all": internetdatagin.XFFIPSelector(1),
	}
	for name, selector := range selectors {
		t.Run(name, func(t *testing.T) {
			api := newAPI(t, freeAnswer(t))
			// FailClosed, so an address left unresolved refuses the request.
			mw, err := internetdatagin.New(internetdatagin.Options{Options: middleware.Options[*gin.Context]{
				Client:     api.client(t),
				IPSelector: selector,
				FailClosed: true,
				Logger:     slog.New(&recorder{}),
			}})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			var lookup *middleware.Lookup
			engine := gin.New()
			engine.Use(mw)
			engine.GET("/", func(c *gin.Context) { lookup = internetdatagin.FromContext(c) })
			for _, peer := range []string{"fe80::1%eth0", "::1%lo"} {
				lookup = nil
				request := httptest.NewRequest(http.MethodGet, "/", nil)
				request.RemoteAddr = "[" + peer + "]:1234"
				response := httptest.NewRecorder()
				engine.ServeHTTP(response, request)
				if response.Code != http.StatusOK || lookup == nil {
					t.Fatalf("%s: answered %d, want the request passed", peer, response.Code)
				}
				if lookup.IP != peer || lookup.Err != nil || lookup.Result == nil || !lookup.Result.IsBogon {
					t.Errorf("%s: attached %+v, want the peer answered as a bogon", peer, lookup)
				}
			}
			if asked := api.addresses(); len(asked) != 0 {
				t.Errorf("asked about %v; a bogon is answered locally", asked)
			}
		})
	}
}
