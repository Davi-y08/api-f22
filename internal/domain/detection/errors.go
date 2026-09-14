package detection

import "errors"

var (
	ErrDetectionEventInvalidData = errors.New("dados do evento de deteccao invalidos")
	ErrDetectionEventNotFound    = errors.New("evento de deteccao nao encontrado")
)
