package journal

import (
	"errors"
	"sort"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type RecoveryKind string

const (
	RecoveryBreakout RecoveryKind = "breakout_terminal"
	RecoverySequence RecoveryKind = "sequence_state"
	RecoveryTailout  RecoveryKind = "tailout_deadline"
	RecoveryCooling  RecoveryKind = "cooling_target"
)

type RecoveryRecord struct {
	Kind       RecoveryKind     `json:"kind"`
	SequenceID model.SequenceID `json:"sequence_id"`
	Strand     model.StrandID   `json:"strand"`
	Revision   model.Revision   `json:"revision"`
	Value      any              `json:"value"`
}

type RecoveryPlan struct {
	SnapshotOffset int64            `json:"snapshot_offset"`
	Records        []RecoveryRecord `json:"records"`
	CreatedAt      time.Time        `json:"created_at"`
}

func BuildRecoveryPlan(snapshot Snapshot, now time.Time) (RecoveryPlan, error) {
	if snapshot.Offset < 0 {
		return RecoveryPlan{}, errors.New("snapshot offset is invalid")
	}
	records := make([]RecoveryRecord, 0, len(snapshot.Sequences)+len(snapshot.Cooling)+len(snapshot.Breakouts)+len(snapshot.Tailouts))
	for _, event := range snapshot.Breakouts {
		if err := event.Validate(); err != nil {
			return RecoveryPlan{}, err
		}
		records = append(records, RecoveryRecord{Kind: RecoveryBreakout, SequenceID: event.SequenceID, Strand: event.Strand, Revision: 1, Value: event})
	}
	for _, sequence := range snapshot.Sequences {
		copyValue := sequence.Clone()
		records = append(records, RecoveryRecord{Kind: RecoverySequence, SequenceID: sequence.ID, Revision: sequence.Revision, Value: copyValue})
	}
	for _, tailout := range snapshot.Tailouts {
		records = append(records, RecoveryRecord{Kind: RecoveryTailout, SequenceID: tailout.SequenceID, Revision: 1, Value: tailout})
	}
	for _, target := range snapshot.Cooling {
		if err := target.Validate(); err != nil {
			return RecoveryPlan{}, err
		}
		records = append(records, RecoveryRecord{Kind: RecoveryCooling, SequenceID: target.SequenceID, Strand: target.Strand, Revision: model.Revision(target.Epoch), Value: target})
	}
	priorities := map[RecoveryKind]int{RecoveryBreakout: 0, RecoverySequence: 1, RecoveryTailout: 2, RecoveryCooling: 3}
	sort.SliceStable(records, func(i, j int) bool {
		left := priorities[records[i].Kind]
		right := priorities[records[j].Kind]
		if left != right {
			return left < right
		}
		if records[i].SequenceID != records[j].SequenceID {
			return records[i].SequenceID < records[j].SequenceID
		}
		return records[i].Strand < records[j].Strand
	})
	return RecoveryPlan{SnapshotOffset: snapshot.Offset, Records: records, CreatedAt: now.UTC()}, nil
}

func (p RecoveryPlan) ForSequence(id model.SequenceID) []RecoveryRecord {
	result := make([]RecoveryRecord, 0)
	for _, record := range p.Records {
		if record.SequenceID == id {
			result = append(result, record)
		}
	}
	return result
}

func (p RecoveryPlan) Empty() bool {
	return len(p.Records) == 0
}
