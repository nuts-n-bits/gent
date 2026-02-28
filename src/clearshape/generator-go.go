package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed runtime/lib-golang.go
var cggoLib string

func cggoProgram(fltProgram FltProgram, indent string, newline string, packageName string) string {
	var b strings.Builder
	write := func(indentCount int, s string) {
		b.WriteString(strings.Repeat(indent, indentCount) + s + newline)
	}
	write(0, "package "+packageName+"\n")
	libNoPkgName := strings.Replace(cggoLib, "package WHATPACKAGENAME\n\n", "", 1)
	libSplit := strings.Split(libNoPkgName, "\n")
	delimiterIndex := slices.Index(libSplit, "// *** HELLO *** KITTY *** DELIMITER *** DO NOT CHANGE THIS LINE ***")
	libImport := strings.Join(strings.Split(libNoPkgName, "\n")[0:delimiterIndex], "\n")
	libRest := strings.Join(strings.Split(libNoPkgName, "\n")[delimiterIndex+1:], "\n")
	write(0, libImport)
	for topIdent, typeExpr := range fltProgram.TopTypes {
		topIdent = cggoBannedWordsMangle(topIdent)
		typeExprLines := cggoTopLevelTypeExpr(typeExpr, indent)
		multiWr(write, 0, "type "+topIdent+" ", typeExprLines, "")
		write(0, "")
	}
	for topIdent, tlt := range fltProgram.TopTypes {
		topIdent = cgtsBannedWordsMangle(topIdent)
		// func (a *topIdent) fromJsonCore(b string) _err { ... }
		typeParserJson := cggoTopTypeParserJson(topIdent, tlt, indent)
		multiWr(write, 0, "", typeParserJson, "")
		write(0, "")
		write(0, "func (a *"+topIdent+") FromJson(b string) _err {")
		write(1, "d := json.NewDecoder(strings.NewReader(b))")
		write(1, "d.UseNumber()")
		write(1, "var obj any")
		write(1, "if err := d.Decode(&obj); err != nil {")
		write(2, `return _newerr(err.Error(), nil)`)
		write(1, "}")
		write(1, "return a.fromJsonCore(obj)")
		write(0, "}")
		write(0, "")
		typeWriterJson := cggoTopTypeWriterJson(topIdent, tlt, indent)
		multiWr(write, 0, "", typeWriterJson, "")
		write(0, "")
		typeParserBinary := cggoTopTypeParserBinary(topIdent, tlt, indent)
		multiWr(write, 0, "", typeParserBinary, "")
		write(0, "")
	}
	write(0, libRest)
	return b.String()
}

func cggoTopTypeParserJson(topIdent string, topTypeExpr FltTopLevelTypeExpr, indent string) []string {
	if topTypeExpr.OneofBuiltin != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		write(0, "func (a *"+topIdent+") fromJsonCore(b any) _err {")
		multiWr(write, 1, "res, err := ", cggoBuiltinParserJson(*topTypeExpr.OneofBuiltin, indent), "(b)")
		write(1, "if err != nil {")
		write(2, `return _newerr("error while parsing builtin type", err)`)
		write(1, "}")
		write(1, "*a = "+topIdent+"(res)")
		write(1, "return nil")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofEnum != nil {
		return cggoTopEnumParserJson(topIdent, *topTypeExpr.OneofEnum, indent)
	} else if topTypeExpr.OneofListof != nil {
		return cggoTopListParserJson(topIdent, *topTypeExpr.OneofListof, indent)
	} else if topTypeExpr.OneofMapof != nil {
		return cggoTopMapParserJson(topIdent, *topTypeExpr.OneofMapof, indent)
	} else if topTypeExpr.OneofStruct != nil {
		return cggoTopStructParserJson(topIdent, *topTypeExpr.OneofStruct, indent)
	} else if topTypeExpr.OneofTokenIdent != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		write(0, "func (a *"+topIdent+") fromJsonCore(b any) _err {")
		write(1, "var ret "+topTypeExpr.OneofTokenIdent.Data)
		write(1, "err := ret.fromJsonCore(b)")
		write(1, "*a = "+topIdent+"(ret)")
		write(1, "return err")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofTuple != nil {
		return cggoTopTupleParserJson(topIdent, *topTypeExpr.OneofTuple, indent)
	} else {
		panic("unreachable")
	}
	//return []string{"UNIMPLEMENTED"}
}

func cggoTopTypeParserBinary(topIdent string, topTypeExpr FltTopLevelTypeExpr, indent string) []string {
	if topTypeExpr.OneofBuiltin != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		write(0, "func (a *"+topIdent+") FromBinary(b []byte) _err {")
		multiWr(write, 1, "res, err := ", cggoBuiltinParserBinary(*topTypeExpr.OneofBuiltin, indent), "(b)")
		write(1, "if err != nil {")
		write(2, `return _newerr("error while parsing builtin type", err)`)
		write(1, "}")
		write(1, "*a = "+topIdent+"(res)")
		write(1, "return nil")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofEnum != nil {
		return cggoTopEnumParserBinary(topIdent, *topTypeExpr.OneofEnum, indent)
	} else if topTypeExpr.OneofListof != nil {
		return cggoTopListParserBinary(topIdent, *topTypeExpr.OneofListof, indent)
	} else if topTypeExpr.OneofMapof != nil {
		return cggoTopMapParserBinary(topIdent, *topTypeExpr.OneofMapof, indent)
	} else if topTypeExpr.OneofStruct != nil {
		return cggoTopStructParserBinary(topIdent, *topTypeExpr.OneofStruct, indent)
	} else if topTypeExpr.OneofTokenIdent != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		write(0, "func (a *"+topIdent+") FromBinary(b []byte) _err {")
		write(1, "var ret "+topTypeExpr.OneofTokenIdent.Data)
		write(1, "err := ret.FromBinary(b)")
		write(1, "*a = "+topIdent+"(ret)")
		write(1, "return err")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofTuple != nil {
		return cggoTopTupleParserBinary(topIdent, *topTypeExpr.OneofTuple, indent)
	} else {
		panic("unreachable")
	}
	//return []string{"UNIMPLEMENTED"}
}

