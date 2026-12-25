# condo-reserves

Straight-line reserve funding for condo associations, in plain Python with no dependencies.

```python
from condo_reserves import Component, compute

r = compute([
    Component("Roof", 450_000, 8, 120_000),
    Component("Plumbing", 350_000, 15, 40_000),
], units=60)
print(round(r.total_annual, 2))      # 61916.67
print(round(r.monthly_per_unit, 2))  # 86.0
```

For each component, the replacement cost (grown by inflation, if you give a rate) less the reserve already set aside is divided by the years left. `compute` returns the totals and one line per component.

The same calculation runs in the browser: [Florida condo reserve calculator](https://agenbord.co/florida-condo-reserve-calculator). The method and its limits are described there.

It does not model pooled reserves, interest or unequal shares per unit. General information, not legal, engineering or financial advice. MIT License.
