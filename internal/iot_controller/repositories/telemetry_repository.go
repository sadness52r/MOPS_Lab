package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	models "mops/internal/models"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
	mongo "go.mongodb.org/mongo-driver/v2/mongo"
	moptions "go.mongodb.org/mongo-driver/v2/mongo/options"
)

const QUEUE_NAME = "telemetry"
const DB_NAME = "MOPS"
const COLLECTION_NAME = "telemetry"

type TelemetryRepository struct {
	mongoClient     *mongo.Client
	mongoCollection *mongo.Collection
	amqpConnection  *amqp.Connection
	amqpChannel     *amqp.Channel
	amqpMutex       sync.Mutex
	cfg             models.Config
}

func NewTelemetryRepository(mongoURI string, rabbitURI string, cfg models.Config) (*TelemetryRepository, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cfg.OpTimeout)
	defer cancel()

	// MONGO
	// connection
	mongoClient, err := mongo.Connect(moptions.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, fmt.Errorf("connect to mongodb: %w", err)
	}
	// ping
	if err := mongoClient.Ping(ctx, nil); err != nil {
		mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("ping mongodb: %w", err)
	}

	// RABBITMQ
	// connection
	conn, err := amqp.Dial(rabbitURI)
	if err != nil {
		mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("connect to rabbitmq: %w", err)
	}
	// channel
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("open rabbitmq channel: %w", err)
	}
	// queue
	if _, err := ch.QueueDeclare(QUEUE_NAME, true, false, false, false, nil); err != nil {
		ch.Close()
		conn.Close()
		mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("declare queue: %w", err)
	}

	return &TelemetryRepository{
		mongoClient:     mongoClient,
		mongoCollection: mongoClient.Database(DB_NAME).Collection(COLLECTION_NAME),
		amqpConnection:  conn,
		amqpChannel:     ch,
		cfg:             cfg,
	}, nil
}

func (r *TelemetryRepository) PutMessageIntoQueue(message models.TelemetryMessage) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.cfg.OpTimeout)
	defer cancel()

	r.amqpMutex.Lock()
	defer r.amqpMutex.Unlock()

	publishing := amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    message.Timestamp,
		Body:         body,
	}

	err = r.amqpChannel.PublishWithContext(ctx, "", QUEUE_NAME, false, false, publishing)

	return err
}

func (r *TelemetryRepository) AddMessageIntoDatabase(message models.TelemetryMessage) error {
	ctx, cancel := context.WithTimeout(context.Background(), r.cfg.OpTimeout)
	defer cancel()

	_, err := r.mongoCollection.InsertOne(ctx, message)
	return err
}

func (r *TelemetryRepository) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), r.cfg.OpTimeout)
	defer cancel()

	return errors.Join(
		r.amqpChannel.Close(),
		r.amqpConnection.Close(),
		r.mongoClient.Disconnect(ctx),
	)
}
