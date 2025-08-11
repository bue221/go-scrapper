package main

import (
	"encoding/csv"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/bue221/scraper/internal/workerpool"
)

func readUrls() ([]string, error) {
	_, nombreArchivo, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("Error: no se pudo obtener la ruta del archivo de código.")
	}

	dirActual := filepath.Dir(nombreArchivo)

	ruta := filepath.Join(dirActual, "..", "..", "urls.txt")
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(contenido), "\n")
	return lines, nil
}

func saveResultsToCSV(results []workerpool.Result, filename string) error {
    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    writer := csv.NewWriter(file)
    defer writer.Flush()

    // Encabezados
    writer.Write([]string{"URL", "Title", "Links", "Status"})

    // Filas
    for _, r := range results {
		var status string
		if r.Err == nil {
			status = "ok"
		} else {
			status = "fail"
		}

		links := strings.Join(r.Body.Links, ",")
		title := r.Body.Title
		if title == "" {
			title = "N/A"
		}

		url := r.URL
		if url == "" {
			url = "N/A"
		}

        writer.Write([]string{url, title, links, status})
    }

    return nil
}

func main() {
	lines, err := readUrls()

	if err != nil {
		log.Fatalf("Error al leer el archivo '%s'", err)
	}
	
	log.Println("Starting scrapper")
	log.Println("Number of lines: ", len(lines))

	numWorkers := 3 // este es el numero de workers que se van a crear
	jobs := make(chan workerpool.Job, len(lines)) // este crea el canal de tareas
	results := make(chan workerpool.Result, len(lines)) // este crea el canal de resultados

	var wg sync.WaitGroup
	wg.Add(numWorkers)
	workerpool.Workerpool(numWorkers, jobs, results, &wg) // este crea los workers

	// Envia las lineas al canal de tareas para que los workers las procesen y cierra el canal
	for _, line := range lines {
		jobs <- workerpool.Job{URL: strings.TrimSpace(line)}
	}
	close(jobs)

	var allResults []workerpool.Result

	// Espera a que todos los workers terminen y muestra los resultados
	for i := 0; i < len(lines); i++ {
		result := <-results
		allResults = append(allResults, result)
	}

	if err := saveResultsToCSV(allResults, "results.csv"); err != nil {
		log.Printf("Error saving results to CSV: %v", err)
	}

	log.Println("Scrapper finished")
}