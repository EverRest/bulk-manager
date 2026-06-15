package service_test

import (
	"testing"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/service"
)

func TestTagPolicy_Validate(t *testing.T) {
	t.Parallel()

	p := service.NewTagPolicy()

	tag, err := p.Validate("  valid-tag  ")
	if err != nil {
		t.Fatal(err)
	}
	if tag.String() != "valid-tag" {
		t.Fatalf("got %q", tag)
	}

	_, err = p.Validate("")
	if err != domainerrors.ErrInvalidTag {
		t.Fatalf("empty tag: got %v", err)
	}

	_, err = p.Validate("bad tag")
	if err != domainerrors.ErrInvalidTag {
		t.Fatalf("whitespace tag: got %v", err)
	}
}
