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
