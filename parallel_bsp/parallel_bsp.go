package parallel_bsp

import (
	"proj3-redesigned/helpers"
	"proj3-redesigned/sequential"
	"sync"
)

func RunParallelBSP(config helpers.Config) {
	bodies := config.Bodies
	dt := 0.01
	theta := 0.5
	numThreads := config.ThreadCount

	if len(bodies) == 0 || numThreads <= 1 {
		sequential.RunSequential(config)
		return
	}

	bounds := helpers.ComputeBounds(bodies)
	root := helpers.NewRoot(bounds)
	for i := range bodies {
		root.Insert(&bodies[i])
	}

	barrier := helpers.NewBarrier(numThreads)
	var wg sync.WaitGroup
	wg.Add(numThreads)

	chunk := (len(bodies) + numThreads - 1) / numThreads

	for t := 0; t < numThreads; t++ {
		start := t * chunk
		end := start + chunk
		if end > len(bodies) {
			end = len(bodies)
		}
		go func(start, end int) {
			defer wg.Done()
			if start >= end {
				barrier.Wait()
				barrier.Wait()
				return
			}

			// Compute accelerations
			for i := start; i < end; i++ {
				b := &bodies[i]
				b.Acc = root.AddForce(b, theta)
			}

			barrier.Wait()

			// Integrate
			for i := start; i < end; i++ {
				b := &bodies[i]
				b.Vel = b.Vel.Add(b.Acc.Mul(dt))
				b.Pos = b.Pos.Add(b.Vel.Mul(dt))
			}

			barrier.Wait()
		}(start, end)
	}

	wg.Wait()
}
