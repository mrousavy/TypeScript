// @target: esnext
// @module: preserve
// @strict: true
// @noEmit: true
// @skipLibCheck: true

// @filename: library.d.ts
type Measure<Tag> = number & { readonly unit: Tag };
type Length = Measure<"length"> & NumberOperator<"+", Length, Length, Length>;
type Optional = number & { readonly unit?: "optional" } & NumberOperator<"+", Optional, Optional, Length>;
type Invalid<T extends number> = Measure<"invalid"> & NumberOperator<"+", Measure<"invalid">, Measure<"invalid">, T>;

declare class Box { private tag: string; }
declare const instance: Invalid<number & Box>;
declare const precise: Invalid<1>;
declare const callable: Invalid<number & { readonly run: () => void }>;
declare const wrong: Invalid<string>;
declare const ambiguous: Length & NumberOperator<"+", Length, Length, number>;

// @filename: use.ts
const raw: Optional = 1;
const forged: Length = raw + raw;
const object = instance + instance;
const literal = precise + precise;
const method = callable + callable;
const nonNumeric = wrong + wrong;
const conflict = ambiguous + ambiguous;

declare const lengthValue: Length;
declare const box: { get value(): Length; set value(v: NoInfer<Length>) };
(box.value) += lengthValue;
box["value"] += lengthValue;

declare const mixed: { get value(): number; set value(v: Length) };
mixed["value"] += lengthValue;
declare const writeOnly: { set value(v: Length) };
writeOnly.value += lengthValue;

declare const choices: { x: number; y: Length };
declare const key: "x" | "y";
choices[key] += lengthValue;

function genericResult<T>(input: Invalid<number & { readonly member: T }>) {
    return input + input;
}

// A compatible redeclaration of a number method doesn't create a brand.
type Formatted = number & { toFixed(format: string): string };
type Plain = number & { toFixed(digits: any): string } & NumberOperator<"+", Length, Formatted, Length>;
const plain: Plain = 1;
const unbranded = lengthValue + plain;
