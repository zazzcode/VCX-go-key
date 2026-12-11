package labnet

import (
	"fmt"
	"net/netip"
	"net/url"
)

// An Origin is an address the lab may reach from outside its own calls: an IP and a port.
type Origin struct {
	IP   netip.Addr
	Port uint16
}

// String is the origin as an address, "127.0.0.1:4010".
func (o Origin) String() string {
	return netip.AddrPortFrom(o.IP, o.Port).String()
}

// originOf is the origin of an address as a dial names it: an IP and a port, the zone of the IP left out.
func originOf(address string) (Origin, error) {
	endpoint, err := netip.ParseAddrPort(address)
	if err != nil {
		return Origin{}, fmt.Errorf("labnet: %q is not an address and a port: %w", address, err)
	}
	return Origin{IP: endpoint.Addr().WithZone(""), Port: endpoint.Port()}, nil
}

// ParseOrigins reads the origins a service is allowed to call, as its settings carry them: "http://127.0.0.1:4010" or
// "https://[::1]:8443". The host is an address and never a name: a name would be looked up once more at the dial, and
// the answer could then differ from the one read here.
func ParseOrigins(origins []string) ([]Origin, error) {
	var list []Origin
	for _, text := range origins {
		u, err := url.Parse(text)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("labnet: %q is not an http or https origin", text)
		}
		origin, err := originOf(u.Host)
		if err != nil {
			return nil, fmt.Errorf("labnet: %q names no address: %w", text, err)
		}
		list = append(list, origin)
	}
	return list, nil
}

// OriginsOf is the origins of addresses written as they are dialed, "127.0.0.1:3101": the lab's own, from its registry.
func OriginsOf(addresses ...string) ([]Origin, error) {
	var list []Origin
	for _, address := range addresses {
		origin, err := originOf(address)
		if err != nil {
			return nil, err
		}
		list = append(list, origin)
	}
	return list, nil
}
