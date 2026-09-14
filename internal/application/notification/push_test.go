package notification

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	domainDetection "stealth-lens/internal/domain/detection"
)

func TestExpoPushSenderIncludesRichContentImage(t *testing.T) {
	var received []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Fatalf("authorization header incorreto: %s", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("payload invalido: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[{"status":"ok","id":"ticket"}]}`))
	}))
	defer server.Close()

	t.Setenv("EXPO_PUSH_ENDPOINT", server.URL)
	t.Setenv("EXPO_PUSH_ACCESS_TOKEN", "secret")
	t.Setenv("PUBLIC_API_BASE_URL", "https://api.example.com/")

	eventID := uuid.New()
	sender := NewExpoPushSender()
	err := sender.SendDetectionAlert(context.Background(), []string{"ExpoPushToken[token]"}, &domainDetection.DetectionEvent{
		ID:               eventID,
		CameraExternalID: "entrada-local",
		CameraName:       "Entrada",
		EventType:        "smoking",
		OccurredAt:       time.Date(2026, 9, 14, 20, 15, 30, 0, time.UTC),
		SnapshotSize:     10,
		SnapshotToken:    "snapshot token",
	})
	if err != nil {
		t.Fatalf("envio push falhou: %v", err)
	}
	if len(received) != 1 {
		t.Fatalf("esperava uma mensagem push, recebeu %d", len(received))
	}

	richContent, ok := received[0]["richContent"].(map[string]any)
	if !ok {
		t.Fatalf("richContent nao enviado: %+v", received[0])
	}
	wantURL := "https://api.example.com/public/events/" + eventID.String() + "/snapshot?token=snapshot+token"
	if richContent["image"] != wantURL {
		t.Fatalf("imagem incorreta no push: %v", richContent["image"])
	}

	data, ok := received[0]["data"].(map[string]any)
	if !ok || data["snapshot_url"] != "/events/"+eventID.String()+"/snapshot" {
		t.Fatalf("snapshot_url autenticado incorreto: %+v", data)
	}
}
