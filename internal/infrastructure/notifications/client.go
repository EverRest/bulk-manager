package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
)

// NotificationLoader loads notification routing data for a bulk process.
type NotificationLoader interface {
	LoadByProcessKey(ctx context.Context, key valueobject.ProcessKey) (mysqlrepo.NotificationData, error)
}

var marshalNotificationBody = func(v any) ([]byte, error) { return json.Marshal(v) }

// Client posts live notifications (m-live-notifications /submit parity).
type Client struct {
	URL    string
	HTTP   *http.Client
	Loader NotificationLoader
}

func NewClient(cfg config.Notifications, loader NotificationLoader) *Client {
	return &Client{
		URL:    cfg.URL,
		HTTP:   &http.Client{Timeout: 15 * time.Second},
		Loader: loader,
	}
}

func (c *Client) NotifyBulkProcess(ctx context.Context, process *entity.BulkProcess, phase string) error {
	if c.URL == "" {
		return nil
	}
	if phase != "created" && phase != "updating" && phase != "deleting" {
		return nil
	}

	data, err := c.Loader.LoadByProcessKey(ctx, process.Key)
	if err != nil {
		return err
	}

	title, message := phaseCopy(phase, process.Key.String())
	payload := map[string]any{
		"source":           "m-bulk-manager-go",
		"title":            title,
		"message":          message,
		"application_uris": data.URIs,
		"resource_groups":  data.Resources,
		"roles":            data.Roles,
		"user_ids":         data.UserIDs,
		"extra": map[string]any{
			"event":      phase,
			"key":        process.Key.String(),
			"status":     process.Status.String(),
			"items":      process.Items,
			"processed":  process.Processed,
			"failed":     process.Failed,
			"svc":        process.SVC,
			"chunk_size": process.ChunkSize.Int(),
			"user_id":    process.UserID,
		},
	}

	body, err := marshalNotificationBody(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/submit", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("notification submit HTTP %d", resp.StatusCode)
	}
	return nil
}

func phaseCopy(phase, key string) (string, string) {
	switch phase {
	case "created":
		return "Creation of Bulk process entity", "The entity with key " + key + " has been created"
	case "deleting":
		return "Removing Bulk process entity", "The entity with key " + key + " has been deleted  "
	default:
		return "Bulk process entity update", "The entity with key " + key + " has changed"
	}
}
