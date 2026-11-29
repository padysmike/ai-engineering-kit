package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
)

const contractPath = "../api/openapi.yaml"

var loadContractOnce = sync.OnceValues(func() (routers.Router, error) {
	doc, err := openapi3.NewLoader().LoadFromFile(contractPath)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", contractPath, err)
	}
	router, err := legacy.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("checking %s: %w", contractPath, err)
	}
	return router, nil
})

// contractCheck records every request and response that does not follow
// api/openapi.yaml. Wrap the server in it wherever a test sends HTTP.
type contractCheck struct {
	router     routers.Router
	mu         sync.Mutex
	violations []string
}

func newContractCheck() (*contractCheck, error) {
	router, err := loadContractOnce()
	if err != nil {
		return nil, err
	}
	return &contractCheck{router: router}, nil
}

// contractCheckedServer is newServer wrapped in a contract check that fails t
// at the end of the test if any request or response broke the contract.
func contractCheckedServer(t testing.TB) http.Handler {
	t.Helper()
	check, err := newContractCheck()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := check.err(); err != nil {
			t.Error(err)
		}
	})
	return check.wrap(newServer())
}

func (c *contractCheck) err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.violations) == 0 {
		return nil
	}
	return errors.New("contract api/openapi.yaml broken:\n  " + strings.Join(c.violations, "\n  "))
}

func (c *contractCheck) report(r *http.Request, problem string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.violations = append(c.violations, fmt.Sprintf("%s %s: %s", r.Method, r.URL.Path, problem))
}

func (c *contractCheck) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestBody, err := io.ReadAll(r.Body)
		if err != nil {
			c.report(r, "reading the request body: "+err.Error())
		}
		r.Body = io.NopCloser(bytes.NewReader(requestBody))
		route, params, findErr := c.router.FindRoute(r)
		input := &openapi3filter.RequestValidationInput{
			Request: r.Clone(r.Context()), PathParams: params, Route: route,
			Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc, MultiError: true},
		}
		input.Request.Body = io.NopCloser(bytes.NewReader(requestBody))
		if findErr == nil {
			if err := openapi3filter.ValidateRequest(r.Context(), input); err != nil {
				c.report(r, "request: "+err.Error())
			}
		}

		recorder := &teeWriter{ResponseWriter: w}
		next.ServeHTTP(recorder, r)

		if findErr != nil {
			c.checkOutsideContract(r, recorder)
			return
		}
		c.checkResponse(r.Context(), input, recorder)
	})
}

func (c *contractCheck) checkOutsideContract(r *http.Request, recorded *teeWriter) {
	if isJSON(recorded.Header().Get("Content-Type")) {
		c.report(r, "answers with JSON but the contract has no such operation")
	}
}

func (c *contractCheck) checkResponse(ctx context.Context, request *openapi3filter.RequestValidationInput, recorded *teeWriter) {
	streaming := strings.HasPrefix(recorded.Header().Get("Content-Type"), "text/event-stream")
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: request,
		Status:                 recorded.statusOrOK(),
		Header:                 recorded.Header(),
		Options:                &openapi3filter.Options{MultiError: true, ExcludeResponseBody: streaming, IncludeResponseStatus: true},
	}
	input.SetBodyBytes(recorded.body.Bytes())
	if err := openapi3filter.ValidateResponse(ctx, input); err != nil {
		c.report(request.Request, fmt.Sprintf("response %d: %v", input.Status, err))
	}
}

func isJSON(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && (mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"))
}

// teeWriter passes the response through unchanged, so streams keep flowing,
// and keeps a copy for the check.
type teeWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (w *teeWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *teeWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.body.Write(p)
	return w.ResponseWriter.Write(p)
}

func (w *teeWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *teeWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *teeWriter) statusOrOK() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func TestContract_EveryOperationHasAnID(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}

	var missing []string
	for path, item := range doc.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.OperationID == "" {
				missing = append(missing, method+" "+path)
			}
		}
	}

	if len(missing) > 0 {
		t.Errorf("operations without operationId: %v", missing)
	}
}

func TestContractCheck(t *testing.T) {
	tests := []struct {
		name          string
		method, path  string
		handler       http.HandlerFunc
		wantViolation string
	}{
		{"WHEN the server answers as the contract says THEN nothing is reported", http.MethodGet, "/healthz", jsonHandler(http.StatusOK, `{"status":"ok"}`), ""},
		{"WHEN a response field breaks the schema THEN it is reported", http.MethodGet, "/healthz", jsonHandler(http.StatusOK, `{"status":"fine"}`), "response 200"},
		{"WHEN a status is not in the contract THEN it is reported", http.MethodGet, "/healthz", jsonHandler(http.StatusTeapot, `{}`), "response 418"},
		{"WHEN a JSON endpoint is not in the contract THEN it is reported", http.MethodGet, "/secret", jsonHandler(http.StatusOK, `{}`), "no such operation"},
		{"WHEN a static file is served THEN nothing is reported", http.MethodGet, "/index.html", textHandler("<html></html>"), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			check, err := newContractCheck()
			if err != nil {
				t.Fatal(err)
			}

			check.wrap(tc.handler).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(tc.method, tc.path, nil))

			got := check.err()
			if tc.wantViolation == "" && got != nil {
				t.Errorf("unexpected violation: %v", got)
			}
			if tc.wantViolation != "" && (got == nil || !strings.Contains(got.Error(), tc.wantViolation)) {
				t.Errorf("violation = %v, want one mentioning %q", got, tc.wantViolation)
			}
		})
	}
}

func TestServer_HealthFollowsTheContract(t *testing.T) {
	server := contractCheckedServer(t)

	server.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))
}

func jsonHandler(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func textHandler(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(body))
	}
}
