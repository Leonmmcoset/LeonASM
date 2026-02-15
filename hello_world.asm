; Hello World example for LeonASM
; Demonstrates string handling

:main
    ; Load 'H' (72), 'e' (101), 'l' (108), 'l' (108), 'o' (111)
    mov r0, 72
    push r0
    mov r0, 101
    push r0
    mov r0, 108
    push r0
    push r0 ; Second 'l'
    mov r0, 111
    push r0
    
    ; Load ' ' (32), 'W' (87), 'o' (111), 'r' (114), 'l' (108), 'd' (100)
    mov r0, 32
    push r0
    mov r0, 87
    push r0
    mov r0, 111
    push r0
    mov r0, 114
    push r0
    mov r0, 108
    push r0
    mov r0, 100
    push r0
    
    hlt ; Halt
