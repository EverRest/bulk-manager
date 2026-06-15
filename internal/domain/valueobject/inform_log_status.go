package valueobject

import "m-bulk-manager-go/pkg/bulkprocess"

// InformLogStatus mirrors PHP inform listener codes.
type InformLogStatus int

const (
	InformSuccess InformLogStatus = bulkprocess.InformStatusSuccess
	InformFail    InformLogStatus = bulkprocess.InformStatusFail
	InformSkipped InformLogStatus = bulkprocess.InformStatusSkipped
)

func (s InformLogStatus) IsSuccess() bool { return s == InformSuccess }

func (s InformLogStatus) Int() int { return int(s) }
