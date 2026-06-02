package rest

import (
	"net/http"

	"github.com/Code-Hex/vz/v3"
	"github.com/crc-org/vfkit/pkg/rest/define"
	"github.com/crc-org/vfkit/pkg/vf"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type VzVirtualMachine struct {
	*vf.VirtualMachine
}

func NewVzVirtualMachine(vm *vf.VirtualMachine) *VzVirtualMachine {
	return &VzVirtualMachine{vm}
}

// Inspect returns information about the virtual machine like hw resources
// and devices
func (vm *VzVirtualMachine) Inspect(c *gin.Context) {
	c.JSON(http.StatusOK, vm.Config())
}

// GetVMState retrieves the current vm state
func (vm *VzVirtualMachine) GetVMState(c *gin.Context) {
	current := vm.State()
	c.JSON(http.StatusOK, gin.H{
		"state":       current.String(),
		"canStart":    vm.CanStart(),
		"canPause":    vm.CanPause(),
		"canResume":   vm.CanResume(),
		"canStop":     vm.CanRequestStop(),
		"canHardStop": vm.CanStop(),
	})
}

// SetVMState requests a state change on a virtual machine.  At this time only
// the following states are valid:
// Pause - pause a running machine
// Resume - resume a paused machine
// Stop - stops a running machine
// HardStop - forceably stops a running machine
func (vm *VzVirtualMachine) SetVMState(c *gin.Context) {
	var (
		s define.VMState
	)

	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := vm.ChangeState(define.StateChange(s.State))
	if response != nil {
		logrus.Errorf("failed action %s: %q", s.State, response)
		c.JSON(http.StatusInternalServerError, gin.H{"error": response.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}

// vmStateSaver is the virtual machine behavior SaveVMState needs.
type vmStateSaver interface {
	State() vz.VirtualMachineState
	SaveMachineState(path string) error
}

// SaveVMState saves the state of a paused virtual machine to disk.
// The VM must be in the paused state before calling this endpoint.
func (vm *VzVirtualMachine) SaveVMState(c *gin.Context) {
	saveVMState(c, vm)
}

func saveVMState(c *gin.Context, vm vmStateSaver) {
	var (
		req define.SaveStateRequest
	)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Path == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing path"})
		return
	}
	if vm.State() != vz.VirtualMachineStatePaused {
		c.JSON(http.StatusConflict, gin.H{"error": "virtual machine must be paused before saving state"})
		return
	}

	if err := vm.SaveMachineState(req.Path); err != nil {
		logrus.Errorf("failed to save VM state to %q: %v", req.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
