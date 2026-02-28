import { __B, B } from "./out"

const data: __B = -288n;
const json = B.toJson(data);
const bin = B.toBinary(data);
if (json instanceof Error) throw json;
if (bin instanceof Error) throw bin;




console.log(B.toJson(data))
console.log(B.toBinary(data))
console.log(B.fromBinary(bin))
console.log(B.fromJson(json))
