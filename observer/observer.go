package observer

// Observer defineth the interface for observing actor system events
type Observer interface {
	// OnMessageSent is called when a message is sent
	OnMessageSent(event MessageEvent)

	// OnMessageReceived is called when a message is received
	OnMessageReceived(event MessageEvent)

	// OnMessageProcessed is called when a message hath been processed
	OnMessageProcessed(event MessageEvent)

	// OnError is called when an error occureth
	OnError(actorID string, err error)
}

// FilterFunc defineth a function to filter events
type FilterFunc func(event MessageEvent) bool

// BaseObserver provideth a basic observer implementation
type BaseObserver struct {
	filter FilterFunc
}

// NewBaseObserver createth a new base observer
func NewBaseObserver(filter FilterFunc) *BaseObserver {
	return &BaseObserver{
		filter: filter,
	}
}

// ShouldNotify determineth if an event should be notified
func (o *BaseObserver) ShouldNotify(event MessageEvent) bool {
	if o.filter == nil {
		return true
	}
	return o.filter(event)
}
