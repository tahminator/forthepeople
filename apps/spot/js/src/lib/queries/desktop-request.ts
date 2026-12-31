import { z } from "zod";

import { ProblemError } from "@forthepeople/ui/lib/errors";

const problemSchema = z.object({ status: z.number(), detail: z.string() });

export async function desktopRequest(method: string, path: string): Promise<Response> {
  const response = await fetch(path, { method });

  if (!response.ok) {
    throw new ProblemError(problemSchema.parse(await response.json()), null);
  }

  return response;
}
