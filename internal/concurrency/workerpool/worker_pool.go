package workerpool

import (
	"bufio"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"time"
)

const runSelector = 5
const outputFileName = "hashed_byron.txt"

func RunWorkerPool() {
	switch runSelector {
	case 1:
		wpSimple()
	case 2:
		wpJobQueue()
	case 3:
		wpWithCancellation()
	case 4:
		wpWithWorkerLimit()
	case 5:
		wpHashingByron(600, 5, 1000000, 100)
	default:
		wpHashingByron(600, 5, 10000000, 100)
	}
}

// ----------------------------- 5. HEAVIER PROCESSING - HASHING A POEM -----------------------------

//go:embed don_juan_canto_the_first.txt
var poem string // embed the file content at compile time to avoid file paths breaking

func wpHashingByron(timeout int, workerCount int, rounds int, ctxCheckFreq int) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	stanzas := strings.Split(string(poem), "\n\n")
	fmt.Printf("\nNumber of poem stanzas to hash: %d", len(stanzas))
	fmt.Printf("\nNumber of workers: %d\n\n", workerCount)

	jobsChan := make(chan string, len(stanzas))
	resultsChan := make(chan string, 100)

	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go wHashingByron(ctx, rounds, ctxCheckFreq, i, jobsChan, resultsChan, &wg)
	}

	go func() {
		fmt.Println("Populating job channel...")
		for i := range stanzas {
			jobsChan <- stanzas[i]
		}
		fmt.Printf("Finished populating job channel\n\n")
		close(jobsChan)
	}()

	// collector to write results to file and a chan to signal completion
	doneSaving := make(chan bool)

	go func() {
		// always signal collector is done to main routine - Note 7
		defer func() {
			doneSaving <- true
		}()

		file, err := os.Create("internal/concurrency/workerpool/" + outputFileName)
		if err != nil {
			fmt.Println("Error creating output file:", err)
			// drain the channel so workers don't get blocked - Note 6
			for range resultsChan {
			}
			return
		}
		defer file.Close()

		writer := bufio.NewWriter(file)

		for res := range resultsChan {
			if res == "" {
				continue
			}
			_, err = writer.WriteString(res + "\n")
			if err != nil {
				fmt.Println("Error writing to output file:", err)
				// don't return because channel needs to be consumed - Note 6
				// can add an additional failed flag, or drain the channel to avoid multiple error prints in case of issues
			}
		}

		err = writer.Flush()
		if err != nil {
			fmt.Println("File flush error:", err)
		}
	}()

	wg.Wait()
	close(resultsChan)
	<-doneSaving

	fmt.Printf("\nFinished and wrote results to %s\n", outputFileName)

	// check the number of hashes
	hashNumber := 0
	file, err := os.Open("internal/concurrency/workerpool/" + "hashed_byron.txt")
	if err != nil {
		fmt.Println("Error opening output file:", err)
		return
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	for {
		_, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		hashNumber++
	}

	fmt.Printf("\nNumber of stanzas: %d\n", len(stanzas))
	fmt.Printf("Number of hashes: %d\n\n", hashNumber)
}

func wHashingByron(ctx context.Context, rounds int, ctxCheckFreq, id int, jobsChan <-chan string, resultsChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Context cancelled, worker %d exiting\n", id)
			return
		case job, ok := <-jobsChan:
			if !ok {
				fmt.Printf("Job queue closed (worker %d)\n", id)
				return
			}

			result := HeavyTask(ctx, job, rounds, ctxCheckFreq, id)
			resultsChan <- result
		}
	}
}

// HeavyTask simulates a heavy process by hashing a string for a specified number of rounds
func HeavyTask(ctx context.Context, input string, rounds int, ctxCheckFreq int, wID int) string {
	data := []byte(input)

	for i := 0; i < rounds; i++ {
		// Check if the context was cancelled every ctxCheckFreq rounds
		if i%ctxCheckFreq == 0 {
			select {
			case <-ctx.Done():
				fmt.Printf("Context cancelled, exiting processing at round %d (worker %d)\n", i, wID)
				return ""
			default:
			}
		}
		hash := sha256.Sum256(data)
		data = hash[:]
	}

	return fmt.Sprintf("%x", data)
}

// ----------------------------- 4. LIMITED NUMBER OF WORKERS -----------------------------

func wpWithWorkerLimit() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(20*time.Second))
	defer cancel()

	workerCount := 3
	jobs := []string{"Job A", "Job B", "Job C", "Job D", "Job E", "Job F", "Job G", "Job H", "Job I", "Job J"}
	jobsChan := make(chan string, len(jobs))
	errorsChan := make(chan error, len(jobs))
	resultsChan := make(chan string, len(jobs))

	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go wWithWorkerLimit(ctx, i, jobsChan, errorsChan, resultsChan, &wg)
	}

	// populate after starting the workers to ensure they are ready to consume data as it comes
	go func() {
		fmt.Println("Populating job channel...")
		for i := range jobs {
			jobsChan <- jobs[i]
		}
		fmt.Println("Finished populating job channel")
		close(jobsChan)
	}()

	wg.Wait()
	close(errorsChan)
	close(resultsChan)

	// channels are buffered to len(jobs), safe to read them after wg.Wait()
	printResultsAndErrors(resultsChan, errorsChan)
}

