package main

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

type B struct {
    Field0 string
    Field1 bool
}

type C struct {
    OneofS *null
    OneofB *B
}

func (a *B) fromJsonCore(b any) _err {
    bList, err := _parseJsonList(b)
    if err != nil {
        return err
    }
    if len(bList) != 2 {
        return _newerr("tuple does not have the correct length", nil)
    }
    var field0 string
    var field1 bool
    {
        v := bList[0]
        parsed, err := _parseString(v)
        if err != nil {
            return _newerr("error when parsing Field0", err)
        }
        field0 = parsed
    }
    {
        v := bList[1]
        parsed, err := _parseBoolean(v)
        if err != nil {
            return _newerr("error when parsing Field1", err)
        }
        field1 = parsed
    }
    a.Field0 = field0
    a.Field1 = field1
    return nil
}

func (a *B) FromJson(b string) _err {
    d := json.NewDecoder(strings.NewReader(b))
    d.UseNumber()
    var obj any
    if err := d.Decode(&obj); err != nil {
        return _newerr(err.Error(), nil)
    }
    return a.fromJsonCore(obj)
}

func (a *B) ToJson() (string, _err) {
    b := strings.Builder{}
    b.WriteString("[")
    {
        v := a.Field0
        innerJson, err := _writeString(v)
        if err != nil {
            return "[]", _newerr("error while writing Field0 of tuple", err)
        }
        b.WriteString(innerJson)
    }
    {
        v := a.Field1
        innerJson, err := _writeBoolean(v)
        if err != nil {
            return "[]", _newerr("error while writing Field1 of tuple", err)
        }
        b.WriteString(","+innerJson)
    }
    b.WriteString("]")
    return b.String(), nil
}

func (a *B) FromBinary(b []byte) _err {
    bList, err := _delimitBinaryList(b)
    if err != nil {
        return err
    }
    if len(bList) != 2 {
        return _newerr("tuple does not have the correct length", nil)
    }
    var field0 string
    var field1 bool
    {
        v := bList[0]
        parsed, err := _binParseString(v)
        if err != nil {
            return _newerr("error when parsing Field0", err)
        }
        field0 = parsed
    }
    {
        v := bList[1]
        parsed, err := _binParseBoolean(v)
        if err != nil {
            return _newerr("error when parsing Field1", err)
        }
        field1 = parsed
    }
    a.Field0 = field0
    a.Field1 = field1
    return nil
}

func (a *C) fromJsonCore(b any) _err {
    bMap, err := _parseJsonObject(b)
    if err != nil {
        return err
    }
    if len(bMap) != 1 {
        return _newerr("expected exactly 1 field in an enum object", nil)
    }
    for k, v := range bMap {
        switch k {
        case "s": 
            parsed, err := _parseNull(v)
            if err != nil {
                return _newerr("error while parsing variant OneofS (wire name '" + "s" + "')", err)
            }
            a.OneofS = &parsed
        case "b": 
            parsed := B{}
            err := parsed.fromJsonCore(v)
            if err != nil {
                return _newerr("error while parsing variant OneofB (wire name '" + "b" + "')", err)
            }
            a.OneofB = &parsed
        default: 
            return _newerr("unknown variant identifier while parsing enum", nil)
        }
    }
    return nil
}

func (a *C) FromJson(b string) _err {
    d := json.NewDecoder(strings.NewReader(b))
    d.UseNumber()
    var obj any
    if err := d.Decode(&obj); err != nil {
        return _newerr(err.Error(), nil)
    }
    return a.fromJsonCore(obj)
}

func (a *C) ToJson() (string, _err) {
    if a.OneofS != nil {
        v := *a.OneofS
        innerJson, err := _writeNull(v)
        if err != nil {
            return "{}", _newerr("error while writing enum variant OneofS", err)
        }
        wireNameMarshalled, err := _writeString("s")
        if err != nil {
            return "{}", _newerr("error while writing wire name for enum variant OneofS", err)
        }
        return "{" + wireNameMarshalled + ":" + innerJson + "}", nil
    } else if a.OneofB != nil {
        v := *a.OneofB
        innerJson, err := v.ToJson()
        if err != nil {
            return "{}", _newerr("error while writing enum variant OneofB", err)
        }
        wireNameMarshalled, err := _writeString("b")
        if err != nil {
            return "{}", _newerr("error while writing wire name for enum variant OneofB", err)
        }
        return "{" + wireNameMarshalled + ":" + innerJson + "}", nil
    } else {
        return "{}", _newerr("enum is unset", nil)
    }
}

