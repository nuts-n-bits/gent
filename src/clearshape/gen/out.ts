export type __B = [
    string,
    boolean,
]

export type __C = {
    s: null
} | {
    b: __B
} | {
    d: {
        linkname: string,
    }
}

export class B {
    static fromJson(a: string): __B | Error {
        try { 
            const obj = JSON.parse(a);
            return B.fromJsonCore(obj);
        } catch(e) {
            if (!(e instanceof Error)) { return new Error("caught non error"); }
            return e;
        }
        
    }
    
    static fromJsonCore(a: $J): __B | Error {
        const parser = (a: $J) => {
            if (!(a instanceof Array)) { return new Error("expected array when parsing tuple"); }
            if (a.length !== 2) { return new Error("wrong tuple length"); }
            const parser0 = $parseString;
            const parser1 = $parseBoolean;
            const parsed0 = parser0(a[0]!);
            if (parsed0 instanceof Error) { return new Error("failed to parse item #0 in tuple", { cause: parsed0 }); }
            const parsed1 = parser1(a[1]!);
            if (parsed1 instanceof Error) { return new Error("failed to parse item #1 in tuple", { cause: parsed1 }); }
            return [
                parsed0,
                parsed1,
            ] as [
                string,
                boolean,
            ];
        };
        return parser(a);
    }
    
    static toJsonCore(a: __B): $J | Error {
        const writer: (a: __B) => $J | Error = a => {
            const writer0 = $writeString;
            const writer1 = $writeBoolean;
            const written0 = writer0(a[0]!);
            const written1 = writer1(a[1]!);
            if (written0 instanceof Error) { return written0; }
            if (written1 instanceof Error) { return written1; }
            return [
                written0,
                written1,
            ];
        };
        return writer(a);
    }
    
    static toJson(a: __B): string | Error {
        return JSON.stringify(B.toJsonCore(a));
    }
    
    static fromBinary(a: $B): __B | Error {
        const parser = (a: $B) => {
            const segmented = $binParseListOrTuple(a);
            if (segmented instanceof Error) { return new Error("error when segmenting tuple subarrays", { cause: segmented }); }
            if (segmented.length !== 2) { return new Error("wrong tuple length"); }
            const parser0 = $binParseString;
            const parser1 = $binParseBoolean;
            const parsed0 = parser0(segmented[0]!);
            if (parsed0 instanceof Error) { return new Error("failed to parse item #0 in tuple", { cause: parsed0 }); }
            const parsed1 = parser1(segmented[1]!);
            if (parsed1 instanceof Error) { return new Error("failed to parse item #1 in tuple", { cause: parsed1 }); }
            return [
                parsed0,
                parsed1,
            ] as [
                string,
                boolean,
            ];
        };
        return parser(a);
    }

    static toBinaryNested(a: __B): $BNested | Error {
        const writer: (a: __B) => $BNested | Error = a => {
            const writer0 = $binWriteString;
            const writer1 = $binWriteBoolean;
            const written0 = writer0(a[0]!);
            const written1 = writer1(a[1]!);
            if (written0 instanceof Error) { return new Error("error while writing field 0", { cause: written0 }); } 
            if (written1 instanceof Error) { return new Error("error while writing field 1", { cause: written1 }); } 
            return [
                written0,
                written1,
            ];
        };
        return writer(a);
    }

    static toBinary(a: __B): $B | Error {
        const bin = B.toBinaryNested(a);
        if (bin instanceof Error) { return bin; }
        return $binConcat(bin);
    }
}

export class C {
    static fromJson(a: string): __C | Error {
        try { 
            const obj = JSON.parse(a);
            return C.fromJsonCore(obj);
        } catch(e) {
            if (!(e instanceof Error)) { return new Error("caught non error"); }
            return e;
        }
        
    }
    
