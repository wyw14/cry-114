package journal

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-114/internal/model"
)

type Event struct {
	ID         string           `json:"id"`
	SequenceID model.SequenceID `json:"sequence_id"`
	Strand     model.StrandID   `json:"strand,omitempty"`
	Kind       string           `json:"kind"`
	Revision   model.Revision   `json:"revision"`
	CreatedAt  time.Time        `json:"created_at"`
	Payload    json.RawMessage  `json:"payload"`
}

func NewEvent(sequenceID model.SequenceID, strand model.StrandID, kind string, revision model.Revision, value any, now time.Time) (Event, error) {
	if !sequenceID.Valid() {
		return Event{}, errors.New("event sequence id is invalid")
	}
	if kind == "" {
		return Event{}, errors.New("event kind is required")
	}
	if revision < 1 {
		return Event{}, errors.New("event revision must be positive")
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return Event{}, err
	}
	return Event{
		ID:         uuid.NewString(),
		SequenceID: sequenceID,
		Strand:     strand,
		Kind:       kind,
		Revision:   revision,
		CreatedAt:  now.UTC(),
		Payload:    payload,
	}, nil
}

func (e Event) Decode(target any) error {
	if len(e.Payload) == 0 {
		return errors.New("event payload is empty")
	}
	return json.Unmarshal(e.Payload, target)
}

type Commit struct {
	Offset int64 `json:"offset"`
	Event  Event `json:"event"`
}

type Cursor struct {
	Partition string `json:"partition"`
	Offset    int64  `json:"offset"`
}

func PartitionFor(strand model.StrandID) string {
	if strand == "" {
		return "global"
	}
	return "strand-" + strand.String()
}
