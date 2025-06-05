package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"modernc.org/libqbe"
)

const test0 = `
function w $add(w %a, w %b) {        # Define a function add
@start
	%c =w add %a, %b                   # Adds the 2 arguments
	ret %c                             # Return the result
}

export function w $main() {          # Main function
@start
	%r =w call $add(w 1, w 1)          # Call add(1, 1)
	call $printf(l $fmt, ..., w %r)    # Show the result
	ret 0
}

data $fmt = { b "One and one make %d!\n", b 0 }
`

func main() {
	var w bytes.Buffer

	if err := libqbe.Main(
		libqbe.DefaultTarget(runtime.GOOS, runtime.GOARCH),
		"test0.ssa", strings.NewReader(test0), &w, nil,
	); err != nil {
		panic(err)
	}

	asm, _ := filepath.Abs("out/test0.s")
	bin, _ := filepath.Abs("out/test0")

	if err := os.WriteFile(asm, w.Bytes(), 0644); err != nil {
		panic(err)
	}

	if out, err := exec.Command("cc", "-o", bin, asm).CombinedOutput(); err != nil {
		panic("cc failed: " + string(out))
	}

	if out, err := exec.Command(bin).CombinedOutput(); err != nil {
		panic("test0 failed: " + string(out))
	} else if len(out) > 0 {
		fmt.Printf("test0 output:\n%s\n", string(out))
	}
}
