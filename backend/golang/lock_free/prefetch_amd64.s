// +build amd64,!appengine,!gc.appengine

#include "textflag.h"

// TEXT ·prefetch(SB), NOSPLIT, $0-8
TEXT ·prefetch(SB), NOSPLIT, $0-0
    MOVQ 0(FP), AX
    PREFETCHT0 0(AX)
    RET
