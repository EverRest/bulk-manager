package bulkprocess

import "strings"

const (
	DefaultInformQueue    = "bulk.process"
	DefaultInformExchange = "bulk.process.topic"
	DefaultTmpQueue       = "bulk.tmp"
	DefaultTmpExchange    = "bulk.tmp.topic"
)

// TmpQueueName returns the per-process tmp queue name (BulkTmpRabbitMQ parity).
func TmpQueueName(baseQueue, processKey string) string {
	return suffixName(baseQueue, processKey)
}

// TmpExchangeName returns the per-process tmp exchange name.
func TmpExchangeName(baseExchange, processKey string) string {
	return suffixName(baseExchange, processKey)
}

func suffixName(base, processKey string) string {
	base = strings.TrimSpace(base)
	processKey = strings.TrimSpace(processKey)
	if base == "" || processKey == "" {
		return base
	}
	return base + "-" + processKey
}
