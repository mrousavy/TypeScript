// @target: esnext
// @module: preserve
// @strict: true
// @noCheck: true
// @declaration: true
// @emitDeclarationOnly: true
// @noTypesAndSymbols: true

type Distance = number & { readonly unit: "distance" }
    & NumberOperator<"+", Distance, Distance, Distance>;
type Digit = 1 | 2 | 3 | 4 | 5 | 6 | 7;
type Segment<T> = T extends string ? Distance & { readonly id: T } : never;
// The product of two 343-member unions exceeds the complexity limit.
declare const segment: Segment<`${Digit}${Digit}${Digit}`>;
declare const distance: Distance;

export const sum = distance + distance;
export const invalid = distance + 1;
export const oversized = segment + segment;
