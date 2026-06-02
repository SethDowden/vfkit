package vf

func (vm *VirtualMachine) SaveMachineState(path string) error {
	return vm.SaveMachineStateToPath(path)
}

func (vm *VirtualMachine) RestoreMachineState(path string) error {
	return vm.RestoreMachineStateFromURL(path)
}
