package detection

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidateAgentDetectionEventDtoStoresSnapshot(t *testing.T) {
	rawSnapshot := []byte{0xff, 0xd8, 0xff, 0xd9}
	encodedSnapshot := base64.StdEncoding.EncodeToString(rawSnapshot)
	snapshotPath := `C:\snapshots\entrada\alerta.jpg`

	event, err := ValidateAgentDetectionEventDto(uuid.New(), AgentDetectionEventDto{
		EventID:          "local-event-1",
		AgentID:          "agent-1",
		Timestamp:        time.Now().UTC().Format(time.RFC3339),
		CameraID:         "entrada-local",
		CameraName:       "Entrada",
		EventType:        "smoking",
		Confidence:       0.91,
		ModelAlias:       "smoking_monitor",
		Label:            "smoking",
		BBox:             []int{10, 20, 30, 40},
		SnapshotPath:     &snapshotPath,
		SnapshotBase64:   &encodedSnapshot,
		SnapshotMimeType: "image/jpeg",
		FrameSize:        []int{1280, 720},
	})
	if err != nil {
		t.Fatalf("esperava evento valido com snapshot: %v", err)
	}

	if event.SnapshotSize != int64(len(rawSnapshot)) {
		t.Fatalf("tamanho do snapshot incorreto: %d", event.SnapshotSize)
	}
	if string(event.SnapshotData) != string(rawSnapshot) {
		t.Fatal("bytes do snapshot nao foram preservados")
	}
	if event.SnapshotMimeType != "image/jpeg" {
		t.Fatalf("mime type incorreto: %s", event.SnapshotMimeType)
	}
	if event.SnapshotFilename != "alerta.jpg" {
		t.Fatalf("filename incorreto: %s", event.SnapshotFilename)
	}
	if event.SnapshotToken == "" {
		t.Fatal("snapshot com imagem deve gerar token publico")
	}
}

func TestValidateAgentDetectionEventDtoRejectsNonImageSnapshot(t *testing.T) {
	encodedSnapshot := base64.StdEncoding.EncodeToString([]byte("not an image"))

	_, err := ValidateAgentDetectionEventDto(uuid.New(), AgentDetectionEventDto{
		EventID:          "local-event-1",
		AgentID:          "agent-1",
		Timestamp:        time.Now().UTC().Format(time.RFC3339),
		CameraID:         "entrada-local",
		CameraName:       "Entrada",
		EventType:        "smoking",
		Confidence:       0.91,
		ModelAlias:       "smoking_monitor",
		Label:            "smoking",
		BBox:             []int{10, 20, 30, 40},
		SnapshotBase64:   &encodedSnapshot,
		SnapshotMimeType: "text/plain",
	})
	if err == nil {
		t.Fatal("esperava rejeitar snapshot sem mime type de imagem")
	}
}
