# 🚀 Parallel Barnes–Hut N-Body Simulation

A gravitational N-body simulator built in Go that can handle tens of thousands of particles by combining the Barnes–Hut algorithm with parallel computation.

**The main idea:** Instead of calculating forces between every pair of particles (which gets really slow), we use a quadtree to group distant particles together and approximate them as single bodies. This cuts complexity from O(n²) down to O(n log n), and then we speed things up even more with Go's concurrency.

---

## How It Works

### The Barnes–Hut Algorithm

Picture this: when calculating gravitational forces on a particle, we don't need to consider every single distant particle individually. If a cluster of particles is far enough away, we can treat the whole group as one big mass at their center.

We use a **quadtree** to organize space:
- Recursively split space into four quadrants
- Each node tracks the total mass and center of mass of everything inside it
- When computing forces, we decide: is this region far enough to approximate? Or do we need to look closer?

The **opening angle θ** controls this tradeoff. Smaller θ = more accurate but slower. Larger θ = faster but less precise.

### Going Parallel

Each particle's force calculation is independent, which makes this perfect for parallelization. We use a worker pool pattern:
- Spin up goroutines that pull particles from a channel
- Each worker traverses the quadtree and calculates forces
- Results come back through another channel
- No shared mutable state means no race conditions

---

## Running It
```bash
# Basic run
go run main.go

# Custom settings
go run main.go -n 10000 -theta 0.5 -steps 100 -workers 8
```

**Parameters:**
- `-n` — number of particles
- `-theta` — opening angle (0.3 = accurate, 0.8 = fast)
- `-steps` — simulation timesteps
- `-workers` — goroutine count

---

## Performance

Here's what I've seen on an 8-core machine:

| Particles | Naive Approach | Barnes–Hut | Parallel |
|-----------|---------------|------------|----------|
| 1,000 | 0.5s | 0.05s | 0.02s |
| 10,000 | 50s | 0.7s | 0.2s |
| 100,000 | too slow | 9s | 2.5s |

The algorithm change alone gives about 10x speedup. Adding parallelization gets another 3-4x on top of that.

---

## What I Learned

**Algorithms matter more than you think.** Optimizing from O(n²) to O(n log n) had way more impact than any amount of parallelization could achieve alone.

**Quadtress are surprisingly versatile.** Once I understood how they work, I realized they're useful in all kinds of situations, from collision detections to nearest-neighbor searches.

**Go makes concurrency approachable.** Using goroutines and channels feels intuitive, and I didn't have to deal with complicated thread management or messy locks.

---

## Tech Stack

Go • Goroutines & Channels • Quadtrees • Numerical Simulation

---

## References

- [Barnes & Hut (1986) - Original Paper](https://www.nature.com/articles/324446a0)