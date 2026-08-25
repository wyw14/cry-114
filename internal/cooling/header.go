package cooling

import (
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-114/internal/model"
)

type HeaderShare struct {
	Header     string           `json:"header"`
	SequenceID model.SequenceID `json:"sequence_id"`
	Strand     model.StrandID   `json:"strand"`
	FlowLPM    float64          `json:"flow_lpm"`
}

type Header struct {
	mu       sync.Mutex
	name     string
	capacity float64
	shares   map[model.StrandID]HeaderShare
}

func NewHeader(name string, capacity float64) (*Header, error) {
	if name == "" {
		return nil, errors.New("header name is required")
	}
	if capacity <= 0 {
		return nil, errors.New("header capacity must be positive")
	}
	return &Header{name: name, capacity: capacity, shares: map[model.StrandID]HeaderShare{}}, nil
}

func (h *Header) Reserve(sequenceID model.SequenceID, strand model.StrandID, flow float64) (HeaderShare, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !sequenceID.Valid() || strand == "" || flow <= 0 {
		return HeaderShare{}, errors.New("cooling reservation is invalid")
	}
	used := 0.0
	for id, share := range h.shares {
		if id != strand {
			used += share.FlowLPM
		}
	}
	if used+flow > h.capacity {
		return HeaderShare{}, fmt.Errorf("cooling header capacity exceeded: %.1f of %.1f", used+flow, h.capacity)
	}
	share := HeaderShare{Header: h.name, SequenceID: sequenceID, Strand: strand, FlowLPM: flow}
	h.shares[strand] = share
	return share, nil
}

func (h *Header) ReleaseStrand(strand model.StrandID) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.shares[strand]; !ok {
		return false
	}
	delete(h.shares, strand)
	return true
}

func (h *Header) ReleaseSequence(sequenceID model.SequenceID) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	released := false
	for strand, share := range h.shares {
		if share.SequenceID == sequenceID {
			delete(h.shares, strand)
			released = true
		}
	}
	return released
}

func (h *Header) Share(strand model.StrandID) (HeaderShare, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	share, ok := h.shares[strand]
	return share, ok
}

func (h *Header) Shares() []HeaderShare {
	h.mu.Lock()
	defer h.mu.Unlock()
	result := make([]HeaderShare, 0, len(h.shares))
	for _, share := range h.shares {
		result = append(result, share)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Strand < result[j].Strand })
	return result
}

func (h *Header) Available() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	used := 0.0
	for _, share := range h.shares {
		used += share.FlowLPM
	}
	return h.capacity - used
}

func (h *Header) Name() string {
	return h.name
}
