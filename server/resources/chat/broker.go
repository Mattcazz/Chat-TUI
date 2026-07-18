package chat

import (
	"log"
	"sync"
	"time"

	"github.com/Mattcazz/Chat-TUI/pkg"
)

type Broker struct {
	mu          sync.RWMutex
	subscribers map[int64][]chan pkg.MsgResponse // convID -> listeners
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[int64][]chan pkg.MsgResponse),
	}
}

func (b *Broker) Subscribe(convID int64) <-chan pkg.MsgResponse {
	ch := make(chan pkg.MsgResponse, 8) // this channel can hold up to 8 messages without blocking
	b.mu.Lock()
	b.subscribers[convID] = append(b.subscribers[convID], ch)
	b.mu.Unlock()

	log.Printf("New subscriber added to conversation %d\n", convID)
	return ch
}

func (b *Broker) Unsubscribe(convID int64, ch <-chan pkg.MsgResponse) {
	b.mu.Lock()
	defer b.mu.Unlock()
	subs, ok := b.subscribers[convID]
	if !ok {
		log.Printf("Could not remove subscriber from conversation %d\n", convID)
		return
	}

	for i, sub := range subs {
		if sub == ch {
			subs[i] = nil
			subs = append(subs[:i], subs[i+1:]...) // remove the subscriber at index i

			if len(b.subscribers[convID]) == 0 {
				delete(b.subscribers, convID)
			} else {
				b.subscribers[convID] = subs
			}

			log.Printf("Subscriber removed from conversation %d\n", convID)
			break
		}
	}
}

func (b *Broker) Publish(convID int64, msg pkg.MsgResponse) {
	// We make create a snapshot of the converstation so that subscribers don't lock the mutex for 5 seconds in worst case scenario.
	b.mu.RLock()
	subs := make([]chan pkg.MsgResponse, len(b.subscribers[convID]))
	copy(subs, b.subscribers[convID])
	b.mu.RUnlock()
	for _, ch := range subs {
		select {
		case ch <- msg:
			log.Printf("Message published to conversation %d\n", convID)
		case <-time.After(1 * time.Second): // client not consuming, drop message
			// TODO: Should we remove the slow consumers?
			// also is this even necessary? we can run a default: here and dropped immediatelly.
			log.Printf("Message dropped for conversation %d due to timeout\n", convID)
		}
	}
}
