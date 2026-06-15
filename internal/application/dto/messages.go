package dto

// BulkMessage is a single job payload on bulk.tmp-{key}.
type BulkMessage struct {
	Prefix string         `json:"prefix"`
	Group  string         `json:"group"`
	Entity string         `json:"entity"`
	Action string         `json:"action"`
	Data   map[string]any `json:"data"`
}

// ConsumeLog is one item result sent via inform or returned from WFA consume.
type ConsumeLog struct {
	Status  int `json:"status"`
	Message any `json:"message"`
	Payload any `json:"payload"`
}

// InformMessage is consumed from bulk.process.
type InformMessage struct {
	Key  string       `json:"key"`
	Type string       `json:"type"`
	Logs []ConsumeLog `json:"logs"`
}
