/**
 * Straight-line reserve funding, component by component.
 *
 * For each component: take the replacement cost (grown by inflation over the
 * remaining life, if a rate is given), subtract what is already in reserve for
 * it, and divide the rest by the years left.
 *
 * Florida also allows pooled reserves (s. 718.112(2)(f)4., Florida Statutes).
 * This module does not model them.
 */

/**
 * @typedef {object} ReserveComponent
 * @property {string} id
 * @property {string} name
 * @property {number} cost Replacement or deferred-maintenance cost today, in dollars.
 * @property {number} remainingLife Years until it must be replaced or repaired.
 * @property {number} balance Reserve already set aside for it, in dollars.
 */

/**
 * @typedef {object} ReserveFigures
 * @property {number} futureCost Cost at the end of the remaining life, after inflation.
 * @property {number} shortfall Amount still to save. Never negative.
 * @property {number} annual Contribution needed each year.
 * @property {number} fundedPct Balance as a percentage of today's cost, 0 to 100.
 */

/** @typedef {ReserveComponent & ReserveFigures} ReserveLine */

/**
 * @typedef {object} ReserveResult
 * @property {ReserveLine[]} lines One line per component, in the order given.
 * @property {number} totalCost
 * @property {number} totalBalance
 * @property {number} totalAnnual
 * @property {number} monthlyTotal
 * @property {number} monthlyPerUnit Equal share per unit. Real shares follow the declaration of condominium.
 * @property {number} fundedPct
 */

/** Replaces NaN and Infinity with the minimum, and raises anything below it. */
const clean = (n, min = 0) => (Number.isFinite(n) ? Math.max(min, n) : min);

/**
 * @param {ReserveComponent[]} components
 * @param {number} units Number of units in the association.
 * @param {number} [inflationPct] Yearly cost inflation in percent, for example 3 for 3%.
 * @returns {ReserveResult}
 */
export function computeReserves(components, units, inflationPct = 0) {
  const rate = clean(inflationPct) / 100;

  const lines = components.map((component) => {
    const cost = clean(component.cost);
    const balance = clean(component.balance);
    const remainingLife = Math.max(1, Math.round(clean(component.remainingLife, 1)));
    const futureCost = cost * Math.pow(1 + rate, remainingLife);
    const shortfall = Math.max(0, futureCost - balance);
    return {
      ...component,
      cost,
      balance,
      remainingLife,
      futureCost,
      shortfall,
      annual: shortfall / remainingLife,
      fundedPct: cost > 0 ? Math.min(100, (balance / cost) * 100) : 100,
    };
  });

  const sum = (key) => lines.reduce((total, line) => total + line[key], 0);
  const totalCost = sum("cost");
  const totalBalance = sum("balance");
  const totalAnnual = sum("annual");
  const unitCount = Math.max(1, Math.round(clean(units, 1)));

  return {
    lines,
    totalCost,
    totalBalance,
    totalAnnual,
    monthlyTotal: totalAnnual / 12,
    monthlyPerUnit: totalAnnual / 12 / unitCount,
    fundedPct: totalCost > 0 ? Math.min(100, (totalBalance / totalCost) * 100) : 100,
  };
}
