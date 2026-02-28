package main

import (
	"fmt"
	"slices"
	"strings"
)

// DO NOT CHANGE THIS LINE *** DELIMITER LINE *** DO NOT CHANGE

// BEGIN RUNTIME LIBRARY

type _TokenKind int

const (
	_TokenNonQuotedString _TokenKind = iota
	_TokenQuotedString
	_TokenLineBreak
)

type _Token struct {
	data string
	kind _TokenKind
}

// All printable characters on ANSI keyboard, less backtick (`), apos ('), quote ("), hash (#), and backslash (\).
var _NONQUOTE_CHARSET = []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDFEGHIJKLMNOPQRSTUVWXYZ~!@$%^&*()-_=+[{]}|;:,<.>/?");

func _tokenizer(src string) ([][]_Token, int, error) {
	coll := [][]_Token{};
	cur := []_Token{};
	i := 0;
	strCannotBeginAt := -1;
	for {
		if i >= len(src) {
			if len(cur) > 0 {
				coll = append(coll, cur);
				cur = []_Token{};
			}
			return coll, i, nil;
		} else if src[i] == '\n' {
			if len(cur) > 0 {
				coll = append(coll, cur);
				cur = []_Token{};
			}
			i += 1;
		} else if src[i] == '\r' || src[i] == '\t' || src[i] == ' ' {
			i += 1;
		} else if src[i] == '"' {
			if i == strCannotBeginAt { 
				return [][]_Token{}, i, fmt.Errorf("quoted string term cannot appear back-to-back with a previous term"); 
			}
			str, newI, err := _consumeQuoted(src, '"', i+1);
			if err != nil { 
				return [][]_Token{}, newI, err; 
			}
			cur = append(cur, _Token{ data: str, kind: _TokenQuotedString });
			strCannotBeginAt = newI;
			i = newI;
		} else if slices.Contains(_NONQUOTE_CHARSET, src[i]) {
			if i == strCannotBeginAt { 
				return [][]_Token{}, i, fmt.Errorf("non-quoted string term cannot appear back-to-back with a previous term"); 
			}

			str, newI := _consumeNonquoted(src, i);
			cur = append(cur, _Token{ data: str, kind: _TokenNonQuotedString} );
			strCannotBeginAt = newI;
			i = newI;
		} else {
			return [][]_Token{}, i, fmt.Errorf("unexpected character");
		}
	}
}

func _consumeQuoted(src string, delim byte, i int) (string, int, error) {
	var b strings.Builder;
	for {
		if i >= len(src) { 
			return "", i, fmt.Errorf("unexpected eof while consuming quoted");
		} else if (src[i] == '\\') {
			if i+1 >= len(src) {
				return "", i, fmt.Errorf("unexpected eof while consuming escape sequence");
			}
			switch src[i+1] {
			case 'n' : 
				b.WriteString("\n");
				i += 2;
			case 'r' : 
				b.WriteString("\r");
				i += 2;
			case '\\': 
				b.WriteString("\\");
				i += 2;
			case 't' : 
				b.WriteString("\t");
				i += 2;
			case '"': 
				b.WriteString("\"");
				i += 2;
			default: 
				return "", i, fmt.Errorf("unexpected escape sequence while consuming quoted string");
			}
		} else if src[i] == delim { 
			return b.String(), i+1, nil; 
		} else { 
			b.WriteByte(src[i]);
			i = i+1; 
		}
	}
}

func _consumeNonquoted(src string, i int) (string, int) {
	var b strings.Builder;
	for {

		if i < len(src) && slices.Contains(_NONQUOTE_CHARSET, src[i]) { 
			b.WriteByte(src[i]);
			i = i+1; 
		} else { 
			return b.String(), i; 
		}
	}
}

func _nqtest(tested string) bool {
	for _, byte := range []byte(tested) {
		if !slices.Contains(_NONQUOTE_CHARSET, byte) { 
			return false; 
		}
	}
	return true;
}

func _encodeStr(s string) string {
	if len(s) > 0 && len(s) < 50 && s[0]!= '-' && _nqtest(s) {
		return s;
	}
	t := strings.ReplaceAll(strings.ReplaceAll(s, "\\", "\\\\"), "\"", "\\\"");
	return "\"" + strings.ReplaceAll(strings.ReplaceAll(t, "\r", "\\r"), "\n", "\\n") + "\"";
}

// BEGIN MACHINE GENERATED CODE