    static fromJsonCore(a: $J): __C | Error {
        const parser = (a: $J) => {
            type retType = {
                s: null
            } | {
                b: __B
            } | {
                d: {
                    linkname: string,
                }
            };
            if (typeof a !== "object" || a === null || a instanceof Array) { return new Error("expected object when parsing enum"); }
            const entries = Object.entries(a);
            if (entries.length !== 1) { return new Error("enum values must contain exactly 1 field"); } 
            const [k, v] = entries[0]!;
            switch (k) {
            case "s": 
                const parserS = $parseNull;
                const parsedS = parserS(v);
                return { s: parsedS } as retType; 
            break;
            case "b": 
                const parserB = (a: $J) => B.fromJsonCore(a);
                const parsedB = parserB(v);
                return { b: parsedB } as retType; 
            break;
            case "d": 
                const parserD = (a: $J) => {
                    if (typeof a !== "object" || a === null || a instanceof Array) { return new Error("expected object when parsing struct"); }
                    const copycat = { ...a };
                    // for each field: create parsers
                    const parserLinkname = $parseString;
                    // for required fields only: check presence
                    if (copycat["l"] === undefined) { return new Error("required field 'linkname' (wire name '" + "l" + "') is undefined") }
                    // for each field: parse, respecting requiredness, early return on error
                    const parsedLinkname = parserLinkname(copycat["l"]);
                    if (parsedLinkname instanceof Error) { return new Error("error when parsing field linkname (wire name '" + "l" + "')", { cause: parsedLinkname }); }
                    // for each field: delete field from copycat object
                    delete copycat["l"];
                    if (Object.keys(copycat).length > 0) { return new Error("unknown fields present: " + Object.keys(copycat).join(", ")); }
                    return {
                        linkname: parsedLinkname, 
                    }
                };
                const parsedD = parserD(v);
                return { d: parsedD } as retType; 
            break;
            default: 
                return new Error("unknown variant name while parsing enum, expected one of " + [
                    "s ('" + "s" + "')",
                    "b ('" + "b" + "')",
                    "d ('" + "d" + "')",
                ].join(" / "));
            }
        };
        return parser(a);
    }
    
    static toJsonCore(a: __C): $J | Error {
        const writer: (a: __C) => $J | Error = a => {
            if ("s" in a) {
                const writerInner: (a: null) => $J | Error = $writeNull;
                const written = writerInner(a.s);
                if (written instanceof Error) { return new Error("error while writing variant s", { cause: written }); };
                return { "s": writerInner(a.s) } as $J;
            }
            if ("b" in a) {
                const writerInner: (a: __B) => $J | Error = a => B.toJsonCore(a);
                const written = writerInner(a.b);
                if (written instanceof Error) { return new Error("error while writing variant b", { cause: written }); };
                return { "b": writerInner(a.b) } as $J;
            }
            if ("d" in a) {
                const writerInner: (a: {
                    linkname: string,
                }) => $J | Error = a => {
                    const writerLinkname: (a: string) => $J | Error = $writeString;
                    const ret: $J = {}
                    const writtenLinkname = writerLinkname(a.linkname);
                    if (writtenLinkname instanceof Error) { return new Error("error while writing linkname", { cause: writtenLinkname }); }
                    ret["l"] = writtenLinkname;
                    return ret;
                }
                const written = writerInner(a.d);
                if (written instanceof Error) { return new Error("error while writing variant d", { cause: written }); };
                return { "d": writerInner(a.d) } as $J;
            }
            return $never(a);
        };
        return writer(a);
    }
    
    static toJson(a: __C): string | Error {
        return JSON.stringify(C.toJsonCore(a));
    }
    