func cggoTopTypeWriterJson(topIdent string, topTypeExpr FltTopLevelTypeExpr, indent string) []string {
	if topTypeExpr.OneofBuiltin != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		typeExpr := cggoTopLevelTypeExpr(topTypeExpr, indent)
		write(0, "func (a *"+topIdent+") ToJson() (string, _err) {")
		multiWr2(write, 1, "return ", cggoBuiltinWriterJson(*topTypeExpr.OneofBuiltin, indent), "(", typeExpr, "(*a))")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofEnum != nil {
		return cggoTopEnumWriterJson(topIdent, *topTypeExpr.OneofEnum, indent)
	} else if topTypeExpr.OneofListof != nil {
		return cggoTopListWriterJson(topIdent, *topTypeExpr.OneofListof, indent)
	} else if topTypeExpr.OneofMapof != nil {
		return cggoTopMapWriterJson(topIdent, *topTypeExpr.OneofMapof, indent)
	} else if topTypeExpr.OneofStruct != nil {
		return cggoTopStructWriterJson(topIdent, *topTypeExpr.OneofStruct, indent)
	} else if topTypeExpr.OneofTokenIdent != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		typeExpr := cggoTopLevelTypeExpr(topTypeExpr, indent)
		write(0, "func (a *"+topIdent+") ToJson() (string, _err) {")
		multiWr(write, 1, "t := ", typeExpr, "(*a)")
		write(1, "return t.ToJson()")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofTuple != nil {
		return cggoTopTupleWriterJson(topIdent, *topTypeExpr.OneofTuple, indent)
	} else {
		panic("unreachable")
	}
	//return []string{"UNIMPLEMENTED"}
}

func cggoTopTypeWriterBinary(topIdent string, topTypeExpr FltTopLevelTypeExpr, indent string) []string {
	if topTypeExpr.OneofBuiltin != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		typeExpr := cggoTopLevelTypeExpr(topTypeExpr, indent)
		write(0, "func (a *"+topIdent+") ToBinary() ([]byte, _err) {")
		multiWr2(write, 1, "return ", cggoBuiltinWriterBinary(*topTypeExpr.OneofBuiltin, indent), "(", typeExpr, "(*a))")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofEnum != nil {
		//return cggoTopEnumWriterBinary(topIdent, *topTypeExpr.OneofEnum, indent)
		return []string{"UNIMPLEMENTED_OneofEnum"}
	} else if topTypeExpr.OneofListof != nil {
		//return cggoTopListWriterBinary(topIdent, *topTypeExpr.OneofListof, indent)
		return []string{"UNIMPLEMENTED_OneofListof"}
	} else if topTypeExpr.OneofMapof != nil {
		//return cggoTopMapWriterBinary(topIdent, *topTypeExpr.OneofMapof, indent)
		return []string{"UNIMPLEMENTED_OneofMapof"}
	} else if topTypeExpr.OneofStruct != nil {
		//return cggoTopStructWriterBinary(topIdent, *topTypeExpr.OneofStruct, indent)
		return []string{"UNIMPLEMENTED_OneofStruct"}
	} else if topTypeExpr.OneofTokenIdent != nil {
		b := []string{}
		write := func(indentCount int, s string) { b = append(b, strings.Repeat(indent, indentCount)+s) }
		typeExpr := cggoTopLevelTypeExpr(topTypeExpr, indent)
		write(0, "func (a *"+topIdent+") ToBinary() (string, _err) {")
		multiWr(write, 1, "t := ", typeExpr, "(*a)")
		write(1, "return t.ToBinary()")
		write(0, "}")
		return b
	} else if topTypeExpr.OneofTuple != nil {
		//return cggoTopTupleWriterBinary(topIdent, *topTypeExpr.OneofTuple, indent)
		return []string{"UNIMPLEMENTED_OneofTuple"}
	} else {
		panic("unreachable")
	}
	//return []string{"UNIMPLEMENTED"}
}

func cggoBuiltinParserJson(builtinType BuiltinType, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if builtinType == BuiltinTypeString && true {
		write(0, `_parseString`)
	} else if builtinType == BuiltinTypeBoolean {
		write(0, `_parseBoolean`)
	} else if builtinType == BuiltinTypeInt64 {
		write(0, `_parseInt64`)
	} else if builtinType == BuiltinTypeUint64 {
		write(0, `_parseUint64`)
	} else if builtinType == BuiltinTypeFloat64 {
		write(0, `_parseFloat64`)
	} else if builtinType == BuiltinTypeNull {
		write(0, `_parseNull`)
	} else if builtinType == BuiltinTypeBinary {
		write(0, `_parseBinary`)
	} else {
		panic("unreachable")
	}
	return b
}

func cggoBuiltinParserBinary(builtinType BuiltinType, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if builtinType == BuiltinTypeString && true {
		write(0, `_binParseString`)
	} else if builtinType == BuiltinTypeBoolean {
		write(0, `_binParseBoolean`)
	} else if builtinType == BuiltinTypeInt64 {
		write(0, `_binParseInt64`)
	} else if builtinType == BuiltinTypeUint64 {
		write(0, `_binParseUint64`)
	} else if builtinType == BuiltinTypeFloat64 {
		write(0, `_binParseFloat64`)
	} else if builtinType == BuiltinTypeNull {
		write(0, `_binParseNull`)
	} else if builtinType == BuiltinTypeBinary {
		write(0, `_binParseBinary`)
	} else {
		panic("unreachable")
	}
	return b
}

func cggoBuiltinWriterJson(builtinType BuiltinType, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if builtinType == BuiltinTypeString && true {
		write(0, `_writeString`)
	} else if builtinType == BuiltinTypeBoolean {
		write(0, `_writeBoolean`)
	} else if builtinType == BuiltinTypeInt64 {
		write(0, `_writeInt64`)
	} else if builtinType == BuiltinTypeUint64 {
		write(0, `_writeUint64`)
	} else if builtinType == BuiltinTypeFloat64 {
		write(0, `_writeFloat64`)
	} else if builtinType == BuiltinTypeNull {
		write(0, `_writeNull`)
	} else if builtinType == BuiltinTypeBinary {
		write(0, `_writeBinary`)
	} else {
		panic("unreachable")
	}
	return b
}

