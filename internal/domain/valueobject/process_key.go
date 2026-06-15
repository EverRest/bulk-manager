package valueobject

import (
	"strings"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
)

// ProcessKey identifies a bulk process (MySQL PK).
type ProcessKey string

func NewProcessKey(s string) (ProcessKey, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", domainerrors.ErrInvalidProcessKey
	}
	return ProcessKey(s), nil
}

func (k ProcessKey) String() string { return string(k) }
