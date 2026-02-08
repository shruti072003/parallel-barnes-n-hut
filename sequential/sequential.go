package sequential

import (
	"fmt"
	"os"
	"proj3-redesigned/helpers"
	"time"
)

func RunSequential(config helpers.Config) {
	bodies := config.Bodies
	nParticles := len(bodies)
	nIters := config.TimeSteps
	dt := 0.01
	theta := 0.5

	file, err := os.Create("particles_sequential.dat")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	fmt.Fprintf(file, "%d %d %d\n", nParticles, nIters, 0)

	startTime := time.Now()

	for iter := 1; iter <= nIters; iter++ {
		// Build quadtree
		bounds := helpers.ComputeBounds(bodies)
		root := helpers.NewRoot(bounds)
		for i := range bodies {
			root.Insert(&bodies[i])
		}

		// Compute forces
		for i := range bodies {
			b := &bodies[i]
			b.Acc = root.AddForce(b, theta)
		}

		// Integrate positions
		for i := range bodies {
			b := &bodies[i]
			b.Vel = b.Vel.Add(b.Acc.Mul(dt))
			b.Pos = b.Pos.Add(b.Vel.Mul(dt))
		}

		for _, b := range bodies {
			fmt.Fprintf(file, "%f %f %f\n", b.Pos.X, b.Pos.Y, 0.0)
		}
	}

	elapsed := time.Since(startTime).Seconds()
	fmt.Printf("Sequential: Completed %d iterations for %d particles in %.3f seconds\n", nIters, nParticles, elapsed)
}
