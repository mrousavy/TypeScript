//// [tests/cases/compiler/numberOperatorInference.ts] ////

//// [operators.d.ts]
interface NumberOperator<Op extends "+" | "-" | "*" | "/", Left extends number, Right extends number, Result extends number> {}

//// [geometry.ts]
declare const unit: unique symbol;
type Measure<Name> = number & { readonly [unit]: Name };

export type Duration = Measure<"duration">;
export type Speed = Measure<"speed">;
export type Length = Measure<"length">
    & NumberOperator<"+", Length, Length, Length>
    & NumberOperator<"*", Length, number, Length>
    & NumberOperator<"*", number, Length, Length>
    & NumberOperator<"/", Length, Duration, Speed>;

export type Position = Measure<"position">
    & NumberOperator<"-", Position, Position, Length>
    & NumberOperator<"+", Position, Length, Position>;

export const start = 3 as Position;
export const end = 9 as Position;
export const elapsed = 2 as Duration;

//// [travel.ts]
import { start, end, elapsed, type Length } from "./geometry";

export const distance = end - start;
export const speed = distance / elapsed;
export const sum = distance + distance;
export const points = [start + distance, end];
export const scaled = [distance * 2, 2 * distance];
export const label = distance + " m";
export const unmarked = elapsed + elapsed;

export function twice<T extends Length>(x: T) {
    return x + x;
}
export function wide<T extends number>(x: T) {
    return x + x;
}
export let total = distance;
total += distance;


//// [geometry.js]
export const start = 3;
export const end = 9;
export const elapsed = 2;
//// [travel.js]
import { start, end, elapsed } from "./geometry";
export const distance = end - start;
export const speed = distance / elapsed;
export const sum = distance + distance;
export const points = [start + distance, end];
export const scaled = [distance * 2, 2 * distance];
export const label = distance + " m";
export const unmarked = elapsed + elapsed;
export function twice(x) {
    return x + x;
}
export function wide(x) {
    return x + x;
}
export let total = distance;
total += distance;


//// [geometry.d.ts]
declare const unit: unique symbol;
type Measure<Name> = number & {
    readonly [unit]: Name;
};
export type Duration = Measure<"duration">;
export type Speed = Measure<"speed">;
export type Length = Measure<"length"> & NumberOperator<"+", Length, Length, Length> & NumberOperator<"*", Length, number, Length> & NumberOperator<"*", number, Length, Length> & NumberOperator<"/", Length, Duration, Speed>;
export type Position = Measure<"position"> & NumberOperator<"-", Position, Position, Length> & NumberOperator<"+", Position, Length, Position>;
export declare const start: Position;
export declare const end: Position;
export declare const elapsed: Duration;
export {};
//// [travel.d.ts]
import { type Length } from "./geometry";
export declare const distance: number;
export declare const speed: number;
export declare const sum: number;
export declare const points: number[];
export declare const scaled: number[];
export declare const label: string;
export declare const unmarked: number;
export declare function twice<T extends Length>(x: T): number;
export declare function wide<T extends number>(x: T): number;
export declare let total: number;
