package pdc

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// se utiliza cuando tengas que realizar multiple tareas
func fetchURL(url string, wg *sync.WaitGroup) {
	defer wg.Done()
	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error fetching %s: %v\n", url, err)
	}
	defer resp.Body.Close()
	duracion := time.Since(start)
	fmt.Printf("Fetch %s en %v - Status %s\n", url, duracion, resp.Status)
}

func Main() {
	urls := []string{
		"https://rickandmortyapi.com/api/character/1",
		"https://rickandmortyapi.com/api/character/2",
		"https://rickandmortyapi.com/api/character/3",
		"https://rickandmortyapi.com/api/character/4",
	}
	start := time.Now()
	var wg sync.WaitGroup
	for _, url := range urls {
		wg.Add(1)
		fetchURL(url, &wg)
	}
	duracionTotal := time.Since(start)
	fmt.Printf("Tiempo total de la secuencia: %v \n", duracionTotal)
}
