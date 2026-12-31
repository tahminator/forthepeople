import { Link } from "react-router";

interface SeeAllLinkProps {
  kind: "albums" | "artists" | "playlists" | "songs";
  text: string;
}

export function SeeAllLink({ kind, text }: SeeAllLinkProps) {
  return (
    <Link
      to={{ pathname: `/search/${kind}`, search: new URLSearchParams({ q: text }).toString() }}
      state={{ backLabel: "Search" }}
      preventScrollReset
      aria-label={`See all ${kind}`}
      className="relative rounded-md type-subheadline leading-none text-primary normal-case outline-none after:absolute after:-inset-x-3 after:-inset-y-2.5 focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-60"
    >
      See all
    </Link>
  );
}
