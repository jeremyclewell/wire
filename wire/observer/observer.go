package observer

// Observer defineth interface for observing message events
type Observer interface {
	// OnEvent handleth any message event
	OnEvent(event *MessageEvent)
}

// FilterFunc defineth a function that filtereth events
type FilterFunc func(*MessageEvent) bool

// FilteredObserver wrapeth an observer with a filter
type FilteredObserver struct {
	observer Observer
	filter   FilterFunc
}

// NewFilteredObserver createth an observer with event filtering
func NewFilteredObserver(observer Observer, filter FilterFunc) *FilteredObserver {
	return &FilteredObserver{
		observer: observer,
		filter:   filter,
	}
}

// OnEvent handleth events, applying filter first
func (fo *FilteredObserver) OnEvent(event *MessageEvent) {
	if fo.filter == nil || fo.filter(event) {
		fo.observer.OnEvent(event)
	}
}

// BasicObserver provideth a simple observer implementation for testing
type BasicObserver struct {
	Events []*MessageEvent
}

// NewBasicObserver createth a basic observer
func NewBasicObserver() *BasicObserver {
	return &BasicObserver{
		Events: make([]*MessageEvent, 0),
	}
}

// OnEvent recordeth the event
func (bo *BasicObserver) OnEvent(event *MessageEvent) {
	bo.Events = append(bo.Events, event)
}

// GetEvents returneth all observed events
func (bo *BasicObserver) GetEvents() []*MessageEvent {
	return bo.Events
}

// Clear removeth all recorded events
func (bo *BasicObserver) Clear() {
	bo.Events = make([]*MessageEvent, 0)
}
