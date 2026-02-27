Use https://markdownlivepreview.com/ for good vizualization.

## Notes:

1. An unbuffered channel (without a capacity) requires both a sender and a receiver to be ready at the exact same time to complete the handoff.\
https://www.reddit.com/r/golang/comments/1ep0b6o/select_in_go_concurrency/ \
With unbuffered channels, the main goroutine is "frozen" whenever all workers are busy, so it waits until a worker finishes the task and reaches out to take the next one.
2. The `select` statement acts as a multi-channel listener, like a multiplexer, and allows waiing for different types of events (work/channels, timeout, context, etc.) \
https://namastedev.com/blog/advanced-go-concurrency-patterns-with-select-and-context/ \
If multiple channels are ready at the same time, Go picks one randomly, so an execution order is not guaranteed. \
An `if` statement like `if val := <-ch { ... }` blocks the entire goroutine until a value arrives.
3. Context with timeout also needs to be cancelled in order to prevent memory leaks and resource exhaustion. \
https://medium.com/@moksh.9/the-hidden-go-context-leak-why-forgetting-cancel-can-take-down-your-service-a8f814610758 
4. When trying to wait for the result collector, do not add the collector routine and the worker routines to the same wg. This will cause a "circular wait" because collector waits for the results channel to close, and `wg.Wait()` waits for the collector to be done.
5. A for range loop on a channel is natively designed to wait, it behaves like a listener. \
https://medium.com/@AlexanderObregon/for-range-over-channels-in-go-and-what-it-does-f6847e10438c 
6. When using a collector to handle the result channel, it's important to drain the channel in case of errors in order to make room for workers to write more resulsts without blocking. \
Similar issue, different approach: passing a done channel to every worker; if collector fails, it closes done, and the workers see that signal and stop trying to send. \
https://go.dev/blog/pipelines#explicit-cancellation 
7. When using a collector to handle the result channel, always signal the collector is done, even if errors occur, otherwise main will be stuck waiting for the collector to finish.

## Observations:
1. Jobs with cancellation: 
```
func workerWithCancellation(ctx context.Context, jobsChan <-chan string) {
	for {
		select {
		case job, ok := <-jobsChan:
			if !ok {
				return
			} else {
				processJob(job)
			}
		case <-ctx.Done():
			return
		}
	}
}
```
Even if the context is cancelled after a few seconds, routines that managed to enter the case statement that calls `processJob` will continue processing, and only after processing is done will it loop the `select` statement again to check for closed context. 
Now even in this case, if the channel still has data to be consumed, both case statements are valid now, and the random nature of `select` still doesn't ensure the worker will be stopped. For this we can perform an additional `ctx.Done()` check on each case statement before running `processJob`.

```
func workerWithCancellation(ctx context.Context, jobsChan <-chan string) {
	for {
		select {
		case job, ok := <-jobsChan:
			if !ok {
				return
			} else {
                // Even if select picked this case, check one last time if the context was cancelled
                select {
                case <-ctx.Done():
                    return
                default:
                    // If the context isn't done, we proceed safely
                }
				processJob(job)
			}
		case <-ctx.Done():
			return
		}
	}
}
```
Ideally we would propagate the context as deep as possible in the call stack: `processJob(ctx, job)`

2. Having `job, ok := <-jobsChan` on the default `select` branch will block the worker waiting on `jobChan`, making it "deaf" to the context. The `job, ok := <-jobsChan` logic should be on another `case` branch in order to wait for both events simultaneously, however in that case Observation 1 applies and an extra `ctx.Done()` should be added for maximum safety. However, the chances of not executing `ctx.Done`, as well as the risk associated is ususally fairly small.
```
for {
    select {
    case <-ctx.Done():
        fmt.Printf("Context done, exiting worker %d\n", id)
        return
    default:
        job, ok := <-jobsChan
        if !ok {
            fmt.Println("Job queue closed")
            return
        }
        // process job
    }
}
```

## Other resources
1. Worker pools \
https://dev.to/ryo_ariyama_b521d7133c493/efficient-concurrent-processing-in-go-implementing-the-worker-pool-pattern-42b
https://medium.com/@SNHacker9/limiting-the-number-of-go-routines-ad52e5a25d40
2. Context \
https://medium.com/@siddharthnarayan/understanding-gos-context-a-beginner-friendly-guide-1c72de4ad671
3. Embed files at compile time using `go:embed` \
https://blog.jetbrains.com/go/2021/06/09/how-to-use-go-embed-in-go-1-16/
4. Buffered I/O operarions with `bufio`. \
https://medium.com/@emusbeny/mastering-bufio-in-go-the-art-of-buffered-i-o-17cae584ee4b
4. Benchmarking \
https://gobyexample.com/testing-and-benchmarking \
https://betterstack.com/community/guides/scaling-go/golang-benchmarking/#subbenchmarks

## Benchmark observations
1. Worker count 16 slows down in comparison to worker count 8 because I have 10 cores available and the CPU manages the workers by swapping them around, resulting in time loss.
2. Checking context at every round of hashing slows down execution due to the overhead of the `select` statement. However, too big a frequency can result in a delayed cancellation if context is done.
3. Increasing the workload (number of rounds of hashing) significantly increases execution time.
