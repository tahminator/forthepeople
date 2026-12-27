import { useState } from "react";

import { Card, CardContent } from "@forthepeople/ui/components/ui/card";

import type { Login } from "@/lib/types/api";

const mask = "••••••••";

function Key({ name }: { name: string }) {
  return <span className="text-primary">{JSON.stringify(name)}</span>;
}

function Value({ value }: { value: string | number }) {
  return <span className="text-muted-foreground">{JSON.stringify(value)}</span>;
}

export function LoginJson({ login }: { login: Login }) {
  const [revealed, setRevealed] = useState(false);

  return (
    <Card>
      <CardContent>
        <pre className="overflow-x-auto font-mono text-sm leading-6" aria-label="Test result">
          {"{\n  "}
          <Key name="email" />
          {": "}
          <Value value={login.email} />
          {",\n  "}
          <Key name="password" />
          {": "}
          <button
            type="button"
            aria-label={revealed ? "Hide password" : "Show password"}
            aria-pressed={revealed}
            className="rounded-md bg-fill px-1 text-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring"
            onClick={() => {
              setRevealed(!revealed);
            }}
          >
            {revealed ? JSON.stringify(login.password) : `"${mask}"`}
          </button>
          {",\n  "}
          <Key name="totp" />
          {": {\n    "}
          <Key name="code" />
          {": "}
          <Value value={login.totp.code} />
          {",\n    "}
          <Key name="remainingMs" />
          {": "}
          <Value value={login.totp.remainingMs} />
          {"\n  }\n}"}
        </pre>
      </CardContent>
    </Card>
  );
}
