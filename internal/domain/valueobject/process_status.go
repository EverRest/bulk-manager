package valueobject

import "m-bulk-manager-go/pkg/bulkprocess"

// ProcessStatus is the bulk process lifecycle state.
type ProcessStatus string

const (
	StatusCreated    ProcessStatus = bulkprocess.StatusCreated
	StatusProcessing ProcessStatus = bulkprocess.StatusProcessing
	StatusPaused     ProcessStatus = bulkprocess.StatusPaused
	StatusFinished   ProcessStatus = bulkprocess.StatusFinished
	StatusFailed     ProcessStatus = bulkprocess.StatusFailed
	StatusKilled     ProcessStatus = bulkprocess.StatusKilled
)

func (s ProcessStatus) String() string { return string(s) }

func (s ProcessStatus) IsTerminal() bool {
	return s == StatusFinished || s == StatusFailed || s == StatusKilled
}