func cggoBuiltinWriterBinary(builtinType BuiltinType, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if builtinType == BuiltinTypeString && true {
		write(0, `_binWriteString`)
	} else if builtinType == BuiltinTypeBoolean {
		write(0, `_binWriteBoolean`)
	} else if builtinType == BuiltinTypeInt64 {
		write(0, `_binWriteInt64`)
	} else if builtinType == BuiltinTypeUint64 {
		write(0, `_binWriteUint64`)
	} else if builtinType == BuiltinTypeFloat64 {
		write(0, `_binWriteFloat64`)
	} else if builtinType == BuiltinTypeNull {
		write(0, `_binWriteNull`)
	} else if builtinType == BuiltinTypeBinary {
		write(0, `_binWriteBinary`)
	} else {
		panic("unreachable")
	}
	return b
}

func cggoTopStructParserJson(topIdent string, lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") fromJsonCore(b any) _err {")
	write(1, "bMap, err := _parseJsonObject(b)")
	write(1, "if err != nil {")
	write(2, "return err")
	write(1, "}")
	linesWithoutReserved := hfSkipReservedFltStructOrEnumLines(lines)
	for _, line := range linesWithoutReserved {
		camelIdent := cggoBannedWordsMangle(hfNormalizedToCamel(line.ProgName))
		innerLines := cggoInnerTypeExpr(line.TypeExpr, indent)
		if line.Omittable {
			multiWr(write, 1, "var "+camelIdent+" *", innerLines, "")
		} else {
			multiWr(write, 1, "var "+camelIdent+" ", innerLines, "")
		}
	}
	for _, line := range linesWithoutReserved {
		camelIdent := cggoBannedWordsMangle(hfNormalizedToCamel(line.ProgName))
		pascalIdent := cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		innerTypeParser := cggoInnerTypeParserJson(line.TypeExpr, indent, "parsed", "err", "t0")
		write(1, "if v, ok := bMap["+cggoEncodeString(line.WireName)+"]; ok {")
		write(2, "// parse v into "+camelIdent+" here")
		multiWr(write, 2, "", innerTypeParser, "")
		write(2, "if err != nil {")
		write(3, fmt.Sprintf(`return _newerr("error when parsing field %s (wire name '"+%s+"')", err)`, pascalIdent, cggoEncodeString(line.WireName)))
		write(2, "}")
		if line.Omittable {
			write(2, camelIdent+" = &parsed")
		} else {
			write(2, camelIdent+" = parsed")
		}
		if !line.Omittable {
			write(1, "} else {")
			write(2, fmt.Sprintf(`return _newerr("missing required field %s (wire name '"+%s+"')", nil)`, pascalIdent, cggoEncodeString(line.WireName)))
		}
		write(1, "}")
	}
	for _, line := range linesWithoutReserved {
		camelIdent := cggoBannedWordsMangle(hfNormalizedToCamel(line.ProgName))
		pascalIdent := cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		write(1, "a."+pascalIdent+" = "+camelIdent)
	}
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopStructParserBinary(topIdent string, lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") FromBinary(b []byte) _err {")
	write(1, "bMap, err := _delimitBinaryStruct(b)")
	write(1, "if err != nil {")
	write(2, "return err")
	write(1, "}")
	linesWithoutReserved := hfSkipReservedFltStructOrEnumLines(lines)
	for _, line := range linesWithoutReserved {
		camelIdent := cggoBannedWordsMangle(hfNormalizedToCamel(line.ProgName))
		innerLines := cggoInnerTypeExpr(line.TypeExpr, indent)
		if line.Omittable {
			multiWr(write, 1, "var "+camelIdent+" *", innerLines, "")
		} else {
			multiWr(write, 1, "var "+camelIdent+" ", innerLines, "")
		}
	}
	for _, line := range linesWithoutReserved {
		camelIdent := cggoBannedWordsMangle(hfNormalizedToCamel(line.ProgName))
		pascalIdent := cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		innerTypeParser := cggoInnerTypeParserBinary(line.TypeExpr, indent, "parsed", "err", "t0", "v")
		write(1, "if v, ok := bMap["+cggoEncodeString(line.WireName)+"]; ok {")
		write(2, "// parse v into "+camelIdent+" here")
		multiWr(write, 2, "", innerTypeParser, "")
		write(2, "if err != nil {")
		write(3, fmt.Sprintf(`return _newerr("error when parsing field %s (wire name '"+%s+"')", err)`, pascalIdent, cggoEncodeString(line.WireName)))
		write(2, "}")
		if line.Omittable {
			write(2, camelIdent+" = &parsed")
		} else {
			write(2, camelIdent+" = parsed")
		}
		if !line.Omittable {
			write(1, "} else {")
			write(2, fmt.Sprintf(`return _newerr("missing required field %s (wire name '"+%s+"')", nil)`, pascalIdent, cggoEncodeString(line.WireName)))
		}
		write(1, "}")
	}
	for _, line := range linesWithoutReserved {
		camelIdent := cggoBannedWordsMangle(hfNormalizedToCamel(line.ProgName))
		pascalIdent := cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		write(1, "a."+pascalIdent+" = "+camelIdent)
	}
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopStructWriterJson(topIdent string, lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") ToJson() (string, _err) {")
	write(1, "b := strings.Builder{}")
	write(1, `b.WriteString("{")`)
	linesWithoutReserved := hfSkipReservedFltStructOrEnumLines(lines)
	for i, line := range linesWithoutReserved {
		pascalIdent := cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		if line.Omittable {
			write(1, "if a."+pascalIdent+" != nil {")
			write(2, "v := *a."+pascalIdent)
		} else {
			write(1, "if true {")
			write(2, "v := a."+pascalIdent)
		}
		write(2, "wireName := "+cggoEncodeString(line.WireName))
		write(2, "wireNameMarshalled, err := _writeString(wireName)")
		write(2, "if err != nil {")
		write(3, `return "{}", _newerr("error while writing wire name for field `+pascalIdent+`", err)`)
		write(2, "}")
		innerParserLines := cggoInnerTypeWriterJson(line.TypeExpr, indent, "innerJson", "err", "t0")
		multiWr(write, 2, "", innerParserLines, "")
		write(2, "if err != nil {")
		write(3, `return "{}", _newerr("error while writing field `+pascalIdent+`", err)`)
		write(2, "}")
		if i == 0 {
			write(2, `b.WriteString(wireNameMarshalled + ":" + innerJson)`)
		} else {
			write(2, `b.WriteString("," + wireNameMarshalled + ":" + innerJson)`)
		}
		write(1, "}")
	}
	write(1, `b.WriteString("}")`)
	write(1, "return b.String(), nil")
	write(0, "}")
	return b
}

