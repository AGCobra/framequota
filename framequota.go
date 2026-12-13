// Package framequota maps constant-rate video frames to audio sample ranges.
// Frame and sample indexes start at zero. Sample indexes count time steps per
// channel, so the same mapping works for mono and interleaved stereo audio.
//
// At 48 kHz and 30000/1001 fps, five frames span 8008 samples per channel.
// They contain 1601, 1602, 1601, 1602 and 1602 samples respectively. To seek
// directly to frame 2, call [Mapper.Range] with 2. It returns [3203, 4804).
package framequota

import (
	"errors"
	"math/bits"
)

// ErrInvalidRate indicates a zero rate component or a zero-value [Mapper].
var ErrInvalidRate = errors.New("framequota: rate components must be positive")

// ErrOverflow indicates that a requested index or exclusive end exceeds uint64.
var ErrOverflow = errors.New("framequota: result exceeds uint64")

// Mapper holds a fixed ratio of audio samples to video frames. Its methods
// are safe for concurrent use. The zero value returns [ErrInvalidRate].
// On error all returned indexes are zero.
type Mapper struct {
	samples uint64
	frames  uint64
}

// New creates a mapping for sampleRate samples per second per channel and
// fpsNum/fpsDen frames per second. It returns [ErrInvalidRate] if any input
// is zero. The frame rate fraction need not be reduced.
func New(sampleRate, fpsNum, fpsDen uint32) (Mapper, error) {
	if sampleRate == 0 || fpsNum == 0 || fpsDen == 0 {
		return Mapper{}, ErrInvalidRate
	}
	return Mapper{
		samples: uint64(sampleRate) * uint64(fpsDen),
		frames:  uint64(fpsNum),
	}, nil
}

// Boundary returns the sample index at the start of frame n, defined by
//
//	B(n) = floor(n × sampleRate × fpsDen / fpsNum).
//
// It returns [ErrOverflow] if B(n) exceeds uint64.
func (m Mapper) Boundary(n uint64) (uint64, error) {
	if m.frames == 0 {
		return 0, ErrInvalidRate
	}
	return mulAddDiv(n, m.samples, 0, m.frames)
}

// Range returns the half-open sample interval [B(n), B(n+1)) for frame n.
// If the frame rate exceeds the sample rate some frames are empty (start == end).
// It returns [ErrOverflow] if either endpoint exceeds uint64.
func (m Mapper) Range(n uint64) (start, end uint64, err error) {
	start, err = m.Boundary(n)
	if err != nil {
		return 0, 0, err
	}
	// Add one frame's numerator before division so n+1 need not fit in uint64.
	end, err = mulAddDiv(n, m.samples, m.samples, m.frames)
	if err != nil {
		return 0, 0, err
	}
	return start, end, nil
}

// Frame returns the unique frame n with B(n) <= sample < B(n+1), skipping
// empty frames. It returns [ErrOverflow] if n exceeds uint64. The frame
// index can be representable even when its exclusive sample end is not.
func (m Mapper) Frame(sample uint64) (uint64, error) {
	if m.frames == 0 {
		return 0, ErrInvalidRate
	}
	// B(n) <= sample iff n*samples < (sample+1)*frames. Take the largest
	// such n, expanding the right side to avoid incrementing MaxUint64.
	return mulAddDiv(sample, m.frames, m.frames-1, m.samples)
}

// mulAddDiv computes floor((x*y + add) / divisor) for a positive divisor.
func mulAddDiv(x, y, add, divisor uint64) (uint64, error) {
	hi, lo := bits.Mul64(x, y)
	lo, carry := bits.Add64(lo, add, 0)
	// Even MaxUint64² + MaxUint64 fits in 128 bits.
	hi += carry
	if hi >= divisor {
		return 0, ErrOverflow
	}
	q, _ := bits.Div64(hi, lo, divisor)
	return q, nil
}
