import { Bell, Star } from "lucide-react-native";
import { useEffect, useState } from "react";
import { Pressable, View } from "react-native";
import { api, ApiError, FuelType, Notification, qs, Ride, useApi, User } from "../api";
import { useAuth } from "../auth";
import { Avatar, Button, C, Chips, Dialog, Empty, ErrorText, Field, Input, Loading, Stepper, T } from "../components/ui";
import { useToast } from "../components/toast";
import { day, euro, fuelLabel, time } from "../format";
import { useDialog } from "./context";

const num = (s: string) => Number(s.replace(",", "."));

export const FUEL_OPTIONS = (Object.keys(fuelLabel) as FuelType[]).map((v) => ({ value: v, label: fuelLabel[v]! }));

export function ProfileDialog({ onClose }: { onClose: () => void }) {
  const { user, setUser, logout } = useAuth();
  const toast = useToast();
  const [name, setName] = useState(user!.displayName);
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const save = async () => {
    setBusy(true);
    try {
      setUser(await api<User>("PATCH", "/me", { displayName: name.trim() }));
      toast("Dein Name wurde gespeichert.");
      setErr(undefined);
    } catch (e) {
      setErr((e as ApiError).message);
    } finally {
      setBusy(false);
    }
  };

  const remove = async () => {
    try {
      await api("DELETE", "/me");
    } catch (e) {
      setErr((e as ApiError).message);
      return;
    }
    onClose();
    await logout();
  };

  return (
    <Dialog open onClose={onClose} title="Dein Profil" subtitle="So sehen dich die anderen in der Community.">
      <View className="flex-row items-center gap-4">
        <Avatar name={user!.displayName} size={56} />
        <T w="sb" className="text-[16px] text-forest">{user!.displayName}</T>
      </View>
      <Field label="Anzeigename">
        <Input value={name} onChangeText={setName} maxLength={20} autoCapitalize="none" />
        <T className="text-[11px] text-muted">3–20 Zeichen: Buchstaben, Zahlen, _ und .</T>
        <ErrorText>{err}</ErrorText>
      </Field>
      <Button title="Speichern" onPress={save} loading={busy} disabled={name.trim() === user!.displayName} />
      <View className="gap-3 border-t border-line pt-5">
        <Button title="Abmelden" variant="secondary" onPress={() => (onClose(), logout())} />
        {confirmDelete ? (
          <>
            <T className="text-[12px] text-terracotta">
              Dein Konto, deine Fahrzeuge, Fahrten und Bewertungen werden endgültig gelöscht.
            </T>
            <Button title="Ja, Konto endgültig löschen" variant="danger" onPress={remove} />
          </>
        ) : (
          <Button title="Konto löschen" variant="danger" onPress={() => setConfirmDelete(true)} />
        )}
      </View>
    </Dialog>
  );
}

export function CalcDialog({ onClose }: { onClose: () => void }) {
  const [km, setKm] = useState("12");
  const [persons, setPersons] = useState(3);
  const [consumption, setConsumption] = useState("6,5");
  const [fuel, setFuel] = useState<FuelType>("benzin");
  const valid = num(km) > 0 && num(consumption) > 0;
  const { data, error } = useApi<{ totalCents: number; perPersonCents: number; pricePerUnit: number }>(
    valid ? "/costs/estimate" + qs({ distanceKm: num(km), persons, consumption: num(consumption), fuelType: fuel }) : null,
  );

  return (
    <Dialog open onClose={onClose} title="Spritgeld-Rechner" subtitle="So könnte euer Spritgeld aussehen.">
      <View className="flex-row gap-3">
        <Field label="Strecke (km)" className="flex-1">
          <Input value={km} onChangeText={setKm} keyboardType="decimal-pad" />
        </Field>
        <Field label="Verbrauch / 100 km" className="flex-1">
          <Input value={consumption} onChangeText={setConsumption} keyboardType="decimal-pad" />
        </Field>
      </View>
      <Field label="Kraftstoff">
        <Chips options={FUEL_OPTIONS} value={fuel} onChange={setFuel} />
      </Field>
      <Field label="Personen inkl. Fahrer:in">
        <Stepper value={persons} min={2} max={9} onChange={setPersons} />
      </Field>
      <View className="rounded-2xl bg-soft p-5">
        <T className="text-[12px] text-muted">Spritgeld pro Person</T>
        <T w="b" className="text-[32px] text-forest">{data && valid ? euro(data.perPersonCents) : "–"}</T>
        {data && valid ? (
          <T className="text-[11px] text-muted">
            Gesamt {euro(data.totalCents)} · {data.pricePerUnit.toFixed(2).replace(".", ",")} € pro {fuel === "elektro" ? "kWh" : "Liter"}
          </T>
        ) : null}
        <ErrorText>{error?.message}</ErrorText>
      </View>
      <T className="text-[11px] text-muted">Ein unverbindlicher Richtwert, nur für den Sprit.</T>
    </Dialog>
  );
}

