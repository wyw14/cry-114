package api

import (
	"net/http"
	"path/filepath"
)

func (s *Server) diagnostics(writer http.ResponseWriter, request *http.Request) {
	journalRoot := s.deps.Journal.Root()
	snapshotPath := s.deps.Snapshots.Path()
	sequences := s.deps.Sequences.List()
	strandCount := 0
	for _, sequence := range sequences {
		strandCount += len(sequence.Strands)
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"service": map[string]any{
			"healthy":    s.deps.Status.Healthy(),
			"started_at": s.deps.Status.StartedAt(),
		},
		"journal": map[string]any{
			"root":              filepath.Clean(journalRoot),
			"snapshot":          filepath.Clean(snapshotPath),
			"snapshot_in_root":  filepath.Dir(snapshotPath) == filepath.Clean(journalRoot),
			"last_offset":       s.deps.Journal.LastOffset(),
			"partition_offsets": s.deps.Journal.PartitionOffsets(),
		},
		"runtime": map[string]any{
			"sequences":       len(sequences),
			"strands":         strandCount,
			"breakout_events": len(s.deps.Detector.Events()),
			"quality_results": s.deps.Quality.Count(),
			"cooling_zones":   len(s.deps.CoolingZones.Snapshot()),
		},
	})
}
