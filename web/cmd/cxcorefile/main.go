// Command cxcorefile runs the serialized CX program appended to a file that
// cx build made, the CX IR form, with no parser. It is the cx-core of
// skycoin-cx t7-cx-command-core for js/wasm, where a core cannot read its own
// file, so the file is the first argument and the rest are os.Args. It links
// no library that reaches the network, files or processes, so a program that
// calls one is refused.
package main

import (
	"fmt"
	"os"
	"strings"

	assert "github.com/skycoin/skycoin-cx/t0-cx-core-assert"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-library-cxiropcodes"
	"github.com/skycoin/skycoin-cx/t4-cx-library-hostabiopcodes"
	"github.com/skycoin/skycoin-cx/t4-cx-library-metaopcodes"
	"github.com/skycoin/skycoin-cx/t4-cx-library-reflectopcodes"
	"github.com/skycoin/skycoin-cx/t4-cx-library-serializeopcodes"
	printer "github.com/skycoin/skycoin-cx/t4-cx-runtime-printer"
	core "github.com/skycoin/skycoin-cx/t5-cx-library-core"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: cxcorefile FILE-MADE-BY-CX-BUILD [ARGS...]")
		os.Exit(2)
	}
	os.Exit(int(coreFileRun(os.Args[1], os.Args[2:])))
}

// coreFileOpcodeDispatch is the opcode switch of the libraries linked here.
func coreFileOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return core.CoreOpcodeDispatch(prgrm, code, inputs, outputs) ||
		reflectopcodes.ReflectOpcodeDispatch(prgrm, code, inputs, outputs) ||
		serializeopcodes.SerializeOpcodeDispatch(prgrm, code, inputs, outputs) ||
		metaopcodes.MetaOpcodeDispatch(prgrm, code, inputs, outputs) ||
		cxiropcodes.CxirOpcodeDispatch(prgrm, code, inputs, outputs) ||
		hostabiopcodes.HostAbiOpcodeDispatch(prgrm, code, inputs, outputs)
}

// coreFileRun loads the program appended to path and runs it with args as
// os.Args. It returns the exit code.
func coreFileRun(path string, args []string) (code int32) {
	defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {
		code = programrun.RunInvariantFailurePrint(os.Stderr, failure)
	})
	programrun.ExecutorMemoryLimitsClamp()
	program, fileError := programrun.TrailerRead(programrun.TrailerFilePathText(path))
	if fileError != nil {
		fmt.Fprintf(os.Stderr, "cxcorefile: %s: %s\n", fileError.FileErrorPath, fileError.FileErrorTextOf([]byte(path)))
		return valuetypes.CXCompilationError
	}
	if program == nil {
		fmt.Fprintf(os.Stderr, "cxcorefile: no CX program is appended to %s, make one with cx build\n", path)
		return valuetypes.CXCompilationError
	}
	core.Register(core.ProgramMake())
	ast.OpcodeDispatch = coreFileOpcodeDispatch
	prgrm, err := ast.Deserialize(program, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cxcorefile: %s\n", err)
		return valuetypes.CXCompilationError
	}
	if missing := core.OpcodesMissing(prgrm); len(missing) > 0 {
		names := make([]string, len(missing))
		for i, name := range missing {
			names[i] = string(name)
		}
		fmt.Fprintf(os.Stderr, "cxcorefile: the program uses opcodes this core does not include: %s\n", strings.Join(names, ", "))
		return valuetypes.CXCompilationError
	}
	core.LibrariesEnabledResolve(prgrm)
	printer.CompileErrorsRegister(prgrm)
	prgrm.ProgramStdinInit(os.Stdin)
	prgrm.ProgramTerminal.ArgsSet(args)
	return programrun.ExecutorRun(prgrm, programrun.ExecutorAuto, args)
}
