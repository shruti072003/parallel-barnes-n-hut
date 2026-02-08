package parallel_ws

import (
	"proj3-redesigned/helpers"
	"proj3-redesigned/sequential"
	"runtime"
	"sync"
	"sync/atomic"
)

type Task struct {
	Start, End int
}

type wsDeque struct {
	bottom int64
	top    int64
	mask   int64
	data   []*Task
}

func newWSDeque(size int) *wsDeque {
	n := 1
	for n < size {
		n <<= 1
	}

	return &wsDeque{
		bottom: 0,
		top:    0,
		mask:   int64(n - 1),
		data:   make([]*Task, n),
	}
}

func (d *wsDeque) PushBottom(task *Task) {
	b := atomic.LoadInt64(&d.bottom)
	d.data[b&d.mask] = task
	atomic.StoreInt64(&d.bottom, b+1)
}

func (d *wsDeque) PopBottom() *Task {
	b := atomic.AddInt64(&d.bottom, -1) - 1
	t := atomic.LoadInt64(&d.top)

	if t > b {
		// empty
		atomic.StoreInt64(&d.bottom, t)
		return nil
	}

	task := d.data[b&d.mask]
	if t != b {
		return task // still >1 item
	}

	if atomic.CompareAndSwapInt64(&d.top, t, t+1) {
		// success
		return task
	}

	// stolen
	atomic.StoreInt64(&d.bottom, t+1)
	return nil
}

func (d *wsDeque) Steal() *Task {
	for {
		t := atomic.LoadInt64(&d.top)
		b := atomic.LoadInt64(&d.bottom)

		if t >= b {
			return nil
		}

		task := d.data[t&d.mask]
		if atomic.CompareAndSwapInt64(&d.top, t, t+1) {
			return task
		}

		runtime.Gosched() // retry
	}
}

func RunParallelWorkStealing(config helpers.Config) {
	bodies := config.Bodies
	// nParticles := len(bodies)
	// nIters := config.TimeSteps
	dt := 0.01
	theta := 0.5
	numWorkers := config.ThreadCount
	grain := 16

	if len(bodies) == 0 || numWorkers <= 1 {
		sequential.RunSequential(config)
		return
	}

	bounds := helpers.ComputeBounds(bodies)
	root := helpers.NewRoot(bounds)
	for i := range bodies {
		root.Insert(&bodies[i])
	}

	doPhase := func(apply func(start, end int)) {
		// init worker deques with coarse tasks
		deques := make([]*wsDeque, numWorkers)
		for i := 0; i < numWorkers; i++ {
			deques[i] = newWSDeque((len(bodies)/grain+numWorkers-1)/numWorkers + 4)
		}

		for i := 0; i < len(bodies); i += grain {
			end := i + grain
			if end > len(bodies) {
				end = len(bodies)
			}
			deques[0].PushBottom(&Task{Start: i, End: end})
		}

		var wg sync.WaitGroup
		wg.Add(numWorkers)

		for w := 0; w < numWorkers; w++ {
			go func(id int) {
				defer wg.Done()
				local := deques[id]
				for {
					task := local.PopBottom()
					if task == nil {
						// steal
						task = stealFromOthers(id, deques)

						if task == nil {
							return // no work anywhere
						}
					}
					apply(task.Start, task.End)
				}
			}(w)
		}

		wg.Wait()
	}

	// Calculate forces
	doPhase(func(start, end int) {
		for i := start; i < end; i++ {
			b := &bodies[i]
			b.Acc = root.AddForce(b, theta)
		}
	})

	// Integrate
	doPhase(func(start, end int) {
		for i := start; i < end; i++ {
			b := &bodies[i]
			b.Vel = b.Vel.Add(b.Acc.Mul(dt))
			b.Pos = b.Pos.Add(b.Vel.Mul(dt))
		}
	})
}

func stealFromOthers(id int, deques []*wsDeque) *Task {
	n := len(deques)
	for offset := 1; offset < n+1; offset++ {
		j := (id + offset) % n
		if j == id {
			continue
		}
		if task := deques[j].Steal(); task != nil {
			return task
		}
	}
	return nil
}
