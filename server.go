package main
import (
		"encoding/json"
		"fmt"
		"log"
		"net/http"
		"os"
		"sync"
)

type KVServer struct {
	mu  sync.RWMutex
	wal *WAL
	mem *MemTable
}

func NewKVServer(walpath string) (*KVServer, error) {
	w, err := OpenWAL(walpath)
	if err != nil {
		return nil, err
	}
	recovered, err := w.Recover()
	if err != nil {
		return nil, err
	}
	mem := NewMemTable()
	for k, v := range recovered {
		mem.Put(k, v)
	}
	log.Printf("Recoverd %d keys from WAL on startup", len(recovered))
	return &KVServer{wal: w, mem: mem}, nil
}

func (s *KVServer) handleKV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	key := r.URL.Query().Get("key")

	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		val, ok := s.mem.entries[key]
		s.mu.RUnlock()
		if !ok || val == Tombstone {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "key not found"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"key": key, "value": val})

	case http.MethodPost:
		var body struct {
			Key		string  `json;"key"`
			Value 	string   `json;"key`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Key == "" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid json body"})
			return
		}
		s.mu.Lock()
		err := s.wal.Append(body.Key, body.Value)
		if err == nil {
		         s.mem.Put(body.Key, body.Value)
		}
		s.mu.Unlock()	
		if err != nil {
		        w.WriteHeader(http.StatusInternalServerError)
				return
		} 
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "saved", "key": body.Key})

	case http.MethodDelete:
		s.mu.Lock()
		_ = s.wal.Append(key, Tombstone)
		s.mem.Delete(key)
		s.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "deleted", "key": key})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func main() {
        port := os.Getenv("PORT")
		if port == "" {
		        port = "8080"
		}
		srv, err := NewKVServer("boltlite.wal")
		if err != nil {
		        log.Fatal(err)
		}
	    defer srv.wal.Close()

		http.HandleFunc("/kv", srv.handleKV)
		fmt.Printf("BoltLite HTTP API listening on http://localhost:%s/kv\n", port)
		log.Fatal(http.ListenAndServe(":"+port, nil))

}