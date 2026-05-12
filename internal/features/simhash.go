package features

import (
	"hash/fnv"
	"strings"
)

func SimHash(normalized string) uint64 {
	tokens := strings.Fields(normalized)
	if len(tokens) == 0 {
		return 0
	}

	var vector [64]int
	for _, token := range tokens {
		hash := hashToken(token)
		for i := 0; i < 64; i++ {
			if hash&(uint64(1)<<i) != 0 {
				vector[i]++
			} else {
				vector[i]--
			}
		}
	}

	var result uint64
	for i, value := range vector {
		if value > 0 {
			result |= uint64(1) << i
		}
	}
	return result
}

func hashToken(token string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(token))
	return h.Sum64()
}
