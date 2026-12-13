# framequota

Use `framequota` to find the audio samples for any constant-rate video frame,
or the frame that owns a particular sample. The mapper has no cursor, so
workers can process frames in any order. It requires Go 1.25 or later and
uses only the standard library.

## Seek to a frame

```go
import "github.com/AGCobra/framequota"

func samplesForFrame(n uint64) (start, end uint64, err error) {
    m, err := framequota.New(48000, 30000, 1001)
    if err != nil {
        return 0, 0, err
    }
    return m.Range(n)
}
```

Frame 30002 owns samples `[48051203, 48052804)`. Calling `m.Frame(48051202)`
returns 30001, while `m.Frame(48051203)` returns 30002. Indexes start at zero
and count samples per channel. For interleaved stereo, slice the corresponding
buffer with `pcm[2*start:2*end]` after checking the buffer length.

## Rounding and limits

For a sample rate in Hz and a frame rate of `fpsNum/fpsDen`, the boundary is

```text
B(n) = floor(n × sampleRate × fpsDen / fpsNum)
```

Adjacent frames share their boundary. At the rates above the first five
sample counts are 1601, 1602, 1601, 1602 and 1602. Rounding each duration to
1602 would already put the next frame two samples late. If the video rate
exceeds the audio rate, some ranges are empty and `Frame` skips them.

All three rate components are positive `uint32` values. A zero component
or a zero-value mapper returns `ErrInvalidRate`. Indexes are `uint64`.
The calculation uses 128-bit integer intermediates. If an output exceeds
`uint64`, the method returns `ErrOverflow` with zero indexes. Use
`m.Boundary(n)` if you only need the start, since a range can overflow
at its exclusive end.

Run `go test ./...` for the examples and tests, including the `math/big`
reference cases. Run `go test -fuzz=FuzzMapper -fuzztime=10s` to try more
rates and indexes.
