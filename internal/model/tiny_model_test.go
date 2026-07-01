package model_test

import (
	"testing"

	"anomaly-sentinel/internal/model"
	"anomaly-sentinel/internal/testdata"
)

func TestSeededTinyModelSeparatesSyntheticSpam(t *testing.T) {
	examples := testdata.SyntheticExamples()
	tiny := model.SeededTinyModel()
	tiny.TrainBatch(examples, 18, 0.03)

	metrics := model.Evaluate(tiny, examples, 0.60, 0.82, 0.96)
	if metrics.SpamQuarantineRate() < 0.90 {
		t.Fatalf("spam quarantine rate = %.3f, want >= 0.90; metrics=%#v", metrics.SpamQuarantineRate(), metrics)
	}
	if metrics.NormalQuarantineFalsePositiveRate() > 0.03 {
		t.Fatalf("normal quarantine FP = %.3f, want <= 0.03; metrics=%#v", metrics.NormalQuarantineFalsePositiveRate(), metrics)
	}
	if metrics.NormalRestrictFalsePositiveRate() > 0.005 {
		t.Fatalf("normal restrict FP = %.3f, want <= 0.005; metrics=%#v", metrics.NormalRestrictFalsePositiveRate(), metrics)
	}
}
