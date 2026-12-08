package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	runapi "github.com/runapi-ai/cli/internal/runapi"
)

type bugReportContract struct {
	Request struct {
		Description string         `json:"description"`
		Context     map[string]any `json:"context"`
	} `json:"request"`
	Response struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    json.RawMessage   `json:"body"`
	} `json:"response"`
}

func readBugReportContract(t *testing.T, name string) bugReportContract {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../../../../test/fixtures/contracts/feedback_submissions", name+".json"))
	if os.IsNotExist(err) {
		data, err = os.ReadFile(filepath.Join("testdata/feedback_submissions", name+".json"))
	}
	if err != nil {
		t.Fatal(err)
	}
	var fixture bugReportContract
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func bugReportCLI(t *testing.T, server *httptest.Server, stdin string) (*cli, *bytes.Buffer) {
	t.Helper()
	isolateConfig(t)
	t.Setenv("RUNAPI_API_KEY", "")
	t.Setenv("RUNAPI_BASE_URL", "")
	if err := saveConfig(configFile{APIKey: "bug-report-test-key", BaseURL: server.URL}); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	c := newCLI()
	c.stdout = &stdout
	c.stderr = &bytes.Buffer{}
	c.stdin = strings.NewReader(stdin)
	c.httpClient = server.Client()
	return c, &stdout
}

func writeBugReportReceipt(t *testing.T, w http.ResponseWriter, fixture bugReportContract) {
	t.Helper()
	var body struct {
		Feedback struct {
			ID        string `json:"id"`
			Reference string `json:"reference"`
		} `json:"feedback"`
	}
	if err := json.Unmarshal(fixture.Response.Body, &body); err != nil {
		t.Error(err)
	}
	w.Header().Set("Content-Type", "application/json")
	for name, value := range fixture.Response.Headers {
		w.Header().Set(name, value)
	}
	w.WriteHeader(fixture.Response.Status)
	_ = json.NewEncoder(w).Encode(map[string]any{"bug_report": map[string]string{"report_id": body.Feedback.ID, "reference": body.Feedback.Reference}})
}

func TestBugReportInputModes(t *testing.T) {
	fixture := readBugReportContract(t, "201")
	input, err := json.Marshal(bugReportInput{Description: fixture.Request.Description, TaskID: "task-test", RequestID: "request-test", Context: fixture.Request.Context})
	if err != nil {
		t.Fatal(err)
	}
	inputPath := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(inputPath, input, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		args  []string
		stdin string
	}{
		{"flags", []string{"--description", fixture.Request.Description, "--task-id", "task-test", "--request-id", "request-test"}, ""},
		{"json", []string{"--input", string(input)}, ""},
		{"file", []string{"--input-file", inputPath}, ""},
		{"stdin", nil, string(input)},
		{"explicit stdin", []string{"--input-file", "-"}, string(input)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != http.MethodPost || r.URL.Path != "/api/v1/bug_reports" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("X-API-Key") != "bug-report-test-key" || r.Header.Get("Idempotency-Key") != "report-test-1" {
					t.Error("missing credentials or idempotency key")
				}
				var request bugReportRequest
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
				}
				if request.Description != fixture.Request.Description || request.TaskID != "task-test" || request.RequestID != "request-test" {
					t.Errorf("unexpected report input: %#v", request)
				}
				if tc.name != "flags" && request.Context["request_id"] != fixture.Request.Context["request_id"] {
					t.Errorf("unexpected context: %#v", request.Context)
				}
				if request.Source.Client != "runapi-cli" || request.Source.Version != runapi.Version {
					t.Errorf("unexpected source: %#v", request.Source)
				}
				writeBugReportReceipt(t, w, fixture)
			}))
			defer server.Close()
			c, stdout := bugReportCLI(t, server, tc.stdin)
			args := append([]string{"report-bug", "--idempotency-key", "report-test-1"}, tc.args...)
			if code := c.run(args); code != 0 {
				t.Fatalf("exit %d: %s", code, stdout.String())
			}
			if calls != 1 {
				t.Fatalf("expected one submission, got %d", calls)
			}
			if stdout.String() != "{\"bug_report\":{\"report_id\":\"FB-12\",\"reference\":\"runapi/FB-12\"}}\n" {
				t.Fatalf("unexpected receipt: %s", stdout.String())
			}
		})
	}
}

