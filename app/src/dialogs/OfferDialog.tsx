// Figma "Dialog Fahrt anbieten 1/3 – 3/3": Strecke → Zeit & Plätze → Zusammenfassung.
import { useState } from "react";
import { Pressable, View } from "react-native";
import { api, ApiError, OfferInput, qs, useApi, Vehicle } from "../api";
import { AddressInput } from "../components/AddressInput";
import { RouteLine } from "../components/RideCard";
import { useToast } from "../components/toast";
import { Button, Chips, Dialog, Empty, ErrorText, Field, Input, Loading, Stepper, T } from "../components/ui";
import { addDays, day, euro, fuelLabel, isoDate } from "../format";
import { useDialog } from "./context";

// Feste Ziele als Schnellauswahl. Der Text geht so an Google, daher immer mit Ort.
export const DESTINATIONS = [
  { label: "ATIW", value: "ATIW Berufskolleg, Paderborn" },
  { label: "SEPE", value: "Siemens Energy, Paderborn" },
];
const nextDays = () => Array.from({ length: 7 }, (_, i) => ({ value: isoDate(addDays(i)), label: day(addDays(i)) }));
export const WEEKDAYS = ["Mo", "Di", "Mi", "Do", "Fr", "Sa", "So"].map((label, i) => ({ value: i + 1, label }));

/** Runde Wochentag-Schalter, Mehrfachauswahl (1 = Mo … 7 = So) */
export function WeekdayPicker({ value, onChange }: { value: number[]; onChange: (v: number[]) => void }) {
  return (
    <View className="flex-row flex-wrap gap-2">
      {WEEKDAYS.map((w) => {
        const on = value.includes(w.value);
        return (
          <Pressable
            key={w.value}
            onPress={() => onChange(on ? value.filter((x) => x !== w.value) : [...value, w.value].sort())}
            className={`size-10 items-center justify-center rounded-full border ${on ? "border-forest bg-forest" : "border-line bg-white"}`}
          >
            <T w={on ? "sb" : "m"} className={`text-[12px] ${on ? "text-white" : "text-muted"}`}>{w.label}</T>
          </Pressable>
        );
      })}
    </View>
  );
}
// Backend erlaubt höchstens 120 Tage pro Serie.
const DURATIONS = [2, 4, 8, 12, 16].map((w) => ({ value: w, label: `${w} Wochen` }));

/** Letzter Tag einer Serie: Start + n Wochen − 1 Tag, als YYYY-MM-DD */
function seriesUntil(from: string, weeks: number) {
  const [y, m, d] = from.split("-").map(Number);
  return isoDate(new Date(y!, m! - 1, d! + weeks * 7 - 1));
}

