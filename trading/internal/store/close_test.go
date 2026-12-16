package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"testing"
	"time"
)

// TestACloseTheDriverDoesNotFinishIsAnsweredByTheEndOfItsContext: Close takes a context and answers by the end of it,
// whatever either pool's driver is doing, as the launcher's stop answers for a process that does not end. The error
// names ErrClosing with the context's own, and both pools' drivers were asked to close all the same.
func TestACloseTheDriverDoesNotFinishIsAnsweredByTheEndOfItsContext(t *testing.T) {
	mainDriver, legacyDriver := newDeaf(), newDeaf()
	t.Cleanup(mainDriver.letEnd)
	t.Cleanup(legacyDriver.letEnd)
	s := &Store{pools: &Pools{Main: sql.OpenDB(mainDriver), Legacy: sql.OpenDB(legacyDriver)}}
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	began := time.Now()
	err := s.Close(ctx)
	took := time.Since(began)
	if !errors.Is(err, ErrClosing) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Close answered %v, and not ErrClosing with the context's error", err)
	}
	if took < 250*time.Millisecond || took > 5*time.Second {
		t.Errorf("Close answered after %s: it was to answer once its context of 300ms had ended, and soon", took)
	}
	for name, d := range map[string]*deaf{"main": mainDriver, "legacy": legacyDriver} {
		select {
		case <-d.asked:
		default:
			t.Errorf("the %s driver was not asked to close", name)
		}
	}
	mainDriver.letEnd()
	legacyDriver.letEnd()
}

// A deaf is a driver whose close ends when the test lets it, and not before. database/sql's Close takes no context,
// so a close the driver holds is deaf to any.
type deaf struct {
	asked   chan struct{} // closed when database/sql asked the driver to close
	release chan struct{} // closed when the test lets the close end
	once    sync.Once
}

// newDeaf is a driver not yet asked to close.
func newDeaf() *deaf {
	return &deaf{asked: make(chan struct{}), release: make(chan struct{})}
}

// letEnd lets the driver's close end, once.
func (d *deaf) letEnd() {
	d.once.Do(func() { close(d.release) })
}

// Connect is driver.Connector's: this driver makes no connection, and no query is asked of it.
func (d *deaf) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("this driver makes no connection")
}

// Driver is driver.Connector's.
func (d *deaf) Driver() driver.Driver {
	return deafDriver{}
}

// Close is io.Closer's, which database/sql calls at its own close: it ends when the test lets it.
func (d *deaf) Close() error {
	close(d.asked)
	<-d.release
	return nil
}

// A deafDriver is the driver the connector names.
type deafDriver struct{}

// Open is driver.Driver's: no connection is opened by a name.
func (deafDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("this driver makes no connection")
}
