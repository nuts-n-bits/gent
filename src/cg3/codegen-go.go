package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

// golang (.go)

//go:embed runtime.go
var cgGoLib string

func cgProgramGolang(chkProgram ChkProgram, cgctx CgContext, packageName string) string {
	var b strings.Builder
	write := func(indentCount int, s string) {
		b.WriteString(strings.Repeat(cgctx.indent, indentCount) + s)
	}
	libNoPkgName := strings.Replace(cgGoLib, "package main\n\n", "", 1)
	write(0, "package "+packageName+"\n\n")
	libSplit := strings.Split(libNoPkgName, "\n")
	delimiterIndex := slices.Index(libSplit, "// DO NOT CHANGE THIS LINE *** DELIMITER LINE *** DO NOT CHANGE")
	libImport := strings.Join(strings.Split(libNoPkgName, "\n")[0:delimiterIndex], "\n")
	libRest := strings.Join(strings.Split(libNoPkgName, "\n")[delimiterIndex+1:], "\n")
	write(0, libImport)
	for _, chkCommand := range chkProgram.commands {
		fragment := cgCommandGolang(chkCommand, cgctx)
		multiWr(write, 0, "", fragment, "")
	}
	write(0, libRest)
	return b.String()
}

func cgCommandGolang(chkCommand ChkCommandDef, cgctx CgContext) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(cgctx.indent, indentCount)+s)
	}
	commandProgNameGoPascal := hfcgGoBannedWordsMangle(hfNormalizedToPascal(chkCommand.commandProgName))
	write(0, "type "+commandProgNameGoPascal+" struct {")
	if chkCommand.argExists {
		typeExpr := hfcgGoType(chkCommand.argBaseType, chkCommand.argModifier)
		write(1, "Args "+typeExpr+";")
	}
	for _, lineDef := range chkCommand.optionDefs {
		if lineDef.isReserved {
			continue
		}
		fieldName := hfcgGoBannedWordsMangle(hfNormalizedToPascal(lineDef.progName))
		typeExpr := hfcgGoType(lineDef.baseType, lineDef.modifier)
		write(1, fieldName+" "+typeExpr)
	}
	write(0, "}\n")
	// end of struct definition, begin CoreParse()
	write(0, "func (a *"+commandProgNameGoPascal+") CoreParse(b Command) (missingFields string, err error) {")
	write(1, "missing := \"\";")
	if chkCommand.argExists {
		write(1, "var bArgs "+hfcgGoType(chkCommand.argBaseType, chkCommand.argModifier)+";")
		if chkCommand.argModifier == ModifierOptional && true {
			write(1, "if len(b.args) > 0 {")
			write(2, "t := b.args[0];")
			write(2, "bArgs = &t")
			write(1, "}")
		} else if chkCommand.argModifier == ModifierRequired {
			write(1, "if len(b.args) == 0 {")
			write(2, `missing += "args;";`)
			write(1, "}")
			write(1, "bArgs = b.args[0];")
		} else { // repeated
			write(1, "bArgs = b.args;")

		}
	}
	for _, lineDef := range chkCommand.optionDefs {
		if lineDef.isReserved {
			continue
		}
		typeExpr := hfcgGoType(lineDef.baseType, lineDef.modifier)
		initExpr := hfcgGoInitExpr(lineDef.baseType, lineDef.modifier)
		write(1, "var b"+hfNormalizedToPascal(lineDef.progName)+" "+typeExpr+" = "+initExpr+";")
		write(1, "var c"+hfNormalizedToPascal(lineDef.progName)+" int = 0;")
	}
	// check command name match
	write(1, `if b.command != "`+chkCommand.commandName+`" {`)
	write(2, `return missing, fmt.Errorf("command name mismatch");`)
	write(1, "}")
	// big for-switch
	write(1, "for i:=0; i<len(b.options); i+=2 {")
	write(2, "switch b.options[i] {")
	for _, lineDef := range chkCommand.optionDefs {
		if lineDef.isReserved {
			continue
		}
		fieldName := hfcgGoBannedWordsMangle(hfNormalizedToPascal(lineDef.progName))
		if lineDef.longName != "" {
			write(2, fmt.Sprintf(`case "%s", "%s":`, lineDef.shortName, lineDef.longName))
		} else {
			write(2, `case "`+lineDef.shortName+`": `)
		}
		write(3, hfcgGoFieldUpdate(lineDef))
		write(3, "c"+fieldName+" += 1;")
	}
	write(2, "}")
	write(1, "}")
	// end big switch, begin checking required fields
	for _, lineDef := range chkCommand.optionDefs {
		if lineDef.isReserved {
			continue
		}
		if lineDef.modifier == ModifierRequired {
			fieldName := "c" + hfcgGoBannedWordsMangle(hfNormalizedToPascal(lineDef.progName))
			write(1, "if "+fieldName+" < 1 {")
			write(2, `missing += "`+lineDef.shortName+" "+lineDef.longName+`;";`)
			write(1, "}")
		}
	}
	// end checking required. begin repopulating
	if chkCommand.argExists {
		write(1, "a.Args = bArgs; ")
	}
	for _, lineDef := range chkCommand.optionDefs {
		if lineDef.isReserved {
			continue
		}
		fieldName1 := hfcgGoBannedWordsMangle(hfNormalizedToPascal(lineDef.progName))
		fieldName2 := "b" + hfcgGoBannedWordsMangle(hfNormalizedToPascal(lineDef.progName))
		write(1, "a."+fieldName1+" = "+fieldName2+";")
	}
	write(1, "return missing, nil;")
	write(0, "}\n")
	// end of CoreParse(), begin CoreEncode()
	write(0, "func (a "+commandProgNameGoPascal+") CoreEncode() Command {")
	write(1, "args := []string{};")
	write(1, "options := []string{};")
	if chkCommand.argExists {
		if chkCommand.argModifier == ModifierRequired && true {
			write(1, "args = append(args, a.Args);")
		} else if chkCommand.argModifier == ModifierOptional {
			write(1, "if a.Args != nil {")
			write(2, "args[0] = *a.Args;")
			write(1, "}")
		} else {
			write(1, "args = a.Args;\n")
		}
	}

	for _, lineDef := range chkCommand.optionDefs {
		if lineDef.isReserved {
			continue
		}
		fieldName := hfcgGoBannedWordsMangle(hfNormalizedToPascal(lineDef.progName))
		if lineDef.baseType == BaseTypeFlag {
			write(1, "if a."+fieldName+" {  // flag")
			write(2, `options = append(options, "`+lineDef.shortName+`", "");`)
			write(1, "}")
		} else if lineDef.modifier == ModifierOptional {
			write(1, "if a."+fieldName+" != nil {")
			write(2, `options = append(options, "`+lineDef.shortName+`", *a.`+fieldName+");")
			write(1, "}")
		} else if lineDef.modifier == ModifierRepeated {
			write(1, `for _, e := range a.`+fieldName+" {")
			write(2, `options = append(options, "`+lineDef.shortName+`", e);`)
			write(1, "}")
		} else {
			write(1, `options = append(options, "`+lineDef.shortName+`", a.`+fieldName+");")
		}
	}
	write(1, "return Command{")
	write(2, `command: "`+chkCommand.commandName+`",`)
	write(2, "args: args,")
	write(2, "options: options,")
	write(1, "};")
	write(0, "}\n")
	// end of CoreEncode(), begin Parse ()
	write(0, "func (a *"+commandProgNameGoPascal+") Parse(b string) (missingFields string, err error) {")
	write(1, "cmds, _, err := CcCore.CoreDynParse(b);")
	write(1, "if err != nil {")
	write(2, "return \"\", err;")
	write(1, "}")
	write(1, "if len(cmds) != 1 {")
	write(2, "return \"\", fmt.Errorf(\"expected exactly 1 command line\");")
	write(1, "}")
	write(1, "return a.CoreParse(cmds[0]);")
	write(0, "}\n")
	// end of Parse(), begin Write()
	write(0, "func (a "+commandProgNameGoPascal+") Write() string {")
	write(1, "return CcCore.CoreDynEncode(a.CoreEncode());")
	write(0, "}\n")
	// end of Write()
	return b
}

