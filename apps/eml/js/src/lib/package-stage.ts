export type PackageStage = "label" | "transit" | "out" | "pickup" | "delivered" | "problem";

const openingLines = 15;

const notYet =
  /\b(?:(?:will|to|can|could|may|might|should|must|not|once|when|after|until|if)\b[^.!?\n]{0,40}\bdelivered|undelivered|(?:not|isn[’']t)\b[^.!?\n]{0,20}\bout for delivery)\b/giu;

const subjectStages: [PackageStage, RegExp][] = [
  [
    "problem",
    /\b(?:delay(?:ed)?|delivery (?:exception|attempt(?:ed)?|problem|issue)|unable to deliver|missed (?:you|delivery)|undeliverable)\b/iu,
  ],
  ["delivered", /\bdelivered\b/iu],
  ["pickup", /\b(?:ready|available) for pick ?-?up\b/iu],
  ["out", /\b(?:out for delivery|arriving today|delivery today)\b/iu],
  [
    "label",
    /\b(?:label (?:has been |was )?created|preparing (?:your|to ship)|shipment (?:ready|information)|will (?:soon )?be handed (?:over )?to|getting ready to ship)\b/iu,
  ],
  [
    "transit",
    /\b(?:shipped|on (?:its|the) way|in transit|has shipped|arriving|expected delivery)\b/iu,
  ],
];

const bodyStages: [PackageStage, RegExp][] = [
  [
    "problem",
    /\b(?:(?:has been|is|was) delayed|delivery exception|(?:we )?attempted (?:to deliver|delivery)|unable to deliver)\b/iu,
  ],
  ["delivered", /\b(?:has been|have been|was|were) delivered\b/iu],
  ["pickup", /\b(?:ready|available) for pick ?-?up\b/iu],
  ["out", /\bout for delivery\b/iu],
  [
    "label",
    /\b(?:label (?:has been |was )?created|carrier (?:has not|hasn[’']t) (?:yet )?(?:received|picked up)|will (?:soon )?be (?:handed (?:over )?to|picked up by))\b/iu,
  ],
];

function firstStage(text: string, stages: [PackageStage, RegExp][]): PackageStage | null {
  return stages.find(([, pattern]) => pattern.test(text))?.[0] ?? null;
}

export function packageStage(subject: string, lines: string[]): PackageStage {
  const opening = lines.slice(0, openingLines).join("\n");

  return (
    firstStage(subject.replaceAll(notYet, ""), subjectStages) ??
    firstStage(opening.replaceAll(notYet, ""), bodyStages) ??
    "transit"
  );
}

const weekday = String.raw`(?:mon|tues?|wed(?:nes)?|thu(?:rs)?|fri|sat(?:ur)?|sun)(?:day)?`;
const month = String.raw`(?:jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)`;
const day = String.raw`${month}\.? \d{1,2}`;
const numericDay = String.raw`\d{1,2}/\d{1,2}(?:/(?:\d{4}|\d{2}))?`;
const label = String.raw`(?:(?:estimated|expected|scheduled) (?:delivery|arrival)(?: date)?|arriv(?:ing|es)|delivery (?:date|by)|(?:should|will) be delivered|get it)`;

const estimatePattern = new RegExp(
  String.raw`\b${label}\b[ :]{0,3}(?:(?:by|on|is) )?(?<date>(?:${weekday},? )?${day}(?: ?[-–] ?(?:(?:${weekday},? )?${day}|\d{1,2}))?|${numericDay})(?![\d/])`,
  "iu",
);

export function packageEstimate(lines: string[]): string | null {
  const text = lines.join(" ").replaceAll(/\s+/gu, " ");

  return estimatePattern.exec(text)?.groups?.["date"] ?? null;
}
