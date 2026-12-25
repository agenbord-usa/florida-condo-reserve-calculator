import assert from "node:assert/strict";
import { test } from "node:test";
import { computeReserves } from "../index.js";

const near = (actual, expected, tolerance = 0.005) =>
  assert.ok(Math.abs(actual - expected) <= tolerance, `${actual} is not within ${tolerance} of ${expected}`);

test("spreads the shortfall evenly over the remaining life", () => {
  const r = computeReserves([{ id: "roof", name: "Roof", cost: 300_000, remainingLife: 10, balance: 100_000 }], 50);
  assert.equal(r.lines[0].shortfall, 200_000);
  assert.equal(r.lines[0].annual, 20_000);
  assert.equal(r.totalAnnual, 20_000);
  near(r.monthlyTotal, 1_666.67);
  near(r.monthlyPerUnit, 33.33);
  near(r.fundedPct, 33.33);
});

test("grows the cost by inflation over the remaining life", () => {
  const r = computeReserves([{ id: "paint", name: "Paint", cost: 100_000, remainingLife: 2, balance: 0 }], 10, 3);
  near(r.lines[0].futureCost, 106_090);
  near(r.lines[0].annual, 53_045);
});

test("adds up several components (the README example)", () => {
  const r = computeReserves(
    [
      { id: "roof", name: "Roof", cost: 450_000, remainingLife: 8, balance: 120_000 },
      { id: "plumbing", name: "Plumbing", cost: 350_000, remainingLife: 15, balance: 40_000 },
      { id: "windows", name: "Windows and exterior doors", cost: 520_000, remainingLife: 14, balance: 50_000 },
    ],
    60,
  );
  assert.equal(r.totalCost, 1_320_000);
  assert.equal(r.totalBalance, 210_000);
  // 330,000 / 8 + 310,000 / 15 + 470,000 / 14
  near(r.totalAnnual, 95_488.1);
  near(r.monthlyTotal, 7_957.34);
  near(r.monthlyPerUnit, 132.62);
  near(r.fundedPct, 15.91);
});

test("never asks for a negative contribution", () => {
  const r = computeReserves([{ id: "a", name: "Overfunded", cost: 10_000, remainingLife: 5, balance: 20_000 }], 10);
  assert.equal(r.lines[0].annual, 0);
  assert.equal(r.lines[0].fundedPct, 100);
});

test("replaces bad input with safe values", () => {
  const r = computeReserves([{ id: "b", name: "Bad", cost: NaN, remainingLife: 0, balance: -5 }], 0);
  assert.equal(r.lines[0].cost, 0);
  assert.equal(r.lines[0].balance, 0);
  assert.equal(r.lines[0].remainingLife, 1);
  assert.equal(r.totalAnnual, 0);
  assert.ok(Number.isFinite(r.monthlyPerUnit));
});

test("handles an empty list and leaves its input unchanged", () => {
  assert.equal(computeReserves([], 10).totalAnnual, 0);
  const input = [{ id: "roof", name: "Roof", cost: 1_000, remainingLife: 2.4, balance: 0 }];
  const copy = structuredClone(input);
  computeReserves(input, 1, 5);
  assert.deepEqual(input, copy);
});
