package withdrawal

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-114/internal/model"
)

type ManualRequest struct {
	ID      string         `json:"id"`
	Strand  model.StrandID `json:"strand"`
	Speed   float64        `json:"speed"`
	HoldFor time.Duration  `json:"hold_for"`
}

type ManualResult struct {
	Request    ManualRequest `json:"request"`
	Setpoint   Setpoint      `json:"setpoint"`
	Applied    bool          `json:"applied"`
	Failure    string        `json:"failure,omitempty"`
	FinishedAt time.Time     `json:"finished_at"`
}

type Manual struct {
	clock      model.Clock
	controller *Controller
	gate       ProtectionGate
}

type ProtectionGate interface {
	PauseProtection(model.StrandID, string) error
	ResumeProtection(model.StrandID, string) bool
}

func NewManual(clock model.Clock, controller *Controller, gate ProtectionGate) (*Manual, error) {
	if clock == nil || controller == nil || gate == nil {
		return nil, errors.New("manual control dependencies are required")
	}
	return &Manual{clock: clock, controller: controller, gate: gate}, nil
}

func (m *Manual) NewRequest(strand model.StrandID, speed float64, holdFor time.Duration) (ManualRequest, error) {
	if strand == "" || speed <= 0 || holdFor < 0 {
		return ManualRequest{}, errors.New("manual request is invalid")
	}
	return ManualRequest{ID: uuid.NewString(), Strand: strand, Speed: speed, HoldFor: holdFor}, nil
}

func (m *Manual) Adjust(ctx context.Context, request ManualRequest, acknowledgement <-chan bool) (ManualResult, error) {
	if request.ID == "" {
		return ManualResult{}, errors.New("manual request id is required")
	}
	if err := m.controller.Suspend(request.Strand, request.ID); err != nil {
		return ManualResult{}, err
	}
	if err := m.gate.PauseProtection(request.Strand, request.ID); err != nil {
		m.controller.Resume(request.Strand, request.ID)
		return ManualResult{}, err
	}
	select {
	case <-ctx.Done():
		// The device never acknowledged within the deadline, so the manual
		// takeover is aborted. Release both the withdrawal suspension and the
		// mold protection pause so automatic control can resume; otherwise the
		// strand stays suspended and no low-level protection is ever requested.
		m.controller.Resume(request.Strand, request.ID)
		m.gate.ResumeProtection(request.Strand, request.ID)
		result := ManualResult{Request: request, Failure: ctx.Err().Error(), FinishedAt: m.clock.Now()}
		return result, ctx.Err()
	case accepted := <-acknowledgement:
		if !accepted {
			m.controller.Resume(request.Strand, request.ID)
			m.gate.ResumeProtection(request.Strand, request.ID)
			result := ManualResult{Request: request, Failure: "device rejected manual speed", FinishedAt: m.clock.Now()}
			return result, errors.New(result.Failure)
		}
	}
	setpoint, err := m.controller.setpoints.Apply(request.Strand, request.Speed, "manual:"+request.ID)
	if err != nil {
		m.controller.Resume(request.Strand, request.ID)
		m.gate.ResumeProtection(request.Strand, request.ID)
		return ManualResult{Request: request, Failure: err.Error(), FinishedAt: m.clock.Now()}, err
	}
	if request.HoldFor == 0 {
		m.controller.Resume(request.Strand, request.ID)
		m.gate.ResumeProtection(request.Strand, request.ID)
	}
	return ManualResult{Request: request, Setpoint: setpoint, Applied: true, FinishedAt: m.clock.Now()}, nil
}

func (m *Manual) Release(request ManualRequest) bool {
	controlReleased := m.controller.Resume(request.Strand, request.ID)
	protectionReleased := m.gate.ResumeProtection(request.Strand, request.ID)
	return controlReleased && protectionReleased
}
