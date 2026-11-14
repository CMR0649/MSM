package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/CMR0649/MSM/internal/mock"
	"github.com/coder/websocket"
)

type hub struct {
	mu      sync.Mutex
	clients map[chan []byte]struct{}
}

func newHub() *hub {
	return &hub{clients: make(map[chan []byte]struct{})}
}

func (h *hub) add() chan []byte {
	ch := make(chan []byte, 32)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *hub) remove(ch chan []byte) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

func (h *hub) broadcast(ev mock.Event) {
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- b:
		default:
		}
	}
}

func (a *App) handleWS(w http.ResponseWriter, r *http.Request) {
	// Leave OriginPatterns empty: coder/websocket then requires the Origin
	// host to match the request Host, which works for both loopback and LAN
	// Web UI while still rejecting cross-site connections.
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{})
	if err != nil {
		return
	}
	defer c.Close(websocket.StatusNormalClosure, "")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	ch := a.hub.add()
	defer a.hub.remove(ch)

	go func() {
		for {
			if _, _, err := c.Read(ctx); err != nil {
				cancel()
				return
			}
		}
	}()

	hello, _ := json.Marshal(mock.Event{Type: "hello", Data: map[string]any{"servers": a.store.List()}})
	select {
	case ch <- hello:
	default:
	}

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			if err := c.Write(ctx, websocket.MessageText, msg); err != nil {
				return
			}
		}
	}
}
