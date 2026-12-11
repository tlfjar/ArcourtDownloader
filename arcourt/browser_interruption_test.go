package arcourt

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

// All triggers are acknowledged by the page, server or CDP. Timers only
// bound failures. Closing a tab uses a different session from the pending call.
func TestBrowserInterruptions(t *testing.T) {
	if os.Getenv("ARCOURT_BROWSER_SMOKE") != "1" {
		t.Skip("set ARCOURT_BROWSER_SMOKE=1 for local browser interruption tests")
	}
	for _, mode := range []string{"detach", "navigate", "terminate", "cancel", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			requested := make(chan struct{}, 1)
			release := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/block":
					select {
					case requested <- struct{}{}:
					default:
					}
					select {
					case <-r.Context().Done():
					case <-release:
					}
				case "/navigate":
					fmt.Fprint(w, `<!doctype html><img src="/block">`)
				default:
					fmt.Fprint(w, "<!doctype html><title>Synthetic case</title>")
				}
			}))
			defer server.Close()
			defer close(release)
			f, err := NewBrowserFetcher(BrowserFetcherConfig{CaseURLTemplate: server.URL + "/case/{case_number}", ExecutablePath: os.Getenv("ARCOURT_BROWSER_EXECUTABLE"), Headless: true})
			if err != nil {
				t.Fatal(err)
			}
			var profile string
			f.launch = func(ctx context.Context, info BrowserInfo, headless bool, dir string) (context.Context, func(), error) {
				profile = dir
				return launchChromedp(ctx, info, headless, dir)
			}
			defer func() {
				if err := f.Close(); err != nil {
					t.Error(err)
				}
				requireProfileRemoved(t, profile)
			}()
			parent, cancel := context.WithCancel(t.Context())
			defer cancel()
			ctx, cleanup, err := f.openBrowser(parent, 20*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer cleanup()
			b := chromedp.FromContext(ctx).Browser
			tab, stop := chromedp.NewContext(ctx)
			defer stop()
			if err := chromedp.Do(tab, chromedp.Navigate(server.URL)); err != nil {
				t.Fatal(err)
			}
			detached, err := chromedp.Detached(tab)
			if err != nil {
				t.Fatal(err)
			}
			events := make(chan string, 4)
			if err := chromedp.Listen(tab, func(event any) {
				if e, ok := event.(*runtime.EventConsoleAPICalled); ok && len(e.Args) == 1 {
					select {
					case events <- string(e.Args[0].Value):
					default:
					}
				}
			}); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				if mode == "navigate" {
					done <- navigateCasePage(tab, chromedp.Navigate(server.URL+"/navigate"))
					return
				}
				// The request proves evaluation began, but the promise cannot
				// resolve. Its command must be completed by the interruption.
				_, err := chromedp.Run(tab, chromedp.Evaluate[casePageState](`new Promise(() => {
                    console.log("first"); console.log("second"); fetch("/block")
                })`, chromedp.EvalAwaitPromise))
				done <- err
			}()
			select {
			case <-requested:
			case err := <-done:
				t.Fatalf("unexpected early completion: %v", err)
			case <-ctx.Done():
				t.Fatal("fixture never entered pending operation")
			}
			want := context.Canceled
			switch mode {
			case "navigate", "detach":
				want = chromedp.ErrTargetDetached
				session := chromedp.FromContext(tab).Target.SessionID
				if _, err := chromedp.CallBrowser(ctx, target.DetachFromTarget, target.DetachFromTargetParams{SessionID: session}); err != nil {
					t.Fatal(err)
				}
				select {
				case <-detached:
				case <-time.After(5 * time.Second):
					t.Fatal("missing target detach")
				}
				if mode == "detach" {
					for _, value := range []string{`"first"`, `"second"`} {
						select {
						case got := <-events:
							if got != value {
								t.Fatalf("event order: got %s, want %s", got, value)
							}
						default:
							t.Fatal("detach delivered before queued DOM events")
						}
					}
				}
			case "terminate":
				if err := b.Process().Kill(); err != nil {
					t.Fatal(err)
				}
			case "cancel":
				cancel()
			case "shutdown":
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			}
			select {
			case err := <-done:
				if !errors.Is(err, want) {
					t.Fatalf("interruption returned %v, want %v", err, want)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("pending command failed to complete")
			}
			if mode == "detach" {
				if _, err := extractCaseDOM(tab); !errors.Is(err, chromedp.ErrTargetDetached) {
					t.Fatalf("DOM read after detach: %v", err)
				}
				if err := chromedp.Do(tab, acceptDisclaimerAction()); !errors.Is(err, chromedp.ErrTargetDetached) {
					t.Fatalf("lost disclaimer error: %v", err)
				}
			}
			stop()
			cleanup()
			select {
			case <-b.LostConnection:
			case <-time.After(5 * time.Second):
				t.Fatal("browser connection survived cleanup")
			}
		})
	}
}