func (a *C) FromBinary(b []byte) _err {
    bMap, err := _delimitBinaryStruct(b)
    if err != nil {
        return err
    }
    if len(bMap) != 1 {
        return _newerr("expected exactly 1 field in an enum object", nil)
    }
    for k, v := range bMap {
        switch k {
        case "s": 
            parsed, err := _binParseNull(v)
            if err != nil {
                return _newerr("error while parsing variant OneofS (wire name '" + "s" + "')", err)
            }
            a.OneofS = &parsed
        case "b": 
            parsed := B{}
            err := parsed.fromJsonCore(v)
            if err != nil {
                return _newerr("error while parsing variant OneofB (wire name '" + "b" + "')", err)
            }
            a.OneofB = &parsed
        default: 
            return _newerr("unknown variant identifier while parsing enum", nil)
        }
    }
    return nil
}

// start runtime util functions for JSON codec

type null struct{}

type _errstr struct {
	ErrorMessage string
	Cause_       *_err
}

type _err interface {
	error
	Cause() _err
}

func (e *_errstr) Error() string {
	return e.ErrorMessage
}

func (e *_errstr) Cause() _err {
	return *e.Cause_
}

func _newerr(s string, e _err) _err {
	return &_errstr{
		ErrorMessage: s,
		Cause_:       &e,
	}
}

func __i64tou64(i64 int64) uint64 {
	if i64 < 0 {
		return (uint64(-(i64+1)) << 1) | 1
	} else {
		return uint64(i64) << 1;
	}
}

func __u64toi64(u64 uint64) int64 {
	sign, val := u64 & 1, u64 >> 1
	if sign != 0 {
		return -int64(val) - 1
	} else {
		return int64(val)
	}
}

func __ieee754FromBuf(b []byte) float64 {
	u := binary.LittleEndian.Uint64(b)
	return math.Float64frombits(u)
}

func __ieee754ToBuf(f float64) [8]byte {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], math.Float64bits(f))
	return buf
}

func __legalVarStringCharCode(cc byte) bool {
    if (0x61 <= cc && cc <= 0x7A) { return true; } // lowercase
    if (0x30 <= cc && cc <= 0x39) { return true; } // digits
    if (0x41 <= cc && cc <= 0x5A) { return true; } // uppercase
    if (cc == 0x5F || cc == 0x2D) { return true; } // _, -
    return false;
}

func __popVarString(b []byte) (string, []byte, _err) {
    if len(b) == 0 { 
		return "", []byte{}, _newerr("cannot seek varstring from a 0-length buffer", nil)
	}
    acc := []byte{}
	for i, onebyte := range b {
        endMarker := (onebyte & 0x80) == 0
        value := (onebyte & 0x7F)
        if !__legalVarStringCharCode(value) { 
			return "", []byte{}, _newerr("invalid varstring charset", nil)
		}
		acc = append(acc, value)
        if len(acc) > 64 { 
			return "", []byte{}, _newerr("varstring did not terminate after 64 bytes", nil)
		} else if (endMarker) { 
            return string(acc), b[i+1:], nil
        }
    }
    return "", []byte{}, _newerr("attempted to seek unterminating varstring", nil)
}

func __seekVarIntAsNumber(b []byte) (varint int, skip int, err _err) {
    if len(b) == 0 { 
		return 0, 0, _newerr("cannot seek varint from a 0-length buffer", nil)
	}
    acc := 0;
	for i, onebyte := range b {
        if (i >= 8) { 
			return 0, 0, _newerr("cannot ingest more than 56 bits of varint which exceeds js number's precision", nil)
		}
        endMarker := (onebyte & 0x80) == 0
        value := (onebyte & 0x7F)
        acc |= int(value) << (i*7)
        if (endMarker) {
            return acc, i+1, nil
        }
    }
    return 0, 0, _newerr("attempted to seek unterminating varint", nil)
}

func __popVarintDelimitedBuf(b []byte) ([]byte, []byte, _err) {
    varint, skip, err := __seekVarIntAsNumber(b);
    if err != nil { 
		return []byte{}, []byte{}, _newerr("malformed varint delimited buffer pattern", err)
	}
    if (varint + skip) > len(b) { 
		return []byte{}, []byte{}, _newerr("nonterminating list due to elements with length exceeding buffer length", nil)
	}
    return b[skip:varint+skip], b[varint+skip:], nil
}

func _parseString(a any) (string, _err) {
	if str, ok := a.(string); ok {
		return str, nil
	} else {
		return "", _newerr("expected string", nil)
	}
}

func _binParseString(b []byte) (string, _err) {
	if !utf8.Valid(b) {
		return "", _newerr("invalid UTF-8", nil)
	}
	return string(b), nil
}

func _parseBoolean(a any) (bool, _err) {
	if b, ok := a.(bool); ok {
		return b, nil
	} else {
		return false, _newerr("expected string", nil)
	}
}

