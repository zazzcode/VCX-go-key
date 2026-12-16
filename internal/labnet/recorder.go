package labnet

import "sync"

// A Recorder holds what a process of the lab asked for outside itself: each address it dialed and each name it looked
// up, in order, whether or not the dial was allowed. The stop check reads it, and holds only addresses of the loopback.
type Recorder struct {
	mu    sync.Mutex
	names []string // looked up, each with its port
	addrs []string // dialed
}

// NewRecorder makes an empty record.
func NewRecorder() *Recorder {
	return &Recorder{}
}

// dialed writes an address the process is about to connect to.
func (r *Recorder) dialed(address string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.addrs = append(r.addrs, address)
}

// lookedUp writes a name the process asked for the addresses of, with its port.
func (r *Recorder) lookedUp(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = append(r.names, name)
}

// Dialed lists the addresses the process dialed, in order. The list is the caller's own.
func (r *Recorder) Dialed() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.addrs...)
}

// LookedUp lists the names the process looked up, in order, each with its port. The list is the caller's own.
func (r *Recorder) LookedUp() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.names...)
}
