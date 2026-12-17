package delivery

import "sync"

// A Counter counts the attempts made to one webhook, one delivery at a time: each send says its number before it
// goes. One counter serves the service, and a send and a count may come together.
type Counter struct {
	mu       sync.Mutex
	attempts map[string]int
}

// NewCounter is a counter over no attempt yet.
func NewCounter() *Counter {
	return &Counter{attempts: map[string]int{}}
}

// Add counts one more attempt on the URL and answers the number this attempt carries.
func (c *Counter) Add(url string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.attempts[url]++
	return c.attempts[url]
}
