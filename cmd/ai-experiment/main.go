package main

import (
	"fmt"
	"sort"

	"anomaly-sentinel/internal/features"
	"anomaly-sentinel/internal/model"
	"anomaly-sentinel/internal/testdata"
)

const (
	reviewThreshold     float32 = 0.60
	quarantineThreshold float32 = 0.82
	restrictThreshold   float32 = 0.96
)

func main() {
	base := testdata.SyntheticExamples()
	train := testdata.PerturbedSyntheticExamples(3, 0.05, 11)
	holdout := testdata.PerturbedSyntheticExamples(2, 0.12, 29)
	noisyTrain := testdata.WithLabelNoise(train, 0.08, 41)
	ambiguous := testdata.AmbiguousExamples()
	normalStress := testdata.NormalStressExamples()
	normalStressHoldout := testdata.PerturbedExamples(normalStress, 3, 0.10, 71)

	seeded := model.SeededTinyModel()
	seededBase := model.Evaluate(seeded, base, reviewThreshold, quarantineThreshold, restrictThreshold)
	seededHoldout := model.Evaluate(seeded, holdout, reviewThreshold, quarantineThreshold, restrictThreshold)

	trained := model.SeededTinyModel()
	trained.TrainBatch(train, 18, 0.03)
	trainedBase := model.Evaluate(trained, base, reviewThreshold, quarantineThreshold, restrictThreshold)
	trainedHoldout := model.Evaluate(trained, holdout, reviewThreshold, quarantineThreshold, restrictThreshold)
	trainedAmbiguous := model.Evaluate(trained, ambiguous, reviewThreshold, quarantineThreshold, restrictThreshold)
	trainedNormalStress := model.Evaluate(trained, normalStressHoldout, reviewThreshold, quarantineThreshold, restrictThreshold)

	noisy := model.SeededTinyModel()
	noisy.TrainBatch(noisyTrain, 18, 0.03)
	noisyHoldout := model.Evaluate(noisy, holdout, reviewThreshold, quarantineThreshold, restrictThreshold)
	noisyAmbiguous := model.Evaluate(noisy, ambiguous, reviewThreshold, quarantineThreshold, restrictThreshold)
	noisyNormalStress := model.Evaluate(noisy, normalStressHoldout, reviewThreshold, quarantineThreshold, restrictThreshold)
	ruleHoldout := model.EvaluateFunc(ruleBaselineScore, holdout, reviewThreshold, quarantineThreshold, restrictThreshold)
	ruleAmbiguous := model.EvaluateFunc(ruleBaselineScore, ambiguous, reviewThreshold, quarantineThreshold, restrictThreshold)
	ruleNormalStress := model.EvaluateFunc(ruleBaselineScore, normalStressHoldout, reviewThreshold, quarantineThreshold, restrictThreshold)

	fmt.Println("Anomaly Sentinel Tiny AI experiment")
	fmt.Println()
	printMetrics("seeded / base", seededBase)
	printMetrics("seeded / perturbed holdout", seededHoldout)
	printMetrics("trained / base", trainedBase)
	printMetrics("trained / perturbed holdout", trainedHoldout)
	printMetrics("trained / ambiguous cases", trainedAmbiguous)
	printMetrics("trained / normal stress holdout", trainedNormalStress)
	printMetrics("trained with 8% label noise / perturbed holdout", noisyHoldout)
	printMetrics("trained with 8% label noise / ambiguous cases", noisyAmbiguous)
	printMetrics("trained with 8% label noise / normal stress holdout", noisyNormalStress)
	printMetrics("rule baseline / perturbed holdout", ruleHoldout)
	printMetrics("rule baseline / ambiguous cases", ruleAmbiguous)
	printMetrics("rule baseline / normal stress holdout", ruleNormalStress)

	fmt.Println()
	fmt.Println("Epoch sweep")
	printEpochSweep(train, holdout, ambiguous, normalStressHoldout, noisyTrain)

	fmt.Println()
	fmt.Println("Threshold sweep on perturbed holdout")
	printSweep(trained, holdout)

	fmt.Println()
	fmt.Println("Ambiguous case scores")
	printScenarioScores(trained, ambiguous)

	fmt.Println()
	fmt.Println("Highest normal stress scores")
	printTopNormalScores(trained, normalStressHoldout, 12)
}

