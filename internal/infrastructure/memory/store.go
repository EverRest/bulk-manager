package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// Store is an in-memory persistence layer for Stage 6 (replaced by MySQL in Stage 7).
type Store struct {
	mu            sync.RWMutex
	processes     map[valueobject.ProcessKey]*entity.BulkProcess
	errors        []*entity.BulkProcessError
	notifications map[valueobject.ProcessKey]notificationBundle
	nextErrID     int64
}

type notificationBundle struct {
	targets []repository.NotificationTarget
	userIDs []int64
}

func NewStore() *Store {
	return &Store{
		processes:     make(map[valueobject.ProcessKey]*entity.BulkProcess),
		notifications: make(map[valueobject.ProcessKey]notificationBundle),
	}
}

func (s *Store) FindByKey(_ context.Context, key valueobject.ProcessKey) (*entity.BulkProcess, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.processes[key]
	if !ok {
		return nil, domainerrors.ErrNotFound
	}
	return cloneProcess(p), nil
}

func (s *Store) FindFiltered(_ context.Context, filter repository.BulkProcessFilter, page repository.Page) ([]*entity.BulkProcess, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var all []*entity.BulkProcess
	for _, p := range s.processes {
		if !matchesFilter(p, filter) {
			continue
		}
		all = append(all, p)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	total := len(all)
	start := (page.Number - 1) * page.PerPage
	if start > total {
		return nil, total, nil
	}
	end := start + page.PerPage
	if end > total {
		end = total
	}
	out := make([]*entity.BulkProcess, 0, end-start)
	for _, p := range all[start:end] {
		out = append(out, cloneProcess(p))
	}
	return out, total, nil
}

func (s *Store) FindProcessingKeys(_ context.Context) ([]valueobject.ProcessKey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var keys []valueobject.ProcessKey
	for k, p := range s.processes {
		if p.Status == valueobject.StatusProcessing {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

func (s *Store) FindChildrenToStart(_ context.Context, parentKey valueobject.ProcessKey) ([]*entity.BulkProcess, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*entity.BulkProcess
	for _, p := range s.processes {
		if p.ParentKey == nil || *p.ParentKey != parentKey {
			continue
		}
		if p.Status == valueobject.StatusCreated || p.Status == valueobject.StatusPaused {
			out = append(out, cloneProcess(p))
		}
	}
	return out, nil
}

func (s *Store) Save(_ context.Context, process *entity.BulkProcess) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	if process.CreatedAt.IsZero() {
		process.CreatedAt = now
	}
	process.UpdatedAt = now
	s.processes[process.Key] = cloneProcess(process)
	return nil
}

func (s *Store) Delete(_ context.Context, key valueobject.ProcessKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.processes[key]; !ok {
		return domainerrors.ErrNotFound
	}
	delete(s.processes, key)
	return nil
}

func (s *Store) DeleteChildren(_ context.Context, parentKey valueobject.ProcessKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, p := range s.processes {
		if p.ParentKey != nil && *p.ParentKey == parentKey {
			delete(s.processes, k)
		}
	}
	return nil
}

func (s *Store) SaveError(_ context.Context, record *entity.BulkProcessError) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextErrID++
	record.ID = s.nextErrID
	now := time.Now().UTC()
	record.CreatedAt = now
	record.UpdatedAt = now
	cp := *record
	s.errors = append(s.errors, &cp)
	return nil
}

func (s *Store) FindErrorsByKey(_ context.Context, key valueobject.ProcessKey, page repository.Page) ([]*entity.BulkProcessError, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var matched []*entity.BulkProcessError
	for _, e := range s.errors {
		if e.BulkProcessKey == key {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.Before(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page.Number - 1) * page.PerPage
	if start > total {
		return nil, total, nil
	}
	end := start + page.PerPage
	if end > total {
		end = total
	}
	out := make([]*entity.BulkProcessError, 0, end-start)
	for _, e := range matched[start:end] {
		cp := *e
		out = append(out, &cp)
	}
	return out, total, nil
}

func (s *Store) AppendTags(_ context.Context, key valueobject.ProcessKey, tags []valueobject.Tag) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.processes[key]
	if !ok {
		return domainerrors.ErrNotFound
	}
	p.Tags = append(p.Tags, tags...)
	return nil
}

func (s *Store) DeleteTagsByKey(_ context.Context, key valueobject.ProcessKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.processes[key]
	if !ok {
		return domainerrors.ErrNotFound
	}
	p.Tags = nil
	return nil
}

func (s *Store) AppendNotifications(_ context.Context, key valueobject.ProcessKey, targets []repository.NotificationTarget, userIDs []int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.processes[key]; !ok {
		return domainerrors.ErrNotFound
	}
	b := s.notifications[key]
	b.targets = append(b.targets, targets...)
	b.userIDs = append(b.userIDs, userIDs...)
	s.notifications[key] = b
	return nil
}

func (s *Store) DeleteNotificationsByKey(_ context.Context, key valueobject.ProcessKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.processes[key]; !ok {
		return domainerrors.ErrNotFound
	}
	delete(s.notifications, key)
	return nil
}

func (s *Store) ListTagsByProcessKey(_ context.Context, key valueobject.ProcessKey) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.processes[key]
	if !ok {
		return nil, domainerrors.ErrNotFound
	}
	out := make([]string, 0, len(p.Tags))
	for _, t := range p.Tags {
		out = append(out, t.String())
	}
	return out, nil
}

func (s *Store) ListNotificationsByProcessKey(_ context.Context, key valueobject.ProcessKey) ([]repository.NotificationTarget, []int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.processes[key]; !ok {
		return nil, nil, domainerrors.ErrNotFound
	}
	b := s.notifications[key]
	targets := append([]repository.NotificationTarget(nil), b.targets...)
	userIDs := append([]int64(nil), b.userIDs...)
	return targets, userIDs, nil
}

func matchesFilter(p *entity.BulkProcess, f repository.BulkProcessFilter) bool {
	if f.Name != "" && p.Name != f.Name {
		return false
	}
	if f.SVC != "" && p.SVC != f.SVC {
		return false
	}
	if f.ClientID != 0 && (p.ClientID == nil || *p.ClientID != f.ClientID) {
		return false
	}
	if f.EventID != 0 && (p.EventID == nil || *p.EventID != f.EventID) {
		return false
	}
	if len(f.Tags) > 0 && !hasAnyTag(p.Tags, f.Tags) {
		return false
	}
	return true
}

func hasAnyTag(have []valueobject.Tag, want []string) bool {
	for _, w := range want {
		w = strings.TrimSpace(w)
		for _, h := range have {
			if h.String() == w {
				return true
			}
		}
	}
	return false
}

func cloneProcess(p *entity.BulkProcess) *entity.BulkProcess {
	cp := *p
	if p.ParentKey != nil {
		k := *p.ParentKey
		cp.ParentKey = &k
	}
	if len(p.Tags) > 0 {
		cp.Tags = append([]valueobject.Tag(nil), p.Tags...)
	}
	return &cp
}
