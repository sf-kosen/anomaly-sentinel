package model

import "math"

type TinyModel struct {
	Weights []float32
	Bias    float32
	Version int
}

func NewTinyModel(featureCount int) TinyModel {
	return TinyModel{
		Weights: make([]float32, featureCount),
		Bias:    -2.2,
		Version: 1,
	}
}

func SeededTinyModel() TinyModel {
	weights := []float32{
		0.35,  // has_image
		0.25,  // has_file
		0.45,  // has_url
		0.85,  // has_invite
		1.25,  // has_everyone
		0.75,  // mention_count
		0.55,  // url_count
		0.05,  // text_length_log
		0.45,  // channel_novelty
		0.75,  // domain_novelty
		0.30,  // media_novelty
		0.05,  // hour_novelty
		1.10,  // unique_channels_5m
		1.60,  // same_content_channels_5m
		0.80,  // message_rate_deviation
		1.25,  // content_seen_10m
		1.55,  // content_users_10m
		1.45,  // content_channels_10m
		1.20,  // domain_seen_10m
		1.45,  // domain_users_10m
		1.35,  // domain_channels_10m
		0.55,  // member_age_inv
		1.00,  // guild_pressure
		-1.10, // trust_score
	}
	return TinyModel{
		Weights: weights,
		Bias:    -4.0,
		Version: 1,
	}
}

func (m TinyModel) Predict(x []float32) float32 {
	z := m.Bias
	limit := minInt(len(x), len(m.Weights))
	for i := 0; i < limit; i++ {
		z += m.Weights[i] * x[i]
	}
	return sigmoid(z)
}

func (m *TinyModel) Train(x []float32, label float32, lr float32) {
	p := m.Predict(x)
	err := p - label
	limit := minInt(len(x), len(m.Weights))
	for i := 0; i < limit; i++ {
		m.Weights[i] = clampWeight(m.Weights[i] - lr*err*x[i])
	}
	m.Bias = clampWeight(m.Bias - lr*err)
	m.Version++
}

func (m *TinyModel) TrainBatch(examples []Example, epochs int, lr float32) {
	for epoch := 0; epoch < epochs; epoch++ {
		for _, example := range examples {
			m.Train(example.Features, example.Label, lr)
		}
	}
}

func sigmoid(z float32) float32 {
	if z >= 0 {
		return 1 / (1 + float32(math.Exp(float64(-z))))
	}
	exp := float32(math.Exp(float64(z)))
	return exp / (1 + exp)
}

func clampWeight(value float32) float32 {
	if value < -8 {
		return -8
	}
	if value > 8 {
		return 8
	}
	return value
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
