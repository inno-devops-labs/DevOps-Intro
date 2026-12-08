package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	if os.Getenv("REQUEST_METHOD") != "GET" || os.Getenv("PATH_INFO") != "/time" {
		fmt.Fprintln(os.Stderr, "expected GET /time")
		os.Exit(1)
	}
	moscow := time.Now().UTC().Add(3 * time.Hour)
	iso := moscow.Format("2006-01-02T15:04:05") + "+03:00"
	fmt.Printf("Content-Type: application/json\r\n\r\n{\"unix\":%d,\"iso\":%q,\"hour_minute\":%q,\"timezone\":\"UTC+03:00\"}\n", moscow.Unix(), iso, moscow.Format("15:04"))
}