func printEpochSweep(train, holdout, ambiguous, normalStress, noisyTrain []model.Example) {
	epochs := []int{0, 3, 10, 18, 40, 80, 160, 320}
	fmt.Println("  clean training:")
	fmt.Println("    epoch | holdout hit | holdout FP | stress review FP | stress quarantine FP | ambiguous hit")
	for _, epoch := range epochs {
		tiny := model.SeededTinyModel()
		tiny.TrainBatch(train, epoch, 0.03)
		holdoutMetrics := model.Evaluate(tiny, holdout, reviewThreshold, quarantineThreshold, restrictThreshold)
		ambiguousMetrics := model.Evaluate(tiny, ambiguous, reviewThreshold, quarantineThreshold, restrictThreshold)
		stressMetrics := model.Evaluate(tiny, normalStress, reviewThreshold, quarantineThreshold, restrictThreshold)
		fmt.Printf("    %5d | %10.1f%% | %9.1f%% | %16.1f%% | %20.1f%% | %13.1f%%\n",
			epoch,
			holdoutMetrics.SpamQuarantineRate()*100,
			holdoutMetrics.NormalQuarantineFalsePositiveRate()*100,
			stressMetrics.NormalReviewFalsePositiveRate()*100,
			stressMetrics.NormalQuarantineFalsePositiveRate()*100,
			ambiguousMetrics.SpamQuarantineRate()*100,
		)
	}

	fmt.Println("  noisy training, 8% flipped labels:")
	fmt.Println("    epoch | holdout hit | holdout FP | stress review FP | stress quarantine FP | ambiguous hit")
	for _, epoch := range epochs {
		tiny := model.SeededTinyModel()
		tiny.TrainBatch(noisyTrain, epoch, 0.03)
		holdoutMetrics := model.Evaluate(tiny, holdout, reviewThreshold, quarantineThreshold, restrictThreshold)
		ambiguousMetrics := model.Evaluate(tiny, ambiguous, reviewThreshold, quarantineThreshold, restrictThreshold)
		stressMetrics := model.Evaluate(tiny, normalStress, reviewThreshold, quarantineThreshold, restrictThreshold)
		fmt.Printf("    %5d | %10.1f%% | %9.1f%% | %16.1f%% | %20.1f%% | %13.1f%%\n",
			epoch,
			holdoutMetrics.SpamQuarantineRate()*100,
			holdoutMetrics.NormalQuarantineFalsePositiveRate()*100,
			stressMetrics.NormalReviewFalsePositiveRate()*100,
			stressMetrics.NormalQuarantineFalsePositiveRate()*100,
			ambiguousMetrics.SpamQuarantineRate()*100,
		)
	}
}

