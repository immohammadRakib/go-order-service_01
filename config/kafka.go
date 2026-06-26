package config

import (
	"github.com/segmentio/kafka-go"
)

// NewKafkaReader পিওর গো কাফকা রিডার তৈরি করার ফাংশন
func NewKafkaReader(topic, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{"localhost:9092"},
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
}
