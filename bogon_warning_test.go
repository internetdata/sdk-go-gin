// The corpus's bogonWarning, through real requests and a header selector: the
// header is what a visitor writes, so its address must not fill the log.

package internetdatagin_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	internetdatagin "github.com/internetdata/sdk-go-gin/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

type bogonWarning struct {
	Why      string   `json:"why"`
	IPs      []string `json:"ips"`
	Warnings int      `json:"warnings"`
	Zoned    struct {
		IP    string `json:"ip"`
		Names string `json:"names"`
	} `json:"zoned"`
}

func corpusBogonWarning(t *testing.T) bogonWarning {
	t.Helper()
	raw, err := os.ReadFile("testdata/testdata.json")
	if err != nil {
		t.Fatalf("reading the corpus: %v", err)
	}
	var data struct {
		Middleware struct {
			BogonWarning bogonWarning `json:"bogonWarning"`
		} `json:"middleware"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("parsing the corpus: %v", err)
	}
	c := data.Middleware.BogonWarning
	if len(c.IPs) < 2 || c.Warnings != 1 || c.Zoned.IP == "" || c.Zoned.Names == "" {
		t.Fatalf("the corpus carries %+v, want several addresses, one warning and a zoned one", c)
	}
	return c
}

// An engine reading the client's address from a header, and a function sending
// it one request whose header names ip. Handed straight to the engine, since a
// real client refuses to send the control character the zoned case holds.
func headerEngine(t *testing.T, api *fakeAPI, logs *recorder) func(ip string) {
	t.Helper()
	mw, err := internetdatagin.New(internetdatagin.Options{Options: middleware.Options[*gin.Context]{
		Client:         api.client(t),
		IPSelector:     internetdatagin.HeaderIPSelector("X-Client-IP"),
		BlockCondition: middleware.Conditions{{"is_bot": true}},
		Logger:         slog.New(logs),
	}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := gin.New()
	engine.Use(mw)
	engine.GET("/", func(c *gin.Context) {
		lookup := internetdatagin.FromContext(c)
		c.String(http.StatusOK, lookup.IP)
	})
	return func(ip string) {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-Client-IP", ip)
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		if response.Code != http.StatusOK || response.Body.String() != ip {
			t.Fatalf("%q: answered %d %q, want 200 and the address", ip, response.Code, response.Body)
		}
	}
}

func TestCorpusTheBogonWarningIsOnceWhateverTheAddress(t *testing.T) {
	c := corpusBogonWarning(t)
	api := newAPI(t, freeAnswer(t))
	logs := &recorder{}
	send := headerEngine(t, api, logs)
	for _, ip := range c.IPs {
		send(ip)
	}
	if seen := logs.seen(); len(seen) != c.Warnings || !strings.Contains(seen[0], "not a public address") {
		t.Errorf("warned %d times for %d addresses, want %d (%s): %q", len(seen), len(c.IPs), c.Warnings, c.Why, seen)
	}
	if asked := api.addresses(); len(asked) != 0 {
		t.Errorf("asked about %v; a bogon is answered locally", asked)
	}
	send(publicIP)
	if seen := logs.seen(); len(seen) != c.Warnings+1 || !strings.Contains(seen[len(seen)-1], "is_bot") {
		t.Errorf("warned %q, want the plan gap naming is_bot after the bogon warning", seen)
	}
}

func TestCorpusTheBogonWarningNamesTheAddressWithoutItsZone(t *testing.T) {
	c := corpusBogonWarning(t)
	api := newAPI(t, freeAnswer(t))
	logs := &recorder{}
	headerEngine(t, api, logs)(c.Zoned.IP)
	seen := logs.seen()
	if len(seen) == 0 || !strings.Contains(seen[0], "as "+c.Zoned.Names+", which is not a public address") {
		t.Fatalf("warned %q, want the address named as %s", seen, c.Zoned.Names)
	}
	for _, part := range []string{"forged", "%", "\x1b", "[2J"} {
		if strings.Contains(strings.Join(seen, "\n"), part) {
			t.Errorf("warned %q, which holds %q from the zone", seen, part)
		}
	}
	if asked := api.addresses(); len(asked) != 0 {
		t.Errorf("asked about %v; a bogon is answered locally", asked)
	}
}
