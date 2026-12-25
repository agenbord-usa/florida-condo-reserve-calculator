import json
import math
import unittest
from pathlib import Path

from condo_reserves import Component, compute

CASES = json.loads((Path(__file__).parents[2] / "testdata" / "cases.json").read_text())


class SharedCases(unittest.TestCase):
    def test_cases(self):
        self.assertTrue(CASES)
        for c in CASES:
            with self.subTest(c["name"]):
                parts = [Component(x["name"], x["cost"], x["remainingLife"], x["balance"]) for x in c["components"]]
                r = compute(parts, c["units"], c["inflationPct"])
                self.assertAlmostEqual(r.total_annual, c["expect"]["totalAnnual"], delta=0.005)
                self.assertAlmostEqual(r.monthly_total, c["expect"]["monthlyTotal"], delta=0.005)
                self.assertAlmostEqual(r.monthly_per_unit, c["expect"]["monthlyPerUnit"], delta=0.005)
                self.assertAlmostEqual(r.funded_pct, c["expect"]["fundedPct"], delta=0.005)

    def test_invalid_numbers_count_as_zero(self):
        r = compute([Component("Roof", math.nan, math.inf, -5)], math.nan, -3)
        self.assertEqual(r.total_annual, 0)
        self.assertEqual(r.lines[0].remaining_life, 1)
        self.assertEqual(r.lines[0].balance, 0)


if __name__ == "__main__":
    unittest.main()
