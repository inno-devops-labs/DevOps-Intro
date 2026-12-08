package main

import (
	"fmt"
	"net/http"
	"time"

	spinhttp "github.com/spinframework/spin-go-sdk/v2/http"
)

func init() {
	spinhttp.Handle(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/time" {
			http.NotFound(w, r)
			return
		}
		moscow := time.Now().UTC().Add(3 * time.Hour)
		w.Header().Set("Content-Type", "application/json")
		iso := moscow.Format("2006-01-02T15:04:05") + "+03:00"
		fmt.Fprintf(w, `{"unix":%d,"iso":%q,"hour_minute":%q,"timezone":"UTC+03:00"}`+"\n", moscow.Unix(), iso, moscow.Format("15:04"))
	})
}

func main() {}