export function OfferDialog({ onClose }: { onClose: () => void }) {
  const { open } = useDialog();
  const toast = useToast();
  const { data: vehicles } = useApi<Vehicle[]>("/vehicles");
  const [step, setStep] = useState(1);
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);

  const [start, setStart] = useState("");
  const [startDetail, setStartDetail] = useState("");
  const [destination, setDestination] = useState(DESTINATIONS[0]!.value);
  const [route, setRoute] = useState<{ distanceKm: number; durationMin: number }>();
  const [days] = useState(nextDays);
  const [date, setDate] = useState(days[1]!.value);
  const [arrival, setArrival] = useState("08:00");
  const [vehicleId, setVehicleId] = useState<string>();
  const [seats, setSeats] = useState(3);
  const [price, setPrice] = useState<number>();
  const [recurring, setRecurring] = useState(false);
  const [weekdays, setWeekdays] = useState<number[]>([1, 2, 3, 4, 5]);
  const [weeks, setWeeks] = useState(4);

  const vehicle = vehicles?.find((v) => v.id === vehicleId) ?? vehicles?.[0];
  const free = vehicle ? Math.min(seats, vehicle.seats - 1) : seats;
  const timeOk = /^([01]\d|2[0-3]):[0-5]\d$/.test(arrival);

  const call = async (fn: () => Promise<void>) => {
    setBusy(true);
    setErr(undefined);
    try {
      await fn();
    } catch (e) {
      setErr((e as ApiError).message);
    } finally {
      setBusy(false);
    }
  };

  const toStep2 = () =>
    call(async () => {
      setRoute(await api("GET", "/routes/estimate" + qs({ start: start.trim(), destination: destination.trim() })));
      setStep(2);
    });

  const toStep3 = () =>
    call(async () => {
      const r = await api<{ perPersonCents: number }>(
        "GET",
        "/costs/estimate" +
          qs({ distanceKm: route!.distanceKm, persons: free + 1, consumption: vehicle!.consumption, fuelType: vehicle!.fuelType }),
      );
      setPrice(r.perPersonCents);
      setStep(3);
    });

  const submit = () =>
    call(async () => {
      const body: OfferInput = {
        vehicleId: vehicle!.id,
        start: start.trim(),
        startDetail: startDetail.trim() || undefined,
        destination: destination.trim(),
        date,
        arrivalTime: arrival,
        seats: free,
        ...(recurring ? { weekdays, until: seriesUntil(date, weeks) } : {}),
      };
      const r = await api<{ rideIds: string[] }>("POST", "/rides", body);
      toast(recurring ? `${r.rideIds.length} Fahrten angelegt und für andere sichtbar.` : "Deine Fahrt ist jetzt für andere sichtbar.");
      onClose();
    });

  // Abfahrt = Ankunft minus Fahrzeit, wie im Backend
  const departure = () => {
    const [h, m] = arrival.split(":").map(Number);
    const d = new Date(2000, 0, 1, h, m - (route?.durationMin ?? 0));
    return d.toTimeString().slice(0, 5);
  };

  if (!vehicles) {
    return (
      <Dialog open onClose={onClose} title="Fahrt anbieten">
        <Loading />
      </Dialog>
    );
  }

  if (!vehicle) {
    return (
      <Dialog open onClose={onClose} title="Fahrt anbieten">
        <Empty
          title="Erst dein Auto, dann die Fahrt."
          text="Leg einmal dein Fahrzeug an, damit wir Plätze und Spritgeld berechnen können."
          action={<Button title="Fahrzeug anlegen" onPress={() => open({ kind: "vehicle" })} />}
        />
      </Dialog>
    );
  }

  return (
    <Dialog open onClose={onClose} title="Fahrt anbieten" subtitle={`Schritt ${step} von 3`}>
      {step === 1 ? (
        <>
          <Field label="Startort">
            <AddressInput value={start} onChange={setStart} placeholder="Straße, Hausnummer, Ort" icon={<View className="size-2.5 rounded-full bg-green" />} />
          </Field>
          <Field label="Treffpunkt (optional)">
            <Input value={startDetail} onChangeText={setStartDetail} placeholder="z. B. Eingang Riemekepark" />
          </Field>
          <Field label="Dein Ziel">
            <Chips options={DESTINATIONS} value={destination} onChange={setDestination} />
            <AddressInput value={destination} onChange={setDestination} placeholder="Oder eine andere Adresse" />
          </Field>
          <ErrorText>{err}</ErrorText>
          <Button title="Weiter" onPress={toStep2} loading={busy} disabled={start.trim().length < 3 || destination.trim().length < 3} />
        </>
      ) : step === 2 ? (
        <>
          <Field label="Wie oft?">
            <Chips
              options={[
                { value: "once", label: "Einmalig" },
                { value: "series", label: "Regelmäßig" },
              ]}
              value={recurring ? "series" : "once"}
              onChange={(v) => setRecurring(v === "series")}
            />
          </Field>
          <Field label={recurring ? "Ab" : "Tag"}>
            <Chips options={days} value={date} onChange={setDate} />
          </Field>
          {recurring ? (
            <>
              <Field label="An diesen Tagen">
                <WeekdayPicker value={weekdays} onChange={setWeekdays} />
                {!weekdays.length ? <ErrorText>Wähle mindestens einen Wochentag.</ErrorText> : null}
              </Field>
              <Field label="Wie lange?">
                <Chips options={DURATIONS} value={weeks} onChange={setWeeks} />
                <T className="text-[12px] text-muted">bis {day(seriesUntil(date, weeks) + "T12:00:00")}</T>
              </Field>
            </>
          ) : null}
          <Field label="Gewünschte Ankunftszeit">
            <Input value={arrival} onChangeText={setArrival} placeholder="08:00" maxLength={5} />
            {timeOk ? (
              <T className="text-[12px] text-muted">
                Abfahrt ca. {departure()} Uhr · {route!.distanceKm.toFixed(0)} km · ca. {route!.durationMin} Min.
              </T>
            ) : (
              <ErrorText>Bitte im Format HH:MM, z. B. 07:45</ErrorText>
            )}
            {route!.distanceKm > 100 ? (
              <ErrorText>
                Die Strecke ist {route!.distanceKm.toFixed(0)} km lang. Stimmt die Adresse? Sonst zurück und einen Vorschlag auswählen.
              </ErrorText>
            ) : null}
          </Field>
          {vehicles.length > 1 ? (
            <Field label="Fahrzeug">
              <Chips
                options={vehicles.map((v) => ({ value: v.id, label: `${v.name || v.color || "Auto"} · ${fuelLabel[v.fuelType]}` }))}
                value={vehicle.id}
                onChange={setVehicleId}
              />
            </Field>
          ) : null}
          <Field label="Freie Plätze">
            <Stepper value={free} min={1} max={vehicle.seats - 1} onChange={setSeats} />
          </Field>
          <ErrorText>{err}</ErrorText>
          <View className="flex-row gap-3">
            <Button title="Zurück" variant="secondary" onPress={() => setStep(1)} className="flex-1" />
            <Button title="Weiter" onPress={toStep3} loading={busy} disabled={!timeOk || (recurring && !weekdays.length)} className="flex-1" />
          </View>
        </>
      ) : (
        <>
          <View className="gap-4 rounded-2xl bg-canvas p-4">
            <RouteLine ride={{ start, startDetail, destination }} />
            <T className="text-[13px]">
              {recurring
                ? `${WEEKDAYS.filter((w) => weekdays.includes(w.value)).map((w) => w.label).join(", ")} · ab ${days.find((d) => d.value === date)?.label} für ${weeks} Wochen`
                : days.find((d) => d.value === date)?.label}{" "}
              · Ankunft {arrival} Uhr · Abfahrt ca. {departure()} Uhr
            </T>
            <T className="text-[13px]">
              {vehicle.name || vehicle.color || "Dein Auto"} · {free} {free === 1 ? "Platz" : "Plätze"} frei
            </T>
          </View>
          <View className="rounded-2xl bg-soft p-4">
            <T className="text-[12px] text-muted">Empfohlenes Spritgeld pro Person</T>
            <T w="b" className="text-[26px] text-forest">{price != null ? euro(price) : "–"}</T>
          </View>
          <ErrorText>{err}</ErrorText>
          <View className="flex-row gap-3">
            <Button title="Zurück" variant="secondary" onPress={() => setStep(2)} className="flex-1" />
            <Button title="Fahrt anbieten" onPress={submit} loading={busy} className="flex-1" />
          </View>
        </>
      )}
    </Dialog>
  );
}
