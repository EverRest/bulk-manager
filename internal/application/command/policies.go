package command

import "m-bulk-manager-go/internal/domain/valueobject"

// LifecyclePolicy gates processing activation (testable via interface).
type LifecyclePolicy interface {
	CanActivateRunner(old, new valueobject.ProcessStatus) bool
}
