package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type WebhookHandler struct{}

func (h *WebhookHandler) HandleEvent(w http.ResponseWriter, r *http.Request) {
	// Parse signature and validate in a real app,
	// but for prompt requirements, we'll accept and process concurrently.

	var payload struct {
		Event string `json:"event"`
		Data  any    `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Bonus B: Go Concurrency
	// Webhook geldiğinde birden fazla işlemi goroutine ile paralel yap
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		fmt.Println("[Webhook] DB yazildi:", payload.Event)
	}()

	go func() {
		defer wg.Done()
		fmt.Println("[Webhook] Log dosyasina yazildi:", payload.Event)
	}()

	go func() {
		defer wg.Done()
		fmt.Println("[Webhook] Istatistikler guncellendi")
	}()

	// In a real scenario we might just run these and return 200 without waiting,
	// or wait to ensure completion. We'll wait here for demonstration.
	wg.Wait()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
