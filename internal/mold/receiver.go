package mold

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-114/internal/model"
)

type WindowResult struct {
	Window     Window    `json:"window"`
	Stable     bool      `json:"stable"`
	SpreadMM   float64   `json:"spread_mm"`
	ReceivedAt time.Time `json:"received_at"`
}

type Receiver struct {
	mu        sync.Mutex
	clock     model.Clock
	windows   *Windows
	maxSpread float64
	listeners []func(WindowResult)
}

func NewReceiver(clock model.Clock, windows *Windows, maxSpread float64) (*Receiver, error) {
	if clock == nil || windows == nil {
		return nil, errors.New("mold receiver dependencies are required")
	}
	if maxSpread <= 0 {
		return nil, errors.New("mold spread limit must be positive")
	}
	return &Receiver{clock: clock, windows: windows, maxSpread: maxSpread}, nil
}

func (r *Receiver) Subscribe(listener func(WindowResult)) error {
	if listener == nil {
		return errors.New("mold listener is required")
	}
	r.mu.Lock()
	r.listeners = append(r.listeners, listener)
	r.mu.Unlock()
	return nil
}

func (r *Receiver) Receive(sample model.MoldSample) (WindowResult, error) {
	window, err := r.windows.Add(sample)
	if err != nil {
		return WindowResult{}, err
	}
	result := WindowResult{Window: window, Stable: window.Stable(r.maxSpread), SpreadMM: window.Spread(), ReceivedAt: r.clock.Now()}
	r.mu.Lock()
	listeners := append([]func(WindowResult){}, r.listeners...)
	r.mu.Unlock()
	for _, listener := range listeners {
		listener(result)
	}
	return result, nil
}

func (r *Receiver) Window(strand model.StrandID) (Window, bool) {
	return r.windows.Get(strand)
}

func (r *Receiver) Windows() []Window {
	return r.windows.List()
}

func (r *Receiver) Limit() float64 {
	return r.maxSpread
}
