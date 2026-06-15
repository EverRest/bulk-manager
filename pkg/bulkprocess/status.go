package bulkprocess

// Process status strings — parity with BulkInterface (PHP bulk-process-library).
const (
	StatusCreated    = "created"
	StatusProcessing = "processing"
	StatusPaused     = "paused"
	StatusFinished   = "finished"
	StatusFailed     = "failed"
	StatusKilled     = "killed"
)

// Inform log status codes — parity with RabbitMQListenCommand.
const (
	InformStatusSuccess = 0
	InformStatusFail    = 1
	InformStatusSkipped = 2
)

// Inform message type values.
const (
	InformTypeStandard = "inform"
	InformTypeChunk    = "inform_chunk"
)
