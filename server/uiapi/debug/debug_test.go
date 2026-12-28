package debug

import (
	"math"
	"testing"
	"time"
)

func TestTimeoutOverflowClamps(t *testing.T) {
	cfg := Config{TimeoutMS: math.MaxInt}
	if got := cfg.Timeout(); got <= 0 {
		t.Fatalf("config timeout overflowed: %v", got)
	}
	req := &Request{TimeoutMS: math.MaxInt}
	if got := req.Timeout(cfg); got <= 0 || got > cfg.Timeout() {
		t.Fatalf("request timeout overflowed: %v", got)
	}
	if got := (&Request{TimeoutMS: math.MaxInt}).Timeout(Config{}); got != DefaultTimeout {
		t.Fatalf("huge request timeout = %v, want default", got)
	}
	if got := (&Request{TimeoutMS: 250}).Timeout(Config{TimeoutMS: 1000}); got != 250*time.Millisecond {
		t.Fatalf("small request timeout = %v", got)
	}
}