    static fromBinary(a: $B): __C | Error {
        const parser = (a: $B) => {
            type retType = {
                s: null
            } | {
                b: __B
            } | {
                d: {
                    linkname: string,
                }
            };
            const segmented = $binParseEnum(a);
            if (segmented instanceof Error) { return new Error("error while segmenting subarrays of enum", { cause: segmented }); }
            const [variantkey, valuebuf] = segmented;
            switch (variantkey) {
            case "s": 
                const parserS = $binParseNull;
                const parsedS = parserS(valuebuf);
                return { s: parsedS } as retType; 
            break;
            case "b": 
                const parserB = (a: $J) => B.fromBinary(a);
                const parsedB = parserB(valuebuf);
                return { b: parsedB } as retType; 
            break;
            case "d": 
                const parserD = (a: $B) => {
                    const rec = $binParseStruct(a);
                    if (rec instanceof Error) { return new Error("Error while delimiting subbuffers for struct", { cause: rec }); }
                    const copycat = { ...rec };
                    // for each field: create parsers
                    const parserLinkname = $binParseString;
                    // for required fields only: check presence
                    if (copycat["l"] === undefined) { return new Error("required field 'linkname' (wire name '" + "l" + "') is undefined") }
                    // for each field: parse, respecting requiredness, early return on error
                    const parsedLinkname = parserLinkname(copycat["l"]);
                    if (parsedLinkname instanceof Error) { return new Error("error when parsing field linkname (wire name '" + "l" + "')", { cause: parsedLinkname }); }
                    // for each field: delete field from copycat object
                    delete copycat["l"];
                    if (Object.keys(copycat).length > 0) { return new Error("unknown fields present: " + Object.keys(copycat).join(", ")); }
                    return {
                        linkname: parsedLinkname, 
                    }
                };
                const parsedD = parserD(valuebuf);
                return { d: parsedD } as retType; 
            break;
            default: 
                return new Error("unknown variant name while parsing enum, expected one of " + [
                    "s ('" + "s" + "')",
                    "b ('" + "b" + "')",
                    "d ('" + "d" + "')",
                ].join(" / "));
            }
        };
        return parser(a);
    }

    static toBinaryNested(a: __C): $BNested | Error {
        const writer: (a: __C) => $BNested | Error = a => {
            if ("s" in a) {
                const writerInner: (a: null) => $BNested | Error = $binWriteNull;
                const dataWritten = writerInner(a.s);
                if (dataWritten instanceof Error) { return new Error("error while writing variant s", { cause: dataWritten }); }
                const variantKeyWritten = $varStringOf("s");
                return [variantKeyWritten, $getVarintDelimiter(dataWritten), dataWritten]
            }
            if ("b" in a) {
                const writerInner: (a: __B) => $BNested | Error = a => B.toBinaryNested(a);
                const dataWritten = writerInner(a.b);
                if (dataWritten instanceof Error) { return new Error("error while writing variant b", { cause: dataWritten }); }
                const variantKeyWritten = $varStringOf("b");
                return [variantKeyWritten, $getVarintDelimiter(dataWritten), dataWritten]
            }
            if ("d" in a) {
                const writerInner: (a: {
                    linkname: string,
                }) => $BNested | Error = a => {
                    const wrLinkname: (a: string) => $BNested | Error = $binWriteString;
                    const ret: $BNested = [];
                    const writtenLinkname = wrLinkname(a.linkname);
                    if (writtenLinkname instanceof Error) { return new Error("error while writing field linkname", { cause: writtenLinkname }); }
                    ret.push($varStringOf("l"), $getVarintDelimiter(writtenLinkname), writtenLinkname);
                    return ret;
                }
                const dataWritten = writerInner(a.d);
                if (dataWritten instanceof Error) { return new Error("error while writing variant d", { cause: dataWritten }); }
                const variantKeyWritten = $varStringOf("d");
                return [variantKeyWritten, $getVarintDelimiter(dataWritten), dataWritten]
            }
            return $never(a);
        };
        return writer(a);
    }

    static toBinary(a: __C): $B | Error {
        const bin = C.toBinaryNested(a);
        if (bin instanceof Error) { return bin; }
        return $binConcat(bin);
    }
}

// BEGIN RUNTIME LIBRARY

type $B = Uint8Array<ArrayBufferLike>;
type $J = 
    string | number | boolean | null | { [i: string]: $J } | $J[];

const $$i64Max = (2n << 63n) - 1n
const $$i64Min = -1n * (2n << 63n)
const $$u64Max = (2n << 64n) - 1n
const $$u64Min = 0n

function $never(_?: never): never { throw new Error("unreachable") }