func TestBugReportReplay(t *testing.T) {
	fixture := readBugReportContract(t, "replay-200")
	var keys []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		writeBugReportReceipt(t, w, fixture)
	}))
	defer server.Close()
	for range 2 {
		c, stdout := bugReportCLI(t, server, "")
		if code := c.run([]string{"report-bug", "--description", fixture.Request.Description, "--idempotency-key", "same-report"}); code != 0 {
			t.Fatalf("exit %d: %s", code, stdout.String())
		}
		if !strings.Contains(stdout.String(), `"report_id":"FB-12"`) {
			t.Fatalf("missing original receipt: %s", stdout.String())
		}
	}
	if len(keys) != 2 || keys[0] != "same-report" || keys[1] != keys[0] {
		t.Fatalf("retry changed idempotency key: %v", keys)
	}
}

func TestBugReportErrors(t *testing.T) {
	for _, tc := range []struct {
		fixture string
		status  int
		exit    int
	}{{"401", 502, 1}, {"403", 502, 1}, {"409", 409, 4}, {"404", 404, 4}, {"413", 413, 4}, {"422", 422, 4}, {"429", 429, 6}} {
		t.Run(tc.fixture, func(t *testing.T) {
			fixture := readBugReportContract(t, tc.fixture)
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write(fixture.Response.Body)
			}))
			defer server.Close()
			c, stdout := bugReportCLI(t, server, "")
			if code := c.run([]string{"report-bug", "--description", fixture.Request.Description, "--idempotency-key", "error-report"}); code != tc.exit {
				t.Fatalf("expected exit %d, got %d: %s", tc.exit, code, stdout.String())
			}
			if calls != 1 || strings.Contains(stdout.String(), `"bug_report"`) || !strings.Contains(stdout.String(), `"idempotency_key":"error-report"`) {
				t.Fatalf("unexpected submission count %d or error: %s", calls, stdout.String())
			}
		})
	}
}

type bugReportTransport func(*http.Request) (*http.Response, error)

