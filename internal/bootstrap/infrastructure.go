package bootstrap

import (
	"context"
	"database/sql"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/application/query"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/infrastructure/httpclient"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
	"m-bulk-manager-go/internal/infrastructure/notifications"
	"m-bulk-manager-go/internal/infrastructure/rabbitmq"
	redisinfra "m-bulk-manager-go/internal/infrastructure/redis"
)

var (
	newInformer       = rabbitmq.NewInformer
	newInformConsumer = rabbitmq.NewInformConsumer
)

// Infrastructure holds Stage 7 adapters and wired use cases.
type Infrastructure struct {
	Config config.Config

	DB             *sql.DB
	Redis          *redisinfra.Client
	RabbitMQ       *amqp.Connection
	InformConsumer *rabbitmq.InformConsumer

	Processes  repository.BulkProcessRepository
	ChunkStore port.ChunkStore

	Create        command.CreateBulkProcess
	Update        command.UpdateBulkProcess
	Delete        command.DeleteBulkProcess
	ProcessInform command.ProcessInform
	StartChildren command.StartEligibleChildren
	RunBulkItem   command.RunBulkItem
	RunBulkChunk  command.RunBulkChunk

	GetBulkProcess    query.GetBulkProcess
	ListBulkProcesses query.ListBulkProcesses
	ListErrors        query.ListBulkProcessErrors

	Lease port.Lease
}

// OpenInfrastructure connects to MySQL, Redis, RabbitMQ and wires production use cases.
func OpenInfrastructure(cfg config.Config) (*Infrastructure, error) {
	db, err := mysqlrepo.Open(cfg.MySQL)
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}

	redisClient := redisinfra.NewClient(cfg.Redis)
	if err := redisClient.Ping(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("redis: %w", err)
	}

	rmqCfg := rabbitmq.FromApp(cfg.RabbitMQ)
	conn, err := rabbitmq.Dial(rmqCfg)
	if err != nil {
		_ = db.Close()
		_ = redisClient.Close()
		return nil, fmt.Errorf("rabbitmq: %w", err)
	}

	processes := mysqlrepo.NewBulkProcessRepository(db)
	errorsRepo := mysqlrepo.NewErrorRepository(db)
	tags := mysqlrepo.NewTagRepository(db)
	notificationsRepo := mysqlrepo.NewNotificationRepository(db)

	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	informLog := service.NewInformLogPolicy()
	completion := service.NewCompletionPolicy()

	tmpAdmin := rabbitmq.NewBindingManager(cfg.RabbitMQ)
	audit := noopAudit{}
	registry := httpclient.NewServiceRegistry(db, cfg.Worker.ServiceURLs)
	consume := httpclient.NewTargetClient(cfg.Worker.Secret)
	chunkStore := redisinfra.NewChunkStore(redisClient.Client)
	lease := redisinfra.NewLease(redisClient.Client, cfg.Lease)

	informer, err := newInformer(conn, rmqCfg)
	if err != nil {
		closeAll(db, redisClient, conn)
		return nil, fmt.Errorf("informer: %w", err)
	}

	notifier := notifications.NewClient(cfg.Notifications, notificationsRepo)
	enricher := &mapper.ProcessEnricher{Tags: tags, Notifications: notificationsRepo}

	update := command.NewUpdateBulkProcessUseCase(
		processes, tags, notificationsRepo,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(processes, parentChild, update)
	processInform := command.NewProcessInformUseCase(
		processes, errorsRepo, informLog, completion, tmpAdmin, audit, notifier, startChildren,
	)

	informConsumer, err := newInformConsumer(conn, rmqCfg, processInform)
	if err != nil {
		closeAll(db, redisClient, conn)
		return nil, fmt.Errorf("inform consumer: %w", err)
	}

	infra := &Infrastructure{
		Config:         cfg,
		DB:             db,
		Redis:          redisClient,
		RabbitMQ:       conn,
		InformConsumer: informConsumer,
		Processes:      processes,
		ChunkStore:     chunkStore,
		Create: command.NewCreateBulkProcessUseCase(
			processes, tags, notificationsRepo, lifecycle, parentChild, tagPolicy, notifier, enricher,
		),
		Update:            update,
		Delete:            command.NewDeleteBulkProcessUseCase(processes, tags, notificationsRepo, tmpAdmin, notifier),
		ProcessInform: command.NewProcessInformUseCase(
			processes, errorsRepo, informLog, completion, tmpAdmin, audit, notifier, startChildren,
		),
		StartChildren:     startChildren,
		RunBulkItem:       command.NewRunBulkItemUseCase(registry, consume, informer),
		RunBulkChunk:      command.NewRunBulkChunkUseCase(processes, registry, consume, informer, chunkStore),
		GetBulkProcess:    query.NewGetBulkProcessUseCase(processes, enricher),
		ListBulkProcesses: query.NewListBulkProcessesUseCase(processes, enricher),
		ListErrors:        query.NewListBulkProcessErrorsUseCase(processes, errorsRepo),
		Lease:             lease,
	}
	return infra, nil
}

func (i *Infrastructure) Close() error {
	if i.InformConsumer != nil {
		_ = i.InformConsumer.Close()
	}
	if i.RabbitMQ != nil {
		_ = i.RabbitMQ.Close()
	}
	if i.Redis != nil {
		_ = i.Redis.Close()
	}
	if i.DB != nil {
		return i.DB.Close()
	}
	return nil
}

func closeAll(db *sql.DB, redis *redisinfra.Client, conn *amqp.Connection) {
	if conn != nil {
		_ = conn.Close()
	}
	if redis != nil {
		_ = redis.Close()
	}
	if db != nil {
		_ = db.Close()
	}
}

// noopAudit mirrors memory.NoopAudit without importing memory in production path.
type noopAudit struct{}

func (noopAudit) LogSuccess(_ context.Context, _, _ string) { _ = 0 }
func (noopAudit) LogError(_ context.Context, _, _ string)   { _ = 0 }
func (noopAudit) LogSkipped(_ context.Context, _, _ string) { _ = 0 }

// Repos returns repository interfaces for tests.
func (i *Infrastructure) Repos() struct {
	Processes     repository.BulkProcessRepository
	Errors        repository.BulkProcessErrorRepository
	Tags          repository.TagRepository
	Notifications repository.NotificationRepository
} {
	return struct {
		Processes     repository.BulkProcessRepository
		Errors        repository.BulkProcessErrorRepository
		Tags          repository.TagRepository
		Notifications repository.NotificationRepository
	}{
		Processes:     mysqlrepo.NewBulkProcessRepository(i.DB),
		Errors:        mysqlrepo.NewErrorRepository(i.DB),
		Tags:          mysqlrepo.NewTagRepository(i.DB),
		Notifications: mysqlrepo.NewNotificationRepository(i.DB),
	}
}
