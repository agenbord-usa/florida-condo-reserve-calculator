# Florida condo reserve calculator

Works out how much a condo association needs to put into reserves each year, and what that means per unit per month. The same calculation comes as a Go package, a Python package, a JavaScript function and a spreadsheet.

You can also use it in the browser: [Florida condo reserve calculator](https://agenbord.co/florida-condo-reserve-calculator).

| Folder | What it is |
|---|---|
| `/` | Go package `condoreserve` |
| `python/` | Python package `condo-reserves` |
| `js/` | One JavaScript file without dependencies |
| `spreadsheet/` | Worksheet with formulas |
| `testdata/` | Test cases that all three languages share |

## How it works

It uses the straight-line method, one building component at a time:

1. Take the replacement cost. If you give an inflation rate, the cost grows by that rate over the remaining life.
2. Subtract what is already in reserve for that component. The result never goes below zero.
3. Divide by the years left. That is the yearly contribution for the component.

The yearly contributions are added up, divided by 12, and divided by the number of units.

## Go

```go
r := condoreserve.Compute([]condoreserve.Component{
	{Name: "Roof", Cost: 450000, RemainingLife: 8, Balance: 120000},
	{Name: "Plumbing", Cost: 350000, RemainingLife: 15, Balance: 40000},
}, 60, 0) // 60 units, no inflation
fmt.Printf("%.2f\n", r.MonthlyPerUnit) // 86.00
```

## Python

```python
from condo_reserves import Component, compute

r = compute([
    Component("Roof", 450_000, 8, 120_000),
    Component("Plumbing", 350_000, 15, 40_000),
], units=60)
print(round(r.monthly_per_unit, 2))  # 86.0
```

## JavaScript

```js
import { computeReserves } from "./js/index.js";

const r = computeReserves([
  { id: "roof", name: "Roof", cost: 450_000, remainingLife: 8, balance: 120_000 },
  { id: "plumbing", name: "Plumbing", cost: 350_000, remainingLife: 15, balance: 40_000 },
], 60);
r.monthlyPerUnit.toFixed(2); // "86.00"
```

These are example figures, not a real association. All amounts are unrounded dollars.

## Limits

- **Not a reserve study.** Florida's [section 718.112(2)(g)](https://www.flsenate.gov/Laws/Statutes/2026/718.112) requires a structural integrity reserve study (SIRS) for residential condo buildings of three or more habitable stories. Take your costs and remaining lives from that study. Our [SIRS guide](https://agenbord.co/guides/florida-sirs-structural-integrity-reserve-study) explains what it covers.
- **No pooled reserves.** Florida also lets associations pool reserves across components (section 718.112(2)(f)4). This is not modeled.
- **Equal shares per unit.** Real assessments follow each unit's share in the declaration of condominium.
- **No interest** on the reserve balance is counted.
- **Percent funded** compares the balance with today's cost, not with the cost after inflation.

Input is cleaned rather than rejected: negative or invalid amounts count as 0, and the remaining life and the number of units are rounded to whole numbers of at least 1.

This is general information. It is not legal, engineering or financial advice.

## Tests

```sh
go test ./...
cd js && npm test
cd python && PYTHONPATH=. python3 -m unittest discover -s tests
```

## License

MIT. See [LICENSE](LICENSE).
