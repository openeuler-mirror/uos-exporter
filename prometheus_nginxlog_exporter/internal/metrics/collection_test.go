package metrics

import "testing"

func TestUniqueRelabelings(t *testing.T) {
	input := []*Relabeling{
		NewRelabeling(&RelabelConfig{TargetLabel: "label1", SourceValue: "v1"}),
		NewRelabeling(&RelabelConfig{TargetLabel: "label1", SourceValue: "v2"}),
		NewRelabeling(&RelabelConfig{TargetLabel: "label2", SourceValue: "v3"}),
	}
	result := UniqueRelabelings(input)
	if len(result) != 2 {
		t.Fatalf("UniqueRelabelings() len = %d, want 2", len(result))
	}
	if result[0].TargetLabel != "label1" || result[1].TargetLabel != "label2" {
		t.Fatalf("unexpected labels: %+v, %+v", result[0].TargetLabel, result[1].TargetLabel)
	}
}

func TestUniqueRelabelingsEmpty(t *testing.T) {
	if got := UniqueRelabelings(nil); got != nil {
		t.Fatalf("UniqueRelabelings(nil) = %v, want nil", got)
	}
	if got := UniqueRelabelings([]*Relabeling{}); got != nil {
		t.Fatalf("UniqueRelabelings(empty) = %v, want nil", got)
	}
}
