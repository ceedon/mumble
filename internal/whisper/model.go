package whisper

import (
	"errors"
)

// Model sizes and their approximate file sizes.
const (
	ModelTiny   = "tiny"   // ~75 MB
	ModelBase   = "base"   // ~142 MB
	ModelSmall  = "small"  // ~466 MB
	ModelMedium = "medium" // ~1.5 GB
	ModelLarge  = "large"  // ~2.9 GB
)

var (
	ErrModelNotFound = errors.New("model file not found")
	ErrInvalidModel  = errors.New("invalid model file")
)
