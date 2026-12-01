package mapreduce

import "sync"

// schedule starts and waits for all tasks in the given phase (Map or Reduce).
func (mr *Master) schedule(phase jobPhase) {
	var ntasks int
	var nios int

	switch phase {
	case mapPhase:
		ntasks = len(mr.files)
		nios = mr.nReduce
	case reducePhase:
		ntasks = mr.nReduce
		nios = len(mr.files)
	}

	debug("Schedule: %v %v tasks (%d I/Os)\n", ntasks, phase, nios)

	var wg sync.WaitGroup

	for task := 0; task < ntasks; task++ {
		wg.Add(1)

		go func(task int) {
			defer wg.Done()

			args := DoTaskArgs{
				JobName:       mr.jobName,
				Phase:         phase,
				TaskNumber:    task,
				NumOtherPhase: nios,
			}

			if phase == mapPhase {
				args.File = mr.files[task]
			}

			for {
				worker := <-mr.registerChannel

				if call(worker, "Worker.DoTask", &args, new(struct{})) {
					go func() {
						mr.registerChannel <- worker
					}()
					break
				}

				debug("Schedule: worker %s failed task %d; retrying\n", worker, task)
			}
		}(task)
	}

	wg.Wait()

	debug("Schedule: %v phase done\n", phase)
}
