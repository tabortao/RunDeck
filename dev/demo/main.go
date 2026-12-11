// Command demo is a stand-in web app for trying RunDeck: it prints
// startup lines, then a log line every two seconds, and serves HTTP.
//
//	go build -o testapps/demo.exe ./_demo
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	port := flag.Int("port", 8099, "listen port")
	name := flag.String("name", "demo", "service name")
	crash := flag.Bool("crash", false, "exit with an error after five seconds")
	flag.Parse()

	fmt.Printf("\x1b[36m[%s]\x1b[0m booting, port=%d pid=%d\n", *name, *port, os.Getpid())
	fmt.Printf("[%s] config loaded, workers=4\n", *name)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s is running on port %d\n", *name, *port)
	})
	go func() {
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", *port), mux); err != nil {
			fmt.Printf("[%s] ERROR listen: %v\n", *name, err)
			os.Exit(1)
		}
	}()
	fmt.Printf("[%s] listening on http://127.0.0.1:%d\n", *name, *port)

	tick := 0
	for {
		time.Sleep(2 * time.Second)
		tick++
		fmt.Printf("[%s] heartbeat #%d, goroutines=8\n", *name, tick)
		if tick%3 == 0 {
			fmt.Printf("[%s] warn: slow request took %dms\n", *name, 120+tick)
		}
		fmt.Printf("\r[%s] progress %d%%", *name, (tick*7)%100)
		if *crash && tick >= 3 {
			fmt.Printf("\n[%s] fatal: simulated crash\n", *name)
			os.Exit(1)
		}
	}
}
