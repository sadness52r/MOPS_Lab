package repositories

import (
	"context"
	"errors"
	"fmt"
	models "mops/internal/models"

	amqp "github.com/rabbitmq/amqp091-go"
	mongo "go.mongodb.org/mongo-driver/v2/mongo"
	moptions "go.mongodb.org/mongo-driver/v2/mongo/options"
)

const COLLECTION_NAME = "rule_results"
const CONSUMER_NAME = "rule_engine"

type RuleRepository struct {
	mongoClient     *mongo.Client
	mongoCollection *mongo.Collection
	amqpConnection  *amqp.Connection
	amqpChannel     *amqp.Channel
	messages        <-chan amqp.Delivery
	cfg             models.Config
}

func NewRuleRepository(mongoURI string, rabbitURI string, cfg models.Config) (*RuleRepository, error) {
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
	if _, err := ch.QueueDeclare(models.TelemetryQueue, true, false, false, false, nil); err != nil {
		ch.Close()
		conn.Close()
		mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("declare queue: %w", err)
	}
	// prefetch
	if err := ch.Qos(1, 0, false); err != nil {
		ch.Close()
		conn.Close()
		mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("set queue prefetch: %w", err)
	}
	// consumer
	messages, err := ch.Consume(models.TelemetryQueue, CONSUMER_NAME, false, true, false, false, nil)
	if err != nil {
		ch.Close()
		conn.Close()
		mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("consume messages: %w", err)
	}

	return &RuleRepository{
		mongoClient:     mongoClient,
		mongoCollection: mongoClient.Database(models.DatabaseName).Collection(COLLECTION_NAME),
		amqpConnection:  conn,
		amqpChannel:     ch,
		messages:        messages,
		cfg:             cfg,
	}, nil
}

func (r *RuleRepository) NextMessage() (amqp.Delivery, bool) {
	delivery, ok := <-r.messages
	return delivery, ok
}

func (r *RuleRepository) StopConsuming() error {
	return r.amqpChannel.Cancel(CONSUMER_NAME, false)
}

func (r *RuleRepository) AddResultIntoDatabase(result models.RuleResult) error {
	ctx, cancel := context.WithTimeout(context.Background(), r.cfg.OpTimeout)
	defer cancel()

	_, err := r.mongoCollection.InsertOne(ctx, result)
	return err
}

func (r *RuleRepository) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), r.cfg.OpTimeout)
	defer cancel()

	return errors.Join(
		r.amqpChannel.Close(),
		r.amqpConnection.Close(),
		r.mongoClient.Disconnect(ctx),
	)
}
