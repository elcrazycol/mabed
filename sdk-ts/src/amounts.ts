/**
 * Amount helpers for MBD and other six-decimal chain assets.
 *
 * The chain speaks in integer base units (`umbd`), while people and storefronts
 * think in display units ("8.9 MBD"). Keeping the conversion in one place
 * avoids floating point drift and off-by-a-million bugs.
 */

/** Base units per display unit for MBD (`1 MBD = 1_000_000 umbd`). */
export const MBD_DECIMALS = 6;

/**
 * Formats base units as a decimal string without trailing zeros.
 *
 * ```ts
 * formatUnits("8900000"); // "8.9"
 * formatUnits("1000000"); // "1"
 * formatUnits("-488000"); // "-0.488"
 * ```
 */
export function formatUnits(
  amount: string | bigint,
  decimals = MBD_DECIMALS,
): string {
  assertDecimals(decimals);
  let value: bigint;
  try {
    value = typeof amount === "bigint" ? amount : BigInt(amount.trim());
  } catch {
    throw new Error(`invalid integer amount: ${amount}`);
  }
  const negative = value < 0n;
  if (negative) value = -value;
  const base = 10n ** BigInt(decimals);
  const whole = value / base;
  const fraction = (value % base)
    .toString()
    .padStart(decimals, "0")
    .replace(/0+$/, "");
  return `${negative ? "-" : ""}${whole}${fraction ? `.${fraction}` : ""}`;
}

/**
 * Converts display units to integer base units. Strings are exact; numbers are
 * rounded to `decimals` places.
 *
 * ```ts
 * parseUnits("8.9"); // "8900000"
 * parseUnits("0.5"); // "500000"
 * ```
 */
export function parseUnits(
  value: string | number,
  decimals = MBD_DECIMALS,
): string {
  assertDecimals(decimals);
  const text =
    typeof value === "number"
      ? formatNumber(value, decimals)
      : value.trim();
  const match = /^(-?)(\d+)(?:\.(\d*))?$/.exec(text);
  if (!match) throw new Error(`invalid amount: ${value}`);
  const [, sign, whole, fraction = ""] = match;
  if (fraction.length > decimals) {
    throw new Error(`too many decimal places (max ${decimals}): ${value}`);
  }
  const digits = `${whole}${fraction.padEnd(decimals, "0")}`.replace(
    /^0+(?=\d)/,
    "",
  );
  const amount = BigInt(digits);
  return `${sign === "-" && amount !== 0n ? "-" : ""}${amount}`;
}

function assertDecimals(decimals: number): void {
  if (!Number.isInteger(decimals) || decimals < 0 || decimals > 18) {
    throw new Error(`decimals must be an integer between 0 and 18: ${decimals}`);
  }
}

function formatNumber(value: number, decimals: number): string {
  if (!Number.isFinite(value)) throw new Error(`invalid amount: ${value}`);
  const text = value.toFixed(decimals);
  return text.includes(".") ? text.replace(/0+$/, "").replace(/\.$/, "") : text;
}
