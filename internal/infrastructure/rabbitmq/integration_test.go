//go:build integration

package rabbitmq_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/rabbitmq"
	redisinfra "m-bulk-manager-go/internal/infrastructure/redis"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func loadRabbitCfg(t *testing.T) (rabbitmq.Config, config.RabbitMQ) {
	t.Helper()
	base := config.Load().RabbitMQ
	return rabbitmq.FromApp(base), base
}

func requireConn(t *testing.T) (*amqp.Connection, rabbitmq.Config, config.RabbitMQ) {
	t.Helper()
	cfg, base := loadRabbitCfg(t)
	conn, err := rabbitmq.Dial(cfg)
	if err != nil {
		t.Skip("rabbitmq unavailable:", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, cfg, base
}

type recordingInform struct {
	ch    chan dto.InformMessage
	err   error
	calls int
}

func (r *recordingInform) Execute(_ context.Context, msg dto.InformMessage) error {
	r.calls++
	select {
	case r.ch <- msg:
	default:
	}
	return r.err
}

func TestIntegration_DeclareInformTopology(t *testing.T) {
	conn, cfg, _ := requireConn(t)
	ch, err := rabbitmq.Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()

	if err := rabbitmq.DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}
}

func TestIntegration_InformerPublish(t *testing.T) {
	conn, cfg, _ := requireConn(t)
	ch, err := rabbitmq.Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	if err := rabbitmq.DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}

	informer, err := rabbitmq.NewInformer(conn, cfg)
	if err != nil {
		t.Fatal(err)
	}

	key, _ := valueobject.NewProcessKey("int-key-1")
	ctx := context.Background()
	if err := informer.Inform(ctx, key, []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess}}); err != nil {
		t.Fatal(err)
	}
}

func TestIntegration_InformConsumerHandleDelivery(t *testing.T) {
	conn, cfg, _ := requireConn(t)
	suffix := strings.ReplaceAll(t.Name(), "/", "_")
	cfg.Exchange = cfg.Exchange + ".integration." + suffix
	testQueue := cfg.Queue + ".integration." + suffix
	cfg.Queue = testQueue

	ch, err := rabbitmq.Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	if err := rabbitmq.DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	handler := &recordingInform{ch: make(chan dto.InformMessage, 1)}
	consumer, err := rabbitmq.NewInformConsumer(conn, cfg, handler)
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	ready := make(chan struct{})
	go func() {
		close(ready)
		_ = consumer.Run(ctx)
	}()
	<-ready
	time.Sleep(200 * time.Millisecond)

	pubCh, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	defer pubCh.Close()

	body, _ := json.Marshal(dto.InformMessage{
		Key:  "int-key-2",
		Type: "inform",
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess}},
	})
	if err := pubCh.PublishWithContext(ctx, cfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	}); err != nil {
		t.Fatal(err)
	}

	select {
	case msg := <-handler.ch:
		if msg.Key != "int-key-2" {
			t.Fatalf("key: %s", msg.Key)
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for inform message (handler calls=%d)", handler.calls)
	}
}

func TestIntegration_InformConsumer_RunCancelled(t *testing.T) {
	conn, cfg, _ := requireConn(t)
	suffix := strings.ReplaceAll(t.Name(), "/", "_")
	cfg.Exchange = cfg.Exchange + ".integration." + suffix
	cfg.Queue = cfg.Queue + ".integration." + suffix

	ch, err := rabbitmq.Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	if err := rabbitmq.DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	handler := &recordingInform{ch: make(chan dto.InformMessage, 1)}
	consumer, err := rabbitmq.NewInformConsumer(conn, cfg, handler)
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()
	if err := consumer.Run(ctx); err != context.Canceled {
		t.Fatalf("Run: %v", err)
	}
}

func TestIntegration_ChunkListener_EmptyQueue(t *testing.T) {
	_, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-empty-chunk")
	listener := rabbitmq.NewChunkListener(base, &noopChunkStore{})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := listener.Run(ctx, key, 2, 0, func(context.Context, string) bool { return true })
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
}

type noopChunkStore struct{}

func (noopChunkStore) Push(context.Context, string, string) error { return nil }
func (noopChunkStore) Delete(context.Context, string) error       { return nil }