export function RateDialog({ ride, onClose }: { ride: Ride; onClose: () => void }) {
  const toast = useToast();
  const [stars, setStars] = useState(0);
  const [comment, setComment] = useState("");
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);

  const send = async () => {
    setBusy(true);
    try {
      await api("POST", `/rides/${ride.id}/rating`, { stars, comment: comment.trim() || undefined });
      toast(`Danke! Deine ${stars}-Sterne-Bewertung wurde gespeichert.`);
      onClose();
    } catch (e) {
      setErr((e as ApiError).message);
      setBusy(false);
    }
  };

  return (
    <Dialog open onClose={onClose} title={`Fahrt mit ${ride.driver.name}`} subtitle="Dein Feedback macht die Community besser.">
      <T className="text-[12px] text-muted">
        {day(ride.departureAt)}, {time(ride.departureAt)} Uhr · {ride.start} → {ride.destination}
      </T>
      <View className="flex-row justify-center gap-3">
        {[1, 2, 3, 4, 5].map((n) => (
          <Pressable key={n} onPress={() => setStars(n)} hitSlop={6}>
            <Star size={36} color={n <= stars ? C.terracotta : C.line} fill={n <= stars ? C.terracotta : "transparent"} />
          </Pressable>
        ))}
      </View>
      <Field label="Kommentar (optional)">
        <Input value={comment} onChangeText={setComment} maxLength={500} placeholder="Pünktlich, entspannt, gute Musik …" />
      </Field>
      <ErrorText>{err}</ErrorText>
      <Button title="Bewertung abgeben" onPress={send} disabled={!stars} loading={busy} />
    </Dialog>
  );
}

export function NotificationsDialog({ onClose }: { onClose: () => void }) {
  const { open } = useDialog();
  const { data, loading } = useApi<{ items: Notification[]; unread: number }>("/me/notifications");

  useEffect(() => {
    api("POST", "/me/notifications/read").catch(() => {});
  }, []);

  return (
    <Dialog open onClose={onClose} title="Benachrichtigungen">
      {loading && !data ? <Loading /> : null}
      {data && !data.items.length ? <Empty title="Alles ruhig." text="Hier siehst du Anfragen und Zusagen zu deinen Fahrten." /> : null}
      {data?.items.map((n) => (
        <Pressable
          key={n.id}
          disabled={!n.rideId}
          onPress={() => open({ kind: "ride", id: n.rideId! })}
          className={`flex-row gap-3 rounded-2xl p-4 ${n.read ? "bg-white border border-line" : "bg-soft"}`}
        >
          <View className="size-9 items-center justify-center rounded-full bg-white">
            <Bell size={16} color={C.green} />
          </View>
          <View className="flex-1 gap-1">
            <T w="sb" className="text-[13px] text-forest">{n.title}</T>
            <T className="text-[12px] text-muted">{n.body}</T>
            <T className="text-[11px] text-muted">
              {day(n.createdAt)}, {time(n.createdAt)} Uhr
            </T>
          </View>
        </Pressable>
      ))}
    </Dialog>
  );
}

export function HelpDialog({ onClose }: { onClose: () => void }) {
  const items = [
    ["Was ist azuber?", "Die Mitfahrbörse für Studis und Azubis. Ihr teilt euch die Fahrt und das Spritgeld."],
    ["Wie funktioniert’s?", "Finde eine passende Fahrt und frag einen Platz an. Die Fahrerin oder der Fahrer bestätigt, dann bekommst du Bescheid."],
    ["Selbst fahren?", "Leg dein Fahrzeug an und biete eine Fahrt an. Das empfohlene Spritgeld rechnen wir für dich aus."],
  ];
  return (
    <Dialog open onClose={onClose} title="Hilfe & Feedback">
      {items.map(([q, a]) => (
        <View key={q} className="gap-1">
          <T w="sb" className="text-[14px] text-forest">{q}</T>
          <T className="text-[13px] leading-5 text-muted">{a}</T>
        </View>
      ))}
    </Dialog>
  );
}
