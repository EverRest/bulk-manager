package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestMain(m *testing.M) {
	old := reconnectDelay
	reconnectDelay = 20 * time.Millisecond
	code := m.Run()
	reconnectDelay = old
	os.Exit(code)
}

type stubProcessInform struct {
	err error
}

func (s *stubProcessInform) Execute(context.Context, dto.InformMessage) error {
	return s.err
}

type noopChunkStore struct{}

func (noopChunkStore) Push(context.Context, string, string) error { return nil }
func (noopChunkStore) Delete(context.Context, string) error       { return nil }

type failingChunkStore struct {
	err error
}

func (f failingChunkStore) Push(context.Context, string, string) error { return f.err }
func (failingChunkStore) Delete(context.Context, string) error       { return nil }

func testRabbitConn(t *testing.T) (*amqp.Connection, Config) {
	t.Helper()
	base := config.Load().RabbitMQ
	cfg := FromApp(base)
	conn, err := Dial(cfg)
	if err != nil {
		t.Skip("rabbitmq unavailable:", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, cfg
}

func declareTmpQueue(t *testing.T, ch *amqp.Channel, cfg Config) {
	t.Helper()
	if err := ch.ExchangeDeclare(cfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueueDeclare(cfg.Queue, false, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(cfg.Queue, "#", cfg.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
}

func TestWait_Cancelled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !wait(ctx, time.Second) {
		t.Fatal("expected wait to report cancelled")
	}
}

func TestWait_Timeout(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	if wait(ctx, 5*time.Millisecond) {
		t.Fatal("expected wait to complete without cancel")
	}
}

func TestHandleDelivery_Success(t *testing.T) {
	t.Parallel()
	handler := &stubProcessInform{}
	c := &InformConsumer{handler: handler}
	body := []byte(`{"key":"job-1","type":"inform","logs":[]}`)
	c.handleDelivery(context.Background(), amqp.Delivery{Body: body})
}

func TestHandleDelivery_InvalidJSON(t *testing.T) {
	t.Parallel()
	handler := &stubProcessInform{}
	c := &InformConsumer{handler: handler}
	c.handleDelivery(context.Background(), amqp.Delivery{Body: []byte("{")})
}

func TestHandleDelivery_HandlerError(t *testing.T) {
	t.Parallel()
	handler := &stubProcessInform{err: errors.New("boom")}
	c := &InformConsumer{handler: handler}
	body := []byte(`{"key":"job-1","type":"inform","logs":[]}`)
	c.handleDelivery(context.Background(), amqp.Delivery{Body: body})
}

func TestTmpConfig(t *testing.T) {
	t.Parallel()
	base := config.RabbitMQ{TmpQueue: "bulk.tmp", TmpExchange: "bulk.tmp.topic"}
	cfg := tmpConfig(base, "my-key")
	if cfg.Queue != bulkprocess.TmpQueueName("bulk.tmp", "my-key") {
		t.Fatalf("queue: %s", cfg.Queue)
	}
	if cfg.Exchange != bulkprocess.TmpExchangeName("bulk.tmp.topic", "my-key") {
		t.Fatalf("exchange: %s", cfg.Exchange)
	}
}

func TestNewItemListener(t *testing.T) {
	t.Parallel()
	l := NewItemListener(config.RabbitMQ{TmpQueue: "bulk.tmp"})
	if l == nil {
		t.Fatal("nil listener")
	}
}

func TestNewChunkListener(t *testing.T) {
	t.Parallel()
	l := NewChunkListener(config.RabbitMQ{TmpQueue: "bulk.tmp"}, nil)
	if l == nil {
		t.Fatal("nil listener")
	}
}

func TestInformConsumer_Close_NilChannel(t *testing.T) {
	t.Parallel()
	c := &InformConsumer{}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestNewInformConsumer_ClosedConnection(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	_ = conn.Close()

	_, err := NewInformConsumer(conn, cfg, &stubProcessInform{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestInformConsumer_openChannelReopen(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	consumer, err := NewInformConsumer(conn, cfg, &stubProcessInform{})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	if err := consumer.openChannel(); err != nil {
		t.Fatal(err)
	}
}

func TestInformConsumer_RunReconnectOnClosedConnection(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	suffix := t.Name()
	cfg.Exchange = cfg.Exchange + ".unit." + suffix
	cfg.Queue = cfg.Queue + ".unit." + suffix

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	consumer, err := NewInformConsumer(conn, cfg, &stubProcessInform{})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = conn.Close()
	}()

	_ = consumer.Run(ctx)
}

func TestInformConsumer_consumeOnceCancelled(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	consumer, err := NewInformConsumer(conn, cfg, &stubProcessInform{})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := consumer.consumeOnce(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("consumeOnce: %v", err)
	}
}

func TestBindingManager_DeleteBindings_DialError(t *testing.T) {
	t.Parallel()
	mgr := NewBindingManager(config.RabbitMQ{
		Host: "127.0.0.1", Port: 1, User: "x", Password: "x", VHost: "/",
		TmpQueue: bulkprocess.DefaultTmpQueue, TmpExchange: bulkprocess.DefaultTmpExchange,
	})
	key, _ := valueobject.NewProcessKey("missing")
	if err := mgr.DeleteBindings(context.Background(), key); err == nil {
		t.Fatal("expected dial error")
	}
}

func TestDeclareInformTopology_EmptyConfig(t *testing.T) {
	conn, _ := testRabbitConn(t)
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()

	if err := DeclareInformTopology(ch, Config{}); err != nil {
		t.Fatal(err)
	}
}

func TestDeclareInformTopology_ClosedChannelErrors(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	if err := DeclareInformTopology(ch, cfg); err == nil {
		t.Fatal("expected exchange declare error")
	}
}

func TestItemListener_DialError(t *testing.T) {
	t.Parallel()
	listener := NewItemListener(config.RabbitMQ{
		Host: "127.0.0.1", Port: 1, User: "x", Password: "x", VHost: "/",
		TmpQueue: bulkprocess.DefaultTmpQueue, TmpExchange: bulkprocess.DefaultTmpExchange,
	})
	key, _ := valueobject.NewProcessKey("dial-err")
	err := listener.Listen(context.Background(), key, 0, func(context.Context, dto.BulkMessage) error { return nil })
	if err == nil {
		t.Fatal("expected dial error")
	}
}

func TestChunkListener_RunChunkSizeDefault(t *testing.T) {
	_, _ = testRabbitConn(t)
	base := config.Load().RabbitMQ
	listener := NewChunkListener(base, noopChunkStore{})
	key, _ := valueobject.NewProcessKey("chunk-default")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = listener.Run(ctx, key, 0, 0, func(context.Context, string) bool { return true })
}

func TestInformConsumer_openChannelQosError(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	orig := informChannelQos
	informChannelQos = func(*amqp.Channel) error { return errors.New("qos failed") }
	defer func() { informChannelQos = orig }()

	c := &InformConsumer{conn: conn, cfg: cfg, handler: &stubProcessInform{}}
	if err := c.openChannel(); err == nil || err.Error() != "qos failed" {
		t.Fatalf("openChannel: %v", err)
	}
}

func TestNewInformer_ClosedConnection(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	_ = conn.Close()

	_, err := NewInformer(conn, cfg)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestChunkListener_consumeBatch_PushError(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("push-err")
	tmpCfg := tmpConfig(base, key.String())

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
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	listener := NewChunkListener(base, failingChunkStore{err: errors.New("push failed")})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err = listener.consumeBatch(ctx, key, 1, 0, func(context.Context, string) bool { return true })
	if err == nil || err.Error() != "push failed" {
		t.Fatalf("consumeBatch: %v", err)
	}
}

func TestChunkListener_consumeBatch_DialError(t *testing.T) {
	t.Parallel()
	listener := NewChunkListener(config.RabbitMQ{
		Host: "127.0.0.1", Port: 1, User: "x", Password: "x", VHost: "/",
		TmpQueue: bulkprocess.DefaultTmpQueue, TmpExchange: bulkprocess.DefaultTmpExchange,
	}, noopChunkStore{})
	key, _ := valueobject.NewProcessKey("dial-batch")
	_, err := listener.consumeBatch(context.Background(), key, 1, 0, func(context.Context, string) bool { return true })
	if err == nil {
		t.Fatal("expected dial error")
	}
}

func TestChunkListener_consumeBatch_QosError(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("qos-err")
	tmpCfg := tmpConfig(base, key.String())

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
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	orig := tmpChannelQos
	tmpChannelQos = func(*amqp.Channel, int) error { return errors.New("qos failed") }
	defer func() { tmpChannelQos = orig }()

	listener := NewChunkListener(base, noopChunkStore{})
	_, err = listener.consumeBatch(context.Background(), key, 1, 0, func(context.Context, string) bool { return true })
	if err == nil || err.Error() != "qos failed" {
		t.Fatalf("consumeBatch: %v", err)
	}
}

func TestChunkListener_consumeBatch_HandlerReturnsFalse(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("nack-batch")
	tmpCfg := tmpConfig(base, key.String())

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
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	listener := NewChunkListener(base, noopChunkStore{})
	empty, err := listener.consumeBatch(context.Background(), key, 1, 0, func(context.Context, string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if empty {
		t.Fatal("expected batch processed")
	}
}

func TestDeclareInformTopology_QueueDeclareError(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	queueOnly := cfg
	queueOnly.Exchange = ""
	if err := DeclareInformTopology(ch, queueOnly); err == nil {
		t.Fatal("expected queue declare error")
	}
}

func TestBindingManager_DeleteBindings_ChannelError(t *testing.T) {
	orig := bindingOpenChannel
	bindingOpenChannel = func(*amqp.Connection) (*amqp.Channel, error) {
		return nil, errors.New("channel failed")
	}
	defer func() { bindingOpenChannel = orig }()

	testRabbitConn(t)
	mgr := NewBindingManager(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("bind-ch-err")
	if err := mgr.DeleteBindings(context.Background(), key); err == nil || err.Error() != "channel failed" {
		t.Fatalf("err: %v", err)
	}
}

func TestItemListener_ChannelError(t *testing.T) {
	orig := tmpOpenChannel
	tmpOpenChannel = func(*amqp.Connection) (*amqp.Channel, error) {
		return nil, errors.New("channel failed")
	}
	defer func() { tmpOpenChannel = orig }()

	testRabbitConn(t)
	listener := NewItemListener(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("item-ch-err")
	err := listener.Listen(context.Background(), key, 0, func(context.Context, dto.BulkMessage) error { return nil })
	if err == nil || err.Error() != "channel failed" {
		t.Fatalf("err: %v", err)
	}
}

func TestItemListener_QosError(t *testing.T) {
	testRabbitConn(t)
	orig := itemChannelQos
	itemChannelQos = func(*amqp.Channel) error { return errors.New("qos failed") }
	defer func() { itemChannelQos = orig }()

	listener := NewItemListener(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("item-qos-err")
	err := listener.Listen(context.Background(), key, 0, func(context.Context, dto.BulkMessage) error { return nil })
	if err == nil || err.Error() != "qos failed" {
		t.Fatalf("err: %v", err)
	}
}

func TestItemListener_ConsumeError(t *testing.T) {
	testRabbitConn(t)
	listener := NewItemListener(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("no-queue-item")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := listener.Listen(ctx, key, 0, func(context.Context, dto.BulkMessage) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "consume") {
		t.Fatalf("err: %v", err)
	}
}

func TestChunkListener_consumeBatch_ChannelError(t *testing.T) {
	orig := tmpOpenChannel
	tmpOpenChannel = func(*amqp.Connection) (*amqp.Channel, error) {
		return nil, errors.New("batch channel failed")
	}
	defer func() { tmpOpenChannel = orig }()

	testRabbitConn(t)
	listener := NewChunkListener(config.Load().RabbitMQ, noopChunkStore{})
	key, _ := valueobject.NewProcessKey("batch-ch-err")
	_, err := listener.consumeBatch(context.Background(), key, 2, 0, func(context.Context, string) bool { return true })
	if err == nil || err.Error() != "batch channel failed" {
		t.Fatalf("err: %v", err)
	}
}

func TestChunkListener_consumeBatch_EmptyQueueDeclared(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("batch-empty-q")
	tmpCfg := tmpConfig(base, key.String())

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
	_ = ch.Close()

	listener := NewChunkListener(base, noopChunkStore{})
	empty, err := listener.consumeBatch(context.Background(), key, 2, 0, func(context.Context, string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	if !empty {
		t.Fatal("expected empty queue")
	}
}

func TestChunkListener_RunCancelledAtLoopHead(t *testing.T) {
	testRabbitConn(t)
	listener := NewChunkListener(config.Load().RabbitMQ, noopChunkStore{})
	key, _ := valueobject.NewProcessKey("run-cancel-head")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := listener.Run(ctx, key, 2, 0, func(context.Context, string) bool { return true })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err: %v", err)
	}
}

func TestChunkListener_consumeBatch_CancelledInLoop(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("batch-cancel-loop")
	tmpCfg := tmpConfig(base, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	declareTmpQueue(t, ch, tmpCfg)
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	deliveries := make(chan amqp.Delivery)
	orig := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return deliveries, nil
	}
	defer func() { tmpConsume = orig }()

	listener := NewChunkListener(base, noopChunkStore{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = listener.consumeBatch(ctx, key, 10, 0, func(context.Context, string) bool { return true })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("consumeBatch: %v", err)
	}
}

func TestChunkListener_consumeBatch_DeliveryClosed(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("batch-del-closed")
	tmpCfg := tmpConfig(base, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	declareTmpQueue(t, ch, tmpCfg)
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	deliveries := make(chan amqp.Delivery)
	close(deliveries)
	orig := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return deliveries, nil
	}
	defer func() { tmpConsume = orig }()

	listener := NewChunkListener(base, noopChunkStore{})
	_, err = listener.consumeBatch(context.Background(), key, 10, 0, func(context.Context, string) bool { return true })
	if err == nil || !strings.Contains(err.Error(), "delivery channel closed") {
		t.Fatalf("consumeBatch: %v", err)
	}
}

func TestChunkListener_consumeBatch_ThinkingCancel(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("batch-think-cancel")
	tmpCfg := tmpConfig(base, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	declareTmpQueue(t, ch, tmpCfg)
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	listener := NewChunkListener(base, noopChunkStore{})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	_, err = listener.consumeBatch(ctx, key, 1, 2*time.Second, func(context.Context, string) bool {
		t.Fatal("handler should not run")
		return true
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("consumeBatch: %v", err)
	}
}

func TestInformConsumer_Run_AlreadyCancelled(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	consumer, err := NewInformConsumer(conn, cfg, &stubProcessInform{})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := consumer.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run: %v", err)
	}
}

func TestInformConsumer_consumeOnce_ConsumeError(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	consumer, err := NewInformConsumer(conn, cfg, &stubProcessInform{})
	if err != nil {
		t.Fatal(err)
	}
	_ = consumer.Close()

	err = consumer.consumeOnce(context.Background())
	if err == nil {
		t.Fatal("expected consume error")
	}
}

func TestInformConsumer_Run_WaitAfterDisconnect(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	suffix := t.Name()
	cfg.Exchange = cfg.Exchange + ".wait." + suffix
	cfg.Queue = cfg.Queue + ".wait." + suffix

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := DeclareInformTopology(ch, cfg); err != nil {
		t.Fatal(err)
	}
	_ = ch.Close()

	origDelay := reconnectDelay
	reconnectDelay = 50 * time.Millisecond
	defer func() { reconnectDelay = origDelay }()

	consumer, err := NewInformConsumer(conn, cfg, &stubProcessInform{})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = consumer.Close()
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	err = consumer.Run(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("Run: %v", err)
	}
}

func TestItemListener_ConsumeErrorHook(t *testing.T) {
	testRabbitConn(t)
	orig := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return nil, errors.New("consume failed")
	}
	defer func() { tmpConsume = orig }()

	listener := NewItemListener(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("item-consume-hook")
	err := listener.Listen(context.Background(), key, 0, func(context.Context, dto.BulkMessage) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "consume failed") {
		t.Fatalf("err: %v", err)
	}
}

func TestChunkListener_consumeBatch_ConsumeErrorHook(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("batch-consume-hook")
	tmpCfg := tmpConfig(base, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	declareTmpQueue(t, ch, tmpCfg)
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	orig := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return nil, errors.New("batch consume failed")
	}
	defer func() { tmpConsume = orig }()

	listener := NewChunkListener(base, noopChunkStore{})
	_, err = listener.consumeBatch(context.Background(), key, 1, 0, func(context.Context, string) bool { return true })
	if err == nil || !strings.Contains(err.Error(), "batch consume failed") {
		t.Fatalf("err: %v", err)
	}
}

func TestChunkListener_RunConsumeBatchError(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("run-batch-err")
	tmpCfg := tmpConfig(base, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	declareTmpQueue(t, ch, tmpCfg)
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	orig := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return nil, errors.New("run batch consume failed")
	}
	defer func() { tmpConsume = orig }()

	listener := NewChunkListener(base, noopChunkStore{})
	err = listener.Run(context.Background(), key, 2, 0, func(context.Context, string) bool { return true })
	if err == nil || err.Error() != "run batch consume failed" {
		t.Fatalf("Run: %v", err)
	}
}

func TestItemListener_DeliveryClosedHook(t *testing.T) {
	testRabbitConn(t)
	deliveries := make(chan amqp.Delivery)
	close(deliveries)

	orig := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return deliveries, nil
	}
	defer func() { tmpConsume = orig }()

	listener := NewItemListener(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("item-del-hook")
	if err := listener.Listen(context.Background(), key, 0, func(context.Context, dto.BulkMessage) error {
		t.Fatal("handler should not run")
		return nil
	}); err != nil {
		t.Fatalf("Listen: %v", err)
	}
}

func TestItemListener_WaitThinkingError(t *testing.T) {
	testRabbitConn(t)
	body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa"})
	deliveries := make(chan amqp.Delivery, 1)
	deliveries <- amqp.Delivery{Body: body}

	origConsume := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return deliveries, nil
	}
	defer func() { tmpConsume = origConsume }()

	origWait := waitThinking
	waitThinking = func(context.Context, time.Duration) error {
		return context.Canceled
	}
	defer func() { waitThinking = origWait }()

	listener := NewItemListener(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("item-wait-think")
	err := listener.Listen(context.Background(), key, time.Second, func(context.Context, dto.BulkMessage) error {
		t.Fatal("handler should not run")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen: %v", err)
	}
}

func TestItemListener_CancelDuringThinkingHook(t *testing.T) {
	testRabbitConn(t)
	body, _ := json.Marshal(dto.BulkMessage{Prefix: "wfa"})
	deliveries := make(chan amqp.Delivery, 1)
	deliveries <- amqp.Delivery{Body: body}

	orig := tmpConsume
	tmpConsume = func(*amqp.Channel, string) (<-chan amqp.Delivery, error) {
		return deliveries, nil
	}
	defer func() { tmpConsume = orig }()

	listener := NewItemListener(config.Load().RabbitMQ)
	key, _ := valueobject.NewProcessKey("item-think-hook")
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(time.Millisecond)
		cancel()
	}()
	err := listener.Listen(ctx, key, time.Second, func(context.Context, dto.BulkMessage) error {
		t.Fatal("handler should not run when cancelled during thinking")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen: %v", err)
	}
}

func TestItemListener_ThinkingCancel(t *testing.T) {
	conn, _ := testRabbitConn(t)
	base := config.Load().RabbitMQ
	key, _ := valueobject.NewProcessKey("item-think-cancel")
	tmpCfg := tmpConfig(base, key.String())

	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	declareTmpQueue(t, ch, tmpCfg)
	body := []byte(`{"prefix":"wfa"}`)
	if err := ch.PublishWithContext(context.Background(), tmpCfg.Exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json", Body: body,
	}); err != nil {
		t.Fatal(err)
	}

	listener := NewItemListener(base)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel()
	}()
	err = listener.Listen(ctx, key, time.Second, func(context.Context, dto.BulkMessage) error {
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen: %v", err)
	}
}

func TestInformMarshalHooks(t *testing.T) {
	orig := MarshalInformMessageForTest()
	SetMarshalInformMessageForTest(orig)
}

func TestInformer_MarshalError(t *testing.T) {
	conn, cfg := testRabbitConn(t)
	informer, err := NewInformer(conn, cfg)
	if err != nil {
		t.Fatal(err)
	}
	orig := marshalInformMessage
	marshalInformMessage = func(dto.InformMessage) ([]byte, error) {
		return nil, errors.New("marshal failed")
	}
	defer func() { marshalInformMessage = orig }()

	key, _ := valueobject.NewProcessKey("marshal-err")
	err = informer.Inform(context.Background(), key, nil)
	if err == nil || err.Error() != "marshal failed" {
		t.Fatalf("err: %v", err)
	}
}
