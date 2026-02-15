; String test for LeonASM
; Demonstrates string handling and PRINT instruction

:main
    ; Test printing string constant
    print "Hello, LeonASM!"
    print "\n"
    
    ; Test printing register value
    mov r0, 42
    print "The answer is: "
    print r0
    print "\n"
    
    ; Test printing immediate value
    print "Immediate value: "
    print 12345
    print "\n"
    
    ; Test printing multiple strings
    print "Multiple "
    print "strings "
    print "concatenated!"
    print "\n"
    
    hlt ; Halt
