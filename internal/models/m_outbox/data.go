package m_outbox

import (
	"time"

	"cloud.google.com/go/spanner"
)

type Data struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string
	Status      string
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

type Model struct{}

func NewModel() *Model {
	return &Model{}
}

func (m *Model) InsertMut(data *Data) *spanner.Mutation {
	columns := []string{
		EventID,
		EventType,
		AggregateID,
		Payload,
		Status,
		CreatedAt,
	}

	values := []interface{}{
		data.EventID,
		data.EventType,
		data.AggregateID,
		spanner.NullJSON{Value: data.Payload, Valid: true},
		data.Status,
		data.CreatedAt,
	}

	if data.ProcessedAt != nil {
		columns = append(columns, ProcessedAt)
		values = append(values, data.ProcessedAt)
	}

	return spanner.Insert(TableName, columns, values)
}

func (m *Model) UpdateStatusMut(eventID string, status string, processedAt *time.Time) *spanner.Mutation {
	columns := []string{EventID, Status}
	values := []interface{}{eventID, status}

	if processedAt != nil {
		columns = append(columns, ProcessedAt)
		values = append(values, processedAt)
	}

	return spanner.Update(TableName, columns, values)
}

func (m *Model) DeleteMut(eventID string) *spanner.Mutation {
	return spanner.Delete(TableName, spanner.Key{eventID})
}