func (transport bugReportTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

type disconnectedBugReportBody struct{}

func (disconnectedBugReportBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func (disconnectedBugReportBody) Close() error             { return nil }

func TestBugReportUnknownResultRetainsGeneratedKey(t *testing.T) {
	fixture := readBugReportContract(t, "201")
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	c, stdout := bugReportCLI(t, server, "")
	var key string
	c.httpClient = &http.Client{Transport: bugReportTransport(func(request *http.Request) (*http.Response, error) {
		key = request.Header.Get("Idempotency-Key")
		return nil, context.DeadlineExceeded
	})}
	if code := c.run([]string{"report-bug", "--description", fixture.Request.Description}); code != 5 {
		t.Fatalf("expected timeout exit 5, got %d: %s", code, stdout.String())
	}
	if len(key) != 32 || !strings.Contains(stdout.String(), `"idempotency_key":"`+key+`"`) || !strings.Contains(stdout.String(), "result unknown") || strings.Contains(stdout.String(), `"bug_report"`) {
		t.Fatalf("missing recovery key or false success: %s", stdout.String())
	}
}

func TestBugReportRecoversAcceptedReportAfterResponseDisconnect(t *testing.T) {
	fixture := readBugReportContract(t, "replay-200")
	var body struct {
		Feedback struct {
			ID        string `json:"id"`
			Reference string `json:"reference"`
		} `json:"feedback"`
	}
	if err := json.Unmarshal(fixture.Response.Body, &body); err != nil {
		t.Fatal(err)
	}
	replayBody, err := json.Marshal(map[string]any{
		"bug_report": map[string]string{"report_id": body.Feedback.ID, "reference": body.Feedback.Reference},
	})
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	calls := 0
	created := 0
	var keys []string
	var requests [][]byte
	transport := bugReportTransport(func(request *http.Request) (*http.Response, error) {
		calls++
		keys = append(keys, request.Header.Get("Idempotency-Key"))
		payload, readErr := io.ReadAll(request.Body)
		if readErr != nil {
			t.Fatalf("read request: %v", readErr)
		}
		requests = append(requests, payload)
		if calls == 1 {
			created++
			return &http.Response{StatusCode: http.StatusCreated, Header: make(http.Header), Body: disconnectedBugReportBody{}}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}, "Idempotent-Replayed": []string{"true"}}, Body: io.NopCloser(bytes.NewReader(replayBody))}, nil
	})

	c, firstOutput := bugReportCLI(t, server, "")
	c.httpClient = &http.Client{Transport: transport}
	if code := c.run([]string{"report-bug", "--description", fixture.Request.Description}); code != 1 {
		t.Fatalf("expected unknown-result exit 1, got %d: %s", code, firstOutput.String())
	}
	var failure struct {
		Error struct {
			Details struct {
				IdempotencyKey string `json:"idempotency_key"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(firstOutput.Bytes(), &failure); err != nil {
		t.Fatalf("invalid unknown-result output: %v (%s)", err, firstOutput.String())
	}
	key := failure.Error.Details.IdempotencyKey
	if len(key) != 32 {
		t.Fatalf("missing generated recovery key: %s", firstOutput.String())
	}

	second, secondOutput := bugReportCLI(t, server, "")
	second.httpClient = &http.Client{Transport: transport}
	if code := second.run([]string{"report-bug", "--description", fixture.Request.Description, "--idempotency-key", key}); code != 0 {
		t.Fatalf("expected replay success, got %d: %s", code, secondOutput.String())
	}
	if !strings.Contains(secondOutput.String(), `"report_id":"FB-12"`) {
		t.Fatalf("missing original receipt: %s", secondOutput.String())
	}
	if calls != 2 || created != 1 || len(keys) != 2 || keys[0] != key || keys[1] != key {
		t.Fatalf("unexpected recovery requests: calls=%d created=%d keys=%v", calls, created, keys)
	}
	if len(requests) != 2 || !bytes.Equal(requests[0], requests[1]) {
		t.Fatalf("recovery changed report input")
	}
}

func TestBugReportRejectsMalformedReceipt(t *testing.T) {
	fixture := readBugReportContract(t, "201")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"bug_report":{"reference":"runapi/FB-12"}}`))
	}))
	defer server.Close()
	c, stdout := bugReportCLI(t, server, "")
	if code := c.run([]string{"report-bug", "--description", fixture.Request.Description, "--idempotency-key", "missing-receipt"}); code != 1 {
		t.Fatalf("expected failure exit 1, got %d: %s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "result unknown") || !strings.Contains(stdout.String(), `"idempotency_key":"missing-receipt"`) || strings.Contains(stdout.String(), `"report_id"`) {
		t.Fatalf("unexpected receipt error: %s", stdout.String())
	}
}

func TestBugReportRequiresCredentials(t *testing.T) {
	isolateConfig(t)
	t.Setenv("RUNAPI_API_KEY", "")
	c := newCLI()
	c.stdout = &bytes.Buffer{}
	c.stderr = &bytes.Buffer{}
	if code := c.run([]string{"report-bug", "--description", "A bug"}); code != 2 {
		t.Fatalf("expected authentication exit 2, got %d", code)
	}
}

func TestBugReportRejectsInvalidInput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid input reached the API")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	for _, args := range [][]string{
		{"--description", " "},
		{"--description", "A bug", "--input", "{}"},
		{"--input", `{"description":"A bug","screenshot":"file.png"}`},
		{"--input", `{"description":"A bug"} {}`},
		{"--input", "null"},
		{"--description", "A bug", "--idempotency-key", ""},
	} {
		c, stdout := bugReportCLI(t, server, "")
		if code := c.run(append([]string{"report-bug"}, args...)); code != 4 {
			t.Fatalf("expected validation exit 4, got %d: %s", code, stdout.String())
		}
	}
}
