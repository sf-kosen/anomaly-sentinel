package model

type Example struct {
	Name     string
	Features []float32
	Label    float32
}

type Metrics struct {
	Total              int
	SpamTotal          int
	NormalTotal        int
	SpamQuarantine     int
	NormalQuarantine   int
	SpamRestrict       int
	NormalRestrict     int
	NormalReview       int
	AverageSpamScore   float32
	AverageNormalScore float32
}

func Evaluate(m TinyModel, examples []Example, reviewThreshold, quarantineThreshold, restrictThreshold float32) Metrics {
	return EvaluateFunc(m.Predict, examples, reviewThreshold, quarantineThreshold, restrictThreshold)
}

func EvaluateFunc(predict func([]float32) float32, examples []Example, reviewThreshold, quarantineThreshold, restrictThreshold float32) Metrics {
	var metrics Metrics
	var spamScoreSum float32
	var normalScoreSum float32
	for _, example := range examples {
		score := predict(example.Features)
		metrics.Total++
		if example.Label >= 0.5 {
			metrics.SpamTotal++
			spamScoreSum += score
			if score >= quarantineThreshold {
				metrics.SpamQuarantine++
			}
			if score >= restrictThreshold {
				metrics.SpamRestrict++
			}
			continue
		}

		metrics.NormalTotal++
		normalScoreSum += score
		if score >= reviewThreshold {
			metrics.NormalReview++
		}
		if score >= quarantineThreshold {
			metrics.NormalQuarantine++
		}
		if score >= restrictThreshold {
			metrics.NormalRestrict++
		}
	}
	if metrics.SpamTotal > 0 {
		metrics.AverageSpamScore = spamScoreSum / float32(metrics.SpamTotal)
	}
	if metrics.NormalTotal > 0 {
		metrics.AverageNormalScore = normalScoreSum / float32(metrics.NormalTotal)
	}
	return metrics
}

func (m Metrics) SpamQuarantineRate() float32 {
	if m.SpamTotal == 0 {
		return 0
	}
	return float32(m.SpamQuarantine) / float32(m.SpamTotal)
}

func (m Metrics) QuarantineAccuracy() float32 {
	if m.Total == 0 {
		return 0
	}
	trueNegatives := m.NormalTotal - m.NormalQuarantine
	return float32(m.SpamQuarantine+trueNegatives) / float32(m.Total)
}

func (m Metrics) QuarantinePrecision() float32 {
	totalQuarantine := m.SpamQuarantine + m.NormalQuarantine
	if totalQuarantine == 0 {
		return 0
	}
	return float32(m.SpamQuarantine) / float32(totalQuarantine)
}

func (m Metrics) NormalReviewFalsePositiveRate() float32 {
	if m.NormalTotal == 0 {
		return 0
	}
	return float32(m.NormalReview) / float32(m.NormalTotal)
}

func (m Metrics) NormalQuarantineFalsePositiveRate() float32 {
	if m.NormalTotal == 0 {
		return 0
	}
	return float32(m.NormalQuarantine) / float32(m.NormalTotal)
}

func (m Metrics) NormalRestrictFalsePositiveRate() float32 {
	if m.NormalTotal == 0 {
		return 0
	}
	return float32(m.NormalRestrict) / float32(m.NormalTotal)
}
