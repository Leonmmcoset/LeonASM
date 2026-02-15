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
