package jobs

import (
	"errors"
	"math"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"github.com/amirali4602/ACDownloader/internal/downloader"
	"github.com/amirali4602/ACDownloader/internal/media"
)

type RetryPolicy struct {
	MaxAttempts    int
	BaseDelay      time.Duration
	MaxDelay       time.Duration
	JitterFraction float64
	Random         func() float64
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 3, BaseDelay: time.Second, MaxDelay: 30 * time.Second,
		JitterFraction: 0.2, Random: rand.Float64,
	}
}

func IsTransient(err error) bool {
	return errors.Is(err, downloader.ErrTransient) || errors.Is(err, media.ErrProcessTimeout)
}

func (p RetryPolicy) NextDelay(attempt int, err error, retryAfter string, now time.Time) (time.Duration, bool) {
	if attempt < 1 || attempt >= p.MaxAttempts || !IsTransient(err) ||
		p.BaseDelay <= 0 || p.MaxDelay < p.BaseDelay || p.JitterFraction < 0 || p.JitterFraction > 1 {
		return 0, false
	}
	delay := p.BaseDelay
	for range min(attempt-1, 30) {
		if delay >= p.MaxDelay/2 {
			delay = p.MaxDelay
			break
		}
		delay *= 2
	}
	delay = min(delay, p.MaxDelay)
	random := 0.5
	if p.Random != nil {
		random = p.Random()
	}
	if math.IsNaN(random) {
		random = 0.5
	}
	random = max(random, 0)
	random = min(random, 1)
	factor := 1 + (random*2-1)*p.JitterFraction
	delay = time.Duration(float64(delay) * factor)
	delay = max(delay, 0)
	delay = min(delay, p.MaxDelay)
	// Retry-After is a server-requested minimum; never jitter below it.
	if parsed, ok := ParseRetryAfter(retryAfter, now); ok && parsed > delay {
		delay = parsed
	}
	return delay, true
}

func ParseRetryAfter(value string, now time.Time) (time.Duration, bool) {
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		if seconds < 0 {
			return 0, false
		}
		const maxSeconds = (1<<63 - 1) / int64(time.Second)
		if seconds > maxSeconds {
			return time.Duration(1<<63 - 1), true
		}
		return time.Duration(seconds) * time.Second, true
	}
	when, err := http.ParseTime(value)
	if err != nil {
		return 0, false
	}
	delay := when.Sub(now)
	delay = max(delay, 0)
	return delay, true
}
