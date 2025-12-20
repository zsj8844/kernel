// 指令实现（空实现，保留接口）
package vcpu

import (
	"fmt"
	"sync"
)

// Instruction 指令接口
type Instruction interface {
	// Opcode 操作码
	Opcode() byte

	// Name 指令名称
	Name() string

	// Execute 执行指令
	Execute(ctx *ExecutionContext) error

	// Decode 解码指令
	Decode(data []byte) error
}

// InstructionSet 指令集
type InstructionSet struct {
	instructions map[byte]Instruction
	mu           sync.RWMutex
}

// NewInstructionSet 创建指令集
func NewInstructionSet() *InstructionSet {
	is := &InstructionSet{
		instructions: make(map[byte]Instruction),
	}

	// 注册默认指令
	is.RegisterInstruction(&MOVInstruction{opcode: 0x89})
	is.RegisterInstruction(&JMPInstruction{opcode: 0xEB})

	return is
}

// RegisterInstruction 注册指令
func (is *InstructionSet) RegisterInstruction(instruction Instruction) error {
	is.mu.Lock()
	defer is.mu.Unlock()

	if instruction == nil {
		return fmt.Errorf("instruction cannot be nil")
	}

	is.instructions[instruction.Opcode()] = instruction
	return nil
}

// GetInstruction 获取指令
func (is *InstructionSet) GetInstruction(opcode byte) (Instruction, bool) {
	is.mu.RLock()
	defer is.mu.RUnlock()

	instruction, exists := is.instructions[opcode]
	return instruction, exists
}

// InstructionDecoder 指令解码器
type InstructionDecoder struct {
	instructionSet *InstructionSet
}

// NewInstructionDecoder 创建指令解码器
func NewInstructionDecoder(instructionSet *InstructionSet) *InstructionDecoder {
	return &InstructionDecoder{
		instructionSet: instructionSet,
	}
}

// Decode 解码指令
func (id *InstructionDecoder) Decode(data []byte) (Instruction, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty instruction data")
	}

	opcode := data[0]
	instruction, exists := id.instructionSet.GetInstruction(opcode)
	if !exists {
		return nil, fmt.Errorf("unknown instruction opcode: 0x%02x", opcode)
	}

	// 让指令自己解码剩余数据
	if err := instruction.Decode(data); err != nil {
		return nil, fmt.Errorf("failed to decode instruction: %v", err)
	}

	return instruction, nil
}

// InstructionExecutor 指令执行器
type InstructionExecutor struct {
	decoder *InstructionDecoder
}

// NewInstructionExecutor 创建指令执行器
func NewInstructionExecutor(decoder *InstructionDecoder) *InstructionExecutor {
	return &InstructionExecutor{
		decoder: decoder,
	}
}

// Execute 执行指令
func (ie *InstructionExecutor) Execute(data []byte, ctx *ExecutionContext) error {
	instruction, err := ie.decoder.Decode(data)
	if err != nil {
		return fmt.Errorf("decode error: %v", err)
	}

	return instruction.Execute(ctx)
}

// ExecutionContext 执行上下文
type ExecutionContext struct {
	PC        uintptr   // 程序计数器
	Registers []uintptr // 寄存器数组
	Memory    []byte    // 内存访问接口
	Flags     uintptr   // 标志寄存器
}

// NewExecutionContext 创建执行上下文
func NewExecutionContext() *ExecutionContext {
	return &ExecutionContext{
		Registers: make([]uintptr, 16),     // 16个通用寄存器
		Memory:    make([]byte, 1024*1024), // 1MB内存
		Flags:     0,
	}
}

// MOVInstruction MOV指令
type MOVInstruction struct {
	opcode       byte
	dstReg       byte
	srcReg       byte
	immediate    uintptr
	useImmediate bool
}

// JMPInstruction JMP指令
type JMPInstruction struct {
	opcode    byte
	target    uintptr
	condition JumpCondition
}

// JumpCondition 跳转条件
type JumpCondition int

const (
	JumpAlways JumpCondition = iota
	JumpIfZero
	JumpIfNotZero
	JumpIfGreater
	JumpIfLess
)

// MOV指令实现
func (m *MOVInstruction) Opcode() byte {
	return m.opcode
}

func (m *MOVInstruction) Name() string {
	return "MOV"
}

func (m *MOVInstruction) Execute(ctx *ExecutionContext) error {
	if ctx == nil {
		return fmt.Errorf("execution context is nil")
	}

	// 检查寄存器索引是否有效
	if int(m.dstReg) >= len(ctx.Registers) {
		return fmt.Errorf("destination register index out of range: %d", m.dstReg)
	}

	if m.useImmediate {
		// 立即数传送
		ctx.Registers[m.dstReg] = m.immediate
	} else {
		// 寄存器到寄存器传送
		if int(m.srcReg) >= len(ctx.Registers) {
			return fmt.Errorf("source register index out of range: %d", m.srcReg)
		}
		ctx.Registers[m.dstReg] = ctx.Registers[m.srcReg]
	}

	return nil
}

func (m *MOVInstruction) Decode(data []byte) error {
	if len(data) < 2 {
		return fmt.Errorf("insufficient data for MOV instruction")
	}

	m.opcode = data[0]

	// 简化的解码逻辑
	if len(data) >= 3 {
		m.dstReg = data[1]
		m.srcReg = data[2]
		m.useImmediate = false
	} else if len(data) >= 2 {
		m.dstReg = data[1]
		m.immediate = 0 // 默认立即数为0
		m.useImmediate = true
	}

	return nil
}

// JMP指令实现
func (j *JMPInstruction) Opcode() byte {
	return j.opcode
}

func (j *JMPInstruction) Name() string {
	return "JMP"
}

func (j *JMPInstruction) Execute(ctx *ExecutionContext) error {
	if ctx == nil {
		return fmt.Errorf("execution context is nil")
	}

	// 检查跳转条件
	shouldJump := false
	switch j.condition {
	case JumpAlways:
		shouldJump = true
	case JumpIfZero:
		shouldJump = (ctx.Flags & 0x40) != 0 // ZF标志位
	case JumpIfNotZero:
		shouldJump = (ctx.Flags & 0x40) == 0
	case JumpIfGreater:
		shouldJump = (ctx.Flags&0x80) == 0 && (ctx.Flags&0x1) == 0 // SF == OF && ZF == 0
	case JumpIfLess:
		shouldJump = (ctx.Flags & 0x80) != (ctx.Flags & 0x1) // SF != OF
	}

	if shouldJump {
		ctx.PC = j.target
	}

	return nil
}

func (j *JMPInstruction) Decode(data []byte) error {
	if len(data) < 2 {
		return fmt.Errorf("insufficient data for JMP instruction")
	}

	j.opcode = data[0]

	// 简化的解码逻辑
	if len(data) >= 6 {
		// 假设目标地址是后面4个字节
		j.target = uintptr(data[2]) |
			uintptr(data[3])<<8 |
			uintptr(data[4])<<16 |
			uintptr(data[5])<<24
	} else {
		j.target = 0 // 默认目标地址
	}

	return nil
}
