// Package labstart is the lab's start, written once and used twice: by the command a person runs, `go tool start`,
// and by the end-to-end suite. It holds the lab's table, its order and its stop. Nothing here is started in a unit
// test of the root module but a stand-in of a process, made of the test's own executable.
package labstart

import (
	"strconv"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// A Process is one of the lab's four as it is started.
type Process struct {
	// Name is the name on its certificate, and what an error calls it.
	Name labtls.Name
	// Module is the directory of its module, from the repository's root.
	Module string
	// Main is its main package, from Module.
	Main string
	// Engine is the engine it is given, and whose address it is given in Setting: none when empty.
	Engine launcher.Engine
	// Setting is the name of the setting that carries the address of its engine: none when empty.
	Setting string
}

// Processes are the lab's four processes, in the order they are started: the three services, each with its engine and
// its own settings, and the gateway, which has neither.
var Processes = []Process{
	{Name: labtls.Accounts, Module: "accounts", Main: "./cmd/accounts", Engine: launcher.MongoDB, Setting: "MONGODB_ADDRESS"},
	{Name: labtls.Trading, Module: "trading", Main: "./cmd/trading", Engine: launcher.MySQL, Setting: "MYSQL_ADDRESS"},
	{Name: labtls.Notifications, Module: "notifications", Main: "./cmd/notifications"},
	{Name: labtls.Gateway, Module: "gateway", Main: "./cmd/gateway"},
}

// Services are the lab's three services, in the order they are started: the processes before the gateway.
func Services() []Process {
	return Processes[:len(Processes)-1]
}

// Gateway is the lab's gateway, which is started last.
func Gateway() Process {
	return Processes[len(Processes)-1]
}

// Engines are the engines the lab's services are given, each once, in the order of the table.
func Engines() []launcher.Engine {
	var engines []launcher.Engine
	for _, p := range Services() {
		if p.Engine != "" {
			engines = append(engines, p.Engine)
		}
	}
	return engines
}

// settings are what a process is given beside what the launcher gives every one: the lab's four addresses, which each
// process reads as its registry, and the address of its engine when it has one.
func settings(p Process, ports labconfig.Registry, store string) labconfig.Values {
	values := labconfig.Values{}
	for _, service := range labconfig.Services() {
		values[labconfig.PortVar(service)] = strconv.Itoa(ports[service].Port)
	}
	if p.Setting != "" {
		values[p.Setting] = store
	}
	return values
}
