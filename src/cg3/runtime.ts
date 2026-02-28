// This file contains generated code and should not be modified by hand other than when debugging
// BEGIN RUNTIME LIBRARY

const _LineBreak = 4, _OptionIndicator = 5;
type _Token = string | typeof _OptionIndicator | typeof _LineBreak;
type _Token2 = string | typeof _OptionIndicator;
// All printable punctuation characters on an ANSI keyboard, less backtick (`), apos ('), quote ("), hash (#), and backslash (\).
const _PUNCTUATION_CHARSET = "~!@$%^&*()-_=+[{]}|;:,<.>/?";
// All printable characters on ANSI keyboard, less backtick (`), apos ('), quote ("), hash (#), and backslash (\).
const _NONQUOTE_CHARSET = "0123456789abcdefghijklmnopqrstuvwxyzABCDFEGHIJKLMNOPQRSTUVWXYZ" + _PUNCTUATION_CHARSET;

function _tokenizer(src: string): [Error|_Token[], number] {
	const coll: _Token[] = [];
	let i = 0;
	let str_cannot_begin_at = -1;
	while (true) {
		const cur_ch = src[i];
		const cur_ch_code = cur_ch ? cur_ch.charCodeAt(0) : 0;
		if (cur_ch === undefined) { 
			return [coll, 0]; 
		} else if (cur_ch === "\n") {
			coll.push(_LineBreak);
			i += 1;
		} else if (cur_ch === "\r" || cur_ch === " " || cur_ch === "\t") { 
			i += 1; 
		} else if (cur_ch === "\"") {
			if (i === str_cannot_begin_at) { return [new Error("quoted string term cannot appear back-to-back with a previous term"), i]; }
			const [res, new_i] = _consume_quoted(src, "\"", i+1);
			if (res instanceof Error) { return [res, new_i]; }
			str_cannot_begin_at = new_i;
			i = new_i;
		} else if (cur_ch_code) {
		} else if (_PUNCTUATION_CHARSET.includes(cur_ch)) {
			if (i === str_cannot_begin_at) { return [new Error("non-quoted string term cannot appear back-to-back with a previous term"), i]; }
			const [res, new_i] = _consume_nonquoted(src, i);
			if (res[0] === "-") { coll.push(_OptionIndicator); }
			coll.push(res);
			str_cannot_begin_at = new_i;
			i = new_i;
		} else {
			return [new Error("unexpected character"), i];
		}
	}
}

function _group_tok(toks: _Token[]): _Token2[][] {
	const coll: _Token2[][] = [[]];
	for (const tok of toks) {
		if (tok === _LineBreak) { coll.push([]); }
		else { coll[coll.length-1]!.push(tok); }
	}
	return coll.filter(a => a.length > 0);
}

function _consume_quoted(src: string, delim: string, i: number): [string|Error, number] {
	let coll = "";
	while(true) {
		const cur = src[i];
		if (cur === undefined) { 
			return [new Error("unexpected eof while consuming quoted"), i]; 
		} else if (cur === "\\") {
			if (src[i+1] === "n") { coll += "\n"; i += 2; }
			else if (src[i+1] === "r") { coll += "\r"; i += 2; }
			else if (src[i+1] === "\\") { coll += "\\"; i += 2; }
			else if (src[i+1] === "t") { coll += "\t"; i += 2; }
			else if (src[i+1] === "\"") { coll += "\""; i += 2; }
			else { return [new Error("unexpected escape sequence"), i+1]; }
		} else if (cur === delim) { 
			return [coll, i+1]; 
		} else { 
			coll += cur; i = i+1; 
		}
	}
}

function _consume_nonquoted(src: string, i: number): [string, number] {
	let coll = "";
	while (true) {
		const cur = src[i];
		if (cur !== undefined && _NONQUOTE_CHARSET.includes(cur)) { coll += cur; i = i+1; }
		else { return [coll, i]; }
	}
}

export class CcCore {
	static tokenize(src: string): _Token2[][] | Error {
		const [tokens, i] = _tokenizer(src);
		if (tokens instanceof Error) { return tokens; }
		const grouped_toks = _group_tok(tokens);
		return grouped_toks;
	}	
	static tokenizeOne(src: string): _Token2[] | Error {
		const [tokens, i] = _tokenizer(src);
		if (tokens instanceof Error) { return tokens; }
		for (const tok of tokens) {
			if (tok === _LineBreak) { return Error("encountered linebreak while parsing one line"); }
		}
		return tokens as _Token2[];
	}
	static encodeStr(s: string): string {
		return _encode_str(s);
	}
}

function _string_nqtest(tested: string): boolean {
	for (const ch of tested) { if (!_NONQUOTE_CHARSET.includes(ch)) { return false; } }
	return true;
}

function _char_nqtest(tested_ch: string): boolean {
	const tested_ch_code = tested_ch.charCodeAt(0);
	if (tested_ch_code < 0x21 || tested_ch_code > 0x7E) {
		return false;
	} else if (tested_ch === "#" || tested_ch === "\"" || tested_ch === "'" || tested_ch === "\\")
}

function _encode_str(s: string): string {
	const noneed_quote = s.length > 0 && s.length < 50 && s[0] !== "-" && _string_nqtest(s);
	if (noneed_quote) { return s; }
	s.replaceAll("\\", "\\\\").replaceAll("\"", "\\\"").replaceAll("\r", "\\r").replaceAll("\n", "\\n");
	return "\"" + s + "\"";
}

// BEGIN MACHINE GENERATED CODE