func cggoTopEnumParserJson(topIdent string, lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") fromJsonCore(b any) _err {")
	write(1, "bMap, err := _parseJsonObject(b)")
	write(1, "if err != nil {")
	write(2, "return err")
	write(1, "}")
	write(1, "if len(bMap) != 1 {")
	write(2, `return _newerr("expected exactly 1 field in an enum object", nil)`)
	write(1, "}")
	write(1, "for k, v := range bMap {")
	write(2, "switch k {")
	linesWithoutReserved := hfSkipReservedFltStructOrEnumLines(lines)
	for _, line := range linesWithoutReserved {
		pascalIdent := "Oneof" + cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		write(2, "case "+cggoEncodeString(line.WireName)+": ")
		innerParserLines := cggoInnerTypeParserJson(line.TypeExpr, indent, "parsed", "err", "t0")
		multiWr(write, 3, "", innerParserLines, "")
		write(3, "if err != nil {")
		write(4, fmt.Sprintf(`return _newerr("error while parsing variant %s (wire name '" + %s + "')", err)`, pascalIdent, cggoEncodeString(line.WireName)))
		write(3, "}")
		write(3, "a."+pascalIdent+" = &parsed")
	}
	write(2, "default: ")
	write(3, `return _newerr("unknown variant identifier while parsing enum", nil)`) // TODO: report expected enum variants
	write(2, "}")
	write(1, "}")
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopEnumParserBinary(topIdent string, lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") FromBinary(b []byte) _err {")
	write(1, "bMap, err := _delimitBinaryStruct(b)")
	write(1, "if err != nil {")
	write(2, "return err")
	write(1, "}")
	write(1, "if len(bMap) != 1 {")
	write(2, `return _newerr("expected exactly 1 field in an enum object", nil)`)
	write(1, "}")
	write(1, "for k, v := range bMap {")
	write(2, "switch k {")
	linesWithoutReserved := hfSkipReservedFltStructOrEnumLines(lines)
	for _, line := range linesWithoutReserved {
		pascalIdent := "Oneof" + cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		write(2, "case "+cggoEncodeString(line.WireName)+": ")
		innerParserLines := cggoInnerTypeParserBinary(line.TypeExpr, indent, "parsed", "err", "t0", "v")
		multiWr(write, 3, "", innerParserLines, "")
		write(3, "if err != nil {")
		write(4, fmt.Sprintf(`return _newerr("error while parsing variant %s (wire name '" + %s + "')", err)`, pascalIdent, cggoEncodeString(line.WireName)))
		write(3, "}")
		write(3, "a."+pascalIdent+" = &parsed")
	}
	write(2, "default: ")
	write(3, `return _newerr("unknown variant identifier while parsing enum", nil)`) // TODO: report expected enum variants
	write(2, "}")
	write(1, "}")
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopEnumWriterJson(topIdent string, lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") ToJson() (string, _err) {")
	linesWithoutReserved := hfSkipReservedFltStructOrEnumLines(lines)
	for i, line := range linesWithoutReserved {
		pascalIdent := "Oneof" + cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		if i == 0 {
			write(1, "if a."+pascalIdent+" != nil {")
		} else {
			write(1, "} else if a."+pascalIdent+" != nil {")
		}
		write(2, "v := *a."+pascalIdent)
		innerParserLines := cggoInnerTypeWriterJson(line.TypeExpr, indent, "innerJson", "err", "t0")
		multiWr(write, 2, "", innerParserLines, "")
		write(2, "if err != nil {")
		write(3, `return "{}", _newerr("error while writing enum variant `+pascalIdent+`", err)`)
		write(2, "}")
		write(2, "wireNameMarshalled, err := _writeString("+cggoEncodeString(line.WireName)+")")
		write(2, "if err != nil {")
		write(3, `return "{}", _newerr("error while writing wire name for enum variant `+pascalIdent+`", err)`)
		write(2, "}")
		write(2, `return "{" + wireNameMarshalled + ":" + innerJson + "}", nil`)
	}
	write(1, "} else {")
	write(2, `return "{}", _newerr("enum is unset", nil)`) // TODO: report expected enum variants
	write(1, "}")
	write(0, "}")
	return b
}

func cggoTopListParserJson(topIdent string, innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") fromJsonCore(b any) _err {")
	listParserLines := cggoListParserJson(innerType, indent)
	multiWr(write, 1, "listParser := ", listParserLines, "")
	write(1, "parsed, err := listParser(b)")
	write(1, "if err != nil {")
	write(2, `return _newerr("error while parsing list", err)`)
	write(1, "}")
	write(1, "*a = parsed")
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopListParserBinary(topIdent string, innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") FromBinary(b []byte) _err {")
	listParserLines := cggoListParserBinary(innerType, indent)
	multiWr(write, 1, "listParser := ", listParserLines, "")
	write(1, "parsed, err := listParser(b)")
	write(1, "if err != nil {")
	write(2, `return _newerr("error while parsing list", err)`)
	write(1, "}")
	write(1, "*a = parsed")
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopListWriterJson(topIdent string, innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") ToJson() (string, _err) {")
	listWriterLines := cggoListWriterJson(innerType, indent)
	multiWr(write, 1, "listWriter := ", listWriterLines, "")
	write(1, "listJson, err := listWriter(*a)")
	write(1, "if err != nil {")
	write(2, `return "[]", _newerr("error while writing top level list", err)`)
	write(1, "}")
	write(1, "return listJson, nil")
	write(0, "}")
	return b
}

