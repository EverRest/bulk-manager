package request

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type bulkProcessJSONBody struct {
	Key                      string                   `json:"key"`
	Name                     string                   `json:"name"`
	BulkProcessKey           string                   `json:"bulk_process_key"`
	Status                   string                   `json:"status"`
	ChunkSize                int                      `json:"chunk_size"`
	SVC                      string                   `json:"svc"`
	Items                    uint64                   `json:"items"`
	ClientID                 *int64                   `json:"client_id"`
	EventID                  *int64                   `json:"event_id"`
	UserID                   *int64                   `json:"user_id"`
	UserEmail                string                   `json:"user_email"`
	UserName                 string                   `json:"user_name"`
	Tags                     []string                 `json:"tags"`
	ProcessNotifications     []notificationJSON       `json:"process_notifications"`
	ProcessUserNotifications jsonFlexibleUserIDs        `json:"process_user_notifications"`
}

type notificationJSON struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// jsonFlexibleUserIDs accepts PHP swagger shapes: [21, 24] or [{"user_id": 21}].
type jsonFlexibleUserIDs []int64

func (ids *jsonFlexibleUserIDs) UnmarshalJSON(data []byte) error {
	var rawInts []int64
	if err := json.Unmarshal(data, &rawInts); err == nil {
		*ids = rawInts
		return nil
	}
	var rawObjs []struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.Unmarshal(data, &rawObjs); err != nil {
		return err
	}
	out := make([]int64, 0, len(rawObjs))
	for _, o := range rawObjs {
		out = append(out, o.UserID)
	}
	*ids = out
	return nil
}

func parseCreateBulkProcessJSON(r *http.Request) (dto.CreateBulkProcessInput, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return dto.CreateBulkProcessInput{}, err
	}
	var payload bulkProcessJSONBody
	if err := json.Unmarshal(body, &payload); err != nil {
		return dto.CreateBulkProcessInput{}, err
	}
	return jsonBodyToCreateInput(payload)
}

func parseUpdateBulkProcessJSON(r *http.Request, key string) (dto.UpdateBulkProcessInput, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return dto.UpdateBulkProcessInput{}, err
	}
	var payload bulkProcessJSONBody
	if err := json.Unmarshal(body, &payload); err != nil {
		return dto.UpdateBulkProcessInput{}, err
	}
	pk, err := valueobject.NewProcessKey(key)
	if err != nil {
		return dto.UpdateBulkProcessInput{}, err
	}
	input := dto.UpdateBulkProcessInput{Key: pk}
	if payload.Status != "" {
		s := valueobject.ProcessStatus(payload.Status)
		input.Status = &s
	}
	if payload.Name != "" {
		input.Name = &payload.Name
	}
	if payload.ChunkSize > 0 {
		cs := valueobject.ChunkSize(payload.ChunkSize)
		input.ChunkSize = &cs
	}
	if payload.SVC != "" {
		input.SVC = &payload.SVC
	}
	if payload.Items > 0 {
		input.Items = &payload.Items
	}
	input.Tags = payload.Tags
	input.ProcessUserNotifications = []int64(payload.ProcessUserNotifications)
	for _, n := range payload.ProcessNotifications {
		input.NotificationTargets = append(input.NotificationTargets, dto.NotificationTargetInput{
			Type:  n.Type,
			Value: n.Value,
		})
	}
	return input, nil
}

func jsonBodyToCreateInput(payload bulkProcessJSONBody) (dto.CreateBulkProcessInput, error) {
	key := strings.TrimSpace(payload.Key)
	if key == "" {
		return dto.CreateBulkProcessInput{}, errValidation("The key field is required.")
	}
	status := valueobject.ProcessStatus(strings.TrimSpace(payload.Status))
	if status == "" {
		status = valueobject.StatusCreated
	}
	chunk := payload.ChunkSize
	if chunk <= 0 {
		chunk = 1
	}
	input := dto.CreateBulkProcessInput{
		Key:                      key,
		Name:                     strings.TrimSpace(payload.Name),
		ParentKey:                strings.TrimSpace(payload.BulkProcessKey),
		Status:                   status,
		ChunkSize:                valueobject.ChunkSize(chunk),
		SVC:                      strings.TrimSpace(payload.SVC),
		Items:                    payload.Items,
		ClientID:                 payload.ClientID,
		EventID:                  payload.EventID,
		UserID:                     payload.UserID,
		UserEmail:                strings.TrimSpace(payload.UserEmail),
		UserName:                 strings.TrimSpace(payload.UserName),
		Tags:                     payload.Tags,
		ProcessUserNotifications: []int64(payload.ProcessUserNotifications),
	}
	for _, n := range payload.ProcessNotifications {
		input.NotificationTargets = append(input.NotificationTargets, dto.NotificationTargetInput{
			Type:  n.Type,
			Value: n.Value,
		})
	}
	return input, nil
}

func isJSONRequest(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Content-Type"), "application/json")
}
