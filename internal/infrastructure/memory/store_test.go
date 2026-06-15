package memory

import (
	"context"
	"testing"
	"time"

	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func testProcess(key string, mutate func(*entity.BulkProcess)) *entity.BulkProcess {
	k := valueobject.ProcessKey(key)
	p := &entity.BulkProcess{
		Key:    k,
		Name:   "job-" + key,
		Status: valueobject.StatusCreated,
		SVC:    "wfa",
		Items:  10,
	}
	if mutate != nil {
		mutate(p)
	}
	return p
}

func TestStore_FindByKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	proc := testProcess("k1", nil)
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}

	got, err := s.FindByKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != proc.Key || got.Name != proc.Name {
		t.Fatalf("got %+v", got)
	}

	_, err = s.FindByKey(ctx, valueobject.ProcessKey("missing"))
	if err != domainerrors.ErrNotFound {
		t.Fatalf("missing key: %v", err)
	}
}

func TestStore_Save_setsTimestampsAndClones(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	proc := testProcess("k1", nil)
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}
	if proc.CreatedAt.IsZero() || proc.UpdatedAt.IsZero() {
		t.Fatal("Save should set timestamps on input")
	}

	got, err := s.FindByKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	got.Name = "mutated"
	got2, err := s.FindByKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if got2.Name == "mutated" {
		t.Fatal("FindByKey should return a clone")
	}
}

func TestStore_Save_preservesCreatedAt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	created := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	proc := testProcess("k1", func(p *entity.BulkProcess) {
		p.CreatedAt = created
	})
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}

	got, err := s.FindByKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if !got.CreatedAt.Equal(created) {
		t.Fatalf("CreatedAt = %v want %v", got.CreatedAt, created)
	}
}

func TestStore_Delete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	proc := testProcess("k1", nil)
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, proc.Key); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, proc.Key); err != domainerrors.ErrNotFound {
		t.Fatalf("second delete: %v", err)
	}
}