func cggoListParserJson(innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	innerTypeLines := cggoInnerTypeExpr(innerType, indent)
	multiWr(write, 0, "func (a any) ([]", innerTypeLines, ", _err) {")
	write(1, "list, err := _parseJsonList(a)")
	write(1, "if err != nil {")
	multiWr(write, 2, "return []", innerTypeLines, `{}, _newerr("error parsing list", err)`)
	write(1, "}")
	multiWr(write, 1, "ret := []", innerTypeLines, "{}")
	write(1, "for i, v := range list {")
	innerParserLines := cggoInnerTypeParserJson(innerType, indent, "parsed", "err", "t0")
	multiWr(write, 2, "", innerParserLines, "")
	write(2, "if err != nil {")
	write(3, "iStr := strconv.Itoa(i)")
	multiWr(write, 3, "return []", innerTypeLines, `{}, _newerr("error parsing item " + iStr + " inside list", err)`)
	write(2, "}")
	write(2, "ret = append(ret, parsed)")
	write(1, "}")
	write(1, "return ret, nil")
	write(0, "}")
	return b
}

func cggoListParserBinary(innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	innerTypeLines := cggoInnerTypeExpr(innerType, indent)
	multiWr(write, 0, "func (a []byte) ([]", innerTypeLines, ", _err) {")
	write(1, "list, err := _delimitBinaryList(a)")
	write(1, "if err != nil {")
	multiWr(write, 2, "return []", innerTypeLines, `{}, _newerr("error delimiting binary list", err)`)
	write(1, "}")
	multiWr(write, 1, "ret := []", innerTypeLines, "{}")
	write(1, "for i, v := range list {")
	innerParserLines := cggoInnerTypeParserBinary(innerType, indent, "parsed", "err", "t0", "v")
	multiWr(write, 2, "", innerParserLines, "")
	write(2, "if err != nil {")
	write(3, "iStr := strconv.Itoa(i)")
	multiWr(write, 3, "return []", innerTypeLines, `{}, _newerr("error parsing item " + iStr + " inside list", err)`)
	write(2, "}")
	write(2, "ret = append(ret, parsed)")
	write(1, "}")
	write(1, "return ret, nil")
	write(0, "}")
	return b
}

func cggoListWriterJson(innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	innerTypeLines := cggoInnerTypeExpr(innerType, indent)
	innerTypeWriterLines := cggoInnerTypeWriterJson(innerType, indent, "innerJson", "err", "t0")
	multiWr(write, 0, "func (a []", innerTypeLines, ") (string, _err) {")
	write(1, "b := strings.Builder{}")
	write(1, `b.WriteString("[")`)
	write(1, "for i, ele := range a {")
	write(2, "v := ele")
	multiWr(write, 2, "", innerTypeWriterLines, "")
	write(2, "if err != nil {")
	write(3, `return "[]", _newerr("error while writing list", err)`)
	write(2, "}")
	write(2, "if i != 0 {")
	write(3, `b.WriteString(",")`)
	write(2, "}")
	write(2, "b.WriteString(innerJson)")
	write(1, "}")
	write(1, `b.WriteString("]")`)
	write(1, "return b.String(), nil")
	write(0, "}")
	return b
}

func cggoListWriterBinary(innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	innerTypeLines := cggoInnerTypeExpr(innerType, indent)
	innerTypeWriterLines := cggoInnerTypeWriterJson(innerType, indent, "innerBinary", "err", "t0")
	multiWr(write, 0, "func (a []", innerTypeLines, ") ([]byte, _err) {")
	write(1, "b := bytes.Builder{}")
	write(1, `b.WriteString("[")`)
	write(1, "for i, ele := range a {")
	write(2, "v := ele")
	multiWr(write, 2, "", innerTypeWriterLines, "")
	write(2, "if err != nil {")
	write(3, `return "[]", _newerr("error while writing list", err)`)
	write(2, "}")
	write(2, "if i != 0 {")
	write(3, `b.WriteString(",")`)
	write(2, "}")
	write(2, "b.WriteString(innerJson)")
	write(1, "}")
	write(1, `b.WriteString("]")`)
	write(1, "return b.String(), nil")
	write(0, "}")
	return b
}

func cggoTopMapParserJson(topIdent string, innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") fromJsonCore(b any) _err {")
	mapParserLines := cggoMapParserJson(innerType, indent)
	multiWr(write, 1, "mapParser := ", mapParserLines, "")
	write(1, "parsed, err := mapParser(b)")
	write(1, "if err != nil {")
	write(2, `return _newerr("error while parsing map", err)`)
	write(1, "}")
	write(1, "*a = parsed")
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopMapParserBinary(topIdent string, innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") FromBinary(b []byte) _err {")
	mapParserLines := cggoMapParserBinary(innerType, indent)
	multiWr(write, 1, "mapParser := ", mapParserLines, "")
	write(1, "parsed, err := mapParser(b)")
	write(1, "if err != nil {")
	write(2, `return _newerr("error while parsing map", err)`)
	write(1, "}")
	write(1, "*a = parsed")
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopMapWriterJson(topIdent string, innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") ToJson() (string, _err) {")
	mapWriterLines := cggoMapWriterJson(innerType, indent)
	multiWr(write, 1, "mapWriter := ", mapWriterLines, "")
	write(1, "innerJson, err := mapWriter(*a)")
	write(1, "if err != nil {")
	write(2, `return "{}", _newerr("error while writing map", err)`)
	write(1, "}")
	write(1, "return innerJson, nil")
	write(0, "}")
	return b
}

func cggoMapParserJson(innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	innerTypeLines := cggoInnerTypeExpr(innerType, indent)
	multiWr(write, 0, "func (a any) (map[string]", innerTypeLines, ", _err) {")
	write(1, "map_, err := _parseJsonObject(a)")
	write(1, "if err != nil {")
	multiWr(write, 2, "return map[string]", innerTypeLines, `{}, _newerr("error parsing map", err)`)
	write(1, "}")
	multiWr(write, 1, "ret := map[string]", innerTypeLines, "{}")
	write(1, "for k, v := range map_ {")
	innerParserLines := cggoInnerTypeParserJson(innerType, indent, "parsed", "err", "t0")
	multiWr(write, 2, "", innerParserLines, "")
	write(2, "if err != nil {")
	multiWr(write, 3, "return map[string]", innerTypeLines, `{}, _newerr("error parsing key '" + k + "' inside map", err)`)
	write(2, "}")
	write(2, "ret[k] = parsed")
	write(1, "}")
	write(1, "return ret, nil")
	write(0, "}")
	return b
}

