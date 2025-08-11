package workerpool

import (
	"fmt"
	"log"
	"sync"

	"github.com/bue221/scraper/internal/fetcher"
	"github.com/bue221/scraper/internal/parser"
)

type Job struct {
	URL string
}

type Result struct {
	URL string
	Body parser.Result
	Err error
}

func Workerpool(numWorkers int, jobs <- chan Job, results chan <- Result, wg *sync.WaitGroup) {
	for i := 0; i < numWorkers; i++ {
		go func(id int) {
			defer wg.Done()

			for job := range jobs {
				fmt.Printf("[Worker %d] Procesando %s \n", id, job.URL)

				html, err := fetcher.FetchURL(job.URL)
				if err != nil {
					log.Printf("[Worker %d] Error al procesar %s: %v\n", id, job.URL, err)
					continue
				}

				result, err := parser.ParseHTML(html)
				if err != nil {
					log.Printf("[Worker %d] Error al procesar %s: %v\n", id, job.URL, err)
					continue
				}

				results <- Result{
					URL: job.URL,
					Body: result,
					Err: err,
				}
			}
		}(i)
	}
}
