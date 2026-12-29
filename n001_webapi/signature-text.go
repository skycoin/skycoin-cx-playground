package webapi

import (
	"fmt"
	"strings"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// literalNameText stands for a parameter without a name.
const literalNameText = "*lit"

// functionSignatureText is a function as "func name(a i32) (b i32)".
func functionSignatureText(prgrm *ast.CXProgram, pkg *ast.CXPackage, f *ast.CXFunction) string {
	return fmt.Sprintf("func %s(%s) (%s)", prgrm.CXProgramNameText(f.NameGid),
		parameterListText(prgrm, pkg, f.InputsGet(prgrm)), parameterListText(prgrm, pkg, f.OutputsGet(prgrm)))
}

func parameterListText(prgrm *ast.CXProgram, pkg *ast.CXPackage, parameters []ast.CXTypeSignatureIndex) string {
	texts := make([]string, len(parameters))
	for index, parameterIndex := range parameters {
		parameter := prgrm.CXTypeSignatureFromArrayGet(parameterIndex)
		imported := ast.CXPackageIndex(pkg.Index) != parameter.Package
		var name string
		if parameter.Type == ast.TypeCXArgumentDeprecate {
			argument := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(parameter.Meta))
			name = string(ast.FormattedNameGet(prgrm, argument, imported, pkg))
		} else {
			name = string(prgrm.CXProgramNameText(parameter.NameGid))
			if name == "" {
				name = literalNameText
			}
			if imported {
				name = fmt.Sprintf("%s.%s", prgrm.CXProgramNameText(pkg.NameGid), name)
			}
		}
		texts[index] = fmt.Sprintf("%s %s", name, ast.FormattedTypeGet(prgrm, parameter))
	}
	return strings.Join(texts, ", ")
}

// structSignatureText is a struct as "name struct { field i32; }".
func structSignatureText(prgrm *ast.CXProgram, s *ast.CXStruct) string {
	fields := ""
	for _, fieldIndex := range s.Fields {
		field := prgrm.CXTypeSignatureFromArrayGet(fieldIndex)
		fields += fmt.Sprintf(" %s %s;", prgrm.CXProgramNameText(field.NameGid), ast.FormattedTypeGet(prgrm, field))
	}
	return fmt.Sprintf("%s struct {%s }", prgrm.CXProgramNameText(s.NameGid), fields)
}
