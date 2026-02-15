; Loop 1,000,000 times example
; Demonstrates timing measurement

:main
    mov r0, 0      ; Initialize counter
    mov r1, 100000000 ; Set loop count

:loop
    cmp r0, r1     ; Check if counter reached 1,000,000
    jz @loop_end   ; If yes, end loop
    add r0, 1      ; Increment counter
    jmp @loop      ; Repeat

:loop_end
    ; Print completion message
    mov r2, 76     ; 'L'
    push r2
    mov r2, 111    ; 'o'
    push r2
    mov r2, 111    ; 'o'
    push r2
    mov r2, 112    ; 'p'
    push r2
    mov r2, 32     ; ' '
    push r2
    mov r2, 99     ; 'c'
    push r2
    mov r2, 111    ; 'o'
    push r2
    mov r2, 109    ; 'm'
    push r2
    mov r2, 112    ; 'p'
    push r2
    mov r2, 108    ; 'l'
    push r2
    mov r2, 101    ; 'e'
    push r2
    mov r2, 116    ; 't'
    push r2
    mov r2, 101    ; 'e'
    push r2
    mov r2, 100    ; 'd'
    push r2
    mov r2, 33     ; '!'
    push r2
    
    hlt            ; Halt