func cggoMapParserBinary(innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	innerTypeLines := cggoInnerTypeExpr(innerType, indent)
	multiWr(write, 0, "func (a []byte) (map[string]", innerTypeLines, ", _err) {")
	write(1, "map_, err := _delimitBinaryStringMap(a)")
	write(1, "if err != nil {")
	multiWr(write, 2, "return map[string]", innerTypeLines, `{}, _newerr("error parsing map", err)`)
	write(1, "}")
	multiWr(write, 1, "ret := map[string]", innerTypeLines, "{}")
	write(1, "for k, v := range map_ {")
	innerParserLines := cggoInnerTypeParserBinary(innerType, indent, "parsed", "err", "t0", "v")
	multiWr(write, 2, "", innerParserLines, "")
	write(2, "if err != nil {")
	multiWr(write, 3, "return map[string]", innerTypeLines, `{}, _newerr("error parsing key '" + k + "' inside map", err)`)
	write(2, "}")
	write(2, "ret[k] = parsed")
	write(1, "}")
	write(1, "return ret, nil")
	write(0, "}")
	return b
}

func cggoMapWriterJson(innerType FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	innerTypeLines := cggoInnerTypeExpr(innerType, indent)
	multiWr(write, 0, "func (a map[string]", innerTypeLines, ") (string, _err) {")
	write(1, "b := strings.Builder{}")
	write(1, `b.WriteString("{")`)
	write(1, "firstEle := true")
	write(1, "for k, v := range a {")
	write(2, "keyMarshalled, err := _writeString(k)")
	write(2, "if err != nil {")
	write(3, `return "{}", _newerr("error while writing map field key " + k, err)`)
	write(2, "}")
	innerTypeWriter := cggoInnerTypeWriterJson(innerType, indent, "innerJson", "err", "t0")
	multiWr(write, 2, "", innerTypeWriter, "")
	write(2, "if err != nil {")
	write(3, `return "{}", _newerr("error while writing map field body " + k, err)`)
	write(2, "}")
	write(2, "if firstEle {")
	write(3, `b.WriteString(keyMarshalled + ":" + innerJson)`)
	write(3, `firstEle = false`)
	write(2, "} else {")
	write(3, `b.WriteString("," + keyMarshalled + ":" + innerJson)`)
	write(2, "}")
	write(1, "}")
	write(1, `b.WriteString("]")`)
	write(1, "return b.String(), nil")
	write(0, "}")
	return b
}

func cggoTopTupleParserJson(topIdent string, innerTypes []FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") fromJsonCore(b any) _err {")
	write(1, "bList, err := _parseJsonList(b)")
	write(1, "if err != nil {")
	write(2, "return err")
	write(1, "}")
	write(1, "if len(bList) != "+strconv.Itoa(len(innerTypes))+" {")
	write(2, `return _newerr("tuple does not have the correct length", nil)`)
	write(1, "}")
	for i, innerType := range innerTypes {
		iStr := strconv.Itoa(i)
		camelIdent := cggoBannedWordsMangle("field" + iStr)
		innerLines := cggoInnerTypeExpr(innerType, indent)
		multiWr(write, 1, "var "+camelIdent+" ", innerLines, "")
	}
	for i, innerType := range innerTypes {
		iStr := strconv.Itoa(i)
		camelIdent := cggoBannedWordsMangle("field" + iStr)
		pascalIdent := cggoBannedWordsMangle("Field" + iStr)
		innerTypeParser := cggoInnerTypeParserJson(innerType, indent, "parsed", "err", "t0")
		write(1, "{")
		write(2, "v := bList["+iStr+"]")
		multiWr(write, 2, "", innerTypeParser, "")
		write(2, "if err != nil {")
		write(3, fmt.Sprintf(`return _newerr("error when parsing %s", err)`, pascalIdent))
		write(2, "}")
		write(2, camelIdent+" = parsed")
		write(1, "}")
	}
	for i := range innerTypes {
		iStr := strconv.Itoa(i)
		camelIdent := cggoBannedWordsMangle("field" + iStr)
		pascalIdent := cggoBannedWordsMangle("Field" + iStr)
		write(1, "a."+pascalIdent+" = "+camelIdent)
	}
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopTupleParserBinary(topIdent string, innerTypes []FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") FromBinary(b []byte) _err {")
	write(1, "bList, err := _delimitBinaryList(b)")
	write(1, "if err != nil {")
	write(2, "return err")
	write(1, "}")
	write(1, "if len(bList) != "+strconv.Itoa(len(innerTypes))+" {")
	write(2, `return _newerr("tuple does not have the correct length", nil)`)
	write(1, "}")
	for i, innerType := range innerTypes {
		iStr := strconv.Itoa(i)
		camelIdent := cggoBannedWordsMangle("field" + iStr)
		innerLines := cggoInnerTypeExpr(innerType, indent)
		multiWr(write, 1, "var "+camelIdent+" ", innerLines, "")
	}
	for i, innerType := range innerTypes {
		iStr := strconv.Itoa(i)
		camelIdent := cggoBannedWordsMangle("field" + iStr)
		pascalIdent := cggoBannedWordsMangle("Field" + iStr)
		innerTypeParser := cggoInnerTypeParserBinary(innerType, indent, "parsed", "err", "t0", "v")
		write(1, "{")
		write(2, "v := bList["+iStr+"]")
		multiWr(write, 2, "", innerTypeParser, "")
		write(2, "if err != nil {")
		write(3, fmt.Sprintf(`return _newerr("error when parsing %s", err)`, pascalIdent))
		write(2, "}")
		write(2, camelIdent+" = parsed")
		write(1, "}")
	}
	for i := range innerTypes {
		iStr := strconv.Itoa(i)
		camelIdent := cggoBannedWordsMangle("field" + iStr)
		pascalIdent := cggoBannedWordsMangle("Field" + iStr)
		write(1, "a."+pascalIdent+" = "+camelIdent)
	}
	write(1, "return nil")
	write(0, "}")
	return b
}

