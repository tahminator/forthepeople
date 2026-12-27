import { z } from "zod";

const loginErrorSchema = z.enum(["not_allowed", "failed"]);

const messages = {
  not_allowed: "This Google account can’t sign in here. Ask an admin to give it access.",
  failed: "Sign-in failed. Please try again.",
} as const;

export function loginErrorMessage(raw: string | null): string | undefined {
  const parsed = loginErrorSchema.safeParse(raw);

  return parsed.success ? messages[parsed.data] : undefined;
}
