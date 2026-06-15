package valueobject_test

import (
	"strings"
	"testing"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestNewProcessKey(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		k, err := valueobject.NewProcessKey("abc-123")
		if err != nil {
			t.Fatal(err)
		}
		if k.String() != "abc-123" {
			t.Fatalf("got %q", k)
		}
	})

	t.Run("trims space", func(t *testing.T) {
		t.Parallel()
		k, err := valueobject.NewProcessKey("  key  ")
		if err != nil {
			t.Fatal(err)
		}
		if k.String() != "key" {
			t.Fatalf("got %q", k)
		}
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		_, err := valueobject.NewProcessKey("")
		if err != domainerrors.ErrInvalidProcessKey {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("whitespace only", func(t *testing.T) {
		t.Parallel()
		_, err := valueobject.NewProcessKey("   ")
		if err != domainerrors.ErrInvalidProcessKey {
			t.Fatalf("got %v", err)
		}
	})
}

func TestProcessStatus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		status   valueobject.ProcessStatus
		terminal bool
	}{
		{valueobject.StatusCreated, false},
		{valueobject.StatusProcessing, false},
		{valueobject.StatusPaused, false},
		{valueobject.StatusFinished, true},
		{valueobject.StatusFailed, true},
		{valueobject.StatusKilled, true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(string(tc.status), func(t *testing.T) {
			t.Parallel()
			if tc.status.String() != string(tc.status) {
				t.Fatalf("String() mismatch")
			}
			if tc.status.IsTerminal() != tc.terminal {
				t.Fatalf("IsTerminal() = %v want %v", tc.status.IsTerminal(), tc.terminal)
			}
		})
	}

	if valueobject.StatusCreated != valueobject.ProcessStatus(bulkprocess.StatusCreated) {
		t.Fatal("StatusCreated should match bulkprocess constant")
	}
}

func TestChunkSize(t *testing.T) {
	t.Parallel()

	if valueobject.ChunkSize(0).IsChunkMode() {
		t.Fatal("0 should not be chunk mode")
	}
	if valueobject.ChunkSize(1).IsChunkMode() {
		t.Fatal("1 should not be chunk mode")
	}
	if !valueobject.ChunkSize(2).IsChunkMode() {
		t.Fatal("2 should be chunk mode")
	}
	if valueobject.ChunkSize(5).Int() != 5 {
		t.Fatalf("Int() = %d", valueobject.ChunkSize(5).Int())
	}
}

func TestNewTag(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		tag, err := valueobject.NewTag("import")
		if err != nil {
			t.Fatal(err)
		}
		if tag.String() != "import" {
			t.Fatalf("got %q", tag)
		}
	})

	t.Run("trims space", func(t *testing.T) {
		t.Parallel()
		tag, err := valueobject.NewTag("  tag  ")
		if err != nil {
			t.Fatal(err)
		}
		if tag.String() != "tag" {
			t.Fatalf("got %q", tag)
		}
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		_, err := valueobject.NewTag("")
		if err != domainerrors.ErrInvalidTag {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("too long", func(t *testing.T) {
		t.Parallel()
		_, err := valueobject.NewTag(strings.Repeat("a", 46))
		if err != domainerrors.ErrInvalidTag {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("internal whitespace", func(t *testing.T) {
		t.Parallel()
		_, err := valueobject.NewTag("a b")
		if err != domainerrors.ErrInvalidTag {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("max length ok", func(t *testing.T) {
		t.Parallel()
		s := strings.Repeat("x", 45)
		tag, err := valueobject.NewTag(s)
		if err != nil {
			t.Fatal(err)
		}
		if tag.String() != s {
			t.Fatalf("got %q", tag)
		}
	})
}

func TestInformLogStatus(t *testing.T) {
	t.Parallel()

	if !valueobject.InformSuccess.IsSuccess() {
		t.Fatal("InformSuccess should be success")
	}
	if valueobject.InformFail.IsSuccess() {
		t.Fatal("InformFail should not be success")
	}
	if valueobject.InformSkipped.IsSuccess() {
		t.Fatal("InformSkipped should not be success")
	}

	if valueobject.InformSuccess.Int() != bulkprocess.InformStatusSuccess {
		t.Fatalf("success int = %d", valueobject.InformSuccess.Int())
	}
	if valueobject.InformFail.Int() != bulkprocess.InformStatusFail {
		t.Fatalf("fail int = %d", valueobject.InformFail.Int())
	}
	if valueobject.InformSkipped.Int() != bulkprocess.InformStatusSkipped {
		t.Fatalf("skipped int = %d", valueobject.InformSkipped.Int())
	}
}
