// Figma "Dialog Fahrtdetails". Mitfahrer: anfragen/stornieren/bewerten. Fahrer: Anfragen bestätigen, Fahrt absagen.
import { Map as MapIcon, Repeat, Users } from "lucide-react-native";
import { useState } from "react";
import { Linking, Pressable, View } from "react-native";
import { api, ApiError, Participant, Ride, useApi } from "../api";
import { RouteLine, STATUS } from "../components/RideCard";
import { useToast } from "../components/toast";
import { Avatar, Badge, Button, C, Dialog, ErrorText, Loading, T } from "../components/ui";
import { day, euro, time } from "../format";
import { useRefresh } from "../refresh";
import { useDialog } from "./context";

export function RideDialog({ id, onClose }: { id: string; onClose: () => void }) {
  const { data: ride, error } = useApi<Ride>(`/rides/${id}`);
  return (
    <Dialog
      open
      onClose={onClose}
      title={ride ? `Fahrt nach ${ride.destination}` : "Fahrtdetails"}
      subtitle={ride ? `${day(ride.departureAt)} · ${time(ride.departureAt)} – ${time(ride.arrivalAt)} Uhr` : undefined}
    >
      {error ? <ErrorText>{error.message}</ErrorText> : ride ? <Details ride={ride} onClose={onClose} /> : <Loading />}
    </Dialog>
  );
}

function Details({ ride, onClose }: { ride: Ride; onClose: () => void }) {
  const toast = useToast();
  const refresh = useRefresh();
  const { open } = useDialog();
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);

  const run = async (fn: () => Promise<unknown>, msg: string, close = false) => {
    setBusy(true);
    setErr(undefined);
    try {
      await fn();
      toast(msg);
      close ? onClose() : refresh();
    } catch (e) {
      setErr((e as ApiError).message);
    } finally {
      setBusy(false);
    }
  };

  const departed = new Date(ride.departureAt) <= new Date();
  const arrived = new Date(ride.arrivalAt) <= new Date();
  const mapsUrl = `https://www.google.com/maps/dir/?api=1&origin=${encodeURIComponent(ride.start)}&destination=${encodeURIComponent(ride.destination)}`;

  return (
    <>
      <View className="flex-row items-center gap-3">
        <Avatar name={ride.driver.name} size={44} />
        <View className="flex-1">
          <T w="sb" className="text-[15px] text-forest">{ride.driver.name}</T>
          <T className="text-[12px] text-muted">
            {ride.driver.rating != null ? `${ride.driver.rating.toFixed(1).replace(".", ",")} · ` : ""}
            {ride.driver.trips} gemeinsame Fahrten
          </T>
        </View>
        {ride.status === "abgesagt" ? (
          <Badge label="Abgesagt" tone="gray" />
        ) : ride.myStatus ? (
          <Badge label={STATUS[ride.myStatus]!.label} tone={STATUS[ride.myStatus]!.tone} />
        ) : null}
      </View>

      <View className="gap-4 rounded-2xl bg-canvas p-4">
        <RouteLine ride={ride} />
        <View className="flex-row items-center justify-between">
          <T className="text-[12px] text-muted">
            {ride.distanceKm.toFixed(0)} km · ca. {ride.durationMin} Min.
          </T>
          <Pressable onPress={() => Linking.openURL(mapsUrl)} className="flex-row items-center gap-1.5">
            <MapIcon size={14} color={C.green} />
            <T w="sb" className="text-[12px] text-green">In Maps öffnen</T>
          </Pressable>
        </View>
      </View>

      <View className="flex-row flex-wrap gap-x-5 gap-y-2">
        <View className="flex-row items-center gap-1.5">
          <Users size={14} color={C.green} />
          <T w="m" className="text-[12px] text-green">{ride.freeSeats} von {ride.seatsOffered} Plätzen frei</T>
        </View>
        {ride.recurring ? (
          <View className="flex-row items-center gap-1.5">
            <Repeat size={13} color={C.muted} />
            <T className="text-[12px] text-muted">Regelmäßig</T>
          </View>
        ) : null}
        {ride.vehicle.color ? <T className="text-[12px] text-muted">Auto: {ride.vehicle.color}</T> : null}
      </View>

      <View className="flex-row items-baseline gap-2">
        <T w="b" className="text-[28px] text-forest">{euro(ride.priceCents)}</T>
        <T className="text-[12px] text-muted">Spritgeld pro Person</T>
      </View>

      <ErrorText>{err}</ErrorText>

      {ride.status === "abgesagt" ? null : ride.isDriver ? (
        <DriverPart ride={ride} departed={departed} busy={busy} run={run} />
      ) : arrived && ride.myStatus === "bestaetigt" ? (
        <Button title="Fahrt bewerten" onPress={() => open({ kind: "rate", ride })} />
      ) : departed ? null : ride.myStatus === "angefragt" || ride.myStatus === "bestaetigt" ? (
        <Button
          title={ride.myStatus === "angefragt" ? "Anfrage zurückziehen" : "Mitfahrt absagen"}
          variant="danger"
          loading={busy}
          onPress={() => run(() => api("DELETE", `/rides/${ride.id}/participants/me`), "Deine Mitfahrt wurde storniert.")}
        />
      ) : ride.myStatus === "abgelehnt" ? null : (
        <Button
          title="Platz anfragen"
          loading={busy}
          disabled={ride.freeSeats < 1}
          onPress={() =>
            run(() => api("POST", `/rides/${ride.id}/participants`), `Anfrage gesendet. ${ride.driver.name} bekommt Bescheid.`)
          }
        />
      )}
    </>
  );
}

