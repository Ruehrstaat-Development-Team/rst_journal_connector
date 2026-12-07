package events

import "encoding/json"

type Event interface {
	GetType() string
	GetTimestamp() string
}

type EventMetadata struct {
	Event     string `json:"event"`
	Timestamp string `json:"timestamp"`
}

// Base carries the two fields every journal event has. Embedding it makes a struct an Event.
type Base struct {
	Event     string `json:"event"`
	Timestamp string `json:"timestamp"`
}

func (b Base) GetType() string {
	return b.Event
}

func (b Base) GetTimestamp() string {
	return b.Timestamp
}

// JSONParser parses an event by unmarshalling the journal line into T.
type JSONParser[T Event] struct{}

func (JSONParser[T]) ParseEvent(eventData []byte) (Event, error) {
	var event T
	if err := json.Unmarshal(eventData, &event); err != nil {
		return nil, err
	}
	return event, nil
}
