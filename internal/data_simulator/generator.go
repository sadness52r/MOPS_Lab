package datasimulator

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func generate(iot_id uint64, delay time.Duration) {
	for {
		fmt.Printf("Thing %d sent value %d\n", iot_id, rand.IntN(100))
		time.Sleep(delay)
	}
}

func Process(cfg Config) {
	var wg sync.WaitGroup
	for iot_id := range cfg.IoTCount {
		wg.Go(func() {
			generate(iot_id, cfg.Delay)
		},
		)
	}
	wg.Wait()
}
