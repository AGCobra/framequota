package framequota_test

import (
	"math"
	"math/big"
	"testing"

	"github.com/AGCobra/framequota"
)

func newMapper(t *testing.T, rate, num, den uint32) framequota.Mapper {
	t.Helper()
	m, err := framequota.New(rate, num, den)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRates(t *testing.T) {
	for _, tc := range []struct {
		name           string
		rate, num, den uint32
		counts         []uint64
	}{
		{"30000/1001", 48000, 30000, 1001, []uint64{1601, 1602, 1601, 1602, 1602}},
		{"60000/1001", 48000, 60000, 1001, []uint64{800, 801, 801, 801, 801}},
		{"exact", 48000, 24, 1, []uint64{2000, 2000, 2000}},
		{"unreduced", 44100, 50, 2, []uint64{1764, 1764, 1764}},
		{"empty", 2, 5, 1, []uint64{0, 0, 1, 0, 1, 0, 0, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMapper(t, tc.rate, tc.num, tc.den)
			var offset uint64
			for i, count := range tc.counts {
				n := uint64(i)
				start, end, err := m.Range(n)
				if err != nil || start != offset || end != offset+count {
					t.Fatalf("Range(%d) = (%d, %d, %v), want [%d, %d)", n, start, end, err, offset, offset+count)
				}
				if b, err := m.Boundary(n); err != nil || b != offset {
					t.Fatalf("Boundary(%d) = (%d, %v), want %d", n, b, err, offset)
				}
				for s := start; s < end; s++ {
					if got, err := m.Frame(s); err != nil || got != n {
						t.Fatalf("Frame(%d) = (%d, %v), want %d", s, got, err, n)
					}
				}
				offset = end
			}
		})
	}
}

func TestZero(t *testing.T) {
	var zero framequota.Mapper
	for _, r := range [][3]uint32{{0, 1, 1}, {1, 0, 1}, {1, 1, 0}, {0, 0, 0}} {
		if m, err := framequota.New(r[0], r[1], r[2]); err != framequota.ErrInvalidRate || m != zero {
			t.Errorf("New%v = (%v, %v), want zero mapper and ErrInvalidRate", r, m, err)
		}
	}
	if got, err := zero.Boundary(0); got != 0 || err != framequota.ErrInvalidRate {
		t.Errorf("zero mapper Boundary = (%d, %v)", got, err)
	}
	if start, end, err := zero.Range(1); start != 0 || end != 0 || err != framequota.ErrInvalidRate {
		t.Errorf("zero mapper Range = (%d, %d, %v)", start, end, err)
	}
	if got, err := zero.Frame(math.MaxUint64); got != 0 || err != framequota.ErrInvalidRate {
		t.Errorf("zero mapper Frame = (%d, %v)", got, err)
	}
}

func TestLastFrame(t *testing.T) {
	const max = uint64(math.MaxUint64)
	m := newMapper(t, 1, 1, 1)
	if b, err := m.Boundary(max); err != nil || b != max {
		t.Fatalf("last boundary = (%d, %v)", b, err)
	}
	if n, err := m.Frame(max); err != nil || n != max {
		t.Fatalf("last sample owner = (%d, %v)", n, err)
	}
	if a, b, err := m.Range(max); err != framequota.ErrOverflow || a != 0 || b != 0 {
		t.Fatalf("end overflow = (%d, %d, %v)", a, b, err)
	}

	// The last possible frame index can still have representable endpoints.
	m = newMapper(t, 1, 2, 1)
	if a, b, err := m.Range(max); err != nil || a != max/2 || b != max/2+1 {
		t.Fatalf("last interval = (%d, %d, %v)", a, b, err)
	}
	if n, err := m.Frame(max / 2); err != nil || n != max {
		t.Fatalf("last representable owner = (%d, %v)", n, err)
	}
	if n, err := m.Frame(max/2 + 1); err != framequota.ErrOverflow || n != 0 {
		t.Fatalf("owner overflow = (%d, %v)", n, err)
	}
}

func FuzzMapper(f *testing.F) {
	const max = math.MaxUint32
	for _, r := range [][3]uint32{
		{48000, 30000, 1001}, {48000, 60000, 1001}, {44100, 24, 1},
		{1, 1, 1}, {1, 2, 1}, {1, max, 1}, {max, 1, max}, {max, max, max},
		{max, 3, 1}, {max - 1, max, 1}, {1, max - 1, max},
	} {
		for _, index := range []uint64{
			0, 1, 2, 30002, 48051202, 48051203, max, max + 2,
			1<<53 + 1, math.MaxUint64 / 3, 1 << 63, math.MaxUint64 - 1, math.MaxUint64,
		} {
			f.Add(r[0], r[1], r[2], index)
		}
	}
	f.Fuzz(func(t *testing.T, rate, num, den uint32, index uint64) {
		if rate == 0 || num == 0 || den == 0 {
			t.Skip()
		}
		m := newMapper(t, rate, num, den)
		bigIndex := new(big.Int).SetUint64(index)
		one := big.NewInt(1)
		// Evaluate the definition with arbitrary precision, including B(2^64).
		boundary := func(n *big.Int) *big.Int {
			x := new(big.Int).Mul(n, big.NewInt(int64(rate)))
			x.Mul(x, big.NewInt(int64(den)))
			return x.Div(x, big.NewInt(int64(num)))
		}
		left := boundary(bigIndex)
		right := boundary(new(big.Int).Add(bigIndex, one))
		wantIndex := func(x *big.Int) (uint64, error) {
			if !x.IsUint64() {
				return 0, framequota.ErrOverflow
			}
			return x.Uint64(), nil
		}
		start, startErr := wantIndex(left)
		if b, err := m.Boundary(index); b != start || err != startErr {
			t.Fatalf("Boundary(%d) = (%d, %v), exact value %s", index, b, err, left)
		}
		end, endErr := wantIndex(right)
		if endErr != nil {
			start = 0 // Range fails as a unit. Monotonicity guarantees end >= start.
		}
		if a, b, err := m.Range(index); a != start || b != end || err != endErr {
			t.Fatalf("Range(%d) = (%d, %d, %v), exact interval [%s, %s)", index, a, b, err, left, right)
		}

		// Treat the same index as a sample. Verify ownership only via the
		// defining interval, independently of the implementation's inverse.
		frame, err := m.Frame(index)
		if bigIndex.Cmp(boundary(new(big.Int).Lsh(one, 64))) >= 0 {
			if frame != 0 || err != framequota.ErrOverflow {
				t.Fatalf("Frame(%d) = (%d, %v), want overflow", index, frame, err)
			}
			return
		}
		n := new(big.Int).SetUint64(frame)
		left = boundary(n)
		right = boundary(new(big.Int).Add(n, one))
		if err != nil || bigIndex.Cmp(left) < 0 || bigIndex.Cmp(right) >= 0 {
			t.Fatalf("Frame(%d) = (%d, %v), frame owns [%s, %s)", index, frame, err, left, right)
		}
	})
}
