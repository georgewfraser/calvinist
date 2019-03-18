package sequencer

import (
	"encoding/base64"
	"encoding/gob"
	"flag"
	"log"
	"net/http"
	"strconv"

	"github.com/georgewfraser/hobbes/kvsmock"
	"github.com/georgewfraser/hobbes/timer"
)

func (s *Slot) handler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/recent":
		if r.Method != "GET" {
			http.Error(w, "", http.StatusMethodNotAllowed)
			return
		}
		// Parse the query string
		query := r.URL.Query()
		sinceTxn, err := strconv.ParseInt(query.Get("sinceTxn"), 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		untilTxn, err := strconv.ParseInt(query.Get("untilTxn"), 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fromKey, err := base64.StdEncoding.DecodeString(query.Get("fromKey"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		untilKey, err := base64.StdEncoding.DecodeString(query.Get("untilKey"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Fetch a batch of recent transactions
		batch := s.Slice(sinceTxn, untilTxn, fromKey, untilKey)
		// Write the batch to the response
		w.Header().Set("Content-Type", "application/x-gob")
		encode := gob.NewEncoder(w)
		err = encode.Encode(batch)
		if err != nil {
			panic(err)
		}
	default:
		http.NotFound(w, r)
	}
}

func main() {
	// Parse command-line args
	slot := flag.Uint("slot", 0, "write to this slot of the log")
	flag.Parse()
	// Start listening on :8080
	store := kvsmock.Mem()                      // TODO use real store
	checkpoint := int64(timer.Now(byte(*slot))) // TODO recover
	s := Connect(store, byte(*slot), checkpoint)
	http.HandleFunc("/", s.handler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
