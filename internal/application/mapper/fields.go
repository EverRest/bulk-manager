package mapper

import (
	"fmt"
	"strings"

	"m-bulk-manager-go/internal/application/dto"
)

// Allowed bulk process field names (PHP ProcessRequestValidator whitelist).
var allowedBulkProcessFields = map[string]struct{}{
	"key":                         {},
	"name":                        {},
	"status":                      {},
	"chunk_size":                  {},
	"svc":                         {},
	"client_id":                   {},
	"event_id":                    {},
	"items":                       {},
	"processed":                   {},
	"failed":                      {},
	"busy":                        {},
	"user_id":                     {},
	"user_name":                   {},
	"user_email":                  {},
	"created_at":                  {},
	"updated_at":                  {},
	"process_notifications":       {},
	"process_notification_users":  {},
	"tags":                        {},
	"process_notifications.type":  {},
	"process_notifications.value": {},
}

// ParseBulkProcessFields validates comma-separated field projection (empty = full resource).
func ParseBulkProcessFields(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, ok := allowedBulkProcessFields[p]; !ok {
			return nil, fmt.Errorf("The selected fields is invalid.")
		}
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// ProjectBulkProcess returns a JSON-serializable value with only requested fields.
func ProjectBulkProcess(out dto.BulkProcessOutput, fields []string) any {
	if len(fields) == 0 {
		return out
	}

	topLevel := make(map[string]struct{})
	nestedNotif := make(map[string]struct{})
	for _, f := range fields {
		switch f {
		case "process_notifications.type":
			nestedNotif["type"] = struct{}{}
		case "process_notifications.value":
			nestedNotif["value"] = struct{}{}
		default:
			topLevel[f] = struct{}{}
		}
	}

	result := make(map[string]any, len(fields))
	for f := range topLevel {
		if v, ok := bulkProcessField(out, f); ok {
			result[f] = v
		}
	}

	if len(nestedNotif) > 0 {
		rows := make([]map[string]any, 0, len(out.ProcessNotifications))
		for _, n := range out.ProcessNotifications {
			row := make(map[string]any, len(nestedNotif))
			if _, ok := nestedNotif["type"]; ok {
				row["type"] = n.Type
			}
			if _, ok := nestedNotif["value"]; ok {
				row["value"] = n.Value
			}
			rows = append(rows, row)
		}
		result["process_notifications"] = rows
	} else if _, ok := topLevel["process_notifications"]; ok {
		result["process_notifications"] = out.ProcessNotifications
	}

	return result
}

// ProjectBulkProcessList applies field projection to paginated list data.
func ProjectBulkProcessList(out dto.PaginatedBulkProcesses, fields []string) any {
	if len(fields) == 0 {
		return out
	}
	data := make([]any, len(out.Data))
	for i, item := range out.Data {
		data[i] = ProjectBulkProcess(item, fields)
	}
	return struct {
		CurrentPage int    `json:"current_page"`
		LastPage    int    `json:"last_page"`
		Path        string `json:"path"`
		From        *int   `json:"from"`
		To          *int   `json:"to"`
		PerPage     int    `json:"per_page"`
		Total       int    `json:"total"`
		Data        []any  `json:"data"`
	}{
		CurrentPage: out.CurrentPage,
		LastPage:    out.LastPage,
		Path:        out.Path,
		From:        out.From,
		To:          out.To,
		PerPage:     out.PerPage,
		Total:       out.Total,
		Data:        data,
	}
}

func bulkProcessField(out dto.BulkProcessOutput, field string) (any, bool) {
	switch field {
	case "key":
		return out.Key, true
	case "name":
		return out.Name, true
	case "status":
		return out.Status, true
	case "chunk_size":
		return out.ChunkSize, true
	case "svc":
		return out.SVC, true
	case "client_id":
		return out.ClientID, true
	case "event_id":
		return out.EventID, true
	case "items":
		return out.Items, true
	case "processed":
		return out.Processed, true
	case "failed":
		return out.Failed, true
	case "busy":
		return out.Busy, true
	case "user_id":
		return out.UserID, true
	case "user_name":
		return out.UserName, true
	case "user_email":
		return out.UserEmail, true
	case "created_at":
		return out.CreatedAt, true
	case "updated_at":
		return out.UpdatedAt, true
	case "process_notification_users":
		return out.ProcessNotificationUsers, true
	case "tags":
		return out.Tags, true
	case "process_notifications":
		return out.ProcessNotifications, true
	default:
		return nil, false
	}
}
