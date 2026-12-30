import { DesktopConnect } from "@/app/_components/connect/desktop-connect";
import { HostedConnect } from "@/app/_components/connect/hosted-connect";
import { isDesktopApp } from "@/lib/desktop";

export function ConnectPage() {
  return (
    <div className="mx-auto flex w-full max-w-sm flex-1 flex-col justify-center gap-10 px-2 pb-10">
      <div className="flex flex-col items-center gap-4 text-center">
        <img
          src="/logo.svg"
          alt=""
          width={96}
          height={96}
          className="size-24 rounded-[22%] shadow-[0_8px_24px_rgba(0,0,0,0.12)]"
        />
        <h1 className="type-title2 font-bold">Connect your Spotify</h1>
        <p className="type-body text-muted-foreground">
          spot plays your music and shows your library. You need Spotify Premium.
        </p>
      </div>
      {isDesktopApp ? <DesktopConnect /> : <HostedConnect />}
    </div>
  );
}
