package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Week 03 課題")

	http.HandleFunc("/webfortune", fortuneHandler)
	http.ListenAndServe(":8080", nil)
}

func fortuneHandler(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	rand.Seed(seed)

	results := []string{"大吉", "中吉", "吉", "凶"}
	f := results[rand.Intn(len(results))]

	fmt.Fprintf(w, "今日の運勢は「%s」です", f)
}
