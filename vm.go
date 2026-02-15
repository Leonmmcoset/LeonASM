package main

import (
	"fmt"
)

const (
	NumRegisters = 8
	MemorySize   = 1024
	StackSize    = 256
)

type VM struct {
	registers  [NumRegisters]int
	memory     [MemorySize]int
	stack      [StackSize]int
	sp         int // Stack pointer
	pc         int // Program counter
	flags      int // Flags register
	instructions []Instruction
	running    bool
}

func NewVM(instructions []Instruction) *VM {
	return &VM{
		registers:  [NumRegisters]int{},
		memory:     [MemorySize]int{},
		stack:      [StackSize]int{},
		sp:         StackSize - 1,
		pc:         0,
		flags:      0,
		instructions: instructions,
		running:    true,
	}
}

const (
	FlagZero = 1 << iota
	FlagCarry
	FlagSign
	FlagOverflow
)

func (vm *VM) setFlag(flag int, value bool) {
	if value {
		vm.flags |= flag
	} else {
		vm.flags &= ^flag
	}
}

func (vm *VM) getFlag(flag int) bool {
	return (vm.flags & flag) != 0
}

func (vm *VM) getOperandValue(op Operand) int {
	switch op.Type {
	case OpRegister:
		if op.Value >= 0 && op.Value < NumRegisters {
			return vm.registers[op.Value]
		}
	case OpImmediate:
		return op.Value
	case OpMemory:
		addr := op.Value
		if addr >= 0 && addr < MemorySize {
			return vm.memory[addr]
		}
	}
	return 0
}

func (vm *VM) getOperandString(op Operand) string {
	switch op.Type {
	case OpString:
		return op.String
	}
	return ""
}

func (vm *VM) setOperandValue(op Operand, value int) {
	switch op.Type {
	case OpRegister:
		if op.Value >= 0 && op.Value < NumRegisters {
			vm.registers[op.Value] = value
		}
	case OpMemory:
		addr := op.Value
		if addr >= 0 && addr < MemorySize {
			vm.memory[addr] = value
		}
	}
}

func (vm *VM) push(value int) {
	if vm.sp >= 0 {
		vm.stack[vm.sp] = value
		vm.sp--
	}
}

func (vm *VM) pop() int {
	if vm.sp < StackSize-1 {
		vm.sp++
		return vm.stack[vm.sp]
	}
	return 0
}

func (vm *VM) step() error {
	if !vm.running || vm.pc >= len(vm.instructions) {
		return fmt.Errorf("vm stopped")
	}

	inst := vm.instructions[vm.pc]
	vm.pc++

	switch inst.Type {
	case InstMOV:
		if len(inst.Operands) >= 2 {
			dest := inst.Operands[0]
			src := inst.Operands[1]
			value := vm.getOperandValue(src)
			vm.setOperandValue(dest, value)
		}

	case InstADD:
		if len(inst.Operands) >= 2 {
			dest := inst.Operands[0]
			src := inst.Operands[1]
			value1 := vm.getOperandValue(dest)
			value2 := vm.getOperandValue(src)
			result := value1 + value2
			vm.setOperandValue(dest, result)
			vm.setFlag(FlagZero, result == 0)
			vm.setFlag(FlagSign, result < 0)
		}

	case InstSUB:
		if len(inst.Operands) >= 2 {
			dest := inst.Operands[0]
			src := inst.Operands[1]
			value1 := vm.getOperandValue(dest)
			value2 := vm.getOperandValue(src)
			result := value1 - value2
			vm.setOperandValue(dest, result)
			vm.setFlag(FlagZero, result == 0)
			vm.setFlag(FlagSign, result < 0)
		}

	case InstMUL:
		if len(inst.Operands) >= 2 {
			dest := inst.Operands[0]
			src := inst.Operands[1]
			value1 := vm.getOperandValue(dest)
			value2 := vm.getOperandValue(src)
			result := value1 * value2
			vm.setOperandValue(dest, result)
			vm.setFlag(FlagZero, result == 0)
			vm.setFlag(FlagSign, result < 0)
		}

	case InstDIV:
		if len(inst.Operands) >= 2 {
			dest := inst.Operands[0]
			src := inst.Operands[1]
			value1 := vm.getOperandValue(dest)
			value2 := vm.getOperandValue(src)
			if value2 != 0 {
				result := value1 / value2
				vm.setOperandValue(dest, result)
				vm.setFlag(FlagZero, result == 0)
				vm.setFlag(FlagSign, result < 0)
			}
		}

	case InstCMP:
		if len(inst.Operands) >= 2 {
			value1 := vm.getOperandValue(inst.Operands[0])
			value2 := vm.getOperandValue(inst.Operands[1])
			result := value1 - value2
			vm.setFlag(FlagZero, result == 0)
			vm.setFlag(FlagSign, result < 0)
		}

	case InstJMP:
		if len(inst.Operands) >= 1 {
			addr := vm.getOperandValue(inst.Operands[0])
			if addr >= 0 && addr < len(vm.instructions) {
				vm.pc = addr
			}
		}

	case InstJZ:
		if len(inst.Operands) >= 1 {
			if vm.getFlag(FlagZero) {
				addr := vm.getOperandValue(inst.Operands[0])
				if addr >= 0 && addr < len(vm.instructions) {
					vm.pc = addr
				}
			}
		}

	case InstJNZ:
		if len(inst.Operands) >= 1 {
			if !vm.getFlag(FlagZero) {
				addr := vm.getOperandValue(inst.Operands[0])
				if addr >= 0 && addr < len(vm.instructions) {
					vm.pc = addr
				}
			}
		}

	case InstPUSH:
		if len(inst.Operands) >= 1 {
			value := vm.getOperandValue(inst.Operands[0])
			vm.push(value)
		}

	case InstPOP:
		if len(inst.Operands) >= 1 {
			value := vm.pop()
			vm.setOperandValue(inst.Operands[0], value)
		}

	case InstCALL:
		if len(inst.Operands) >= 1 {
			addr := vm.getOperandValue(inst.Operands[0])
			vm.push(vm.pc)
			if addr >= 0 && addr < len(vm.instructions) {
				vm.pc = addr
			}
		}

	case InstRET:
		addr := vm.pop()
		if addr >= 0 && addr < len(vm.instructions) {
			vm.pc = addr
		}

	case InstHLT:
		vm.running = false

	case InstPRINT:
		if len(inst.Operands) >= 1 {
			op := inst.Operands[0]
			switch op.Type {
			case OpRegister:
				fmt.Printf("%d", vm.getOperandValue(op))
			case OpImmediate:
				fmt.Printf("%d", vm.getOperandValue(op))
			case OpString:
				fmt.Printf("%s", op.String)
			}
		}
	}

	return nil
}

func (vm *VM) Run() error {
	for vm.running && vm.pc < len(vm.instructions) {
		err := vm.step()
		if err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) Dump() {
	// Only print the stack as string
	for i := StackSize - 1; i > vm.sp; i-- {
		value := vm.stack[i]
		if value >= 32 && value <= 126 {
			fmt.Printf("%c", value)
		}
	}
	fmt.Println()
}
