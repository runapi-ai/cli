package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	timeoutTaskID     = "tsk_wait_timeout_1"
	timeoutTaskPath   = "/api/v1/gemini_omni/text_to_video/" + timeoutTaskID
	timeoutRetrieve   = "runapi get " + timeoutTaskID + " --service gemini-omni --action text-to-video"
	timeoutCreateBody = `{"prompt":"A quiet harbor at dawn","duration_seconds":8}`
)

// timeoutTaskServer simulates a task that is still processing while the CLI
// waits and that completes server-side after the CLI gives up.
type timeoutTaskServer struct {
	*httptest.Server
	mu        sync.Mutex
	creates   int
	completed bool
	hangPolls bool
	pollFail  int
}

func newTimeoutTaskServer(t *testing.T) *timeoutTaskServer {
	t.Helper()
	s := &timeoutTaskServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		s.mu.Lock()
		completed, hang, fail := s.completed, s.hangPolls, s.pollFail
		s.mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/gemini_omni/text_to_video":
			s.mu.Lock()
			s.creates++
			s.mu.Unlock()
			_, _ = w.Write([]byte(`{"id":"` + timeoutTaskID + `","status":"processing"}`))
		case r.Method == http.MethodGet && r.URL.Path == timeoutTaskPath:
			if fail != 0 {
				w.WriteHeader(fail)
				_, _ = w.Write([]byte(`{"error":{"message":"Task not found","code":"not_found"}}`))
				return
			}
			if hang && !completed {
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
				}
				return
			}
			if completed {
				_, _ = w.Write([]byte(`{"id":"` + timeoutTaskID + `","status":"completed","videos":[{"url":"https://example.test/harbor.mp4"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":"` + timeoutTaskID + `","status":"processing"}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func runCLI(t *testing.T, args ...string) (int, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	c := newCLI()
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	c.stdout, c.stderr = stdout, stderr
	return c.run(args), stdout, stderr
}

type timeoutErrorOutput struct {
	Error struct {
		Message string         `json:"message"`
		Code    string         `json:"code"`
		Status  int            `json:"status"`
		Details map[string]any `json:"details"`
	} `json:"error"`
}

func assertTimeoutRecovery(t *testing.T, code int, stdout, stderr *bytes.Buffer, wantCode string, quiet bool) timeoutErrorOutput {
	t.Helper()
	if code != 5 {
		t.Fatalf("expected exit code 5, got %d; stdout=%s stderr=%s", code, stdout, stderr)
	}
	var output timeoutErrorOutput
	if err := json.Unmarshal(stdout.Bytes(), &output); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
	}
	if output.Error.Code != wantCode {
		t.Fatalf("expected error code %q, got %q", wantCode, output.Error.Code)
	}
	if !strings.Contains(output.Error.Message, timeoutTaskID) || !strings.Contains(output.Error.Message, timeoutRetrieve) {
		t.Fatalf("message lacks task ID or retrieve command: %q", output.Error.Message)
	}
	want := map[string]string{"task_id": timeoutTaskID, "service": "gemini-omni", "action": "text-to-video", "retrieve_command": timeoutRetrieve}
	for key, value := range want {
		if output.Error.Details[key] != value {
			t.Fatalf("details[%q] = %v, want %q; details=%v", key, output.Error.Details[key], value, output.Error.Details)
		}
	}
	if strings.Contains(stdout.String(), "test-key") || strings.Contains(stderr.String(), "test-key") {
		t.Fatal("error output must not contain the API key")
	}
	if quiet {
		if stderr.Len() != 0 {
			t.Fatalf("expected no stderr with --quiet, got %q", stderr)
		}
	} else if !strings.Contains(stderr.String(), timeoutRetrieve) {
		t.Fatalf("stderr lacks retrieve command: %q", stderr)
	}
	return output
}

func TestActionWaitTimeoutReportsTaskRecovery(t *testing.T) {
	for _, quiet := range []bool{false, true} {
		t.Run(map[bool]string{false: "default", true: "quiet"}[quiet], func(t *testing.T) {
			isolateConfig(t)
			server := newTimeoutTaskServer(t)
			args := []string{"--api-key", "test-key", "--base-url", server.URL, "--timeout", "300ms", "--poll-interval", "1s"}
			if quiet {
				args = append(args, "--quiet")
			}
			args = append(args, "gemini-omni", "text-to-video", "--input", timeoutCreateBody)
			code, stdout, stderr := runCLI(t, args...)
			output := assertTimeoutRecovery(t, code, stdout, stderr, "task_timeout", quiet)
			if !strings.HasPrefix(output.Error.Message, "Task polling timed out") {
				t.Fatalf("expected original timeout reason first, got %q", output.Error.Message)
			}
		})
	}
}

func TestExplicitWaitTimeoutReportsTaskRecovery(t *testing.T) {
	isolateConfig(t)
	server := newTimeoutTaskServer(t)
	code, stdout, stderr := runCLI(t, "--api-key", "test-key", "--base-url", server.URL, "--timeout", "300ms", "--poll-interval", "1s", "wait", timeoutTaskID, "--service", "gemini-omni", "--action", "text-to-video")
	assertTimeoutRecovery(t, code, stdout, stderr, "task_timeout", false)
}

func TestInFlightPollTimeoutReportsTaskRecovery(t *testing.T) {
	isolateConfig(t)
	server := newTimeoutTaskServer(t)
	server.hangPolls = true
	code, stdout, stderr := runCLI(t, "--api-key", "test-key", "--base-url", server.URL, "--timeout", "300ms", "--poll-interval", "20ms", "gemini-omni", "text-to-video", "--input", timeoutCreateBody)
	output := assertTimeoutRecovery(t, code, stdout, stderr, "timeout", false)
	if output.Error.Status != http.StatusRequestTimeout {
		t.Fatalf("expected original request timeout status, got %d", output.Error.Status)
	}
}

func TestWaitTimeoutRetrieveCommandFetchesOriginalTask(t *testing.T) {
	isolateConfig(t)
	server := newTimeoutTaskServer(t)
	code, stdout, stderr := runCLI(t, "--api-key", "test-key", "--base-url", server.URL, "--timeout", "300ms", "--poll-interval", "1s", "gemini-omni", "text-to-video", "--input", timeoutCreateBody)
	output := assertTimeoutRecovery(t, code, stdout, stderr, "task_timeout", false)

	server.mu.Lock()
	server.completed = true
	server.mu.Unlock()

	fields := strings.Fields(output.Error.Details["retrieve_command"].(string))
	if fields[0] != "runapi" {
		t.Fatalf("unexpected retrieve command: %v", fields)
	}
	args := append([]string{"--api-key", "test-key", "--base-url", server.URL}, fields[1:]...)
	code, stdout, stderr = runCLI(t, args...)
	if code != 0 {
		t.Fatalf("retrieve command failed with %d: %s", code, stderr)
	}
	var result struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Videos []struct {
			URL string `json:"url"`
		} `json:"videos"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("retrieve output is not JSON: %v\n%s", err, stdout)
	}
	if result.ID != timeoutTaskID || result.Status != "completed" || len(result.Videos) != 1 {
		t.Fatalf("unexpected retrieved task: %s", stdout)
	}
	if server.creates != 1 {
		t.Fatalf("expected exactly one create request, got %d", server.creates)
	}
}

func TestWaitNonTimeoutErrorsKeepOriginalOutput(t *testing.T) {
	isolateConfig(t)
	server := newTimeoutTaskServer(t)
	server.pollFail = http.StatusNotFound
	code, stdout, _ := runCLI(t, "--api-key", "test-key", "--base-url", server.URL, "--timeout", "2s", "--poll-interval", "20ms", "wait", timeoutTaskID, "--service", "gemini-omni", "--action", "text-to-video")
	if code != 4 {
		t.Fatalf("expected not-found exit code 4, got %d: %s", code, stdout)
	}
	if strings.Contains(stdout.String(), "retrieve_command") || strings.Contains(stdout.String(), "Retrieve it later") {
		t.Fatalf("non-timeout error must not gain recovery hints: %s", stdout)
	}
}

func TestWaitSuccessOutputUnchanged(t *testing.T) {
	isolateConfig(t)
	server := newTimeoutTaskServer(t)
	server.completed = true
	code, stdout, stderr := runCLI(t, "--api-key", "test-key", "--base-url", server.URL, "--timeout", "2s", "--poll-interval", "20ms", "gemini-omni", "text-to-video", "--input", timeoutCreateBody)
	if code != 0 {
		t.Fatalf("expected success, got %d: %s", code, stderr)
	}
	if strings.Contains(stdout.String(), "error") || !strings.Contains(stdout.String(), `"status":"completed"`) {
		t.Fatalf("unexpected success output: %s", stdout)
	}
}
