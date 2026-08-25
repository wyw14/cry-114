package main

import (
	"errors"
	"path/filepath"

	"github.com/wyw14/cry-114/internal/api"
	"github.com/wyw14/cry-114/internal/breakout"
	"github.com/wyw14/cry-114/internal/cooling"
	"github.com/wyw14/cry-114/internal/interlock"
	"github.com/wyw14/cry-114/internal/journal"
	"github.com/wyw14/cry-114/internal/ladle"
	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/mold"
	"github.com/wyw14/cry-114/internal/monitor"
	"github.com/wyw14/cry-114/internal/oscillation"
	"github.com/wyw14/cry-114/internal/quality"
	"github.com/wyw14/cry-114/internal/sequence"
	"github.com/wyw14/cry-114/internal/tundish"
	"github.com/wyw14/cry-114/internal/withdrawal"
)

type Runtime struct {
	Clock        model.Clock
	Journal      *journal.Store
	Snapshots    *journal.SnapshotStore
	Status       *monitor.Status
	Events       *monitor.EventFeed
	Sequences    *sequence.Coordinator
	Server       *api.Server
	Dependencies api.Dependencies
}

func BuildRuntime(dataDir, webDir string) (*Runtime, error) {
	if dataDir == "" || webDir == "" {
		return nil, errors.New("data and web directories are required")
	}
	clock := model.RealClock{}
	store, err := journal.Open(filepath.Join(dataDir, "journal"))
	if err != nil {
		return nil, err
	}
	snapshots := journal.NewSnapshotStore(filepath.Join(dataDir, "journal"))
	status, err := monitor.NewStatus(clock)
	if err != nil {
		return nil, err
	}
	events, err := monitor.NewEventFeed(store)
	if err != nil {
		return nil, err
	}
	coordinator, err := sequence.NewCoordinator(clock, store)
	if err != nil {
		return nil, err
	}
	windows, err := mold.NewWindows(6)
	if err != nil {
		return nil, err
	}
	receiver, err := mold.NewReceiver(clock, windows, 12)
	if err != nil {
		return nil, err
	}
	moldState, err := mold.NewState(55)
	if err != nil {
		return nil, err
	}
	if err := receiver.Subscribe(func(result mold.WindowResult) {
		if len(result.Window.Samples) == 0 {
			return
		}
		sample := result.Window.Samples[len(result.Window.Samples)-1]
		moldState.Update(sample.Strand, sample.LevelMM)
	}); err != nil {
		return nil, err
	}
	setpoints, err := withdrawal.NewSetpoints(clock, 0, 3)
	if err != nil {
		return nil, err
	}
	withdrawalController, err := withdrawal.NewController(setpoints)
	if err != nil {
		return nil, err
	}
	if err := withdrawalController.SetLevelSnapshot(func(strand model.StrandID) (float64, bool) {
		value, ok := moldState.Snapshot(strand)
		return value.LevelMM, ok
	}); err != nil {
		return nil, err
	}
	if err := moldState.Subscribe(func(state mold.LevelState) {
		if state.Low {
			_, _ = withdrawalController.ProtectLowLevel(state.Strand, state.LevelMM)
		}
	}); err != nil {
		return nil, err
	}
	moldControl, err := mold.NewController(withdrawalController, 55)
	if err != nil {
		return nil, err
	}
	manual, err := withdrawal.NewManual(clock, withdrawalController, moldControl)
	if err != nil {
		return nil, err
	}
	emergency, err := withdrawal.NewEmergency(clock, setpoints)
	if err != nil {
		return nil, err
	}
	routing, err := withdrawal.NewRouting(clock)
	if err != nil {
		return nil, err
	}
	oscillationWindow, err := oscillation.NewWindow(8)
	if err != nil {
		return nil, err
	}
	oscillationController, err := oscillation.NewController(clock, oscillationWindow)
	if err != nil {
		return nil, err
	}
	header, err := cooling.NewHeader("secondary-main", 4800)
	if err != nil {
		return nil, err
	}
	zones, err := cooling.NewZones(clock)
	if err != nil {
		return nil, err
	}
	reservations, err := tundish.NewReservations(90)
	if err != nil {
		return nil, err
	}
	levels, err := tundish.NewLevelMonitor(18, 75)
	if err != nil {
		return nil, err
	}
	book := ladle.NewCommandBook()
	ladleController, err := ladle.NewController(clock, book)
	if err != nil {
		return nil, err
	}
	ladleChange, err := sequence.NewLadleChange(coordinator, ladleController, reservations)
	if err != nil {
		return nil, err
	}
	heatChange, err := sequence.NewHeatChange(coordinator, func(strand model.StrandID, heat model.HeatNumber) {
		windows.ResetHeat(strand, heat)
	})
	if err != nil {
		return nil, err
	}
	strandStop, err := sequence.NewStrandStop(coordinator, header)
	if err != nil {
		return nil, err
	}
	tailouts, err := sequence.NewTailouts(clock)
	if err != nil {
		return nil, err
	}
	decoder, err := quality.NewDecoder(1 << 20)
	if err != nil {
		return nil, err
	}
	results := quality.NewResults()
	slabs, err := sequence.NewSlabs(clock)
	if err != nil {
		return nil, err
	}
	slabQuality, err := sequence.NewSlabQuality(decoder, results, slabs)
	if err != nil {
		return nil, err
	}
	if err := results.Subscribe(func(result model.QualityResult) {
		decision := model.SlabDecision{Range: result.Range, Revision: result.Revision, Disposition: result.Disposition, UpdatedAt: clock.Now()}
		_, _ = routing.Apply(result.SequenceID, result.Strand, decision)
	}); err != nil {
		return nil, err
	}
	detector, err := breakout.NewDetector(clock, 1250, 18)
	if err != nil {
		return nil, err
	}
	breakoutCoordinator, err := breakout.NewCoordinator(coordinator, emergency)
	if err != nil {
		return nil, err
	}
	policy, err := interlock.NewPolicy([]interlock.Rule{
		{Name: "mold-level", Device: "mold_level", Minimum: 45, Maximum: 105, RequireHealthy: true},
		{Name: "withdrawal-speed", Device: "withdrawal", Minimum: 0, Maximum: 3, RequireHealthy: true},
	})
	if err != nil {
		return nil, err
	}
	arbiter, err := interlock.NewArbiter(clock, policy)
	if err != nil {
		return nil, err
	}
	dependencies := api.Dependencies{
		Clock: clock, Status: status, Events: events, Journal: store, Snapshots: snapshots, Sequences: coordinator,
		HeatChange: heatChange, LadleChange: ladleChange, StrandStop: strandStop,
		Tailouts: tailouts, SlabQuality: slabQuality, Ladles: ladleController,
		Reservations: reservations, TundishLevels: levels, MoldReceiver: receiver,
		MoldState: moldState, MoldControl: moldControl, Oscillation: oscillationController,
		Withdrawal: withdrawalController, Manual: manual, Routing: routing,
		CoolingHeader: header, CoolingZones: zones, Quality: results, Decoder: decoder,
		Detector: detector, Breakout: breakoutCoordinator, Emergency: emergency, Setpoints: setpoints, Interlock: arbiter,
	}
	server, err := api.NewServer(dependencies, webDir)
	if err != nil {
		return nil, err
	}
	if err := restoreRuntime(snapshots, coordinator, zones, tailouts); err != nil {
		return nil, err
	}
	_ = status.Set("journal", true, "file journal ready")
	_ = status.Set("control", true, "device controllers ready")
	_ = status.Set("recovery", true, "snapshot recovery complete")
	return &Runtime{Clock: clock, Journal: store, Snapshots: snapshots, Status: status, Events: events, Sequences: coordinator, Server: server, Dependencies: dependencies}, nil
}

