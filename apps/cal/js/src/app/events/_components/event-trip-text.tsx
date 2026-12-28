import {
  BellOffIcon,
  BikeIcon,
  BusIcon,
  CarIcon,
  FootprintsIcon,
  TrainFrontIcon,
} from "lucide-react";

import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { formatTime } from "@/lib/calendar-format";
import { MINUTE_MS } from "@/lib/calendar-time";
import { formatTravelDuration, travelModePhrase } from "@/lib/travel-format";
import type { TravelMode, Trip } from "@/lib/types/api";

export function TripIcon({ mode }: { mode: TravelMode }) {
  if (mode === "subway") {
    return <TrainFrontIcon aria-hidden="true" />;
  }

  if (mode === "transit") {
    return <BusIcon aria-hidden="true" />;
  }

  if (mode === "drive") {
    return <CarIcon aria-hidden="true" />;
  }

  if (mode === "walk") {
    return <FootprintsIcon aria-hidden="true" />;
  }

  if (mode === "bike") {
    return <BikeIcon aria-hidden="true" />;
  }

  return <BellOffIcon aria-hidden="true" />;
}

export function TripSkeleton() {
  return (
    <div className="flex flex-col gap-1.5 pt-1">
      <Skeleton className="h-4 w-32" />
      <Skeleton className="h-3 w-44" />
    </div>
  );
}

interface TripTextProps {
  trip: Trip;
  alertMinutes: number | null;
  now: Date;
}

function readyDetail(
  { trip, alertMinutes, now }: TripTextProps,
  leaveAt: Date,
  travelSeconds: number,
): { title: string; detail: string } {
  const travel = `${formatTravelDuration(travelSeconds)} ${travelModePhrase(trip.mode)}`;

  if (leaveAt <= now) {
    return { title: "Leave now", detail: travel };
  }

  const alertAt =
    alertMinutes === null ? null : new Date(leaveAt.getTime() - alertMinutes * MINUTE_MS);

  return {
    title: `Leave by ${formatTime(leaveAt)}`,
    detail:
      alertAt === null || alertAt <= now ? travel : `${travel} · Alert at ${formatTime(alertAt)}`,
  };
}

function tripDetail(props: TripTextProps): { title: string; detail: string } | null {
  const { trip } = props;

  if (trip.status === "ready" && trip.leaveAt !== undefined && trip.travelSeconds !== undefined) {
    return readyDetail(props, new Date(trip.leaveAt), trip.travelSeconds);
  }

  if (trip.status === "no-route") {
    return { title: "No route found", detail: "Try another way to get there" };
  }

  if (trip.status === "needs-home") {
    return { title: "When to leave", detail: "Add your home address to see it" };
  }

  if (trip.status === "off") {
    return { title: "No leave alert", detail: "Pick a way there to plan a trip" };
  }

  if (trip.status === "online") {
    return { title: "Online meeting", detail: "Going in person? Pick a way there" };
  }

  if (trip.status === "pending") {
    return { title: "When to leave", detail: "Shows up within a week of the event" };
  }

  return null;
}

export function TripText(props: TripTextProps) {
  const text = tripDetail(props);

  return text === null ? null : (
    <>
      <span className="type-body">{text.title}</span>
      <span className="type-footnote text-muted-foreground">{text.detail}</span>
    </>
  );
}