func ruleBaselineScore(x []float32) float32 {
	v := namedFeatureValues(x)
	score := float32(0.05)
	if v["has_everyone"] >= 1 {
		score += 0.35
	}
	if v["mention_count"] >= 0.7 {
		score += 0.20
	}
	if v["same_content_channels_5m"] >= 0.55 && v["unique_channels_5m"] >= 0.55 {
		score += 0.35
	}
	if v["content_users_10m"] >= 0.34 && v["content_channels_10m"] >= 0.34 {
		score += 0.35
	}
	if v["domain_users_10m"] >= 0.34 && v["domain_channels_10m"] >= 0.34 {
		score += 0.35
	}
	if v["domain_novelty"] >= 0.68 && v["message_rate_deviation"] >= 0.45 {
		score += 0.25
	}
	if v["channel_novelty"] >= 0.65 && (v["has_url"] >= 1 || v["has_image"] >= 1) {
		score += 0.18
	}
	if v["trust_score"] >= 0.8 {
		score -= 0.18
	}
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func namedFeatureValues(x []float32) map[string]float32 {
	values := make(map[string]float32, len(features.FeatureNames))
	for i, name := range features.FeatureNames {
		if i < len(x) {
			values[name] = x[i]
		}
	}
	return values
}

func printMetrics(label string, metrics model.Metrics) {
	fmt.Printf("%s:\n", label)
	fmt.Printf("  spam quarantine rate: %.1f%% (%d/%d)\n",
		metrics.SpamQuarantineRate()*100,
		metrics.SpamQuarantine,
		metrics.SpamTotal,
	)
	fmt.Printf("  normal review false positive: %.1f%% (%d/%d)\n",
		metrics.NormalReviewFalsePositiveRate()*100,
		metrics.NormalReview,
		metrics.NormalTotal,
	)
	fmt.Printf("  normal quarantine false positive: %.1f%% (%d/%d)\n",
		metrics.NormalQuarantineFalsePositiveRate()*100,
		metrics.NormalQuarantine,
		metrics.NormalTotal,
	)
	fmt.Printf("  normal restrict false positive: %.1f%% (%d/%d)\n",
		metrics.NormalRestrictFalsePositiveRate()*100,
		metrics.NormalRestrict,
		metrics.NormalTotal,
	)
	fmt.Printf("  quarantine accuracy: %.1f%%\n", metrics.QuarantineAccuracy()*100)
	fmt.Printf("  quarantine precision: %.1f%%\n", metrics.QuarantinePrecision()*100)
	fmt.Printf("  avg spam score: %.3f\n", metrics.AverageSpamScore)
	fmt.Printf("  avg normal score: %.3f\n", metrics.AverageNormalScore)
	fmt.Println()
}

func printSweep(tiny model.TinyModel, examples []model.Example) {
	thresholds := []float32{0.50, 0.60, 0.70, 0.82, 0.90, 0.96}
	for _, threshold := range thresholds {
		metrics := model.Evaluate(tiny, examples, threshold, threshold, threshold)
		fmt.Printf("  threshold %.2f: spam hit %.1f%%, normal FP %.1f%%\n",
			threshold,
			metrics.SpamQuarantineRate()*100,
			metrics.NormalQuarantineFalsePositiveRate()*100,
		)
	}
}

func printScenarioScores(tiny model.TinyModel, examples []model.Example) {
	scenarios := representativeExamples(examples)
	for _, example := range scenarios {
		score := tiny.Predict(example.Features)
		fmt.Printf("- %-32s label=%.0f score=%.3f reasons=", example.Name, example.Label, score)
		reasons := model.Explain(tiny, example.Features, 3)
		for i, reason := range reasons {
			if i > 0 {
				fmt.Print(" / ")
			}
			fmt.Print(reason.Name)
		}
		fmt.Println()
	}
}

func printTopNormalScores(tiny model.TinyModel, examples []model.Example, limit int) {
	type scored struct {
		example model.Example
		score   float32
	}
	items := make([]scored, 0, len(examples))
	for _, example := range examples {
		items = append(items, scored{example: example, score: tiny.Predict(example.Features)})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].score > items[j].score
	})
	if limit > len(items) {
		limit = len(items)
	}
	for i := 0; i < limit; i++ {
		item := items[i]
		action := "allow"
		if item.score >= restrictThreshold {
			action = "restrict-score"
		} else if item.score >= quarantineThreshold {
			action = "quarantine-score"
		} else if item.score >= reviewThreshold {
			action = "review-score"
		}
		fmt.Printf("- %-38s score=%.3f action=%s reasons=", item.example.Name, item.score, action)
		reasons := model.Explain(tiny, item.example.Features, 3)
		for j, reason := range reasons {
			if j > 0 {
				fmt.Print(" / ")
			}
			fmt.Print(reason.Name)
		}
		fmt.Println()
	}
}

func representativeExamples(examples []model.Example) []model.Example {
	seen := map[string]model.Example{}
	for _, example := range examples {
		if _, ok := seen[example.Name]; !ok {
			seen[example.Name] = example
		}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]model.Example, 0, len(names))
	for _, name := range names {
		result = append(result, seen[name])
	}
	return result
}
