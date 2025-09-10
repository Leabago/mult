package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

var (
	rtp        float64
	globalRand *rand.Rand
	mu         sync.Mutex
	couner     int64
)

func main() {
	flag.Float64Var(&rtp, "rtp", 0.5, "RTP value in (0, 1.0]")
	flag.Parse()

	if rtp <= 0 || rtp > 1.0 {
		log.Fatal("rtp must be in (0, 1.0]")
	}

	globalRand = rand.New(rand.NewSource(time.Now().UnixNano()))

	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		mu.Lock()
		u := globalRand.Float64()
		couner++
		mu.Unlock()

		var multiplier float64
		if u <= 1-rtp {
			multiplier = 1.0
		} else {
			multiplier = min(rtp/(1-u), 10000.0)
		}

		fmt.Println("u=", u)
		fmt.Println("couner=", couner)
		fmt.Println("multiplier=", multiplier)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "{\"result\": %f}", multiplier)
	})

	log.Println("Server starting on :64333")
	log.Fatal(http.ListenAndServe(":64333", nil))
}