func cggoTopTupleWriterJson(topIdent string, innerTypes []FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "func (a *"+topIdent+") ToJson() (string, _err) {")
	write(1, "b := strings.Builder{}")
	write(1, `b.WriteString("[")`)
	for i, innerType := range innerTypes {
		pascalIdent := "Field" + strconv.Itoa(i)
		write(1, "{")
		write(2, "v := a." + pascalIdent)
		innerWriter := cggoInnerTypeWriterJson(innerType, indent, "innerJson", "err", "t0")
		multiWr(write, 2, "", innerWriter, "")
		write(2, "if err != nil {")
		write(3, `return "[]", _newerr("error while writing `+pascalIdent+` of tuple", err)`)
		write(2, "}")
		if i == 0 {
			write(2, "b.WriteString(innerJson)")
		} else {
			write(2, `b.WriteString(","+innerJson)`)
		}
		write(1, "}")
	}
	write(1, `b.WriteString("]")`)
	write(1, "return b.String(), nil")
	write(0, "}")
	return b
}

// this function assumes the symbols "parsed" "err" are available in local scope, and will assume "v" is the input!!
func cggoInnerTypeParserJson(innerType FltInnerTypeExpr, indent string, freeNameRes, freeNameErr, freeNameT0 string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if innerType.OneofBuiltin != nil {
		multiWr(write, 0, freeNameRes+", "+freeNameErr+" := ", cggoBuiltinParserJson(*innerType.OneofBuiltin, indent), "(v)")
	} else if innerType.OneofMintedIdent != nil {
		write(0, freeNameRes+" := "+*innerType.OneofMintedIdent+"{}")
		write(0, freeNameErr+" := "+freeNameRes+".fromJsonCore(v)")
	} else if innerType.OneofTokenIdent != nil {
		write(0, freeNameRes+" := "+innerType.OneofTokenIdent.Data+"{}")
		write(0, freeNameErr+" := "+freeNameRes+".fromJsonCore(v)")
	} else if innerType.OneofListof != nil {
		listParserLines := cggoListParserJson(*innerType.OneofListof, indent)
		multiWr(write, 0, freeNameT0+" := ", listParserLines, "")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"(v)")
	} else if innerType.OneofMapof != nil {
		mapParserLines := cggoMapParserJson(*innerType.OneofMapof, indent)
		multiWr(write, 0, freeNameT0+" := ", mapParserLines, "")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"(v)")
	} else {
		panic("unreachable")
	}
	return b
}

// this function assumes the symbols "parsed" "err" are available in local scope, and will assume "v" is the input!!
func cggoInnerTypeParserBinary(innerType FltInnerTypeExpr, indent string, freeNameRes, freeNameErr, freeNameT0, inputName string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if innerType.OneofBuiltin != nil {
		multiWr(write, 0, freeNameRes+", "+freeNameErr+" := ", cggoBuiltinParserBinary(*innerType.OneofBuiltin, indent), "(v)")
	} else if innerType.OneofMintedIdent != nil {
		write(0, freeNameRes+" := "+*innerType.OneofMintedIdent+"{}")
		write(0, freeNameErr+" := "+freeNameRes+".fromJsonCore("+inputName+")")
	} else if innerType.OneofTokenIdent != nil {
		write(0, freeNameRes+" := "+innerType.OneofTokenIdent.Data+"{}")
		write(0, freeNameErr+" := "+freeNameRes+".fromJsonCore("+inputName+")")
	} else if innerType.OneofListof != nil {
		listParserLines := cggoListParserBinary(*innerType.OneofListof, indent)
		multiWr(write, 0, freeNameT0+" := ", listParserLines, "")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"("+inputName+")")
	} else if innerType.OneofMapof != nil {
		mapParserLines := cggoMapParserBinary(*innerType.OneofMapof, indent)
		multiWr(write, 0, freeNameT0+" := ", mapParserLines, "")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"("+inputName+")")
	} else {
		panic("unreachable")
	}
	return b
}

func cggoInnerTypeWriterJson(innerType FltInnerTypeExpr, indent string, freeNameRes, freeNameErr, freeNameT0 string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if innerType.OneofBuiltin != nil {
		multiWr(write, 0, freeNameRes+", "+freeNameErr+" := ", cggoBuiltinWriterJson(*innerType.OneofBuiltin, indent), "(v)")
	} else if innerType.OneofMintedIdent != nil {
		write(0, freeNameRes+", "+freeNameErr+" := v.ToJson()")
	} else if innerType.OneofTokenIdent != nil {
		write(0, freeNameRes+", "+freeNameErr+" := v.ToJson()")
	} else if innerType.OneofListof != nil {
		listWriterLines := cggoListWriterJson(*innerType.OneofListof, indent)
		multiWr(write, 0, freeNameT0+" := ", listWriterLines, "")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"(v)")
	} else if innerType.OneofMapof != nil {
		mapWriterLines := cggoMapWriterJson(*innerType.OneofMapof, indent)
		multiWr(write, 0, freeNameT0+" := ", mapWriterLines, "")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"(v)")
	} else {
		panic("unreachable")
	}
	return b
}

func cggoInnerTypeWriterBinary(innerType FltInnerTypeExpr, indent string, freeNameRes, freeNameErr, freeNameT0 string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if innerType.OneofBuiltin != nil {
		multiWr(write, 0, freeNameRes+", "+freeNameErr+" := ", cggoBuiltinWriterBinary(*innerType.OneofBuiltin, indent), "(v)")
	} else if innerType.OneofMintedIdent != nil {
		write(0, freeNameRes+", "+freeNameErr+" := v.ToJson()")
	} else if innerType.OneofTokenIdent != nil {
		write(0, freeNameRes+", "+freeNameErr+" := v.ToJson()")
	} else if innerType.OneofListof != nil {
		listWriterLines := cggoListWriterBinary(*innerType.OneofListof, indent)
		multiWr(write, 0, freeNameT0+" := ", listWriterLines, "")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"(v)")
	} else if innerType.OneofMapof != nil {
		//mapWriterLines := cggoMapWriterBinary(*innerType.OneofMapof, indent)
		//multiWr(write, 0, freeNameT0+" := ", mapWriterLines, "")
		panic("unimplemented")
		write(0, freeNameRes+", "+freeNameErr+" := "+freeNameT0+"(v)")
	} else {
		panic("unreachable")
	}
	return b
}