func TestIntegration_DeclareInformTopology_PartialConfig(t *testing.T) {
	conn, cfg, _ := requireConn(t)
	ch, err := rabbitmq.Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()

	queueOnly := cfg
	queueOnly.Exchange = ""
	if err := rabbitmq.DeclareInformTopology(ch, queueOnly); err != nil {
		t.Fatal(err)
	}

	exOnly := cfg
	exOnly.Queue = ""
	if err := rabbitmq.DeclareInformTopology(ch, exOnly); err != nil {
		t.Fatal(err)
	}
}

func TestIntegration_ChunkListener(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-chunk-" + time.Now().Format("150405.000000"))
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa", Data: map[string]any{"n": i}})
		if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
			ContentType: "application/json", Body: body,
		}); err != nil {
			t.Fatal(err)
		}
	}
	_ = ch.Close()

	redisCfg := config.Load().Redis
	redisClient := redisinfra.NewClient(redisCfg)
	if err := redisClient.Ping(context.Background()); err != nil {
		t.Skip("redis unavailable:", err)
	}
	defer redisClient.Close()

	store := redisinfra.NewChunkStore(redisClient.Client)
	listener := rabbitmq.NewChunkListener(base, store)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	handled := make(chan string, 1)
	go func() {
		err := listener.Run(ctx, key, 2, 0, func(_ context.Context, tag string) bool {
			handled <- tag
			cancel()
			return true
		})
		if err != nil && ctx.Err() == nil {
			t.Errorf("Run: %v", err)
		}
	}()

	select {
	case tag := <-handled:
		if tag == "" {
			t.Fatal("empty consumer tag")
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for chunk batch")
	}
}

func TestIntegration_ItemListener_InvalidJSON(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-bad-json")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "text/plain", Body: []byte("{"),
	}); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	listener := rabbitmq.NewItemListener(base)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = listener.Listen(ctx, key, 0, func(_ context.Context, _ dto.BulkMessage) error {
		t.Fatal("handler should not run for invalid json")
		return nil
	})
	if err != nil && err != context.DeadlineExceeded && ctx.Err() == nil {
		t.Fatalf("Listen: %v", err)
	}
}

func TestIntegration_ChunkListener_HandlerFailure(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-chunk-fail")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa"})
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	redisCfg := config.Load().Redis
	redisClient := redisinfra.NewClient(redisCfg)
	if err := redisClient.Ping(context.Background()); err != nil {
		t.Skip("redis unavailable:", err)
	}
	defer redisClient.Close()

	listener := rabbitmq.NewChunkListener(base, redisinfra.NewChunkStore(redisClient.Client))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = listener.Run(ctx, key, 1, 0, func(context.Context, string) bool { return false })
	if err != nil && ctx.Err() == nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestIntegration_BindingManagerDeleteBindings(t *testing.T) {
	_, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-del-key")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	conn, err := rabbitmq.Dial(tmpCfg)
	if err != nil {
		t.Skip("rabbitmq unavailable:", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	mgr := rabbitmq.NewBindingManager(base)
	if err := mgr.DeleteBindings(context.Background(), key); err != nil {
		t.Fatal(err)
	}
}

func TestIntegration_ItemListenerPublishedMessage(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-item-key")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa", Data: map[string]any{"id": 1}})
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	}); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	listener := rabbitmq.NewItemListener(base)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	done := make(chan dto.BulkMessage, 1)
	go func() {
		err := listener.Listen(ctx, key, 0, func(_ context.Context, msg dto.BulkMessage) error {
			done <- msg
			cancel()
			return nil
		})
		if err != nil && ctx.Err() == nil {
			t.Errorf("Listen: %v", err)
		}
	}()

	select {
	case msg := <-done:
		if msg.Prefix != "wfa" {
			t.Fatalf("msg: %+v", msg)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for item message")
	}
}

func TestIntegration_ItemListener_ThinkingTime(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-item-think")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa"})
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	listener := rabbitmq.NewItemListener(base)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	start := time.Now()
	done := make(chan struct{})
	go func() {
		_ = listener.Listen(ctx, key, 50*time.Millisecond, func(_ context.Context, _ dto.BulkMessage) error {
			close(done)
			cancel()
			return nil
		})
	}()

	select {
	case <-done:
		if time.Since(start) < 40*time.Millisecond {
			t.Fatal("expected thinking time delay")
		}
	case <-ctx.Done():
		t.Fatal("timed out")
	}
}

