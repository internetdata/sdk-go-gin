package internetdatagin_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	internetdatagin "github.com/internetdata/sdk-go-gin/v2"
	"github.com/internetdata/sdk-go/v3/middleware"
)

// Options are what an app logs at startup, and they hold the key.
func TestPrintedOptionsHoldNoKeyAndStillShowEveryField(t *testing.T) {
	options := internetdatagin.Options{
		Options: middleware.Options[*gin.Context]{
			APIKey:  "s3cretkey",
			BaseURL: "https://alice:s3cretpw@api.example.test/v",
		},
		OnBlocked: func(*gin.Context, *middleware.Lookup) {},
		OnError:   func(*gin.Context, error) {},
	}
	type holding struct{ Middleware internetdatagin.Options }
	var logged bytes.Buffer
	slog.New(slog.NewTextHandler(&logged, nil)).Info("starting", "options", options)
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("starting", "options", options)
	said := []string{logged.String(), fmt.Sprint(options)}
	for _, value := range []any{options, &options, holding{options}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
			said = append(said, fmt.Sprintf(verb, value))
		}
	}
	for _, text := range said {
		if strings.Contains(text, "s3cret") {
			t.Errorf("printed %s", text)
		}
	}

	printed := fmt.Sprintf("%+v", options)
	fields := reflect.TypeOf(options)
	for n := range fields.NumField() {
		if name := fields.Field(n).Name; !strings.Contains(printed, name+":") {
			t.Errorf("printed %s, which leaves %s out", printed, name)
		}
	}
	for _, want := range []string{"APIKey:[redacted]", "BaseURL:https://api.example.test/v", "OnBlocked:0x",
		"OnError:0x"} {
		if !strings.Contains(printed, want) {
			t.Errorf("printed %s, want it to say %s", printed, want)
		}
	}
}
