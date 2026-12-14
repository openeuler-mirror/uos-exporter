package metrics

import "testing"

func TestUniqueRelabelings(t *testing.T) {
	input := []*Relabeling{
		NewRelabeling(&RelabelConfig{TargetLabel: "label1", SourceValue: "v1"}),
		NewRelabeling(&RelabelConfig{TargetLabel: "label1", SourceValue: "v2"}),
		NewRelabeling(&RelabelConfig{TargetLabel: "label2", SourceValue: "v3"}),
	}
	result := UniqueRelabelings(input)
}
