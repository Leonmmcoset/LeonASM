# LeonASM - 仿汇编编程语言

LeonASM是一个用Go语言实现的仿汇编编程语言，旨在提供一个简单但功能完整的汇编语言学习环境。

## 特性

- 完整的词法分析器和语法分析器
- 基于虚拟机的执行引擎
- 支持8个通用寄存器
- 1024字节的内存空间
- 256字节的堆栈空间
- 丰富的指令集
- 支持标签和函数调用

## 安装

1. 确保你已经安装了Go语言环境
2. 克隆或下载本项目到本地
3. 在项目根目录执行以下命令编译：

```bash
go build -o leonasm.exe main.go lexer.go parser.go vm.go
```

## 使用方法

```bash
./leonasm.exe <assembly-file>
```

例如：

```bash
./leonasm.exe example.asm
```

## 指令集

| 指令 | 操作数 | 描述 |
|------|--------|------|
| MOV  | dest, src | 将src的值移动到dest |
| ADD  | dest, src | dest = dest + src |
| SUB  | dest, src | dest = dest - src |
| MUL  | dest, src | dest = dest * src |
| DIV  | dest, src | dest = dest / src |
| CMP  | op1, op2 | 比较op1和op2，设置标志位 |
| JMP  | label | 无条件跳转到label |
| JZ   | label | 如果零标志位为1，跳转到label |
| JNZ  | label | 如果零标志位为0，跳转到label |
| PUSH | src | 将src的值压入堆栈 |
| POP  | dest | 从堆栈弹出值到dest |
| CALL | label | 调用label处的函数 |
| RET  | - | 从函数返回 |
| HLT  | - | 停止执行 |

## 语法规则

### 寄存器

使用`r0`到`r7`表示8个通用寄存器。

### 立即数

直接使用数字，如`5`, `100`, `-1`。

### 标签

使用`:`前缀定义标签，如`:main`。
使用`@`前缀引用标签，如`@main`。

### 注释

使用`;`开始注释，直到行尾。

## 示例程序

### 1. 基本算术运算

```assembly
; Example assembly program for LeonASM
; Computes the sum of numbers from 1 to 10

:start
    mov r0, 0      ; Initialize sum to 0
    mov r1, 1      ; Initialize counter to 1
    mov r2, 10     ; Set limit to 10

:loop
    add r0, r1     ; Add counter to sum
    add r1, 1      ; Increment counter
    cmp r1, r2     ; Compare counter with limit
    jnz @loop      ; Jump if not zero (counter != limit)

    ; Print the result (simulated)
    push r0        ; Push sum to stack

:end
    hlt            ; Halt execution
```

### 2. 函数调用

```assembly
; Function example for LeonASM
; Demonstrates CALL and RET instructions

:main
    mov r0, 5      ; Set initial value
    mov r1, 3      ; Set multiplier
    call @multiply ; Call multiply function
    hlt            ; Halt

:multiply
    ; Multiply r0 by r1, result in r0
    push r2        ; Save r2
    mov r2, 0      ; Initialize result

:multiply_loop
    cmp r1, 0      ; Check if multiplier is zero
    jz @multiply_end ; If zero, end
    add r2, r0     ; Add multiplicand to result
    sub r1, 1      ; Decrement multiplier
    jmp @multiply_loop ; Repeat

:multiply_end
    mov r0, r2     ; Move result to r0
    pop r2         ; Restore r2
    ret            ; Return from function
```

## 虚拟机状态

执行完成后，LeonASM会显示虚拟机的最终状态，包括：

- 所有寄存器的值
- 标志寄存器的状态
- 程序计数器和堆栈指针的位置
- 堆栈顶部的内容

## 标志位

- Z (Zero): 结果为零时设置
- C (Carry): 进位时设置
- S (Sign): 结果为负时设置
- O (Overflow): 溢出时设置

## 限制

- 内存大小固定为1024字节
- 堆栈大小固定为256字节
- 仅支持整数运算
- 没有输入/输出指令

## 项目结构

- `main.go`: 主程序，处理命令行参数和执行流程
- `lexer.go`: 词法分析器，将源代码分解为token
- `parser.go`: 语法分析器，将token解析为指令序列
- `vm.go`: 虚拟机，执行指令并管理系统状态

## 许可证

本项目采用MIT许可证。
