// Regelmäßige Fahrt bearbeiten oder beenden. Änderungen gelten für alle kommenden Termine.
import { useState } from "react";
import { View } from "react-native";
import { api, ApiError, Series, SeriesInput, useApi, Vehicle } from "../api";
import { RouteLine } from "../components/RideCard";
import { useToast } from "../components/toast";
import { Button, Chips, Dialog, ErrorText, Field, Input, Loading, Stepper, T } from "../components/ui";
import { addDays, isoDate } from "../format";
import { WEEKDAYS, WeekdayPicker } from "./OfferDialog";

/** "Fr., 19.12." aus YYYY-MM-DD */
export const shortDate = (ymd: string) =>
  new Date(ymd + "T12:00:00").toLocaleDateString("de-DE", { weekday: "short", day: "2-digit", month: "2-digit" });

export const weekdayLabel = (days: number[]) =>
  days.length === 5 && [1, 2, 3, 4, 5].every((d) => days.includes(d))
    ? "Mo–Fr"
    : WEEKDAYS.filter((w) => days.includes(w.value)).map((w) => w.label).join(", ");

export function SeriesDialog({ id, onClose }: { id: string; onClose: () => void }) {
  const { data, error } = useApi<Series[]>("/series");
  const series = data?.find((s) => s.id === id);
  return (
    <Dialog open onClose={onClose} title="Regelmäßige Fahrt" subtitle="Änderungen gelten für alle kommenden Termine.">
      {error ? (
        <ErrorText>{error.message}</ErrorText>
      ) : !data ? (
        <Loading />
      ) : !series ? (
        <T className="text-[13px] text-muted">Diese Serie hat keine kommenden Termine mehr.</T>
      ) : (
        <Form series={series} onClose={onClose} />
      )}
    </Dialog>
  );
}

function Form({ series, onClose }: { series: Series; onClose: () => void }) {
  const toast = useToast();
  const { data: vehicles } = useApi<Vehicle[]>("/vehicles");
  const vehicle = vehicles?.find((v) => v.id === series.vehicleId);
  const maxSeats = vehicle ? vehicle.seats - 1 : series.seats;

  const [weekdays, setWeekdays] = useState(series.weekdays);
  const [arrival, setArrival] = useState(series.arrivalTime);
  const [seats, setSeats] = useState(series.seats);
  const [until, setUntil] = useState(series.validUntil);
  const [confirmEnd, setConfirmEnd] = useState(false);
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);

  // Ende: bisheriges Datum oder ab heute 2–16 Wochen (Backend erlaubt höchstens 120 Tage im Voraus).
  const ends = [
    { value: series.validUntil, label: `bis ${shortDate(series.validUntil)}` },
    ...[2, 4, 8, 12, 16]
      .map((w) => ({ value: isoDate(addDays(w * 7 - 1)), label: `${w} Wochen` }))
      .filter((o) => o.value !== series.validUntil),
  ];

  const timeOk = /^([01]\d|2[0-3]):[0-5]\d$/.test(arrival);
  const changed =
    arrival !== series.arrivalTime ||
    seats !== series.seats ||
    until !== series.validUntil ||
    weekdays.join() !== series.weekdays.join();
  const dropsDays = until < series.validUntil || series.weekdays.some((d) => !weekdays.includes(d));

  const run = async (fn: () => Promise<unknown>, msg: string) => {
    setBusy(true);
    setErr(undefined);
    try {
      await fn();
      toast(msg);
      onClose();
    } catch (e) {
      setErr((e as ApiError).message);
    } finally {
      setBusy(false);
    }
  };

  const save = () => {
    const body: SeriesInput = { arrivalTime: arrival, seats, weekdays, until };
    run(() => api("PUT", `/series/${series.id}`, body), "Serie gespeichert. Betroffene Mitfahrer bekommen Bescheid.");
  };
  const end = () => run(() => api("DELETE", `/series/${series.id}`), "Serie beendet. Deine Mitfahrer bekommen Bescheid.");

  return (
    <>
      <View className="gap-3 rounded-2xl bg-canvas p-4">
        <RouteLine ride={series} />
        <T className="text-[12px] text-muted">
          {series.upcomingRides} kommende {series.upcomingRides === 1 ? "Fahrt" : "Fahrten"} · ca. {series.durationMin} Min.
          {series.vehicleColor ? ` · Auto ${series.vehicleColor}` : ""}
        </T>
      </View>

      <Field label="An diesen Tagen">
        <WeekdayPicker value={weekdays} onChange={setWeekdays} />
        {!weekdays.length ? <ErrorText>Wähle mindestens einen Wochentag.</ErrorText> : null}
      </Field>
      <Field label="Ankunftszeit">
        <Input value={arrival} onChangeText={setArrival} placeholder="08:00" maxLength={5} />
        {!timeOk ? <ErrorText>Bitte im Format HH:MM, z. B. 07:45</ErrorText> : null}
      </Field>
      <Field label="Freie Plätze">
        <Stepper value={seats} min={1} max={maxSeats} onChange={setSeats} />
      </Field>
      <Field label="Läuft bis">
        <Chips options={ends} value={until} onChange={setUntil} />
        {until !== series.validUntil ? <T className="text-[12px] text-muted">bis {shortDate(until)}</T> : null}
      </Field>

      {dropsDays && changed ? (
        <T className="text-[12px] text-terracotta">Termine, die dadurch wegfallen, werden abgesagt. Mitfahrer werden benachrichtigt.</T>
      ) : null}
      <ErrorText>{err}</ErrorText>
      <Button title="Änderungen speichern" onPress={save} loading={busy} disabled={!changed || !timeOk || !weekdays.length} />

      <View className="gap-3 border-t border-line pt-5">
        {confirmEnd ? (
          <>
            <T className="text-[12px] text-terracotta">
              Alle {series.upcomingRides} kommenden Fahrten werden abgesagt. Deine Mitfahrer werden benachrichtigt.
            </T>
            <View className="flex-row gap-3">
              <Button title="Doch nicht" variant="secondary" onPress={() => setConfirmEnd(false)} className="flex-1" />
              <Button title="Serie beenden" variant="danger" onPress={end} loading={busy} className="flex-1" />
            </View>
          </>
        ) : (
          <Button title="Serie beenden" variant="danger" onPress={() => setConfirmEnd(true)} />
        )}
      </View>
    </>
  );
}