function $parseI64(a: $J): bigint | Error {	
    try {
        if (typeof a !== "string") { return new Error("expecting string"); }
        if (a.length > 99) { return new Error("i64 bigint decimal length overflow"); }
        const i64 = BigInt(a);
        if (i64 > $$i64Max) { return new Error("i64 range overflow"); }
        if (i64 < $$i64Min) { return new Error("i64 range underflow"); }
        return i64;
    } catch (e) {
        if (e instanceof Error) { return e; }
        else { return new Error("caught non error", { cause: e }); }
    }
}

function $parseU64(a: $J): bigint | Error {	
    try {
        if (typeof a !== "string") { return new Error("expecting string"); }
        if (a.length > 99) { return new Error("u64 bigint decimal length overflow"); }
        const u64 = BigInt(a);
        if (u64 > $$u64Max) { return new Error("u64 range overflow"); }
        if (u64 < $$u64Min) { return new Error("u64 range underflow"); }
        return u64;
    } catch (e) {
        if (e instanceof Error) { return e; }
        else { return new Error("caught non error", { cause: e }); }
    }
}

function $parseF64(a: $J): number | Error {	
    try {
        if (typeof a !== "string") { return new Error("expecting string"); }
        if (a.length > 99) { return new Error("f64 decimal length overflow"); }
        const num = Number(a);
        if (isNaN(num)) { return new Error("f64 is NaN"); }
        return num;
    } catch (e) {
        if (e instanceof Error) { return e; }
        else { return new Error("caught non error", { cause: e }); }
    }
}

function $parseBoolean(a: $J): boolean|Error {
    return typeof a === "boolean" ? a : new Error("expected boolean");
}

function $parseString(a: $J): string|Error {
    return typeof a === "string" ? a : new Error("expected string");
}

function $parseNull(a: $J): null|Error {
    return a === null ? a : new Error("expected null");
}

function $parseBinary(a: $J): Uint8Array|Error {
    if (typeof a !== "string") { return new Error("expecting string"); }
    if (a.length % 4 !== 0) { return new Error("Invalid input") }
    return $fromb64(a)
}

const $b64dict = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
const $b64idict = Object.fromEntries($b64dict.split("").map((char, idx) => [char, idx]));
$b64idict["="] = 0;

function $tob64(buf: Uint8Array): string {
	let str = "";
	for (let i=0; i<buf.length; i+=3) {
		const word24 = ((buf[i] ?? 0) << 16) | ((buf[i+1] ?? 0) << 8) | (buf[i+2] ?? 0)
		const b64char4 = $b64dict[(word24      ) & 0b00_11_11_11];
		const b64char3 = $b64dict[(word24 >> 6 ) & 0b00_11_11_11];
		const b64char2 = $b64dict[(word24 >> 12) & 0b00_11_11_11];
		const b64char1 = $b64dict[(word24 >> 18) & 0b00_11_11_11];
		str += (b64char1! + b64char2! + b64char3! + b64char4!);
	}
	if (buf.length % 3 === 0) { return str; }
	if (buf.length % 3 === 1) { return str.slice(0, str.length-2) + "=="; }
	if (buf.length % 3 === 2) { return str.slice(0, str.length-1) + "="; }
	throw new Error("lol impossible");
}

function $fromb64(b64: string): Uint8Array|Error {
	if (b64.length % 4 === 1) { return new Error("Invalid input"); }
	while (b64.length % 4 !== 0) { b64 += "="; }
	if (b64.length === 0) { return new Uint8Array(0); }
	const missing = b64[b64.length-2] === "=" ? 2 : b64[b64.length-1] === "=" ? 1 : 0;
    if (b64[b64.length-2] === "=" && b64[b64.length-1] !== "=") { return new Error("malformed base64 input"); }
	const buf = new Uint8Array(b64.length / 4 * 3 - missing);
	for (let i=0; i<b64.length; i+=4) {
		const word24 = ($b64idict[b64[i]!]! << 18) | ($b64idict[b64[i+1]!]! << 12) | ($b64idict[b64[i+2]!]! << 6) | $b64idict[b64[i+3]!]!;
		const byte3 = (word24       ) & 0xFF;
		const byte2 = (word24 >> 8  ) & 0xFF;
		const byte1 = (word24 >> 16 ) & 0xFF;
		if (i !== b64.length - 4 || missing === 0) {
			buf.set([byte1, byte2, byte3], i/4*3);
		}
		else {
			if (missing === 1) { buf.set([byte1, byte2], i/4*3); }
			else if (missing === 2) { buf.set([byte1], i/4*3); }
			else { throw new Error("lol impossible"); }
		}
	}
	return buf;
}