func _binParseBoolean(b []byte) (bool, _err) {
	if len(b) != 1 {
		return false, _newerr("length of boolean buffer is not 1", nil)
	} else if b[0] == 0 {
		return false, nil
	} else if b[0] == 1 {
		return true, nil
	} else {
		return false, _newerr("boolean valut out of bounds (must be 0 or 1)", nil)
	}
}

func _parseUint64(a any) (uint64, _err) {
	if num, ok := a.(json.Number); ok {
		u64, err := strconv.ParseUint(num.String(), 10, 64)
		if err != nil {
			return 0, _newerr("error when parsing json number into uint64", _newerr(err.Error(), nil))
		}
		return u64, nil
	} else {
		return 0, _newerr("expecting json number", nil)
	}
}

func _binParseUint64(b []byte) (uint64, _err) {
	acc := uint64(0)
	if len(b) > 8 {
		return 0, _newerr("length of u64 buffer greater than 8", nil)
	}
	for i, onebyte := range b {
		acc |= uint64(onebyte) << (i*8)
	}
	return acc, nil
}

func _parseInt64(a any) (int64, _err) {
	if num, ok := a.(json.Number); ok {
		i64, err := num.Int64()
		if err != nil {
			return 0, _newerr("error when parsing json number into int64", _newerr(err.Error(), nil))
		}
		return i64, nil
	} else {
		return 0, _newerr("expecting json number", nil)
	}
}

func _binParseInt64(b []byte) (int64, _err) {
	acc := uint64(0)
	if len(b) > 8 {
		return 0, _newerr("length of i64 buffer greater than 8", nil)
	}
	for i, onebyte := range b {
		acc |= uint64(onebyte) << (i*8)
	}
	return __u64toi64(acc), nil
}

func _parseFloat64(a any) (float64, _err) {
	if num, ok := a.(json.Number); ok {
		f64, err := num.Float64()
		if err != nil {
			return 0, _newerr("error when parsing json number into uint64", _newerr(err.Error(), nil))
		}
		return f64, nil
	} else {
		return 0, _newerr("expecting json number", nil)
	}
}

func _binParseFloat64(b []byte) (float64, _err) {
	if len(b) != 8 {
		return 0, _newerr("slice length is incorrect for f64 type", nil)
	}
	return __ieee754FromBuf(b), nil
} 

func _parseNull(a any) (null, _err) {
	switch a.(type) {
	case nil:
		return null{}, nil
	default:
		return null{}, _newerr("expecting null", nil)
	}
}

func _binParseNull(b []byte) (null, _err) {
	if len(b) != 0 {
		return null{}, _newerr("slice length is incorrect for null type", nil)
	}
	return null{}, nil
}

func _parseBinary(a any) ([]byte, _err) {
	if str, ok := a.(string); ok {
		strictDecoder := base64.StdEncoding.Strict()
		decoded, err := strictDecoder.DecodeString(str)
		if err != nil {
			return []byte{}, _newerr("base64 decode error", _newerr(err.Error(), nil))
		}
		return decoded, nil
	} else {
		return []byte{}, _newerr("expecting string while parsing binary data", nil)
	}
}

func _binParseBinary(b []byte) ([]byte, _err) {
	return b, nil
}

func _parseJsonObject(a any) (map[string]any, _err) {
	if obj, ok := a.(map[string]any); ok {
		return obj, nil
	} else {
		return nil, _newerr("expected json object", nil)
	}
}

func _parseJsonList(a any) ([]any, _err) {
	if obj, ok := a.([]any); ok {
		return obj, nil
	} else {
		return nil, _newerr("expected json list", nil)
	}
}

func _writeInt64(a int64) (string, _err) {
	return `"` + strconv.FormatInt(a, 10) + `"`, nil
}

func _writeUint64(a uint64) (string, _err) {
	return `"` + strconv.FormatUint(a, 10) + `"`, nil
}

func _writeFloat64(a float64) (string, _err) {
	return `"` + strconv.FormatFloat(a, 'g', -1, 64) + `"`, nil
}

func _writeString(a string) (string, _err) {
	encoded, err := json.Marshal(a)
	if err != nil {
		return `""`, _newerr(err.Error(), nil)
	}
	return string(encoded), nil
}

func _writeBoolean(a bool) (string, _err) {
	if a {
		return "true", nil
	} else {
		return "false", nil
	}
}

func _writeBinary(a []byte) (string, _err) {
	strictEncoder := base64.StdEncoding.Strict()
	encoded := strictEncoder.EncodeToString(a)
	return `"` + encoded + `"`, nil
}

func _writeNull(a null) (string, _err) {
	return "null", nil
}

func _useImport() {
	var _ strings.Builder
}

// start runtime lib for binary format