func TestIntegration_InformConsumer_RunReconnect(t *testing.T) {
	conn, cfg, _ := requireConn(t)
	suffix := strings.ReplaceAll(t.Name(), "/", "_")
	cfg.Exchange = cfg.Exchange + ".reconnect." + suffix
	cfg.Queue = cfg.Queue + ".reconnect." + suffix

	ch, err := rabbitmq.Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	if err := rabbitmq.DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	handler := &recordingInform{ch: make(chan dto.InformMessage, 1)}
	consumer, err := rabbitmq.NewInformConsumer(conn, cfg, handler)
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	go func() {
		_ = consumer.Run(ctx)
	}()
	time.Sleep(100 * time.Millisecond)

	_ = conn.Close()

	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		cancel()
	}
}

func TestIntegration_ChunkListener_ThinkingTime(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-chunk-think")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa"})
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	redisCfg := config.Load().Redis
	redisClient := redisinfra.NewClient(redisCfg)
	if err := redisClient.Ping(context.Background()); err != nil {
		t.Skip("redis unavailable:", err)
	}
	defer redisClient.Close()

	listener := rabbitmq.NewChunkListener(base, redisinfra.NewChunkStore(redisClient.Client))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	start := time.Now()
	err = listener.Run(ctx, key, 1, 50*time.Millisecond, func(_ context.Context, _ string) bool { return true })
	if err != nil && ctx.Err() == nil {
		t.Fatalf("Run: %v", err)
	}
	if time.Since(start) < 40*time.Millisecond {
		t.Fatal("expected thinking time delay in chunk batch")
	}
}

func TestIntegration_InformConsumer_DeliveryChannelClosed(t *testing.T) {
	conn, cfg, _ := requireConn(t)
	suffix := strings.ReplaceAll(t.Name(), "/", "_")
	cfg.Exchange = cfg.Exchange + ".closed." + suffix
	cfg.Queue = cfg.Queue + ".closed." + suffix

	ch, err := rabbitmq.Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	if err := rabbitmq.DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	handler := &recordingInform{ch: make(chan dto.InformMessage, 1)}
	consumer, err := rabbitmq.NewInformConsumer(conn, cfg, handler)
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go func() {
		time.Sleep(100 * time.Millisecond)
		_ = consumer.Close()
	}()
	_ = consumer.Run(ctx)
}

func TestIntegration_ItemListener_CancelDuringThinking(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-item-cancel-think")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa"})
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	listener := rabbitmq.NewItemListener(base)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	err = listener.Listen(ctx, key, 500*time.Millisecond, func(context.Context, dto.BulkMessage) error {
		t.Fatal("handler should not run when cancelled during thinking")
		return nil
	})
	if err != context.Canceled {
		t.Fatalf("Listen: %v", err)
	}
}

func TestIntegration_ChunkListener_IndexGreaterThanAvailable(t *testing.T) {
	conn, _, base := requireConn(t)
	key, _ := valueobject.NewProcessKey("int-chunk-avail")
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, key.String())
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa", Data: map[string]any{"i": i}})
		if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
			ContentType: "application/json", Body: body,
		}); err != nil {
			t.Fatal(err)
		}
	}
	_ = ch.Close()

	redisCfg := config.Load().Redis
	redisClient := redisinfra.NewClient(redisCfg)
	if err := redisClient.Ping(context.Background()); err != nil {
		t.Skip("redis unavailable:", err)
	}
	defer redisClient.Close()

	listener := rabbitmq.NewChunkListener(base, redisinfra.NewChunkStore(redisClient.Client))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	called := make(chan struct{}, 1)
	err = listener.Run(ctx, key, 5, 0, func(_ context.Context, tag string) bool {
		select {
		case called <- struct{}{}:
		default:
		}
		_ = tag
		cancel()
		return true
	})
	if err != nil && ctx.Err() == nil {
		t.Fatalf("Run: %v", err)
	}
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("handler not called")
	}
}
