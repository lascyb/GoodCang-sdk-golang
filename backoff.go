package goodcang

import (
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

// exponentialBackoff 指数退避，带抖动，上限 maxDuration。
func exponentialBackoff(retryCount int, maxDuration time.Duration) time.Duration {
	exponent := math.Pow(2, float64(retryCount))
	exponentDelay := time.Duration(float64(time.Second) * exponent)
	capped := exponentDelay
	if capped > maxDuration {
		capped = maxDuration
	}
	jitter := 0.5 + rand.Float64() // 0.5–1.5
	out := time.Duration(float64(capped) * jitter)
	if out > maxDuration {
		return maxDuration
	}
	return out
}

func waitRetryAfter(retryAfter string, attempts int) time.Duration {
	if retryAfter != "" {
		if seconds, err := strconv.Atoi(retryAfter); err == nil {
			return time.Duration(seconds) * time.Second
		}
		if t, err := http.ParseTime(retryAfter); err == nil {
			if wait := time.Until(t); wait > 0 {
				return wait
			}
		}
	}
	return exponentialBackoff(attempts, time.Minute)
}