function DriverPart({
  ride,
  departed,
  busy,
  run,
}: {
  ride: Ride;
  departed: boolean;
  busy: boolean;
  run: (fn: () => Promise<unknown>, msg: string, close?: boolean) => void;
}) {
  const { open } = useDialog();
  const { data: people } = useApi<Participant[]>(`/rides/${ride.id}/participants`);
  const [confirm, setConfirm] = useState(false);
  const active = people?.filter((p) => p.status === "angefragt" || p.status === "bestaetigt") ?? [];

  const decide = (p: Participant, status: "bestaetigt" | "abgelehnt") =>
    run(
      () => api("PUT", `/rides/${ride.id}/participants/${p.userId}`, { status }),
      status === "bestaetigt" ? `${p.name} fährt mit.` : `Anfrage von ${p.name} abgelehnt.`,
    );

  const cancel = (series: boolean) =>
    run(() => api("DELETE", `/rides/${ride.id}${series ? "?series=true" : ""}`), "Fahrt abgesagt. Deine Mitfahrer bekommen Bescheid.", true);

  return (
    <View className="gap-4">
      <T w="sb" className="text-[13px] text-forest">Mitfahrer</T>
      {!people ? <Loading /> : !active.length ? <T className="text-[12px] text-muted">Noch keine Anfragen.</T> : null}
      {active.map((p) => (
        <View key={p.userId} className="flex-row items-center gap-3">
          <Avatar name={p.name} size={32} />
          <T w="m" className="flex-1 text-[13px]">{p.name}</T>
          {p.status === "angefragt" && !departed ? (
            <View className="flex-row gap-2">
              <Button title="Ablehnen" variant="secondary" onPress={() => decide(p, "abgelehnt")} disabled={busy} className="h-9 px-3" />
              <Button title="Bestätigen" onPress={() => decide(p, "bestaetigt")} disabled={busy} className="h-9 px-3" />
            </View>
          ) : (
            <Badge label={STATUS[p.status!]!.label} tone={STATUS[p.status!]!.tone} />
          )}
        </View>
      ))}

      {ride.seriesId ? (
        <Button title="Serie verwalten" variant="secondary" icon={<Repeat size={14} color={C.forest} />} onPress={() => open({ kind: "series", id: ride.seriesId! })} />
      ) : null}
      {departed ? null : confirm ? (
        <View className="gap-2 border-t border-line pt-4">
          <T className="text-[12px] text-terracotta">Wirklich absagen? Alle Mitfahrer werden benachrichtigt.</T>
          <Button title="Diese Fahrt absagen" variant="danger" loading={busy} onPress={() => cancel(false)} />
          {ride.recurring ? <Button title="Alle kommenden Fahrten der Serie absagen" variant="danger" onPress={() => cancel(true)} /> : null}
        </View>
      ) : (
        <Button title="Fahrt absagen" variant="danger" onPress={() => setConfirm(true)} />
      )}
    </View>
  );
}