func _toVarint(u uint64) []byte {
	ret := []byte{}
	for {
		lower7 := u & 0x7F
		ret = append(ret, byte(lower7))
		if u == 0 {
			return ret
		}
		u = u >> 7
	}
}

// given a slice with a known varint value starting at i, return the parsed varint, the next byte index after the
// varint, or error if (1) varint does not terminate within 10 bytes max, or (2) if the 10th byte of the varint is
// not 0x1 or 0x0
func _parseVarint(slice []byte, i int) (varint uint64, newI int, err _err) {
	if i >= len(slice) {
		return 0, 0, _newerr("reached the end of the input slice", nil)
	}
	varint, j := 0, 0
	for j = i; j < len(slice) && slice[j]&0x80 != 0; j++ {
		if j-i > 10 {
			return 0, 0, _newerr("varint is longer than 10 bytes", nil)
		}
		lower7 := slice[j] & 0x7F
		if j-i == 10 && lower7 > 1 {
			return 0, 0, _newerr(fmt.Sprintf("the 10th byte of a varint must be 1 or 0 but found %x", lower7), nil)
		}
		varint |= uint64(lower7) << ((j - i) * 7)
	}
	return varint, j, nil
}

func _varintDelimitedBufferPopFromLeft(buf []byte) ([]byte, []byte, _err) {
	varint, newI, err := _parseVarint(buf, 0)
	if err != nil {
		return []byte{}, []byte{}, err
	}
	convertedInt := int(varint)
	if convertedInt < 0 {
		return []byte{}, []byte{}, _newerr("varint exceeded max", nil)
	}
	if len(buf) < newI + convertedInt {
		return []byte{}, []byte{}, _newerr("insufficient remaining buf length", nil)
	}
	return buf[0:convertedInt], buf[convertedInt:], nil
}

func _delimitBinaryList(buf []byte) ([][]byte, _err) {
	acc := [][]byte{}
	for len(buf) > 0 {
		popped, rest, err := _varintDelimitedBufferPopFromLeft(buf)
		if err != nil {
			return [][]byte{}, nil
		}
		acc = append(acc, popped)
		buf = rest
	}
	return acc, nil
}

func _delimitBinaryStringMap(buf []byte) (map[string][]byte, _err) {
	acc := map[string][]byte{}
	for len(buf) > 0 {
		poppedStringKey, rest, err := _varintDelimitedBufferPopFromLeft(buf)
		if err != nil {
			return map[string][]byte{}, err
		}
		if !utf8.Valid(poppedStringKey) {
			return map[string][]byte{}, _newerr("encountered invalid key in string map binary", nil)
		}
		if len(rest) == 0 {
			return map[string][]byte{}, _newerr("missing value in key-value pair in a map", nil)
		}
		poppedValue, rest, err := _varintDelimitedBufferPopFromLeft(rest)
		if err != nil {
			return map[string][]byte{}, err
		}
		acc[string(poppedStringKey)] = poppedValue
		buf = rest
	}
	return acc, nil
}

func _varstringPopFromLeft(buf []byte) (string, []byte, _err) {
	acc := []byte{}
	for i, b := range buf {
		if i >= 64 {
			return "", []byte{}, _newerr("struct wire name is too long (64+ chars), possible data corruption", nil)
		}
		if b < 128 {
			if !_isAsciiAllowedWireNameChar(b){
				return "", []byte{}, _newerr(fmt.Sprintf("struct wire name contains illegal byte %x", b), nil)
			}
			acc = append(acc, b)
			break;
		} else {
			if !_isAsciiAllowedWireNameChar(b & 0x7F){
				return "", []byte{}, _newerr(fmt.Sprintf("struct wire name contains illegal byte %x", b), nil)
			}
			acc = append(acc, b & 0x7F)
		}
	}
	return string(acc), buf[len(acc):], nil
}

func _isAsciiAllowedWireNameChar(b byte) bool {
	if 'a' <= b && b <= 'z' {
		return true
	} else if 'A' <= b && b <= 'Z' { 
		return true
	} else if '0' <= b && b <= '9' {
		return true
	} else if '_' == b || '-' == b {
		return true
	} else {
		return false
	}
}

func _delimitBinaryStruct(buf []byte) (map[string][]byte, _err) {
	acc := map[string][]byte{}
	for len(buf) > 0 {
		poppedVarstring, rest, err := __popVarString(buf)
		if err != nil {
			return map[string][]byte{}, err
		}
		if len(rest) == 0 {
			return map[string][]byte{}, _newerr("missing value in key-value pair in a struct", nil)
		}
		poppedValue, rest, err := _varintDelimitedBufferPopFromLeft(rest)
		if err != nil {
			return map[string][]byte{}, err
		}
		acc[poppedVarstring] = poppedValue
		buf = rest
	}
	return acc, nil
}
