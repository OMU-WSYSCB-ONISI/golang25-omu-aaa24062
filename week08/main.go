package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Week 08 課題")

	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/ave", sumhandler2)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
func sumhandler2(w http.ResponseWriter, r *http.Request) {
	var ave, tt int
	var bunpu = [10]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(tokuten)
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		ave += tt
		var a int
		a = tt / 10
		if tt == 100 {
			bunpu[9]++
		} else {
			bunpu[a]++
		}

	}
	ave /= len(tokuten)
	fmt.Fprintln(w, ave)
	fmt.Println(ave)
	for j := 0; j < 9; j++ {
		fmt.Fprintf(w, "%d〜%d 点: %d 人\n", j*10, j*10+9, bunpu[j])
	}
	fmt.Fprintf(w, "90〜100 点: %d 人\n", bunpu[9])
}
