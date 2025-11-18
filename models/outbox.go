package models



type OutboxEvent struct {
    AggregateType string
    AggregateID   int64
    EventType     string
    Payload       []byte
    Processed     bool
}