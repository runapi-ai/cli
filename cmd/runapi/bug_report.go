package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"

	runapi "github.com/runapi-ai/cli/internal/runapi"
	"github.com/runapi-ai/core-sdk/go/core"
	"github.com/spf13/cobra"
)

type bugReportInput struct {
	Description string         `json:"description"`
	TaskID      string         `json:"task_id,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	Context     map[string]any `json:"context,omitempty"`
}

type bugReportRequest struct {
	bugReportInput
	Source struct {
		Client  string `json:"client"`
		Version string `json:"version"`
	} `json:"source"`
}

type bugReportResponse struct {
	BugReport struct {
		ReportID  string `json:"report_id"`
		Reference string `json:"reference"`
	} `json:"bug_report"`
}

func (c *cli) bugReportCommand() *cobra.Command {
	var fields bugReportInput
	var input, inputFile, key string
	cmd := &cobra.Command{
		Use:   "report-bug",
		Short: "Submit a bug report and return its reference",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			apiKey, baseURL, err := c.listenerCredentials()
			if err != nil {
				return err
			}
			flagInput := cmd.Flags().Changed("description") || cmd.Flags().Changed("task-id") || cmd.Flags().Changed("request-id")
			if flagInput && (cmd.Flags().Changed("input") || cmd.Flags().Changed("input-file")) {
				return core.NewError(core.ErrValidation, "description, task-id, and request-id flags cannot be combined with JSON input", 422, "", nil, nil)
			}
			if !flagInput {
				payload, err := c.readInput(input, inputFile)
				if err != nil {
					return err
				}
				decoder := json.NewDecoder(bytes.NewReader(payload))
				decoder.DisallowUnknownFields()
				if err := decoder.Decode(&fields); err != nil {
					return core.NewError(core.ErrValidation, "bug report input must be a JSON object with description, task_id, request_id, or context", 422, "", nil, err)
				}
				if err := decoder.Decode(new(any)); err != io.EOF {
					return core.NewError(core.ErrValidation, "bug report input must contain one JSON object", 422, "", nil, err)
				}
			}
			if strings.TrimSpace(fields.Description) == "" {
				return core.NewError(core.ErrValidation, "description is required", 422, "", nil, nil)
			}
			if !cmd.Flags().Changed("idempotency-key") {
				var random [16]byte
				if _, err := rand.Read(random[:]); err != nil {
					return err
				}
				key = hex.EncodeToString(random[:])
			}
			if key == "" {
				return core.NewError(core.ErrValidation, "idempotency-key cannot be empty", 422, "", nil, nil)
			}
			request := bugReportRequest{bugReportInput: fields}
			request.Source.Client = "runapi-cli"
			request.Source.Version = runapi.Version
			body, err := json.Marshal(request)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), c.timeout)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/v1/bug_reports", bytes.NewReader(body))
			if err != nil {
				return err
			}
			req.Header.Set("X-API-Key", apiKey)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json")
			req.Header.Set("User-Agent", core.CLIUserAgent(runapi.Version))
			req.Header.Set("Idempotency-Key", key)
			client := c.httpClient
			if client == nil {
				client = &http.Client{Timeout: c.timeout}
			}
			response, err := client.Do(req)
			if err != nil {
				code := core.ErrNetwork
				var netErr net.Error
				if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) && netErr.Timeout() {
					code = core.ErrTimeout
				}
				return bugReportError(core.NewError(code, "Bug report result unknown; retry the same input with --idempotency-key "+key, 0, "", nil, err), key)
			}
			defer response.Body.Close()
			payload, err := io.ReadAll(response.Body)
			if err != nil {
				return bugReportError(core.NewError(core.ErrNetwork, "Bug report result unknown; retry the same input with --idempotency-key "+key, 0, "", nil, err), key)
			}
			if response.StatusCode != http.StatusCreated && response.StatusCode != http.StatusOK {
				return bugReportError(cliAPIError(response, payload), key)
			}
			var receipt bugReportResponse
			if err := json.Unmarshal(payload, &receipt); err != nil || receipt.BugReport.ReportID == "" || receipt.BugReport.Reference == "" {
				return bugReportError(core.NewError(core.ErrServer, "Bug report result unknown; retry the same input with --idempotency-key "+key, 502, "", nil, err), key)
			}
			return c.writeJSON(receipt)
		},
	}
	cmd.Flags().StringVar(&fields.Description, "description", "", "Bug description")
	cmd.Flags().StringVar(&fields.TaskID, "task-id", "", "Related Task ID")
	cmd.Flags().StringVar(&fields.RequestID, "request-id", "", "Related request ID")
	cmd.Flags().StringVar(&input, "input", "", "Bug report JSON")
	cmd.Flags().StringVar(&inputFile, "input-file", "", "Bug report JSON file, or - for stdin")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "Reuse this key and identical input when retrying a report")
	return cmd
}

func bugReportError(err error, key string) error {
	var apiErr *core.Error
	if errors.As(err, &apiErr) {
		apiErr.Details = map[string]any{"idempotency_key": key, "response": apiErr.Details}
	}
	return err
}
