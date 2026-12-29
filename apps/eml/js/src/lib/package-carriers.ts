export type CarrierId = "ups" | "usps" | "fedex" | "dhl" | "amazon" | "ontrac" | "post";

export interface Carrier {
  name: string;
  siteName: string;
  trackingUrl: (number: string) => string;
}

function digitsOf(value: string): number[] {
  return Array.from(value, Number);
}

function weightedSum(digits: number[], weights: number[]): number {
  let sum = 0;

  for (const [index, digit] of digits.entries()) {
    sum += digit * (weights[index % weights.length] ?? 0);
  }

  return sum;
}

export const carriers: Record<CarrierId, Carrier> = {
  ups: {
    name: "UPS",
    siteName: "UPS",
    trackingUrl: (number) => `https://www.ups.com/track?tracknum=${number}`,
  },
  usps: {
    name: "USPS",
    siteName: "USPS",
    trackingUrl: (number) => `https://tools.usps.com/go/TrackConfirmAction?tLabels=${number}`,
  },
  fedex: {
    name: "FedEx",
    siteName: "FedEx",
    trackingUrl: (number) => `https://www.fedex.com/fedextrack/?trknbr=${number}`,
  },
  dhl: {
    name: "DHL",
    siteName: "DHL",
    trackingUrl: (number) =>
      `https://www.dhl.com/us-en/home/tracking.html?tracking-id=${number}&submit=1`,
  },
  amazon: {
    name: "Amazon",
    siteName: "Amazon",
    trackingUrl: (number) => `https://track.amazon.com/tracking/${number}`,
  },
  ontrac: {
    name: "OnTrac",
    siteName: "OnTrac",
    trackingUrl: (number) => `https://www.ontrac.com/tracking/?number=${number}`,
  },
  post: {
    name: "International post",
    siteName: "17TRACK",
    trackingUrl: (number) => `https://t.17track.net/en#nums=${number}`,
  },
};

export function isUps(number: string): boolean {
  if (!/^1Z[0-9A-Z]{15}\d$/u.test(number)) {
    return false;
  }

  const values = Array.from(number.slice(2, -1), (char) =>
    /\d/u.test(char) ? Number(char) : ((char.codePointAt(0) ?? 0) - 63) % 10,
  );

  return (10 - (weightedSum(values, [1, 2]) % 10)) % 10 === Number(number.at(-1));
}

function hasMod10Check(number: string): boolean {
  const reversed = digitsOf(number.slice(0, -1)).toReversed();

  return (10 - (weightedSum(reversed, [3, 1]) % 10)) % 10 === Number(number.at(-1));
}

export function isUsps(number: string): boolean {
  return /^9[1-5]\d{18}(?:\d{2})?$/u.test(number) && hasMod10Check(number);
}

export function isFedex(number: string): boolean {
  if (/^\d{15}$/u.test(number)) {
    return hasMod10Check(number);
  }

  if (!/^\d{12}$/u.test(number)) {
    return false;
  }

  const sum = weightedSum(digitsOf(number.slice(0, -1)), [3, 1, 7]);

  return (sum % 11) % 10 === Number(number.at(-1));
}

export function isDhl(number: string): boolean {
  return /^\d{10}$/u.test(number) && Number(number.slice(0, -1)) % 7 === Number(number.at(-1));
}

export function isPost(number: string): boolean {
  if (!/^[A-Z]{2}\d{9}[A-Z]{2}$/u.test(number)) {
    return false;
  }

  const sum = weightedSum(digitsOf(number.slice(2, 10)), [8, 6, 4, 2, 3, 5, 9, 7]);
  const check = [5, 0, 9, 8, 7, 6, 5, 4, 3, 2, 1][sum % 11];

  return check === Number(number.at(10));
}
