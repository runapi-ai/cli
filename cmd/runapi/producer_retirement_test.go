package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRetiredFamiliesCannotCreateButCanQueryHistoricalTasks(t *testing.T) {
	for _, family := range []struct{ service, action, path string }{{"producer", "text-to-music", "producer/text_to_music"}, {"luma", "modify-video", "luma/modify_video"}, {"runway-aleph", "edit-video", "runway_aleph/edit_video"}} {
		t.Run(family.service, func(t *testing.T) {
			isolateConfig(t)
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != http.MethodGet || r.URL.Path != "/api/v1/"+family.path+"/existing-task" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"existing-task","status":"completed"}`))
			}))
			defer server.Close()
			for _, async := range []bool{false, true} {
				c := newCLI()
				c.stdout, c.stderr = &bytes.Buffer{}, &bytes.Buffer{}
				args := []string{family.service, family.action, "--api-key", "test-key", "--base-url", server.URL, "--input", `{"model":"fuzz-2.0"}`}
				if async {
					args = append(args, "--async")
				}
				if code := c.run(args); code == 0 {
					t.Fatal("retired generation command accepted")
				}
			}
			if requests != 0 {
				t.Fatalf("retired generation sent %d requests", requests)
			}
			c := newCLI()
			c.stdout, c.stderr = &bytes.Buffer{}, &bytes.Buffer{}
			if code := c.run([]string{"--help"}); code != 0 {
				t.Fatal("help failed")
			}
			if strings.Contains(c.stdout.(*bytes.Buffer).String(), family.service) {
				t.Fatal("help advertises retired generation")
			}
			for _, command := range []string{"get", "wait"} {
				c := newCLI()
				c.stdout, c.stderr = &bytes.Buffer{}, &bytes.Buffer{}
				if code := c.run([]string{command, "existing-task", "--service", family.service, "--action", family.action, "--api-key", "test-key", "--base-url", server.URL}); code != 0 {
					t.Fatalf("historical %s failed: %s", command, c.stderr.(*bytes.Buffer).String())
				}
				if !strings.Contains(c.stdout.(*bytes.Buffer).String(), "existing-task") {
					t.Fatal("historical result missing")
				}
			}
			if requests != 2 {
				t.Fatalf("expected two historical queries, got %d", requests)
			}

		})
	}
}
