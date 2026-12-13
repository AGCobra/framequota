package framequota_test

import (
	"fmt"
	"log"

	"github.com/AGCobra/framequota"
)

func ExampleMapper_Range() {
	m, err := framequota.New(48000, 30000, 1001)
	if err != nil {
		log.Fatal(err)
	}
	for n := uint64(0); n < 5; n++ {
		start, end, err := m.Range(n)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("frame %d [%d, %d) holds %d samples\n", n, start, end, end-start)
	}
	// Output:
	// frame 0 [0, 1601) holds 1601 samples
	// frame 1 [1601, 3203) holds 1602 samples
	// frame 2 [3203, 4804) holds 1601 samples
	// frame 3 [4804, 6406) holds 1602 samples
	// frame 4 [6406, 8008) holds 1602 samples
}

func ExampleMapper_Frame() {
	m, err := framequota.New(48000, 30000, 1001)
	if err != nil {
		log.Fatal(err)
	}
	// Seek directly to frame 30002, then check both sides of its boundary.
	start, err := m.Boundary(30002)
	if err != nil {
		log.Fatal(err)
	}
	for _, sample := range []uint64{start - 1, start} {
		frame, err := m.Frame(sample)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("sample %d belongs to frame %d\n", sample, frame)
	}
	// Output:
	// sample 48051202 belongs to frame 30001
	// sample 48051203 belongs to frame 30002
}
