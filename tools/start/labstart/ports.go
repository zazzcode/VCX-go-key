package labstart

import (
	"strconv"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// PortsNothingHolds is the lab's four addresses at ports nothing holds on the loopback, each chosen as a listener would
// learn a free one: for the end-to-end suite, which is not to need the first lab's ports.
func PortsNothingHolds() (labconfig.Registry, error) {
	values := labconfig.Values{}
	for _, service := range labconfig.Services() {
		port, err := launcher.FreePort()
		if err != nil {
			return nil, err
		}
		values[labconfig.PortVar(service)] = strconv.Itoa(port)
	}
	return labconfig.NewRegistry(values)
}
