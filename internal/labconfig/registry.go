package labconfig

import (
	"fmt"
	"net"
	"strconv"
)

// Service is one of the lab's four processes.
type Service string

// The four services of the lab.
const (
	Gateway       Service = "gateway"
	Accounts      Service = "accounts"
	Trading       Service = "trading"
	Notifications Service = "notifications"
)

// Loopback is the only host a listener of the lab binds and the only host a client of it dials, the launcher's two
// engine downloads aside.
const Loopback = "127.0.0.1"

// Address is where a service listens.
type Address struct {
	Host string
	Port int
}

// String is the address as net.Listen and net.Dial take it.
func (a Address) String() string {
	return net.JoinHostPort(a.Host, strconv.Itoa(a.Port))
}

// Registry holds the lab's addresses, by service: four fixed addresses on loopback, of which only the ports are the
// environment's. There is no service discovery.
type Registry map[Service]Address

// ports is, for each service, the variable its port comes from and the port it has when the variable is not set: the
// first lab's.
var ports = []struct {
	service  Service
	variable string
	port     int
}{
	{Gateway, "GATEWAY_PORT", 3000},
	{Accounts, "ACCOUNTS_PORT", 3101},
	{Trading, "TRADING_PORT", 3102},
	{Notifications, "NOTIFICATIONS_PORT", 3103},
}

// Services are the lab's services, in the order the ports are read.
func Services() []Service {
	services := make([]Service, 0, len(ports))
	for _, p := range ports {
		services = append(services, p.service)
	}
	return services
}

// PortVar is the name of the variable a service's port is read from, as a process is given its port in its settings.
func PortVar(service Service) string {
	for _, p := range ports {
		if p.service == service {
			return p.variable
		}
	}
	return ""
}

// NewRegistry reads the four ports from v: each from its variable, and at the first lab's port when the variable is not
// set. A variable that is not a port from 1 to 65535 is refused by name.
func NewRegistry(v Values) (Registry, error) {
	registry := make(Registry, len(ports))
	for _, p := range ports {
		port := p.port
		if raw := v[p.variable]; raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || n > 65535 {
				return nil, fmt.Errorf("labconfig: %s is %q, not a port from 1 to 65535", p.variable, raw)
			}
			port = n
		}
		registry[p.service] = Address{Host: Loopback, Port: port}
	}
	return registry, nil
}

// Addr is the address a service listens on.
func (r Registry) Addr(service Service) string {
	return r[service].String()
}