func cggoTopLevelTypeExpr(fltTopLevelTypeExpr FltTopLevelTypeExpr, indent string) []string {
	if fltTopLevelTypeExpr.OneofBuiltin != nil {
		return []string{cggoTypeBuiltIn(*fltTopLevelTypeExpr.OneofBuiltin)}
	} else if fltTopLevelTypeExpr.OneofEnum != nil {
		return cggoTypeEnum(*fltTopLevelTypeExpr.OneofEnum, indent)
	} else if fltTopLevelTypeExpr.OneofListof != nil {
		b := []string{}
		write := func(indentCount int, s string) {
			b = append(b, strings.Repeat(indent, indentCount)+s)
		}
		multiWr(write, 0, "[]", cggoInnerTypeExpr(*fltTopLevelTypeExpr.OneofListof, indent), "")
		return b
	} else if fltTopLevelTypeExpr.OneofMapof != nil {
		b := []string{}
		write := func(indentCount int, s string) {
			b = append(b, strings.Repeat(indent, indentCount)+s)
		}
		multiWr(write, 0, "map[string]", cggoInnerTypeExpr(*fltTopLevelTypeExpr.OneofMapof, indent), "")
		return b
	} else if fltTopLevelTypeExpr.OneofStruct != nil {
		return cggoTypeStruct(*fltTopLevelTypeExpr.OneofStruct, indent)
	} else if fltTopLevelTypeExpr.OneofTokenIdent != nil {
		return []string{cggoBannedWordsMangle(hfNormalizedToPascal(hfNormalizeIdent(fltTopLevelTypeExpr.OneofTokenIdent.Data)))}
	} else if fltTopLevelTypeExpr.OneofTuple != nil {
		return cggoTypeTuple(*fltTopLevelTypeExpr.OneofTuple, indent)
	} else {
		panic("unreachable")
	}
	//return []string{"UNIMPLEMENTED"}
}

func cggoInnerTypeExpr(fltInnerTypeExpr FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	if fltInnerTypeExpr.OneofBuiltin != nil {
		write(0, cggoTypeBuiltIn(*fltInnerTypeExpr.OneofBuiltin))
	} else if fltInnerTypeExpr.OneofMintedIdent != nil {
		write(0, cggoBannedWordsMangle(hfNormalizedToPascal(hfNormalizeIdent(*fltInnerTypeExpr.OneofMintedIdent))))
	} else if fltInnerTypeExpr.OneofTokenIdent != nil {
		write(0, cggoBannedWordsMangle(hfNormalizedToPascal(hfNormalizeIdent(fltInnerTypeExpr.OneofTokenIdent.Data))))
	} else if fltInnerTypeExpr.OneofListof != nil {
		innerLines := cggoInnerTypeExpr(*fltInnerTypeExpr.OneofListof, indent)
		multiWr(write, 0, "[]", innerLines, "")
	} else if fltInnerTypeExpr.OneofMapof != nil {
		innerLines := cggoInnerTypeExpr(*fltInnerTypeExpr.OneofMapof, indent)
		multiWr(write, 0, "map[string]", innerLines, "")
	} else {
		panic("unreachable")
	}
	return b
}

func cggoTypeStruct(lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "struct {")
	for _, line := range lines {
		pascalIdent := cggoBannedWordsMangle(hfNormalizedToPascal(line.ProgName))
		innerLines := cggoInnerTypeExpr(line.TypeExpr, indent)
		if line.Omittable {
			multiWr(write, 1, pascalIdent+" *", innerLines, "")
		} else {
			multiWr(write, 1, pascalIdent+" ", innerLines, "")
		}
	}
	write(0, "}")
	return b
}

func cggoTypeEnum(lines []FltStructOrEnumLine, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "struct {")
	for _, line := range lines {
		pascalIdent := cggoBannedWordsMangle("Oneof" + hfNormalizedToPascal(line.ProgName))
		innerLines := cggoInnerTypeExpr(line.TypeExpr, indent)
		multiWr(write, 1, pascalIdent+" *", innerLines, "")
	}
	write(0, "}")
	return b
}

func cggoTypeTuple(innerTypes []FltInnerTypeExpr, indent string) []string {
	b := []string{}
	write := func(indentCount int, s string) {
		b = append(b, strings.Repeat(indent, indentCount)+s)
	}
	write(0, "struct {")
	for i, innerType := range innerTypes {
		iStr := strconv.Itoa(i)
		pascalIdent := "Field" + iStr
		innerLines := cggoInnerTypeExpr(innerType, indent)
		multiWr(write, 1, pascalIdent+" ", innerLines, "")
	}
	write(0, "}")
	return b
}

func cggoTypeBuiltIn(builtinType BuiltinType) string {
	if builtinType == BuiltinTypeString && true {
		return "string"
	} else if builtinType == BuiltinTypeBoolean {
		return "bool"
	} else if builtinType == BuiltinTypeInt64 {
		return "int64"
	} else if builtinType == BuiltinTypeUint64 {
		return "uint64"
	} else if builtinType == BuiltinTypeFloat64 {
		return "float64"
	} else if builtinType == BuiltinTypeNull {
		return "null"
	} else if builtinType == BuiltinTypeBinary {
		return "[]byte"
	} else {
		panic("unreachable")
	}
}

func cggoBannedWordsMangle(ident string) string {
	switch ident {
	case "break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range", "return", "select", "struct", "switch", "type", "var":
		return ident + "_"
	case "json", "error", "strings", "nil", "any", "int64", "uint64", "float64", "bool", "string":
		return ident + "_"
	default:
		return ident
	}
}

func cggoEncodeString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	s = strings.ReplaceAll(s, `"`, "\\\"")
	s = strings.ReplaceAll(s, `'`, "\\'")
	return `"` + s + `"`
}
