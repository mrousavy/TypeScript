// @target: esnext
// @module: preserve
// @strict: true
// @noEmit: true

// @filename: use.ts
declare const tag: unique symbol;
type Unit<K> = number & { readonly [tag]: K };
type Span = Unit<"span">
    & NumberOperator<"+", Span, Span, Span>
    & NumberOperator<"*", Span, number, Span>;
type Instant = Unit<"instant">
    & NumberOperator<"+", Instant, Span, Instant>
    & NumberOperator<"-", Instant, Instant, Span>;
type Count = Unit<"count">;
declare const span: Span, time: Instant, count: Count;
declare const either: Span | Instant, maybe: Span | Count;

const sum: Span = span + span;
const moved: Instant = time + span;
const mixed = either + span;
const missing = maybe + span;
const wrongOrder = span + time;
const noScalar = span + 1;
const wrongUnit = span * count;
const identity: Span = count;
const literal: Span = 1;

let elapsed = span;
elapsed += span;
let position = time;
position -= time;

function preserve<T extends Span>(x: T): T {
    return x + x;
}

function accumulate(values: Span[]) {
    let total = span;
    for (const value of values) total = total + value;
    return total;
}

function invalidLoop(repeat: boolean) {
    let total;
    total = span;
    while (repeat) total = total + count;
    return total;
}

function partialLoop(repeat: boolean) {
    let total;
    total = span;
    while (repeat) total = total + maybe;
    return total;
}
const outsideLoop = span + maybe;
