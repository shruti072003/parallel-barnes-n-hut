package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"proj3-redesigned/helpers"
	"proj3-redesigned/parallel_bsp"
	"proj3-redesigned/parallel_ws"
	"proj3-redesigned/sequential"
)

const usage = "Usage: main mode input.csv output.csv [timesteps] [threads]\n" +
	"mode = (s) sequential, (bsp) parallel BSP, (ws) work-stealing\n" +
	"input.csv  = input CSV file containing particle data (x,y,vx,vy,mass)\n" +
	"output.csv = output CSV file (optional, use _ to skip)\n" +
	"timesteps  = number of iterations (default 100)\n" +
	"threads    = number of threads for parallel modes (default 4)\n"

func main() {
	args := os.Args[1:]

	if len(args) < 3 {
		fmt.Print(usage)
		os.Exit(1)
	}

	mode := args[0]
	inPath := args[1]
	outPath := args[2]

	// Default values
	timeSteps := 100
	if len(args) > 3 {
		if t, err := strconv.Atoi(args[3]); err == nil {
			timeSteps = t
		}
	}

	threadCount := 4
	if (mode == "bsp" || mode == "ws") && len(args) > 4 {
		if th, err := strconv.Atoi(args[4]); err == nil {
			threadCount = th
		}
	}

	// Load input CSV
	bodies, err := helpers.LoadBodiesCSV(inPath)
	if err != nil {
		fmt.Printf("Failed to load input CSV: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d bodies from %s\n", len(bodies), inPath)
	start := time.Now()

	config := helpers.Config{
		Bodies:      bodies,
		TimeSteps:   timeSteps,
		ThreadCount: threadCount,
	}

	switch mode {
	case "s":
		sequential.RunSequential(config)
	case "bsp":
		parallel_bsp.RunParallelBSP(config)
	case "ws":
		parallel_ws.RunParallelWorkStealing(config)
	default:
		fmt.Print(usage)
		os.Exit(1)
	}

	elapsed := time.Since(start)
	fmt.Printf("Mode=%s Steps=%d Time=%v\n", mode, timeSteps, elapsed)

	// Save output
	if outPath != "" && outPath != "_" {
		if err := helpers.SaveBodiesCSV(outPath, config.Bodies); err != nil {
			fmt.Printf("Failed to save output CSV: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Saved output to %s\n", outPath)
	}
}
