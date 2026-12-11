package arcourt

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/zendev-sh/goai"
)

// Exercise the SDK's typed output separately. Production naming still takes a
// short plain label through the evidence and filename checks.
func TestNamingProviderStructuredOutput(t *testing.T) {
	type result struct {
		Label string `json:"label"`
	}
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"valid", `{"label":"Motion to Dismiss"}`, true},
		{"malformed", `{"label":`, false},
		{"wrong type", `{"label":123}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			config := NamingRequest{Provider: "openai", Model: "gpt-4o", APIKey: "synthetic"}
			model := (&providerClient{request: config}).model(&http.Client{Transport: namingRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				defer r.Body.Close()
				b, err := io.ReadAll(r.Body)
				var body struct {
					Text struct {
						Format struct {
							Type, Name string
							Schema     struct{ Properties map[string]any }
						}
					}
				}
				if err != nil || json.Unmarshal(b, &body) != nil || body.Text.Format.Type != "json_schema" || body.Text.Format.Name != "document" || body.Text.Format.Schema.Properties["label"] == nil {
					t.Fatal("missing structured response contract")
				}
				quoted, _ := json.Marshal(tc.text)
				return namingReply(200, `{"id":"fixture","model":"gpt-4o","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":`+string(quoted)+`}]}]}`), nil
			})})
			got, err := goai.GenerateObject[result](t.Context(), model, goai.WithPrompt("Synthetic motion"), goai.WithSchemaName("document"), goai.WithMaxRetries(0))
			if calls != 1 || (err == nil) != tc.valid || (tc.valid && got.Object.Label != "Motion to Dismiss") {
				t.Fatalf("structured response: calls=%d result=%v err=%v", calls, got, err)
			}
		})
	}
}

func TestNamingProviderDeadline(t *testing.T) {
	for _, limit := range []time.Duration{time.Second, 10 * time.Second} {
		t.Run(limit.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx := t.Context()
				if limit < 10*time.Second {
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, limit)
					defer cancel()
				}
				calls := 0
				c, err := newProviderClient(NamingRequest{Provider: "openai", Model: "gpt-4o", APIKey: "synthetic"}, namingRoundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					<-r.Context().Done()
					return nil, r.Context().Err()
				}))
				if err != nil {
					t.Fatal(err)
				}
				start := time.Now()
				text, usage, err := c.Generate(ctx, "Name this", namingInput{Text: "Synthetic motion"})
				if calls != 1 || !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != limit || text != "" || usage.Reported || usage.RequestBytes == 0 {
					t.Fatalf("calls=%d duration=%v text=%q usage=%+v err=%v", calls, time.Since(start), text, usage, err)
				}
			})
		})
	}
}