// helper functions
func hfcgGoType(baseType Builtin, modifier Modifier) string {
	var t string
	var m string
	switch modifier {
	case ModifierOptional:
		m = "*"
	case ModifierRequired:
		m = ""
	case ModifierRepeated:
		m = "[]"
	}
	switch baseType {
	case BaseTypeUdecimal, BaseTypeDecimal, BaseTypeString, BaseTypeBase64:
		t = m + "string"
	case BaseTypeFlag:
		t = "bool"
	default:
		t = m + "string"
	}
	return t
}

func hfcgGoInitExpr(baseType Builtin, modifier Modifier) string {
	var initExpr string
	switch baseType {
	case BaseTypeUdecimal, BaseTypeDecimal, BaseTypeString, BaseTypeBase64:
		initExpr = "\"\""
	case BaseTypeFlag:
		return "false"
	default:
		initExpr = "\"\""
	}
	switch modifier {
	case ModifierOptional:
		return "nil"
	case ModifierRequired:
		return initExpr
	case ModifierRepeated:
		return "make(" + hfcgGoType(baseType, modifier) + ", 0)"
	default:
		return initExpr
	}
}

func hfcgGoFieldUpdate(lineDef ChkOptionDef) string {
	progName := "b" + hfNormalizedToPascal(lineDef.progName)
	if lineDef.baseType == BaseTypeFlag {
		return progName + " = true;"
	} else if lineDef.modifier == ModifierRepeated {
		return progName + " = append(" + progName + ", b.options[i+1]);"
	} else if lineDef.modifier == ModifierOptional {
		return progName + " = &b.options[i+1];"
	} else {
		return progName + " = b.options[i+1];"
	}
}

func hfcgGoBannedWordsMangle(ident string) string {
	switch ident {
	case "break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range", "return", "select", "struct", "switch", "type", "var":
		return ident + "_"
	}
	return hfcgOtherBannedWordsMangle(ident)
}
