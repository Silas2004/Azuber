import { ArrowRight, Repeat, Star, Users } from "lucide-react-native";
import { ReactNode } from "react";
import { Pressable, View } from "react-native";
import { Ride } from "../api";
import { useDialog } from "../dialogs/context";
import { day, euro, time } from "../format";
import { useWide } from "./Shell";
import { Avatar, Badge, C, T } from "./ui";

export const STATUS: Record<string, { label: string; tone: "green" | "peach" | "gray" }> = {
  angefragt: { label: "Angefragt", tone: "peach" },
  bestaetigt: { label: "Bestätigt", tone: "green" },
  abgelehnt: { label: "Abgelehnt", tone: "gray" },
  storniert: { label: "Storniert", tone: "gray" },
};

/** Start (Punkt) → Ziel (Quadrat), wie in Figma "Nächste Fahrt" */
export function RouteLine({ ride }: { ride: Pick<Ride, "start" | "startDetail" | "destination"> }) {
  return (
    <View className="gap-2">
      <View className="flex-row items-center gap-3">
        <View className="size-2 rounded-full bg-green" />
        <T w="m" className="shrink text-[13px]" numberOfLines={1}>
          {ride.start}
          {ride.startDetail ? <T className="text-muted"> · {ride.startDetail}</T> : null}
        </T>
      </View>
      <View className="flex-row items-center gap-3">
        <View className="size-2 rounded-sm bg-forest" />
        <T w="m" className="shrink text-[13px]" numberOfLines={1}>{ride.destination}</T>
      </View>
    </View>
  );
}

export function RideCard({ ride, footer }: { ride: Ride; footer?: ReactNode }) {
  const wide = useWide();
  const { open } = useDialog();
  const status = ride.status === "abgesagt" ? { label: "Abgesagt", tone: "gray" as const } : ride.myStatus && STATUS[ride.myStatus];

  return (
    <Pressable onPress={() => open({ kind: "ride", id: ride.id })} className="rounded-2xl border border-line bg-white p-5 active:border-green">
      <View className="flex-row items-center gap-3">
        <Avatar name={ride.driver.name} size={40} />
        <View className="flex-1">
          <T w="sb" className="text-[14px] text-forest">{ride.isDriver ? "Deine Fahrt" : ride.driver.name}</T>
          <View className="flex-row items-center gap-1">
            {ride.driver.rating != null ? (
              <>
                <Star size={11} color={C.terracotta} fill={C.terracotta} />
                <T className="text-[11px] text-muted">{ride.driver.rating.toFixed(1).replace(".", ",")} · </T>
              </>
            ) : null}
            <T className="text-[11px] text-muted">{ride.driver.trips} gemeinsame Fahrten</T>
          </View>
        </View>
        {status ? <Badge label={status.label} tone={status.tone} /> : null}
      </View>

      <View className={`mt-5 gap-5 ${wide ? "flex-row items-center" : ""}`}>
        <View className="flex-row items-center gap-3">
          <View>
            <T className="text-[11px] text-muted">{day(ride.departureAt)}</T>
            <T w="b" className="text-[24px] text-forest">{time(ride.departureAt)}</T>
          </View>
          <ArrowRight size={14} color={C.muted} />
          <View>
            <T className="text-[11px] text-muted">Ankunft</T>
            <T w="sb" className="text-[16px] text-forest">{time(ride.arrivalAt)}</T>
          </View>
        </View>
        <View className="flex-1">
          <RouteLine ride={ride} />
        </View>
        <View className={wide ? "items-end" : "flex-row items-baseline gap-2"}>
          <T w="b" className="text-[20px] text-forest">{euro(ride.priceCents)}</T>
          <T className="text-[11px] text-muted">pro Person</T>
        </View>
      </View>

      <View className="mt-5 flex-row flex-wrap items-center gap-4 border-t border-line pt-4">
        <View className="flex-row items-center gap-1.5">
          <Users size={14} color={C.green} />
          <T w="m" className="text-[12px] text-green">
            {ride.freeSeats} {ride.freeSeats === 1 ? "Platz" : "Plätze"} frei
          </T>
        </View>
        {ride.recurring ? (
          <View className="flex-row items-center gap-1.5">
            <Repeat size={13} color={C.muted} />
            <T className="text-[12px] text-muted">Regelmäßig</T>
          </View>
        ) : null}
        <T className="text-[12px] text-muted">
          {ride.distanceKm.toFixed(0)} km · ca. {ride.durationMin} Min.
          {ride.vehicle.color ? ` · Auto ${ride.vehicle.color}` : ""}
        </T>
        {footer ? <View className="ml-auto">{footer}</View> : null}
      </View>
    </Pressable>
  );
}
