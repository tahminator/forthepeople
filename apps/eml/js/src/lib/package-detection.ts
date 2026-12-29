import { htmlText } from "@/lib/copyable-code";
import { isDhl, isFedex, isPost, isUps, isUsps } from "@/lib/package-carriers";
import type { CarrierId } from "@/lib/package-carriers";
import { packageEstimate, packageStage } from "@/lib/package-stage";
import type { PackageStage } from "@/lib/package-stage";

export interface DetectedPackage {
  carrier: CarrierId;
  number: string;
  stage: PackageStage;
  estimate: string | null;
}

interface PackageSource {
  subject: string;
  text: string | null;
  html: string | null;
}

interface TrackingNumber {
  carrier: CarrierId;
  number: string;
}

interface CarrierRule {
  carrier: CarrierId;
  matches: (number: string) => boolean;
  mention?: RegExp;
}

const maxPackages = 4;
const contextLines = 2;

const shippingWords =
  /\b(?:track(?:ing)?|ship(?:ped|ping|ment)?|deliver(?:y|ed|ing)?|package|parcel)\b/iu;

const solidToken = /(?<![A-Z\d])[A-Z\d]{10,34}(?![A-Z\d])/giu;

const spacedTokens = [
  /(?<![A-Z\d])1Z(?: ?[A-Z\d]){16}(?![A-Z\d])/giu,
  /(?<![A-Z\d])\d{4}(?: \d{4}){2,6}(?: \d{2})?(?![A-Z\d])/gu,
  /(?<![A-Z\d])[A-Z]{2} \d{3} ?\d{3} ?\d{3} [A-Z]{2}(?![A-Z\d])/gu,
];

function withoutZip(token: string): string {
  if (/^420\d{27}$/u.test(token)) {
    return token.slice(8);
  }

  return /^420\d{31}$/u.test(token) ? token.slice(12) : token;
}

const rules: CarrierRule[] = [
  { carrier: "ups", matches: isUps },
  { carrier: "usps", matches: isUsps },
  { carrier: "amazon", matches: (number) => /^TBA\d{12}$/u.test(number) },
  { carrier: "usps", matches: (number) => number.endsWith("US") && isPost(number) },
  { carrier: "post", matches: isPost },
  { carrier: "fedex", matches: isFedex, mention: /fedex/iu },
  { carrier: "dhl", matches: isDhl, mention: /\bdhl\b/iu },
  {
    carrier: "ontrac",
    matches: (number) => /^(?:[CD]\d{14}|1LS\d{12,15})$/u.test(number),
    mention: /ontrac|lasership/iu,
  },
];

function identify(token: string, context: string): TrackingNumber | null {
  const number = withoutZip(token);
  const rule = rules.find(
    ({ matches, mention }) => matches(number) && (mention?.test(context) ?? true),
  );

  return rule === undefined ? null : { carrier: rule.carrier, number };
}

function tokensIn(text: string): string[] {
  const solid = [...text.matchAll(solidToken)].map(([token]) => token);
  const spaced = spacedTokens.flatMap((pattern) =>
    [...text.matchAll(pattern)].map(([token]) => token.replaceAll(" ", "")),
  );

  return [...solid, ...spaced].map((token) => token.toUpperCase());
}

function decoded(href: string): string {
  try {
    return decodeURIComponent(decodeURIComponent(href));
  } catch {
    return href;
  }
}

function linksIn(html: string | null): string[] {
  if (html === null) {
    return [];
  }

  const doc = new DOMParser().parseFromString(html, "text/html");

  return [...doc.querySelectorAll("a[href]")].map((link) =>
    decoded(link.getAttribute("href") ?? ""),
  );
}

function linesOf(subject: string, text: string): string[] {
  return [subject, ...text.split(/\r?\n/u)]
    .map((line) => line.trim())
    .filter((line) => line !== "");
}

function numbersInLines(lines: string[]): (TrackingNumber | null)[] {
  const mentions = lines.join("\n");

  return lines.flatMap((line, index) => {
    const nearby = lines.slice(Math.max(0, index - contextLines), index + 1).join("\n");
    const context = shippingWords.test(nearby) ? mentions : "";

    return tokensIn(line).map((token) => identify(token, context));
  });
}

function numbersIn(versions: string[][], links: string[]): TrackingNumber[] {
  const fromLines = versions.flatMap((lines) => numbersInLines(lines));
  const fromLinks = links.flatMap((link) => tokensIn(link).map((token) => identify(token, link)));
  const unique = new Map<string, TrackingNumber>();

  for (const found of [...fromLines, ...fromLinks]) {
    if (found !== null && !unique.has(found.number)) {
      unique.set(found.number, found);
    }
  }

  return [...unique.values()].slice(0, maxPackages);
}

export function findPackages({ subject, text, html }: PackageSource): DetectedPackage[] {
  const versions = [text, html === null ? null : htmlText(html)]
    .filter((version) => version !== null)
    .map((version) => linesOf(subject, version));
  const lines = versions.find((version) => version.length > 1) ?? [subject];

  if (!versions.some((version) => shippingWords.test(version.join("\n")))) {
    return [];
  }

  const numbers = numbersIn(versions, linksIn(html));

  if (numbers.length === 0) {
    return [];
  }

  const stage = packageStage(subject, lines.slice(1));
  const estimate = stage === "delivered" ? null : packageEstimate(lines);

  return numbers.map(({ carrier, number }) => ({ carrier, number, stage, estimate }));
}
