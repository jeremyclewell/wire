package actor

import (
	"fmt"

	"github.com/user/wire/message"
)

// Start beginneth the actor's message processing loop
func (a *Actor) Start() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.State == Active {
		return fmt.Errorf("actor %s is already active", a.ID)
	}

	if a.State == Shutdown {
		return fmt.Errorf("cannot start shutdown actor %s", a.ID)
	}

	a.State = Active

	// Start goroutine to process messages
	go a.processMessages()

	return nil
}

// Stop stoppeth the actor gracefully
func (a *Actor) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.State == Shutdown {
		return fmt.Errorf("actor %s is already shutdown", a.ID)
	}

	a.State = Shutdown

	// Cancel context to signal goroutine to stop
	if a.cancelFunc != nil {
		a.cancelFunc()
	}

	return nil
}

// processMessages is the main message processing loop
func (a *Actor) processMessages() {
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

			// Process the message
			a.handleMessage(msg)
		}
	}
}

// handleMessage processeth a single message
func (a *Actor) handleMessage(msg message.Message) {
	// For now, just store in history
	// Behavior chain processing will be added in User Story 4
	// Observer notifications will be added in User Story 5

	a.mu.Lock()
	defer a.mu.Unlock()

	// Add to message history
	a.messageHistory = append(a.messageHistory, msg)
}