func TestStore_DeleteChildren(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	parent := testProcess("parent", nil)
	child := testProcess("child", func(p *entity.BulkProcess) {
		pk := parent.Key
		p.ParentKey = &pk
	})
	other := testProcess("other", nil)

	for _, p := range []*entity.BulkProcess{parent, child, other} {
		if err := s.Save(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	if err := s.DeleteChildren(ctx, parent.Key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindByKey(ctx, child.Key); err != domainerrors.ErrNotFound {
		t.Fatalf("child should be deleted: %v", err)
	}
	if _, err := s.FindByKey(ctx, parent.Key); err != nil {
		t.Fatalf("parent should remain: %v", err)
	}
	if _, err := s.FindByKey(ctx, other.Key); err != nil {
		t.Fatalf("unrelated should remain: %v", err)
	}
}

func TestStore_FindProcessingKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	for _, key := range []string{"a", "b", "c"} {
		status := valueobject.StatusCreated
		if key == "b" {
			status = valueobject.StatusProcessing
		}
		p := testProcess(key, func(bp *entity.BulkProcess) { bp.Status = status })
		if err := s.Save(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	keys, err := s.FindProcessingKeys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0].String() != "b" {
		t.Fatalf("keys: %v", keys)
	}
}

func TestStore_FindChildrenToStart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	parentKey := valueobject.ProcessKey("parent")
	childCreated := testProcess("c-created", func(p *entity.BulkProcess) {
		p.ParentKey = &parentKey
		p.Status = valueobject.StatusCreated
	})
	childPaused := testProcess("c-paused", func(p *entity.BulkProcess) {
		p.ParentKey = &parentKey
		p.Status = valueobject.StatusPaused
	})
	childFinished := testProcess("c-finished", func(p *entity.BulkProcess) {
		p.ParentKey = &parentKey
		p.Status = valueobject.StatusFinished
	})
	unrelated := testProcess("other", nil)

	for _, p := range []*entity.BulkProcess{childCreated, childPaused, childFinished, unrelated} {
		if err := s.Save(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	out, err := s.FindChildrenToStart(ctx, parentKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("children: %d", len(out))
	}
}

func TestStore_FindFiltered(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	clientID := int64(42)
	eventID := int64(7)
	tag, _ := valueobject.NewTag("vip")

	older := testProcess("older", func(p *entity.BulkProcess) {
		p.SVC = "wfa"
		p.ClientID = &clientID
		p.CreatedAt = time.Now().UTC().Add(-2 * time.Hour)
	})
	newer := testProcess("newer", func(p *entity.BulkProcess) {
		p.Name = "special"
		p.SVC = "api"
		p.EventID = &eventID
		p.Tags = []valueobject.Tag{tag}
		p.CreatedAt = time.Now().UTC().Add(-1 * time.Hour)
	})

	for _, p := range []*entity.BulkProcess{older, newer} {
		if err := s.Save(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("no filter paginated newest first", func(t *testing.T) {
		t.Parallel()
		list, total, err := s.FindFiltered(ctx, repository.BulkProcessFilter{}, repository.Page{Number: 1, PerPage: 1})
		if err != nil {
			t.Fatal(err)
		}
		if total != 2 || len(list) != 1 || list[0].Key.String() != "newer" {
			t.Fatalf("page1: total=%d list=%v", total, list)
		}

		list, total, err = s.FindFiltered(ctx, repository.BulkProcessFilter{}, repository.Page{Number: 4, PerPage: 1})
		if err != nil {
			t.Fatal(err)
		}
		if total != 2 || list != nil {
			t.Fatalf("page beyond total: total=%d list=%v", total, list)
		}
	})

	t.Run("filter by name svc client event tags", func(t *testing.T) {
		t.Parallel()
		list, total, err := s.FindFiltered(ctx, repository.BulkProcessFilter{
			Name:     "special",
			SVC:      "api",
			EventID:  eventID,
			Tags:     []string{" vip "},
		}, repository.Page{Number: 1, PerPage: 10})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || len(list) != 1 || list[0].Key.String() != "newer" {
			t.Fatalf("filtered: total=%d list=%+v", total, list)
		}

		list, total, err = s.FindFiltered(ctx, repository.BulkProcessFilter{
			ClientID: clientID,
		}, repository.Page{Number: 1, PerPage: 10})
		if err != nil {
			t.Fatal(err)
		}
		if total != 1 || list[0].Key.String() != "older" {
			t.Fatalf("client filter: total=%d key=%s", total, list[0].Key)
		}

		list, total, err = s.FindFiltered(ctx, repository.BulkProcessFilter{
			Tags: []string{"missing"},
		}, repository.Page{Number: 1, PerPage: 10})
		if err != nil {
			t.Fatal(err)
		}
		if total != 0 {
			t.Fatalf("tag miss: total=%d", total)
		}
	})

	t.Run("filter mismatches", func(t *testing.T) {
		t.Parallel()
		for name, filter := range map[string]repository.BulkProcessFilter{
			"name":     {Name: "nope"},
			"svc":      {SVC: "other"},
			"client":   {ClientID: 999},
			"event":    {EventID: 999},
			"nil client on filter": {ClientID: 1},
			"nil event on filter":  {EventID: 1},
		} {
			filter := filter
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				list, total, err := s.FindFiltered(ctx, filter, repository.Page{Number: 1, PerPage: 10})
				if err != nil {
					t.Fatal(err)
				}
				if total != 0 || len(list) != 0 {
					t.Fatalf("filter %s: total=%d list=%d", name, total, len(list))
				}
			})
		}
	})
}

func TestStore_Errors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	proc := testProcess("k1", nil)
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}

	rec := &entity.BulkProcessError{
		BulkProcessKey: proc.Key,
		Payload:        `{}`,
		Status:         entity.ErrorStatusFailed,
		Message:        "boom",
	}
	if err := s.SaveError(ctx, rec); err != nil {
		t.Fatal(err)
	}
	if rec.ID != 1 {
		t.Fatalf("ID = %d", rec.ID)
	}
	if rec.CreatedAt.IsZero() {
		t.Fatal("SaveError should set timestamps")
	}

	rec2 := &entity.BulkProcessError{BulkProcessKey: proc.Key, Message: "two"}
	if err := s.SaveError(ctx, rec2); err != nil {
		t.Fatal(err)
	}
	if rec2.ID != 2 {
		t.Fatalf("second ID = %d", rec2.ID)
	}

	list, total, err := s.FindErrorsByKey(ctx, proc.Key, repository.Page{Number: 1, PerPage: 1})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(list) != 1 || list[0].ID != 1 {
		t.Fatalf("page1: total=%d id=%d", total, list[0].ID)
	}

	list, total, err = s.FindErrorsByKey(ctx, proc.Key, repository.Page{Number: 5, PerPage: 1})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || list != nil {
		t.Fatalf("beyond page: total=%d list=%v", total, list)
	}
}

func TestStore_Tags(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	proc := testProcess("k1", nil)
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}

	tag1, _ := valueobject.NewTag("a")
	tag2, _ := valueobject.NewTag("b")
	if err := s.AppendTags(ctx, proc.Key, []valueobject.Tag{tag1}); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendTags(ctx, proc.Key, []valueobject.Tag{tag2}); err != nil {
		t.Fatal(err)
	}

	tags, err := s.ListTagsByProcessKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || tags[0] != "a" || tags[1] != "b" {
		t.Fatalf("tags: %v", tags)
	}

	if err := s.DeleteTagsByKey(ctx, proc.Key); err != nil {
		t.Fatal(err)
	}
	tags, err = s.ListTagsByProcessKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 {
		t.Fatalf("after delete: %v", tags)
	}

	if err := s.AppendTags(ctx, valueobject.ProcessKey("missing"), nil); err != domainerrors.ErrNotFound {
		t.Fatalf("append missing: %v", err)
	}
	if err := s.DeleteTagsByKey(ctx, valueobject.ProcessKey("missing")); err != domainerrors.ErrNotFound {
		t.Fatalf("delete tags missing: %v", err)
	}
	if _, err := s.ListTagsByProcessKey(ctx, valueobject.ProcessKey("missing")); err != domainerrors.ErrNotFound {
		t.Fatalf("list tags missing: %v", err)
	}
}

func TestStore_Notifications(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	proc := testProcess("k1", nil)
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}

	targets := []repository.NotificationTarget{{Type: "uri", Value: "/a"}}
	if err := s.AppendNotifications(ctx, proc.Key, targets, []int64{1}); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendNotifications(ctx, proc.Key, []repository.NotificationTarget{{Type: "email", Value: "x@y.z"}}, []int64{2, 3}); err != nil {
		t.Fatal(err)
	}

	gotTargets, gotUsers, err := s.ListNotificationsByProcessKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotTargets) != 2 || gotTargets[0].Type != "uri" || gotTargets[1].Value != "x@y.z" {
		t.Fatalf("targets: %+v", gotTargets)
	}
	if len(gotUsers) != 3 || gotUsers[0] != 1 || gotUsers[2] != 3 {
		t.Fatalf("users: %v", gotUsers)
	}

	if err := s.DeleteNotificationsByKey(ctx, proc.Key); err != nil {
		t.Fatal(err)
	}
	gotTargets, gotUsers, err = s.ListNotificationsByProcessKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotTargets) != 0 || len(gotUsers) != 0 {
		t.Fatalf("after delete: targets=%v users=%v", gotTargets, gotUsers)
	}

	if err := s.AppendNotifications(ctx, valueobject.ProcessKey("missing"), nil, nil); err != domainerrors.ErrNotFound {
		t.Fatalf("append missing: %v", err)
	}
	if err := s.DeleteNotificationsByKey(ctx, valueobject.ProcessKey("missing")); err != domainerrors.ErrNotFound {
		t.Fatalf("delete missing: %v", err)
	}
	if _, _, err := s.ListNotificationsByProcessKey(ctx, valueobject.ProcessKey("missing")); err != domainerrors.ErrNotFound {
		t.Fatalf("list missing: %v", err)
	}
}

func TestStore_cloneProcess_parentAndTags(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := NewStore()

	parentKey := valueobject.ProcessKey("parent")
	tag, _ := valueobject.NewTag("t")
	proc := testProcess("child", func(p *entity.BulkProcess) {
		p.ParentKey = &parentKey
		p.Tags = []valueobject.Tag{tag}
	})
	if err := s.Save(ctx, proc); err != nil {
		t.Fatal(err)
	}

	got, err := s.FindByKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	*got.ParentKey = valueobject.ProcessKey("mutated")
	got.Tags[0] = valueobject.Tag("mutated")

	got2, err := s.FindByKey(ctx, proc.Key)
	if err != nil {
		t.Fatal(err)
	}
	if got2.ParentKey.String() != "parent" || got2.Tags[0].String() != "t" {
		t.Fatalf("clone isolation failed: %+v", got2)
	}
}
