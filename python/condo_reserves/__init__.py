"""Straight-line reserve funding for condo associations.

For each building component: the replacement cost, optionally grown by
inflation over the remaining life, less the reserve already set aside,
divided by the years left.

The same calculation runs in the browser at
https://agenbord.co/florida-condo-reserve-calculator

General information, not legal, engineering or financial advice.
"""

from __future__ import annotations

import math
from dataclasses import dataclass, field
from typing import Iterable

__all__ = ["Component", "Line", "Result", "compute"]
__version__ = "1.0.0"


@dataclass(frozen=True)
class Component:
    """One part of the building. Amounts are in dollars, the life in years."""

    name: str
    cost: float
    remaining_life: float
    balance: float = 0.0


@dataclass(frozen=True)
class Line:
    name: str
    cost: float
    remaining_life: int
    balance: float
    future_cost: float
    shortfall: float
    annual: float
    funded_pct: float


@dataclass(frozen=True)
class Result:
    """Totals for the association, in unrounded dollars."""

    total_cost: float
    total_balance: float
    total_annual: float
    monthly_total: float
    monthly_per_unit: float
    funded_pct: float
    lines: list[Line] = field(default_factory=list)


def _clean(n: float, minimum: float = 0.0) -> float:
    return max(minimum, float(n)) if math.isfinite(n) else minimum


def _whole(n: float) -> int:
    return max(1, math.floor(_clean(n, 1.0) + 0.5))


def _funded(balance: float, cost: float) -> float:
    return min(100.0, balance / cost * 100) if cost > 0 else 100.0


def compute(components: Iterable[Component], units: float, inflation_pct: float = 0.0) -> Result:
    """Return the yearly and monthly reserve need.

    Input is cleaned rather than rejected: negative or invalid amounts count
    as 0, and the remaining life and the number of units are rounded to whole
    numbers of at least 1. The amount per unit is an equal share.
    """
    rate = _clean(inflation_pct) / 100
    lines = []
    for c in components:
        cost, balance, life = _clean(c.cost), _clean(c.balance), _whole(c.remaining_life)
        future_cost = cost * (1 + rate) ** life
        shortfall = max(0.0, future_cost - balance)
        lines.append(Line(c.name, cost, life, balance, future_cost, shortfall, shortfall / life, _funded(balance, cost)))
    total_cost = sum(x.cost for x in lines)
    total_balance = sum(x.balance for x in lines)
    total_annual = sum(x.annual for x in lines)
    return Result(
        total_cost=total_cost,
        total_balance=total_balance,
        total_annual=total_annual,
        monthly_total=total_annual / 12,
        monthly_per_unit=total_annual / 12 / _whole(units),
        funded_pct=_funded(total_balance, total_cost),
        lines=lines,
    )