func restoreRuntime(snapshots *journal.SnapshotStore, coordinator *sequence.Coordinator, zones *cooling.Zones, tailouts *sequence.Tailouts) error {
	snapshot, err := snapshots.Load()
	if err != nil {
		return err
	}
	coordinator.Restore(snapshot.Sequences)
	plan, err := journal.BuildRecoveryPlan(snapshot, model.RealClock{}.Now())
	if err != nil {
		return err
	}
	if plan.Empty() {
		return nil
	}
	for sequenceID := range snapshot.Sequences {
		if len(plan.ForSequence(sequenceID)) == 0 {
			return errors.New("recovery plan omitted a sequence")
		}
	}
	breakoutRecovery := breakout.NewRecovery()
	coolingRecovery := cooling.NewRecovery(zones)
	terminals := breakoutRecovery.Restore(snapshot.Breakouts, 1)
	for _, terminal := range terminals {
		restored, ok := breakoutRecovery.Terminal(terminal.Strand)
		if !ok || restored.Epoch < terminal.Epoch {
			return errors.New("breakout recovery terminal is inconsistent")
		}
	}
	if breakoutRecovery.Count() > len(terminals) {
		return errors.New("breakout recovery count is inconsistent")
	}
	coolingRecovery.Restore(terminals, snapshot.Cooling)
	for _, terminal := range terminals {
		restored, ok := coolingRecovery.Terminal(terminal.Strand)
		if !ok || restored.Epoch < terminal.Epoch {
			return errors.New("cooling recovery terminal is inconsistent")
		}
	}
	for _, state := range snapshot.Tailouts {
		if _, err := tailouts.Restore(state); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runtime) SaveSnapshot() error {
	sequences := map[model.SequenceID]model.Sequence{}
	for _, value := range r.Sequences.List() {
		sequences[value.ID] = value
	}
	coolingTargets := make([]model.CoolingTarget, 0)
	for _, state := range r.Dependencies.CoolingZones.Snapshot() {
		coolingTargets = append(coolingTargets, state.Target)
	}
	snapshot := journal.Snapshot{
		Version:   1,
		Offset:    r.Journal.LastOffset(),
		SavedAt:   r.Clock.Now(),
		Sequences: sequences,
		Cooling:   coolingTargets,
		Breakouts: r.Dependencies.Detector.Events(),
		Tailouts:  r.Dependencies.Tailouts.List(),
	}
	return r.Snapshots.Save(journal.CloneSnapshot(snapshot))
}
