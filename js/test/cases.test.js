import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { computeReserves } from "../index.js";

const cases = JSON.parse(readFileSync(new URL("../../testdata/cases.json", import.meta.url)));

for (const c of cases) {
  test(c.name, () => {
    const r = computeReserves(c.components.map((x, i) => ({ id: String(i), ...x })), c.units, c.inflationPct);
    for (const [key, want] of Object.entries(c.expect)) {
      assert.ok(Math.abs(r[key] - want) <= 0.005, `${key} is ${r[key]}, not ${want}`);
    }
  });
}
