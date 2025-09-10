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

// Математическое ожидание вклада одного элемента:
// E[Y] = x × P(multiplier > x) + 0 × P(multiplier ≤ x) = x × P(multiplier > x)

// каждый элемент в сумме sum0 считается как 1 (по условию: "sum0 — количество всех начальных чисел последовательности"). rtp × 1
// E[Y] = rtp × 1
// x × P(multiplier > x) = rtp
// P(multiplier > x) = rtp / x

// Определим функцию распределения мультипликатора:
// F(m) = P(multiplier ≤ m)
// P(multiplier > m) = 1 - F(m)
// 1 - F(m) = rtp / m
// F(m) = 1 - rtp / m

// Метод обратного преобразования
// u = F(m) = 1 - rtp/m
// u = 1 - rtp/m
// rtp/m = 1 - u
// m = rtp / (1 - u)

// Ограничение снизу: m ≥ 1.0
// m = rtp/(1-u) ≥ 1.0
// rtp ≥ 1-u
// u ≥ 1 - rtp
// Если u < 1 - rtp, то m < 1.0 → устанавливаем m = 1.0

// Ограничение сверху: m ≤ 10000.0
// m = rtp/(1-u) ≤ 10000.0
// 1-u ≥ rtp/10000.0
// u ≤ 1 - rtp/10000.0
// Если u > 1 - rtp/10000.0, то m > 10000.0 → устанавливаем m = 10000.0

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
