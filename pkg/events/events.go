package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go-web-app/pkg/config"
	"go-web-app/pkg/errors"

	"github.com/segmentio/kafka-go"
	"github.com/streadway/amqp"
)

// Provider represents supported event/messaging providers
type Provider string

const (
	ProviderKafka    Provider = "kafka"
	ProviderRabbitMQ Provider = "rabbitmq"
	ProviderNATS     Provider = "nats"
)

// Message represents an event message
type Message struct {
	ID        string            `json:"id"`
	Topic     string            `json:"topic"`
	Key       string            `json:"key,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Payload   []byte            `json:"payload"`
	Timestamp time.Time         `json:"timestamp"`
}

// Handler represents a message handler function
type Handler func(ctx context.Context, message *Message) error

// Publisher interface defines the contract for publishing events
type Publisher interface {
	// Connection management
	Connect(ctx context.Context) error
	Close() error

	// Publishing operations
	Publish(ctx context.Context, topic string, message *Message) error
	PublishJSON(ctx context.Context, topic string, key string, payload interface{}) error
	PublishBatch(ctx context.Context, topic string, messages []*Message) error

	// Utility methods
	GetProvider() Provider
}

// Subscriber interface defines the contract for subscribing to events
type Subscriber interface {
	// Connection management
	Connect(ctx context.Context) error
	Close() error

	// Subscription operations
	Subscribe(ctx context.Context, topic string, groupID string, handler Handler) error
	SubscribeMultiple(ctx context.Context, topics []string, groupID string, handler Handler) error
	Unsubscribe(ctx context.Context, topic string) error

	// Utility methods
	GetProvider() Provider
}

// EventBus combines Publisher and Subscriber interfaces
type EventBus interface {
	Publisher
	Subscriber
}

// kafkaEventBus implements EventBus using Kafka
type kafkaEventBus struct {
	config   *config.EventsConfig
	writer   *kafka.Writer
	readers  map[string]*kafka.Reader
	provider Provider
	brokers  []string
}

// rabbitmqEventBus implements EventBus using RabbitMQ
type rabbitmqEventBus struct {
	config     *config.EventsConfig
	connection *amqp.Connection
	channel    *amqp.Channel
	provider   Provider
}

// NewPublisher creates a new publisher based on the provider
func NewPublisher(cfg *config.EventsConfig) (Publisher, error) {
	provider := Provider(cfg.Provider)

	switch provider {
	case ProviderKafka:
		return &kafkaEventBus{
			config:   cfg,
			provider: provider,
			brokers:  cfg.Kafka.Brokers,
			readers:  make(map[string]*kafka.Reader),
		}, nil
	case ProviderRabbitMQ:
		return &rabbitmqEventBus{
			config:   cfg,
			provider: provider,
		}, nil
	case ProviderNATS:
		// TODO: Implement NATS support
		return nil, errors.NewValidationError("NATS provider not yet implemented")
	default:
		return nil, errors.NewValidationError(fmt.Sprintf("unsupported event provider: %s", provider))
	}
}

// NewSubscriber creates a new subscriber based on the provider
func NewSubscriber(cfg *config.EventsConfig) (Subscriber, error) {
	provider := Provider(cfg.Provider)

	switch provider {
	case ProviderKafka:
		return &kafkaEventBus{
			config:   cfg,
			provider: provider,
			brokers:  cfg.Kafka.Brokers,
			readers:  make(map[string]*kafka.Reader),
		}, nil
	case ProviderRabbitMQ:
		return &rabbitmqEventBus{
			config:   cfg,
			provider: provider,
		}, nil
	case ProviderNATS:
		// TODO: Implement NATS support
		return nil, errors.NewValidationError("NATS provider not yet implemented")
	default:
		return nil, errors.NewValidationError(fmt.Sprintf("unsupported event provider: %s", provider))
	}
}

// NewEventBus creates a new event bus based on the provider
func NewEventBus(cfg *config.EventsConfig) (EventBus, error) {
	provider := Provider(cfg.Provider)

	switch provider {
	case ProviderKafka:
		return &kafkaEventBus{
			config:   cfg,
			provider: provider,
			brokers:  cfg.Kafka.Brokers,
			readers:  make(map[string]*kafka.Reader),
		}, nil
	case ProviderRabbitMQ:
		return &rabbitmqEventBus{
			config:   cfg,
			provider: provider,
		}, nil
	case ProviderNATS:
		return nil, errors.NewValidationError("NATS provider not yet implemented")
	default:
		return nil, errors.NewValidationError(fmt.Sprintf("unsupported event provider: %s", provider))
	}
}

// Kafka implementation

// Connect establishes a connection to Kafka
func (k *kafkaEventBus) Connect(ctx context.Context) error {
	// Create writer
	k.writer = &kafka.Writer{
		Addr:         kafka.TCP(k.brokers...),
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: time.Duration(k.config.Kafka.BatchTimeout) * time.Millisecond,
		BatchSize:    k.config.Kafka.BatchSize,
		RequiredAcks: kafka.RequiredAcks(k.config.Kafka.RequiredAcks),
		Compression:  kafka.Snappy,
	}

	return nil
}

// Close closes the Kafka connections
func (k *kafkaEventBus) Close() error {
	var lastErr error

	// Close writer
	if k.writer != nil {
		if err := k.writer.Close(); err != nil {
			lastErr = err
		}
	}

	// Close all readers
	for _, reader := range k.readers {
		if err := reader.Close(); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// Publish publishes a message to Kafka
func (k *kafkaEventBus) Publish(ctx context.Context, topic string, message *Message) error {
	if k.writer == nil {
		return errors.NewInternalError("kafka writer not initialized")
	}

	kafkaMessage := kafka.Message{
		Topic:   topic,
		Key:     []byte(message.Key),
		Value:   message.Payload,
		Time:    message.Timestamp,
		Headers: make([]kafka.Header, 0, len(message.Headers)),
	}

	// Convert headers
	for key, value := range message.Headers {
		kafkaMessage.Headers = append(kafkaMessage.Headers, kafka.Header{
			Key:   key,
			Value: []byte(value),
		})
	}

	if err := k.writer.WriteMessages(ctx, kafkaMessage); err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to publish message to Kafka")
	}

	return nil
}

// PublishJSON publishes a JSON message to Kafka
func (k *kafkaEventBus) PublishJSON(ctx context.Context, topic string, key string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return errors.Wrap(err, errors.ErrorTypeInternal, "failed to marshal message payload")
	}

	message := &Message{
		ID:        generateMessageID(),
		Topic:     topic,
		Key:       key,
		Payload:   data,
		Timestamp: time.Now(),
		Headers: map[string]string{
			"content-type": "application/json",
		},
	}

	return k.Publish(ctx, topic, message)
}

// PublishBatch publishes multiple messages to Kafka
func (k *kafkaEventBus) PublishBatch(ctx context.Context, topic string, messages []*Message) error {
	if k.writer == nil {
		return errors.NewInternalError("kafka writer not initialized")
	}

	kafkaMessages := make([]kafka.Message, len(messages))
	for i, msg := range messages {
		kafkaMessages[i] = kafka.Message{
			Topic:   topic,
			Key:     []byte(msg.Key),
			Value:   msg.Payload,
			Time:    msg.Timestamp,
			Headers: make([]kafka.Header, 0, len(msg.Headers)),
		}

		// Convert headers
		for key, value := range msg.Headers {
			kafkaMessages[i].Headers = append(kafkaMessages[i].Headers, kafka.Header{
				Key:   key,
				Value: []byte(value),
			})
		}
	}

	if err := k.writer.WriteMessages(ctx, kafkaMessages...); err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to publish batch messages to Kafka")
	}

	return nil
}

// Subscribe subscribes to a Kafka topic
func (k *kafkaEventBus) Subscribe(ctx context.Context, topic string, groupID string, handler Handler) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        k.brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       k.config.Kafka.MinBytes,
		MaxBytes:       k.config.Kafka.MaxBytes,
		CommitInterval: time.Duration(k.config.Kafka.CommitInterval) * time.Millisecond,
		StartOffset:    kafka.LastOffset,
	})

	k.readers[topic] = reader

	// Start consuming messages in a goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				msg, err := reader.ReadMessage(ctx)
				if err != nil {
					// Log error and continue
					continue
				}

				// Convert Kafka message to our Message format
				message := &Message{
					ID:        string(msg.Key), // Use key as ID for now
					Topic:     msg.Topic,
					Key:       string(msg.Key),
					Payload:   msg.Value,
					Timestamp: msg.Time,
					Headers:   make(map[string]string),
				}

				// Convert headers
				for _, header := range msg.Headers {
					message.Headers[header.Key] = string(header.Value)
				}

				// Call handler
				if err := handler(ctx, message); err != nil {
					// Log error but don't stop processing
					continue
				}
			}
		}
	}()

	return nil
}

// SubscribeMultiple subscribes to multiple Kafka topics
func (k *kafkaEventBus) SubscribeMultiple(ctx context.Context, topics []string, groupID string, handler Handler) error {
	for _, topic := range topics {
		if err := k.Subscribe(ctx, topic, groupID, handler); err != nil {
			return err
		}
	}
	return nil
}

// Unsubscribe unsubscribes from a Kafka topic
func (k *kafkaEventBus) Unsubscribe(ctx context.Context, topic string) error {
	if reader, exists := k.readers[topic]; exists {
		if err := reader.Close(); err != nil {
			return errors.Wrap(err, errors.ErrorTypeExternal, "failed to close Kafka reader")
		}
		delete(k.readers, topic)
	}
	return nil
}

// GetProvider returns the provider type
func (k *kafkaEventBus) GetProvider() Provider {
	return k.provider
}

// RabbitMQ implementation

// Connect establishes a connection to RabbitMQ
func (r *rabbitmqEventBus) Connect(ctx context.Context) error {
	// url := fmt.Sprintf("amqp://%s:%s@%s:%d/",
	// 	r.config.RabbitMQ.Username, r.config.RabbitMQ.Password, r.config.RabbitMQ.Host, r.config.RabbitMQ.Port)

	conn, err := amqp.Dial(r.config.RabbitMQ.URL)
	if err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to connect to RabbitMQ")
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to open RabbitMQ channel")
	}

	r.connection = conn
	r.channel = ch

	return nil
}

// Close closes the RabbitMQ connection
func (r *rabbitmqEventBus) Close() error {
	var lastErr error

	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			lastErr = err
		}
	}

	if r.connection != nil {
		if err := r.connection.Close(); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// Publish publishes a message to RabbitMQ
func (r *rabbitmqEventBus) Publish(ctx context.Context, topic string, message *Message) error {
	if r.channel == nil {
		return errors.NewInternalError("RabbitMQ channel not initialized")
	}

	// Declare exchange
	if err := r.channel.ExchangeDeclare(
		topic,    // name
		"fanout", // type
		true,     // durable
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	); err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to declare RabbitMQ exchange")
	}

	// Convert headers
	headers := make(amqp.Table)
	for key, value := range message.Headers {
		headers[key] = value
	}

	publishing := amqp.Publishing{
		Headers:     headers,
		ContentType: "application/json",
		Body:        message.Payload,
		Timestamp:   message.Timestamp,
		MessageId:   message.ID,
	}

	if err := r.channel.Publish(
		topic, // exchange
		"",    // routing key
		false, // mandatory
		false, // immediate
		publishing,
	); err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to publish message to RabbitMQ")
	}

	return nil
}

// PublishJSON publishes a JSON message to RabbitMQ
func (r *rabbitmqEventBus) PublishJSON(ctx context.Context, topic string, key string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return errors.Wrap(err, errors.ErrorTypeInternal, "failed to marshal message payload")
	}

	message := &Message{
		ID:        generateMessageID(),
		Topic:     topic,
		Key:       key,
		Payload:   data,
		Timestamp: time.Now(),
		Headers: map[string]string{
			"content-type": "application/json",
		},
	}

	return r.Publish(ctx, topic, message)
}

// PublishBatch publishes multiple messages to RabbitMQ
func (r *rabbitmqEventBus) PublishBatch(ctx context.Context, topic string, messages []*Message) error {
	for _, message := range messages {
		if err := r.Publish(ctx, topic, message); err != nil {
			return err
		}
	}
	return nil
}

// Subscribe subscribes to a RabbitMQ topic
func (r *rabbitmqEventBus) Subscribe(ctx context.Context, topic string, groupID string, handler Handler) error {
	if r.channel == nil {
		return errors.NewInternalError("RabbitMQ channel not initialized")
	}

	// Declare exchange
	if err := r.channel.ExchangeDeclare(
		topic,    // name
		"fanout", // type
		true,     // durable
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	); err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to declare RabbitMQ exchange")
	}

	// Declare queue
	queueName := fmt.Sprintf("%s.%s", topic, groupID)
	queue, err := r.channel.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to declare RabbitMQ queue")
	}

	// Bind queue to exchange
	if err := r.channel.QueueBind(
		queue.Name, // queue name
		"",         // routing key
		topic,      // exchange
		false,
		nil,
	); err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to bind RabbitMQ queue")
	}

	// Start consuming
	msgs, err := r.channel.Consume(
		queue.Name, // queue
		"",         // consumer
		true,       // auto-ack
		false,      // exclusive
		false,      // no-local
		false,      // no-wait
		nil,        // args
	)
	if err != nil {
		return errors.Wrap(err, errors.ErrorTypeExternal, "failed to register RabbitMQ consumer")
	}

	// Start consuming messages in a goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-msgs:
				// Convert RabbitMQ message to our Message format
				headers := make(map[string]string)
				for key, value := range msg.Headers {
					if str, ok := value.(string); ok {
						headers[key] = str
					}
				}

				message := &Message{
					ID:        msg.MessageId,
					Topic:     topic,
					Payload:   msg.Body,
					Timestamp: msg.Timestamp,
					Headers:   headers,
				}

				// Call handler
				if err := handler(ctx, message); err != nil {
					// Log error but don't stop processing
					continue
				}
			}
		}
	}()

	return nil
}

// SubscribeMultiple subscribes to multiple RabbitMQ topics
func (r *rabbitmqEventBus) SubscribeMultiple(ctx context.Context, topics []string, groupID string, handler Handler) error {
	for _, topic := range topics {
		if err := r.Subscribe(ctx, topic, groupID, handler); err != nil {
			return err
		}
	}
	return nil
}

// Unsubscribe unsubscribes from a RabbitMQ topic
func (r *rabbitmqEventBus) Unsubscribe(ctx context.Context, topic string) error {
	// RabbitMQ doesn't have a direct unsubscribe method
	// This would require more complex consumer management
	return nil
}

// GetProvider returns the provider type
func (r *rabbitmqEventBus) GetProvider() Provider {
	return r.provider
}

// Helper functions

// generateMessageID generates a unique message ID
func generateMessageID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
