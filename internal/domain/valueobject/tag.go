package valueobject

import (
	"strings"
	"unicode"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
)

const maxTagLength = 45

// Tag is a bulk process label.
type Tag string

func NewTag(s string) (Tag, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", domainerrors.ErrInvalidTag
	}
	if len(s) > maxTagLength {
		return "", domainerrors.ErrInvalidTag
	}
	if strings.ContainsFunc(s, unicode.IsSpace) {
		return "", domainerrors.ErrInvalidTag
	}
	return Tag(s), nil
}

func (t Tag) String() string { return string(t) }