function $writeI64(a: bigint): $J | Error { 
    if (a > $$i64Max || a < $$i64Min) { return new Error("i64 out of bounds"); }
    return a.toString(); 
}
function $writeU64(a: bigint): $J | Error { 
    if (a > $$u64Max || a < $$u64Min) { return new Error("u64 out of bounds"); }
    return a.toString(); 
}
function $writeF64(a: number): $J { 
    return a.toString(); 
}
function $writeBoolean(a: boolean): $J { 
    return a; 
}
function $writeNull(a: null): $J { 
    return null; 
}
function $writeBinary(a: Uint8Array): $J { 
    return $tob64(a) 
}
function $writeString(a: string): $J { 
    return a; 
}

// END OF JSON UTILS, BEGIN OF BIN UTILS

type $BNested = $BNested[]|$B

const $lenHelperStore = new WeakMap<$BNested, number>();
function $bNestedLen(bNested: $BNested): number {
    const cache = $lenHelperStore.get(bNested);
    if (cache !== undefined) { return cache; }
    if (bNested instanceof Uint8Array) { 
        $lenHelperStore.set(bNested, bNested.length);
        return bNested.length;
    } else {
        let acc = 0;
        for (const elem of bNested) { acc += $bNestedLen(elem); }
        $lenHelperStore.set(bNested, acc);
        return acc;
    }
}

function $getVarintDelimiter(bNested: $BNested): $B {
    const acc: number[] = [];
    let len = $bNestedLen(bNested);
    do {
        acc.push((len & 0x7F) | 0x80);
        len = len >> 7;
    } while (len > 0)
    acc[acc.length-1] = (acc[acc.length-1]!) & 0x7F;
    return new Uint8Array(acc);
}

function $varStringOf(string: string): $B {
    const acc: number[] = [];
    for (const char of string) {
        const code = char.charCodeAt(0);
        acc.push(code | 0x80);
    }
    acc[acc.length-1] = (acc[acc.length-1]!) & 0x7F;
    return new Uint8Array(acc);
}

function $$bigintSignedToPositive(b: bigint): bigint { return b < 0n ? ((-(b+1n) << 1n) | 1n) : b << 1n; }
function $$bigintPositiveToSigned(b: bigint): bigint { const sign = b & 1n, val = b >> 1n ; return sign ? -val - 1n : val; }
function $$ieee754ToBuf(n: number): Uint8Array { const buf = new ArrayBuffer(8); const view = new DataView(buf); view.setFloat64(0, n, true); return new Uint8Array(buf); }
function $$ieee754FromBuf(bytes: Uint8Array): number { const view = new DataView(bytes.buffer, bytes.byteOffset, 8); return view.getFloat64(0, true); }

function $$legalVarStringCharCode(cc: number): boolean {
    if (0x61 <= cc && cc <= 0x7A) { return true; } // lowercase
    if (0x41 <= cc && cc <= 0x5A) { return true; } // uppercase
    if (0x30 <= cc && cc <= 0x39) { return true; } // digits
    if (cc === 0x5F || cc === 0x2D) { return true; } // _, -
    return false;
}

