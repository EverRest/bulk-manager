package service_test

import (
	"testing"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestInformLogPolicy_ApplyLog(t *testing.T) {
	p := service.NewInformLogPolicy()
	key, _ := valueobject.NewProcessKey("k1")

	success := p.ApplyLog(key, valueobject.InformSuccess, "", `{}`)
	if success.ProcessedDelta != 1 || success.FailedDelta != 0 || len(success.Errors) != 0 {
		t.Fatalf("success log: %+v", success)
	}

	fail := p.ApplyLog(key, valueobject.InformFail, "boom", `{"id":1}`)
	if fail.ProcessedDelta != 1 || fail.FailedDelta != 1 || len(fail.Errors) != 1 {
		t.Fatalf("fail log: %+v", fail)
	}
	if fail.Errors[0].Status != entity.ErrorStatusFailed {
		t.Fatalf("fail status: %s", fail.Errors[0].Status)
	}

	skip := p.ApplyLog(key, valueobject.InformSkipped, "skip", `{}`)
	if skip.FailedDelta != 1 || skip.Errors[0].Status != entity.ErrorStatusSkipped {
		t.Fatalf("skip log: %+v", skip)
	}
}
