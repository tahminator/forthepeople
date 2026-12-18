import {
  BellOffIcon,
  BikeIcon,
  BusIcon,
  CarIcon,
  FootprintsIcon,
  TrainFrontIcon,
} from "lucide-react";
import { Link } from "react-router";

import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { formatTime } from "@/lib/calendar-format";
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

function tripDetail(trip: Trip): { title: string; detail: string } | null {
  if (trip.status === "ready" && trip.leaveAt !== undefined && trip.travelSeconds !== undefined) {
    return {
      title: `Leave by ${formatTime(new Date(trip.leaveAt))}`,
      detail: `${formatTravelDuration(trip.travelSeconds)} ${travelModePhrase(trip.mode)}`,
    };
  }

  if (trip.status === "no-route") {
    return { title: "No route found", detail: "Try another way to get there" };
  }

  if (trip.status === "off") {
    return { title: "No leave alert", detail: "Travel isn’t planned for this event" };
  }

  if (trip.status === "online") {
    return { title: "Online meeting", detail: "Pick a way there to plan a trip" };
  }

  if (trip.status === "pending") {
    return { title: "When to leave", detail: "Shows up within a week of the event" };
  }

  return null;
}

export function TripText({ trip }: { trip: Trip }) {
  if (trip.status === "needs-home") {
    return (
      <>
        <span className="type-body">When to leave</span>
        <Link to="/settings/places" className="type-footnote text-primary">
          Add your home address
        </Link>
      </>
    );
  }

  const text = tripDetail(trip);

  if (text === null) {
    return null;
  }

  return (
    <>
      <span className="type-body">{text.title}</span>
      <span className="type-footnote text-muted-foreground">{text.detail}</span>
    </>
  );
}
