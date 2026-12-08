package labnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"syscall"
	"time"
)

// ErrBlocked says that a dial was refused: the address about to be connected is not one of the dialer's origins.
var ErrBlocked = errors.New("labnet: the address is not one the lab may call")

// A lookup asks for the addresses of a name.
type lookup func(ctx context.Context, host string) ([]netip.Addr, error)

// A Dialer is the lab's dialer: it records every name it looks up and every address it dials, and reaches only the
// origins it was given. Its DialContext is what a gRPC client and an HTTP transport are made with.
type Dialer struct {
	dialer *net.Dialer
	record *Recorder
	allow  map[Origin]bool
	lookup lookup
}

// systemLookup is the resolver of the lab: the system's, asked through this package and nowhere else.
func systemLookup(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// Dialer is a dialer of the recorder's that reaches the origins given and no other address.
func (r *Recorder) Dialer(origins ...Origin) *Dialer {
	d := &Dialer{record: r, allow: map[Origin]bool{}, lookup: systemLookup}
	for _, origin := range origins {
		d.allow[origin] = true
	}
	d.dialer = &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
		Control:   control(r, d.allow),
	}
	return d
}

// control is the dialer's Control, which runs on the address about to be connected, after every lookup, and is where
// the decision is taken. The address goes to the record, then passes only if it is one of the origins allowed, and any
// other is refused. What a name resolved to a moment before counts for nothing here.
func control(record *Recorder, allow map[Origin]bool) func(network, address string, c syscall.RawConn) error {
	return func(_, address string, _ syscall.RawConn) error {
		record.dialed(address)
		origin, err := originOf(address)
		if err != nil || !allow[origin] {
			return fmt.Errorf("%w: %s", ErrBlocked, address)
		}
		return nil
	}
}

// DialContext connects to an address: a name is looked up once, and each address it has is dialed as an IP, where
// control decides on it. A refusal is final: no other address of the name is tried.
func (d *Dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("labnet: %q: %w", address, err)
	}
	addresses := []netip.Addr{}
	if ip, err := netip.ParseAddr(host); err == nil {
		addresses = append(addresses, ip)
	} else {
		d.record.lookedUp(address)
		if addresses, err = d.lookup(ctx, host); err != nil {
			return nil, fmt.Errorf("labnet: %q: %w", address, err)
		}
	}
	var last error
	for _, ip := range addresses {
		conn, err := d.dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		if errors.Is(err, ErrBlocked) {
			return nil, err
		}
		last = err
	}
	if last == nil {
		last = fmt.Errorf("labnet: %q has no address", address)
	}
	return nil, last
}

// Dial connects to an address, without a context of the caller's.
func (d *Dialer) Dial(network, address string) (net.Conn, error) {
	return d.DialContext(context.Background(), network, address)
}