function $$popVarString(b: $B): { varstring: string, rest: $B } | Error {
    if (b.length === 0) { return new Error("cannot seek varstring from a 0-length buffer"); }
    let acc = "";
    for (let i = 0; i < b.length; i++) {
        const endMarker = (b[i]! & 0x80) === 0;
        const value = (b[i]! & 0x7F);
        if (!$$legalVarStringCharCode(value)) { return new Error("invalid varstring charset"); }
        acc += String.fromCharCode(value);
        if (acc.length > 64) { return new Error("varstring did not terminate after 64 bytes"); }
        if (endMarker) { 
            return { varstring: acc, rest: b.subarray(i+1) }
        }
    }
    return new Error("attempted to seek unterminating varstring");
}

function $$seekVarIntAsNumber(b: $B): { varint: number, skip: number } | Error {
    if (b.length === 0) { return new Error("cannot seek varint from a 0-length buffer"); }
    let acc = 0;
    for (let i = 0; i < b.length; i++) {
        if (i >= 7) { return new Error("cannot ingest more than 49 bits of varint which exceeds js number's precision"); }
        const endMarker = (b[i]! & 0x80) === 0;
        const value = (b[i]! & 0x7F);
        acc |= value << (i*7);
        if (endMarker) { 
            return { varint: acc, skip: i+1 }
        }
    }
    return new Error("attempted to seek unterminating varint");
}

function $$popVarintDelimitedBuf(b: $B): { buf: $B, rest: $B } | Error {
    const tmp = $$seekVarIntAsNumber(b);
    if (tmp instanceof Error) { return new Error("malformed varint delimited buffer pattern", { cause: tmp }); }
    const { varint, skip } = tmp;
    if ((varint + skip) > b.length) { return new Error("nonterminating list due to elements with length exceeding buffer length"); }
    return { buf: b.subarray(skip, varint+skip), rest: b.subarray(varint+skip) };
}

// wire format is always LE
function $binParseI64(a: $B): bigint | Error {
    if (a.length > 8) { return new Error("slice is too long for i64 type"); }
    let acc = 0n;
    for (let i=0; i<a.length; i++) {
        acc |= BigInt(a[i]!) << BigInt(i*8);
    }
    return $$bigintPositiveToSigned(acc);
}

function $binParseU64(a: $B): bigint | Error {
    if (a.length > 8) { return new Error("slice is too long for u64 type"); }
    let acc = 0n;
    for (let i=0; i<a.length; i++) {
        acc |= BigInt(a[i]!) << BigInt(i*8);
    }
    return acc;
}

function $binParseF64(a: $B): number | Error {
    if (a.length !== 8) { return new Error("slice length is incorrect for f64 type"); }
    return $$ieee754FromBuf(a);
}

function $binParseBoolean(a: $B): boolean | Error {
    if (a.length !== 1) { return new Error("slice length is incorrect for boolean type"); }
    if (a[0] === 0) { return false; }
    if (a[0] === 1) { return true; }
    return new Error("boolean value range error");
}

function $binParseNull(a: $B): null | Error {
    if (a.length !== 0) { return new Error("slice length is incorrect for null type"); }
    return null;
}

function $binParseBinary(a: $B): Uint8Array | Error {
    return a;
}

function $binParseString(a: $B): string | Error {
    try {
        return new TextDecoder().decode(a);
    } catch(e) {
        if (e instanceof Error) { return new Error("text decode error", { cause: e }); }
        else { throw e; }
    }
}

function $binParseListOrTuple(a: $B): $B[] | Error {
    const acc = [] as $B[];
    while (a.length > 0) {
        const tmp = $$popVarintDelimitedBuf(a);
        if (tmp instanceof Error) { return new Error("bad list content", { cause: tmp }); }
        const { buf, rest } = tmp;
        acc.push(buf);
        a = rest;
    }
    return acc;
}

function $binParseStruct(a: $B): Record<string, $B> | Error {
    const acc: Record<string, $B> = Object.create(null);
    while (a.length > 0) {
        const tmp = $$popVarString(a);
        if (tmp instanceof Error) { return new Error("bad struct/enum content", { cause: tmp }); }
        const { varstring, rest } = tmp;
        if (varstring in acc) { return new Error("repeated entry in a struct/enum"); }
        const tmp2 = $$popVarintDelimitedBuf(rest);
        if (tmp2 instanceof Error) { return new Error("bad struct/enum content", { cause: tmp }); }
        const { buf, rest: rest2 } = tmp2;
        acc[varstring] = buf;
        a = rest2;
    }
    return acc;
}

