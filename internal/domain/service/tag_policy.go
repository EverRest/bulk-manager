package service

import "m-bulk-manager-go/internal/domain/valueobject"

// TagPolicy validates tag strings.
type TagPolicy struct{}

func NewTagPolicy() *TagPolicy {
	return &TagPolicy{}
}

func (p *TagPolicy) Validate(raw string) (valueobject.Tag, error) {
	return valueobject.NewTag(raw)
}
