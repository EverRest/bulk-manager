package bulkprocess

// InformMessage is published to bulk.process by workers (BulkInformer parity).
type InformMessage struct {
	Key  string      `json:"key"`
	Type string      `json:"type"`
	Logs []InformLog `json:"logs"`
}

// InformLog is a single item result in an inform batch.
type InformLog struct {
	Status  int `json:"status"`
	Message any `json:"message"`
	Payload any `json:"payload"`
}
