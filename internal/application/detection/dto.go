package detection

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"

	domainDetection "stealth-lens/internal/domain/detection"
)

const maxSnapshotUploadBytes = 5 * 1024 * 1024

type AgentDetectionEventDto struct {
	EventID          string         `json:"event_id"`
	AgentID          string         `json:"agent_id"`
	Timestamp        string         `json:"timestamp"`
	CameraID         string         `json:"camera_id"`
	CameraName       string         `json:"camera_name"`
	EventType        string         `json:"event_type"`
	Confidence       float64        `json:"confidence"`
	ModelAlias       string         `json:"model_alias"`
	Label            string         `json:"label"`
	BBox             []int          `json:"bbox"`
	Zone             *string        `json:"zone"`
	SnapshotPath     *string        `json:"snapshot_path"`
	SnapshotBase64   *string        `json:"snapshot_base64"`
	SnapshotMimeType string         `json:"snapshot_mime_type"`
	SnapshotFilename string         `json:"snapshot_filename"`
	FrameSize        []int          `json:"frame_size"`
	Metadata         map[string]any `json:"metadata"`
}

func ValidateAgentDetectionEventDto(userID uuid.UUID, dto AgentDetectionEventDto) (*domainDetection.DetectionEvent, error) {
	agentID := strings.TrimSpace(dto.AgentID)
	eventType := strings.TrimSpace(strings.ToLower(dto.EventType))
	cameraExternalID := strings.TrimSpace(dto.CameraID)

	if userID == uuid.Nil || agentID == "" || eventType == "" || cameraExternalID == "" {
		return nil, domainDetection.ErrDetectionEventInvalidData
	}

	occurredAt := time.Now().UTC()
	if strings.TrimSpace(dto.Timestamp) != "" {
		parsed, err := time.Parse(time.RFC3339, dto.Timestamp)
		if err != nil {
			return nil, domainDetection.ErrDetectionEventInvalidData
		}
		occurredAt = parsed.UTC()
	}

	bbox, err := json.Marshal(dto.BBox)
	if err != nil {
		return nil, domainDetection.ErrDetectionEventInvalidData
	}

	frameSize, err := json.Marshal(dto.FrameSize)
	if err != nil {
		return nil, domainDetection.ErrDetectionEventInvalidData
	}

	metadata := dto.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadataBytes, err := json.Marshal(metadata)
	if err != nil {
		return nil, domainDetection.ErrDetectionEventInvalidData
	}

	snapshotData, snapshotMimeType, snapshotFilename, err := decodeSnapshot(dto)
	if err != nil {
		return nil, domainDetection.ErrDetectionEventInvalidData
	}

	return &domainDetection.DetectionEvent{
		UserID:           userID,
		AgentID:          agentID,
		LocalEventID:     strings.TrimSpace(dto.EventID),
		CameraExternalID: cameraExternalID,
		CameraName:       strings.TrimSpace(dto.CameraName),
		EventType:        eventType,
		Confidence:       dto.Confidence,
		ModelAlias:       strings.TrimSpace(dto.ModelAlias),
		Label:            strings.TrimSpace(dto.Label),
		BBox:             string(bbox),
		FrameSize:        string(frameSize),
		Zone:             cleanOptionalString(dto.Zone),
		SnapshotPath:     cleanOptionalString(dto.SnapshotPath),
		SnapshotMimeType: snapshotMimeType,
		SnapshotFilename: snapshotFilename,
		SnapshotSize:     int64(len(snapshotData)),
		SnapshotData:     snapshotData,
		SnapshotToken:    snapshotToken(snapshotData),
		Metadata:         string(metadataBytes),
		OccurredAt:       occurredAt,
	}, nil
}

func decodeSnapshot(dto AgentDetectionEventDto) ([]byte, string, string, error) {
	if dto.SnapshotBase64 == nil || strings.TrimSpace(*dto.SnapshotBase64) == "" {
		return nil, "", "", nil
	}

	raw := strings.TrimSpace(*dto.SnapshotBase64)
	mimeType := strings.TrimSpace(dto.SnapshotMimeType)
	if strings.HasPrefix(raw, "data:") {
		header, payload, ok := strings.Cut(raw, ",")
		if !ok {
			return nil, "", "", domainDetection.ErrDetectionEventInvalidData
		}
		raw = strings.TrimSpace(payload)
		if mimeType == "" {
			mimeType = strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		}
	}

	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, "", "", err
	}
	if len(data) == 0 || len(data) > maxSnapshotUploadBytes {
		return nil, "", "", domainDetection.ErrDetectionEventInvalidData
	}

	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}
	mimeType = strings.ToLower(strings.TrimSpace(mimeType))
	if !strings.HasPrefix(mimeType, "image/") {
		return nil, "", "", domainDetection.ErrDetectionEventInvalidData
	}

	filename := cleanSnapshotFilename(dto)
	return data, mimeType, filename, nil
}

func cleanSnapshotFilename(dto AgentDetectionEventDto) string {
	filename := strings.TrimSpace(dto.SnapshotFilename)
	if filename == "" && dto.SnapshotPath != nil {
		filename = strings.TrimSpace(*dto.SnapshotPath)
	}
	filename = strings.ReplaceAll(filename, "\\", "/")
	filename = path.Base(filename)
	if filename == "." || filename == "/" {
		filename = ""
	}
	if len(filename) > 220 {
		filename = filename[len(filename)-220:]
	}
	return filename
}

func cleanOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	cleaned := strings.TrimSpace(*value)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

func snapshotToken(snapshotData []byte) string {
	if len(snapshotData) == 0 {
		return ""
	}
	return uuid.NewString()
}
