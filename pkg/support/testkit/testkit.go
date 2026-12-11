package testkit

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/lokago/lokago/app"
)

// App wraps a LokaGo app for testing.
type App struct {
	App *app.Application
}

func New() *App {
	a := app.New()
	_ = a.Boot()
	return &App{App: a}
}

type Response struct {
	*httptest.ResponseRecorder
}

func (a *App) Do(method, path string, body any, headers map[string]string) Response {
	var r io.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			r = bytes.NewBufferString(v)
		case []byte:
			r = bytes.NewBuffer(v)
		default:
			b, _ := json.Marshal(v)
			r = bytes.NewBuffer(b)
		}
	}
	req := httptest.NewRequest(method, path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	a.App.RouterTyped().ServeHTTP(w, req)
	return Response{ResponseRecorder: w}
}

func (a *App) Get(path string) Response            { return a.Do(http.MethodGet, path, nil, nil) }
func (a *App) Post(path string, body any) Response { return a.Do(http.MethodPost, path, body, nil) }

func (r Response) AssertStatus(t interface{ Fatalf(string, ...any) }, code int) {
	if r.Code != code {
		t.Fatalf("expected status %d got %d body=%s", code, r.Code, r.Body.String())
	}
}

func (r Response) JSON(t interface{ Fatalf(string, ...any) }) map[string]any {
	var out map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v body=%s", err, r.Body.String())
	}
	return out
}
