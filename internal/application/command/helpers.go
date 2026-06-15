package command

import (
	"encoding/json"
	"fmt"
)

func stringifyPayload(v any) string {
	if v == nil {
		return "{}"
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(b)
	}
}

func stringifyMessage(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		s := string(b)
		if len(s) > 255 {
			return s[:255]
		}
		return s
	}
}
