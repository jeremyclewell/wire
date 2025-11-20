package actor

import (
	"fmt"

	"github.com/user/wire/message"
)

// MessageHandler defineth a function that processeth incoming messages
type MessageHandler func(*message.Message) error

// Start beginneth the actor's message processing loop
func (a *Actor) Start(handler MessageHandler) {
	if a.State != Created && a.State != Paused {
		return
	}

	a.State = Active

	go func() {
		for {
			select {
			case <-a.Context.Done():
				// Context cancelled, stop processing
				return

			case msg, ok := <-a.Mailbox:
				if !ok {
					// Mailbox closed, stop processing
					return
				}

				// Process message with handler
				if handler != nil {
					if err := handler(msg); err != nil {
						// Log error but continue processing
						fmt.Printf("Error processing message: %v\n", err)
					}
				}
			}
		}
	}()
}

// Stop gracefully shutteth down the actor
func (a *Actor) Stop() error {
	if a.State == Shutdown {
		return nil
	}

	a.State = Shutdown

	// Cancel context to signal goroutines to stop
	if a.cancel != nil {
		a.cancel()
	}

	return nil
}

// Pause temporarily halteth message processing
func (a *Actor) Pause() {
	if a.State == Active {
		a.State = Paused
	}
}

// Resume continueth message processing after pause
func (a *Actor) Resume(handler MessageHandler) {
	if a.State == Paused {
		a.Start(handler)
	}
}
