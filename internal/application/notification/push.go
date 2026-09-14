package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	domainDetection "stealth-lens/internal/domain/detection"
)

const defaultExpoPushEndpoint = "https://exp.host/--/api/v2/push/send"

type PushSender interface {
	SendDetectionAlert(ctx context.Context, tokens []string, event *domainDetection.DetectionEvent) error
}

type ExpoPushSender struct {
	accessToken   string
	endpoint      string
	publicBaseURL string
	client        *http.Client
}

func NewExpoPushSender() *ExpoPushSender {
	endpoint := strings.TrimSpace(os.Getenv("EXPO_PUSH_ENDPOINT"))
	if endpoint == "" {
		endpoint = defaultExpoPushEndpoint
	}

	return &ExpoPushSender{
		accessToken:   strings.TrimSpace(os.Getenv("EXPO_PUSH_ACCESS_TOKEN")),
		endpoint:      endpoint,
		publicBaseURL: strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_API_BASE_URL")), "/"),
		client:        &http.Client{Timeout: 8 * time.Second},
	}
}

func (s *ExpoPushSender) SendDetectionAlert(ctx context.Context, tokens []string, event *domainDetection.DetectionEvent) error {
	if event == nil || len(tokens) == 0 || strings.EqualFold(os.Getenv("EXPO_PUSH_ENABLED"), "false") {
		return nil
	}

	messages := make([]map[string]any, 0, len(tokens))
	for _, token := range tokens {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}

		snapshotPath := eventSnapshotPath(event)
		publicSnapshotURL := publicEventSnapshotURL(s.publicBaseURL, event)
		data := map[string]any{
			"event_id":            event.ID.String(),
			"camera_id":           event.CameraExternalID,
			"camera_name":         event.CameraName,
			"event_type":          event.EventType,
			"occurred_at":         event.OccurredAt.Format(time.RFC3339),
			"has_snapshot":        event.SnapshotSize > 0,
			"snapshot_url":        snapshotPath,
			"public_snapshot_url": publicSnapshotURL,
		}

		message := map[string]any{
			"to":        token,
			"sound":     "default",
			"priority":  "high",
			"channelId": "alerts",
			"title":     fmt.Sprintf("Alerta em %s", event.CameraName),
			"body":      fmt.Sprintf("%s detectado às %s", strings.ToUpper(event.EventType), event.OccurredAt.Format("15:04:05")),
			"data":      data,
		}
		if publicSnapshotURL != "" {
			message["richContent"] = map[string]any{
				"image": publicSnapshotURL,
			}
		}

		messages = append(messages, message)
	}
	if len(messages) == 0 {
		return nil
	}

	body, err := json.Marshal(messages)
	if err != nil {
		return err
	}

	requestCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if s.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.accessToken)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("expo push retornou HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(payload)))
	}

	return nil
}

func eventSnapshotPath(event *domainDetection.DetectionEvent) string {
	if event == nil || event.SnapshotSize <= 0 {
		return ""
	}
	return fmt.Sprintf("/events/%s/snapshot", event.ID)
}

func publicEventSnapshotURL(publicBaseURL string, event *domainDetection.DetectionEvent) string {
	if publicBaseURL == "" || event == nil || event.SnapshotSize <= 0 || event.SnapshotToken == "" {
		return ""
	}

	return fmt.Sprintf(
		"%s/public/events/%s/snapshot?token=%s",
		publicBaseURL,
		event.ID,
		url.QueryEscape(event.SnapshotToken),
	)
}
