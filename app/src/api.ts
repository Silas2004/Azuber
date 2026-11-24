// Schlanker Client für die azuber-API (siehe internal/http/docs/openapi.yaml).
import { useCallback, useEffect, useState } from "react";
import { useRefreshKey } from "./refresh";

export const API_URL = process.env.EXPO_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

export type FuelType = "benzin" | "diesel" | "elektro" | "hybrid" | "lpg";
export type ParticipationStatus = "angefragt" | "bestaetigt" | "abgelehnt" | "storniert" | null;

export type User = { id: string; displayName: string; pushEnabled: boolean };
export type Stats = {
  sharedRides: number;
  sharedThisMonth: number;
  savedCents: number;
  co2SavedKg: number;
  communityMembers: number;
};
export type VehicleInput = { name: string; color: string; seats: number; fuelType: FuelType; consumption: number };
export type Vehicle = VehicleInput & { id: string };
export type Ride = {
  id: string;
  status: "geplant" | "abgesagt";
  recurring: boolean;
  /** nur für den Fahrer gesetzt */
  seriesId: string | null;
  departureAt: string;
  arrivalAt: string;
  start: string;
  startDetail: string;
  destination: string;
  destinationDetail: string;
  distanceKm: number;
  durationMin: number;
  seatsOffered: number;
  freeSeats: number;
  priceCents: number;
  vehicle: { color: string };
  driver: { id: string; name: string; rating: number | null; trips: number };
  isDriver: boolean;
  myStatus: ParticipationStatus;
};
/** Eigene regelmäßige Fahrt (GET /series) */
export type Series = {
  id: string;
  start: string;
  startDetail: string;
  destination: string;
  destinationDetail: string;
  durationMin: number;
  weekdays: number[];
  arrivalTime: string;
  seats: number;
  validFrom: string;
  validUntil: string;
  vehicleId: string;
  vehicleColor: string;
  upcomingRides: number;
  nextDepartureAt: string;
};
export type SeriesInput = { arrivalTime: string; seats: number; weekdays: number[]; until: string };
export type Participant = { userId: string; name: string; status: ParticipationStatus; updatedAt: string };
export type Notification = {
  id: string;
  kind: string;
  title: string;
  body: string;
  rideId: string | null;
  createdAt: string;
  read: boolean;
};
export type OfferInput = {
  vehicleId: string;
  start: string;
  startDetail?: string;
  destination: string;
  date: string;
  arrivalTime: string;
  seats: number;
  /** Serie: Wochentage 1 = Mo … 7 = So, dazu das letzte Datum (YYYY-MM-DD) */
  weekdays?: number[];
  until?: string;
};

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) {
    super(message);
  }
}

let token: string | null = null;
let onUnauthorized: () => void = () => {};

export function setToken(t: string | null) {
  token = t;
}
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn;
}

export async function api<T = void>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(API_URL + path, {
      method,
      headers: {
        ...(body !== undefined ? { "Content-Type": "application/json" } : {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError(0, "network", "Keine Verbindung zum Server.");
  }
  if (res.status === 401 && token) onUnauthorized();
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new ApiError(res.status, err.error ?? "error", err.message ?? "Da ist etwas schiefgelaufen.");
  }
  return res.status === 204 ? (undefined as T) : res.json();
}

export function qs(params: Record<string, string | number | undefined>) {
  const p = Object.entries(params).filter(([, v]) => v !== undefined && v !== "");
  return p.length ? "?" + p.map(([k, v]) => `${k}=${encodeURIComponent(String(v))}`).join("&") : "";
}

/** GET mit Lade-/Fehlerzustand. Lädt neu, wenn sich der Pfad ändert oder refresh() aufgerufen wird. */
export function useApi<T>(path: string | null) {
  const key = useRefreshKey();
  const [data, setData] = useState<T | undefined>();
  const [error, setError] = useState<ApiError | undefined>();
  const [loading, setLoading] = useState(!!path);

  const load = useCallback(() => {
    if (!path) return;
    let alive = true;
    setLoading(true);
    api<T>("GET", path)
      .then((d) => alive && (setData(d), setError(undefined)))
      .catch((e) => alive && setError(e))
      .finally(() => alive && setLoading(false));
    return () => {
      alive = false;
    };
  }, [path]);

  useEffect(load, [load, key]);
  return { data, error, loading };
}
