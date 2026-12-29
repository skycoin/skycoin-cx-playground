package webapi

import (
	"unicode"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// ProgramMetaResp is a program meta data response.
type ProgramMetaResp struct {
	UsedHeapMemory valuetypes.Pointer `json:"used_heap_memory"`
	FreeHeapMemory valuetypes.Pointer `json:"free_heap_memory"`
	StackSize      valuetypes.Pointer `json:"stack_size"`
	CallStackSize  int                `json:"call_stack_size"`
}

func extractProgramMeta(pg *ast.CXProgram) ProgramMetaResp {
	return ProgramMetaResp{
		UsedHeapMemory: pg.Heap.Pointer,
		FreeHeapMemory: pg.Heap.SizeBytes - pg.Heap.Pointer,
		StackSize:      pg.Stack.SizeBytes,
		CallStackSize:  len(pg.CallStack),
	}
}

// ExportedSymbol represents a single exported cx symbol.
type ExportedSymbol struct {
	Name      string          `json:"name"`
	Signature interface{}     `json:"signature,omitempty"`
	Type      valuetypes.Code `json:"type"`
	TypeName  string          `json:"type_name"`
}

// ExportedSymbolsResp is the exported symbols response.
type ExportedSymbolsResp struct {
	Functions []ExportedSymbol `json:"functions"`
	Structs   []ExportedSymbol `json:"structs"`
	Globals   []ExportedSymbol `json:"globals"`
}

func extractExportedSymbols(prgrm *ast.CXProgram, pkg *ast.CXPackage) ExportedSymbolsResp {
	resp := ExportedSymbolsResp{
		Functions: make([]ExportedSymbol, 0, len(pkg.Functions)),
		Structs:   make([]ExportedSymbol, 0, len(pkg.Structs)),
		Globals:   make([]ExportedSymbol, 0, len(pkg.Globals.Fields)),
	}

	for _, fIdx := range pkg.Functions {
		f := prgrm.CxIrState.CXFunctionMng.CXFunctionGet(fIdx)

		if isExported(string(prgrm.CXProgramNameText(f.NameGid))) {
			resp.Functions = append(resp.Functions, displayCXFunction(prgrm, pkg, f))
		}
	}

	for _, sIdx := range pkg.Structs {
		strct := &prgrm.CXStructs[sIdx]
		if isExported(string(prgrm.CXProgramNameText(strct.NameGid))) {
			resp.Structs = append(resp.Structs, displayCXStruct(prgrm, strct))
		}
	}

	for _, gIdx := range pkg.Globals.Fields {
		typeSigGlobal := prgrm.CXTypeSignatureFromArrayGet(gIdx)

		if isExported(string(prgrm.CXProgramNameText(typeSigGlobal.NameGid))) {
			resp.Globals = append(resp.Globals, displayCXGlobal(prgrm, typeSigGlobal))
		}
	}

	return resp
}

func displayCXFunction(prgrm *ast.CXProgram, pkg *ast.CXPackage, f *ast.CXFunction) ExportedSymbol {
	return ExportedSymbol{
		Name:      string(prgrm.CXProgramNameText(f.NameGid)),
		Signature: functionSignatureText(prgrm, pkg, f),
		Type:      valuetypes.FUNC,
		TypeName:  string(valuetypes.FUNC.TypeName()),
	}
}

func displayCXStruct(prgrm *ast.CXProgram, s *ast.CXStruct) ExportedSymbol {
	return ExportedSymbol{
		Name:      string(prgrm.CXProgramNameText(s.NameGid)),
		Signature: structSignatureText(prgrm, s),
		Type:      valuetypes.STRUCT,
		TypeName:  "struct",
	}
}

func displayCXGlobal(prgrm *ast.CXProgram, glbl *ast.CXTypeSignature) ExportedSymbol {
	glblType := valuetypes.Code(1)

	switch glbl.Type {
	case ast.TypeAtomic:
		glblType = valuetypes.Code(glbl.Meta)
	case ast.TypePointerAtomic:
		glblType = valuetypes.Code(glbl.Meta)
	case ast.TypeArrayAtomic:
		arrDetails := prgrm.CXTypeSignatureArrayFromArrayGet(glbl.Meta)
		glblType = valuetypes.Code(arrDetails.Meta)
	case ast.TypePointerArrayAtomic:
		arrDetails := prgrm.CXTypeSignatureArrayFromArrayGet(glbl.Meta)
		glblType = valuetypes.Code(arrDetails.Meta)
	case ast.TypeSliceAtomic:
		arrDetails := prgrm.CXTypeSignatureArrayFromArrayGet(glbl.Meta)
		glblType = valuetypes.Code(arrDetails.Meta)
	case ast.TypeCXArgumentDeprecate:
		arg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(glbl.Meta))
		glblType = arg.Type
	}
	return ExportedSymbol{
		Name:      string(prgrm.CXProgramNameText(glbl.NameGid)),
		Signature: nil,
		Type:      glblType,
		TypeName:  string(glblType.TypeName()),
	}
}

func isExported(s string) bool {
	if len(s) == 0 {
		return false
	}
	return unicode.IsUpper(rune(s[0]))
}
