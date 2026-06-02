package vf

import "fmt"

func (vm *VirtualMachine) SaveMachineState(_ string) error {
	return fmt.Errorf("VM state save/restore is not supported on non-arm64 platforms")
}

func (vm *VirtualMachine) RestoreMachineState(_ string) error {
	return fmt.Errorf("VM state save/restore is not supported on non-arm64 platforms")
}
