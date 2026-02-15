package main

import (
	"fmt"
	"strconv"
)

type InstructionType int

const (
	InstUnknown InstructionType = iota
	InstMOV
	InstADD
	InstSUB
	InstMUL
	InstDIV
	InstJMP
	InstJZ
	InstJNZ
	InstCMP
	InstPUSH
	InstPOP
	InstCALL
	InstRET
	InstHLT
	InstPRINT
)

type OperandType int

const (
	OpNone OperandType = iota
	OpRegister
	OpImmediate
	OpMemory
	OpLabel
	OpString
)

type Operand struct {
	Type  OperandType
	Value int
	Label string
	String string
}

type Instruction struct {
	Type     InstructionType
	Operands []Operand
	Line     int
}

type Parser struct {
	lexer   *Lexer
	current Token
	labels  map[string]int
	instructions []Instruction
}

func NewParser(lexer *Lexer) *Parser {
	return &Parser{
		lexer:   lexer,
		current: lexer.NextToken(),
		labels:  make(map[string]int),
		instructions: []Instruction{},
	}
}

func (p *Parser) expect(tokenType TokenType) error {
	if p.current.Type != tokenType {
		return fmt.Errorf("line %d, col %d: expected %v, got %v", 
			p.current.Line, p.current.Col, tokenType, p.current.Type)
	}
	p.current = p.lexer.NextToken()
	return nil
}

func (p *Parser) parseOperand() (Operand, error) {
	switch p.current.Type {
	case TokenRegister:
		regNum, err := strconv.Atoi(p.current.Value[1:])
		if err != nil {
			return Operand{}, fmt.Errorf("line %d, col %d: invalid register number", 
				p.current.Line, p.current.Col)
		}
		operand := Operand{Type: OpRegister, Value: regNum}
		p.current = p.lexer.NextToken()
		return operand, nil

	case TokenNumber:
		val, err := strconv.Atoi(p.current.Value)
		if err != nil {
			return Operand{}, fmt.Errorf("line %d, col %d: invalid number", 
				p.current.Line, p.current.Col)
		}
		operand := Operand{Type: OpImmediate, Value: val}
		p.current = p.lexer.NextToken()
		return operand, nil

	case TokenString:
		operand := Operand{Type: OpString, String: p.current.Value}
		p.current = p.lexer.NextToken()
		return operand, nil

	case TokenLabelRef:
		operand := Operand{Type: OpLabel, Label: p.current.Value}
		p.current = p.lexer.NextToken()
		return operand, nil

	default:
		return Operand{}, fmt.Errorf("line %d, col %d: unexpected operand type %v", 
			p.current.Line, p.current.Col, p.current.Type)
	}
}

func (p *Parser) parseInstruction() (Instruction, error) {
	instType := InstUnknown
	switch p.current.Value {
	case "mov":
		instType = InstMOV
	case "add":
		instType = InstADD
	case "sub":
		instType = InstSUB
	case "mul":
		instType = InstMUL
	case "div":
		instType = InstDIV
	case "jmp":
		instType = InstJMP
	case "jz":
		instType = InstJZ
	case "jnz":
		instType = InstJNZ
	case "cmp":
		instType = InstCMP
	case "push":
		instType = InstPUSH
	case "pop":
		instType = InstPOP
	case "call":
		instType = InstCALL
	case "ret":
		instType = InstRET
	case "hlt":
		instType = InstHLT
	case "print":
		instType = InstPRINT
	default:
		return Instruction{}, fmt.Errorf("line %d, col %d: unknown instruction %s", 
			p.current.Line, p.current.Col, p.current.Value)
	}

	line := p.current.Line
	p.current = p.lexer.NextToken()

	inst := Instruction{
		Type:     instType,
		Operands: []Operand{},
		Line:     line,
	}

	switch instType {
	case InstMOV, InstADD, InstSUB, InstMUL, InstDIV, InstCMP:
		// Two operands
		op1, err := p.parseOperand()
		if err != nil {
			return inst, err
		}
		inst.Operands = append(inst.Operands, op1)

		if p.current.Type == TokenComma {
			p.current = p.lexer.NextToken()
		}

		op2, err := p.parseOperand()
		if err != nil {
			return inst, err
		}
		inst.Operands = append(inst.Operands, op2)

	case InstJMP, InstJZ, InstJNZ, InstCALL, InstPUSH, InstPOP, InstPRINT:
		// One operand
		op, err := p.parseOperand()
		if err != nil {
			return inst, err
		}
		inst.Operands = append(inst.Operands, op)

	case InstRET, InstHLT:
		// No operands
	}

	return inst, nil
}

func (p *Parser) parseLine() error {
	for p.current.Type == TokenEOL {
		p.current = p.lexer.NextToken()
	}

	if p.current.Type == TokenEOF {
		return nil
	}

	if p.current.Type == TokenComment {
		p.current = p.lexer.NextToken()
		return p.parseLine()
	}

	if p.current.Type == TokenLabel {
		p.labels[p.current.Value] = len(p.instructions)
		p.current = p.lexer.NextToken()
	}

	if p.current.Type == TokenInstruction {
		inst, err := p.parseInstruction()
		if err != nil {
			return err
		}
		p.instructions = append(p.instructions, inst)
	}

	for p.current.Type != TokenEOL && p.current.Type != TokenEOF {
		if p.current.Type == TokenComment {
			p.current = p.lexer.NextToken()
		} else {
			p.current = p.lexer.NextToken()
		}
	}

	return p.parseLine()
}

func (p *Parser) Parse() ([]Instruction, map[string]int, error) {
	err := p.parseLine()
	if err != nil {
		return nil, nil, err
	}

	// Resolve label references
	for i, inst := range p.instructions {
		for j, op := range inst.Operands {
			if op.Type == OpLabel {
				if addr, ok := p.labels[op.Label]; ok {
					p.instructions[i].Operands[j].Type = OpImmediate
					p.instructions[i].Operands[j].Value = addr
				} else {
					return nil, nil, fmt.Errorf("line %d: undefined label %s", 
						inst.Line, op.Label)
				}
			}
		}
	}

	return p.instructions, p.labels, nil
}