func wWithWorkerLimit(ctx context.Context, id int, jobsChan <-chan string, errorsChan chan<- error, resultsChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Context cancelled, worker %d exiting\n", id)
			return
		// If we use default here, the worker will remain waiting for next job or will return when jobsChan is closed - Observation 2
		case job, ok := <-jobsChan:
			if !ok {
				fmt.Printf("Job queue closed (worker %d)\n", id)
				return
			}

			sleepRandomTime(20)
			fmt.Printf("Worker %d started %s\n", id, job)

			result, err := processJob(job)
			if err != nil {
				errorsChan <- err
			} else {
				resultsChan <- result
			}
		}
	}
}

// ----------------------------- 3. WITH CANCELLATION -----------------------------

func wpWithCancellation() {
	ctx, cancel := context.WithCancel(context.Background())

	jobs := []string{"Job A", "Job B", "Job C", "Job D", "Job E"}
	jobsChan := make(chan string, len(jobs))
	errorsChan := make(chan error, len(jobs))
	resultsChan := make(chan string, len(jobs))

	go func() {
		time.Sleep(time.Duration(1) * time.Second)
		fmt.Println("Time expired!")
		cancel()
	}()

	go func() {
		fmt.Println("Populating job channel...")
		for i := 0; i < len(jobs); i++ {
			jobsChan <- jobs[i]
			sleepRandomTime(5)
		}
		fmt.Println("Finished populating job channel")
		close(jobsChan)
	}()

	var wg sync.WaitGroup

	for i := 0; i < len(jobs); i++ {
		wg.Add(1)
		go wWithCancellation(ctx, i, jobsChan, errorsChan, resultsChan, &wg)
	}

	wg.Wait()
	close(errorsChan)
	close(resultsChan)

	// channels are buffered to len(jobs), safe to read them after wg.Wait()
	printResultsAndErrors(resultsChan, errorsChan)
}

func wWithCancellation(ctx context.Context, id int, jobsChan <-chan string, errorsChan chan<- error, resultsChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case job, ok := <-jobsChan:
			if !ok {
				fmt.Printf("Job queue closed (worker %d)\n", id)
				return
			} else {
				// Check again if ctx is done - Observation 1
				select {
				case <-ctx.Done():
					fmt.Printf("Context cancelled, worker %d dropping %s and exiting\n", id, job)
					errorsChan <- fmt.Errorf("%s aborted due to cancellation", job)
					return
				default:
				}

				sleepRandomTime(20)
				fmt.Printf("Worker %d started %s\n", id, job)

				result, err := processJob(job)
				if err != nil {
					errorsChan <- err
				} else {
					resultsChan <- result
				}
			}
		case <-ctx.Done():
			fmt.Printf("Context cancelled, worker %d exiting\n", id)
			return
		}
	}
}

// ----------------------------- 2. JOB QUEUE -----------------------------

func wpJobQueue() {
	jobs := []string{"Job A", "Job B", "Job C", "Job D", "Job E"}
	jobsChan := make(chan string, len(jobs))
	errorsChan := make(chan error, len(jobs))
	resultsChan := make(chan string, len(jobs))

	go func() {
		fmt.Println("Populating job channel...")
		for i := 0; i < len(jobs); i++ {
			jobsChan <- jobs[i]
		}
		fmt.Println("Finished populating job channel")
		close(jobsChan)
	}()

	var wg sync.WaitGroup

	for i := 0; i < len(jobs); i++ {
		wg.Add(1)
		go wJobQueue(i, jobsChan, errorsChan, resultsChan, &wg)
	}

	wg.Wait()
	close(resultsChan)
	close(errorsChan)

	// channels are buffered to len(jobs), safe to read them after wg.Wait()
	printResultsAndErrors(resultsChan, errorsChan)
}

func wJobQueue(id int, jobsChan <-chan string, errorChan chan<- error, resultsChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	job, ok := <-jobsChan
	if !ok {
		fmt.Printf("Job queue closed (worker %d)\n", id)
		return
	}

	sleepRandomTime(20)
	fmt.Printf("Worker %d started %s\n", id, job)

	fmt.Printf("\tProcessing %s on worker %d\n", job, id)
	result, err := processJob(job)
	if err != nil {
		errorChan <- err
	} else {
		resultsChan <- result
	}
}

func processJob(job string) (string, error) {
	sleepRandomTime(20)

	randomNumber := rand.IntN(10)
	if randomNumber%2 == 0 {
		fmt.Printf("\t\t%s failed\n", job)
		return "", errors.New(job + " error")
	}
	fmt.Printf("\t\t%s succeeded\n", job)
	return "Result of " + job, nil
}

func printResultsAndErrors(resultsChan <-chan string, errorsChan <-chan error) {
	if resultsChan != nil {
		fmt.Println("\nRESULTS:")
		for result := range resultsChan {
			fmt.Println(result)
		}
	}
	if errorsChan != nil {
		fmt.Println("\nERRORS:")
		for err := range errorsChan {
			fmt.Println(err.Error())
		}
	}
}

// ----------------------------- 1. SIMPLE WP -----------------------------

func wpSimple() {
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go wSimple(i, &wg)
	}

	wg.Wait()
	fmt.Printf("Finished\n")
}

func wSimple(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d started\n", id)
	sleepRandomTime(20)
	fmt.Printf("Worker %d done\n", id)
}

func sleepRandomTime(maxSleepTimeInSec int) {
	randomWaitTime := rand.IntN(maxSleepTimeInSec)
	time.Sleep(time.Duration(randomWaitTime) * time.Second)
}