function $binParseEnum(a: $B): [string, $B] | Error {
    const tmp = $binParseStruct(a);
    if (tmp instanceof Error) { return tmp; }
    const entires = Object.entries(tmp);
    if (entires.length !== 1) { return new Error("found 0 or multiple entries while parsing enum"); }
    return entires[0]!;
}

function $binParseMap(a: $B): Map<string, $B> | Error {
    const list = $binParseListOrTuple(a);
    if (list instanceof Error) { return new Error("a valid map buffer should be a valid list buffer", { cause: list }); }
    if (list.length % 2 !== 0) { return new Error("a map buffer must contain an even number of sub-buffers"); }
    const acc = new Map<string, $B>();
    for (let i=0; i<list.length; i+=2) {
        let mapkey: string;
        try { 
            mapkey = new TextDecoder().decode(list[i]); 
        } catch (e) { 
            if (e instanceof Error) { return new Error("error decoding mapkey", { cause: e }); }
            else { throw e; }
        }
        if (acc.has(mapkey)) { return new Error("repeated map key in map buffer"); }
        acc.set(mapkey, list[i+1]!);
    }
    return acc;
}

function $binWriteI64(a: bigint): $B | Error {
    if (a > $$i64Max) { return new Error("bigint exceeds i64 max value"); }
    if (a < $$i64Min) { return new Error("bigint exceeds i64 min value"); }
    let positive = $$bigintSignedToPositive(a);
    const acc = [] as number[];
    while (positive !== 0n) {
        acc.push(Number(positive & 0xFFn));
        positive = positive >> 8n;
    }
    return new Uint8Array(acc);
}

function $binWriteU64(a: bigint): $B | Error {
    if (a > $$u64Max) { return new Error("bigint exceeds u64 max value"); }
    if (a < $$u64Min) { return new Error("bigint exceeds u64 min value"); }
    const acc = [] as number[];
    while (a !== 0n) {
        acc.push(Number(a & 0xFFn));
        a = a >> 8n;
    }
    return new Uint8Array(acc);
}

function $binWriteF64(a: number): $B {
    return $$ieee754ToBuf(a);
}

function $binWriteBoolean(a: boolean): $B {
    const ret = new Uint8Array(1);
    ret.fill(a ? 1 : 0);
    return ret;
}

function $binWriteNull(a: null): $B {
    return new Uint8Array(0);
}

function $binWriteBinary(a: Uint8Array): $B {
    return a;
}

function $binWriteString(a: string): $B {
    return new TextEncoder().encode(a);
}

function $binConcat(nested: $BNested): $B {
    if (nested instanceof Uint8Array) { return nested; }
    const totalLen = $bNestedLen(nested);  
    const acc = new Uint8Array(totalLen);
    let i = 0;
    const flat = (nested as any).flat(Infinity) as Uint8Array[];
    for (const chunk of flat) {
        acc.set(chunk, i);
        i += chunk.length;
    }
    return acc;
}

/**
 * 
 * Tuple/List's layout:  VILB(Elem1) + VILB(Elem2) + ...
 * Map's layout:         VILB(key1) + VILB(Value1) + VILB(key2) + VILB(Value2) + ...  // looks like list!
 * Struct's layout:      Varstring(key1) + VILB(Value1) + Varstring(key2) + VILB(Value2) + ... 
 * Enum's layout:        Varstring(VariantKey) + VILB(VariantValue) 
 * I64/U64's layout:     raw_bits, 2's complement if signed, max 8 bytes
 * String/Binary layout: raw_content / utf-8
 * F64's layout:         8_bytes( IEEE754 )
 * Boolean's layout:     1_byte ( 0x1 / 0x0 )
 * Null's layout:        Zero-width buffer
 * 
 */
