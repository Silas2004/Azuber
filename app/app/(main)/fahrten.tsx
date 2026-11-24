// Figma "Meine Fahrten" (+ "Fahrt angeboten")
import { router } from "expo-router";
import { Check, Repeat, Search, Users } from "lucide-react-native";
import { ReactNode, useState } from "react";
import { Pressable, View } from "react-native";
import { Ride, Series, useApi } from "@/api";
import { RideCard, RouteLine } from "@/components/RideCard";
import { Page } from "@/components/Shell";
import { Button, C, Chips, Empty, Eyebrow, ErrorText, Input, Loading, T } from "@/components/ui";
import { useDialog } from "@/dialogs/context";
import { shortDate, weekdayLabel } from "@/dialogs/SeriesDialog";
import { day, time } from "@/format";

const upcoming = (r: Ride) => new Date(r.arrivalAt) > new Date();
const byTime = (a: Ride, b: Ride) => a.departureAt.localeCompare(b.departureAt);

type View_ = "alle" | "mit" | "angeboten" | "serien";
const VIEWS: { value: View_; label: string }[] = [
  { value: "alle", label: "Alle" },
  { value: "mit", label: "Mitfahrten" },
  { value: "angeboten", label: "Angeboten" },
  { value: "serien", label: "Serien" },
];

/** Suche ohne Groß-/Kleinschreibung über alle sichtbaren Texte einer Karte */
const matches = (q: string, ...fields: (string | undefined | null)[]) =>
  !q || fields.some((f) => f?.toLowerCase().includes(q));

const rideText = (r: Ride) => [r.start, r.startDetail, r.destination, r.destinationDetail, r.driver.name, r.vehicle.color, day(r.departureAt)];

export default function MyRides() {
  const { open } = useDialog();
  const { data, loading, error } = useApi<{ asDriver: Ride[]; asPassenger: Ride[] }>("/me/rides");
  const { data: series } = useApi<Series[]>("/series");
  const [query, setQuery] = useState("");
  const [view, setView] = useState<View_>("alle");
  const [hideCancelled, setHideCancelled] = useState(false);

  const q = query.trim().toLowerCase();
  const filtering = !!q || hideCancelled;
  const keep = (r: Ride) => (!hideCancelled || r.status !== "abgesagt") && matches(q, ...rideText(r));
  const show = (v: View_) => view === "alle" || view === v;

  const passenger = data?.asPassenger.filter((r) => r.myStatus !== "storniert") ?? [];
  const nextAsPassenger = passenger.filter(upcoming).filter(keep).sort(byTime);
  const toRate = passenger.filter((r) => !upcoming(r) && r.myStatus === "bestaetigt" && r.status === "geplant").filter(keep);
  const allDriver = data?.asDriver.filter(upcoming) ?? [];
  const driver = allDriver.filter(keep).sort(byTime);
  const cancelledCount = [...passenger, ...allDriver].filter((r) => upcoming(r) && r.status === "abgesagt").length;
  const shownSeries =
    series?.filter((s) => matches(q, s.start, s.startDetail, s.destination, s.destinationDetail, s.vehicleColor, weekdayLabel(s.weekdays))) ?? [];

  const noHits = <Empty title="Keine Treffer." text="Passe die Suche oder die Filter an." />;

  return (
    <Page title="Alles auf deinem Weg." subtitle="Deine Mitfahrten und deine angebotenen Fahrten an einem Ort.">
      {loading && !data ? <Loading /> : null}
      <ErrorText>{error?.message}</ErrorText>

      {data ? (
        <>
          <View className="gap-3">
            <Input
              value={query}
              onChangeText={setQuery}
              placeholder="Suchen nach Ort, Treffpunkt, Fahrer, Tag …"
              icon={<Search size={16} color={C.muted} />}
            />
            <View className="flex-row flex-wrap items-center justify-between gap-3">
              <Chips options={VIEWS} value={view} onChange={setView} />
              <Pressable onPress={() => setHideCancelled(!hideCancelled)} className="flex-row items-center gap-2 py-1">
                <View
                  className={`size-5 items-center justify-center rounded-md border ${hideCancelled ? "border-forest bg-forest" : "border-line bg-white"}`}
                >
                  {hideCancelled ? <Check size={13} color={C.white} strokeWidth={3} /> : null}
                </View>
                <T w="m" className="text-[12px] text-muted">
                  Abgesagte ausblenden{cancelledCount ? ` (${cancelledCount})` : ""}
                </T>
              </Pressable>
            </View>
          </View>

          {show("mit") ? (
            <Section title="Deine Mitfahrten">
              {nextAsPassenger.length ? (
                nextAsPassenger.map((r) => <RideCard key={r.id} ride={r} />)
              ) : filtering ? (
                noHits
              ) : (
                <Empty
                  title="Noch keine Mitfahrt geplant."
                  text="Such dir eine Fahrt und frag einen Platz an."
                  action={<Button title="Fahrt finden" variant="secondary" onPress={() => router.push("/suchen")} />}
                />
              )}
            </Section>
          ) : null}

          {show("mit") && toRate.length ? (
            <Section title="Zuletzt mitgefahren" eyebrow="LETZTE WOCHE">
              {toRate.map((r) => (
                <RideCard
                  key={r.id}
                  ride={r}
                  footer={<Button title="Fahrt bewerten" variant="secondary" className="h-9" onPress={() => open({ kind: "rate", ride: r })} />}
                />
              ))}
            </Section>
          ) : null}

          {show("serien") && (shownSeries.length || view === "serien") ? (
            <Section title="Deine regelmäßigen Fahrten" eyebrow="SERIEN">
              {shownSeries.length ? (
                shownSeries.map((s) => <SeriesCard key={s.id} series={s} onPress={() => open({ kind: "series", id: s.id })} />)
              ) : q ? (
                noHits
              ) : (
                <Empty
                  title="Noch keine regelmäßige Fahrt."
                  text="Biete eine Fahrt an und wähle „Regelmäßig“."
                  action={<Button title="Fahrt anbieten" onPress={() => open({ kind: "offer" })} />}
                />
              )}
            </Section>
          ) : null}

          {show("angeboten") ? (
            <Section title="Deine angebotenen Fahrten">
              {driver.length ? (
                driver.map((r) => <RideCard key={r.id} ride={r} />)
              ) : filtering ? (
                noHits
              ) : (
                <Empty
                  title="Ein freier Platz kann viel verändern."
                  text="Du fährst sowieso? Nimm jemanden mit."
                  action={<Button title="Fahrt anbieten" onPress={() => open({ kind: "offer" })} />}
                />
              )}
            </Section>
          ) : null}
        </>
      ) : null}
    </Page>
  );
}

function Section({ title, eyebrow, children }: { title: string; eyebrow?: string; children: ReactNode }) {
  return (
    <View className="gap-4">
      <View className="gap-1">
        {eyebrow ? <Eyebrow>{eyebrow}</Eyebrow> : null}
        <T w="b" className="text-[20px] text-forest">{title}</T>
      </View>
      {children}
    </View>
  );
}

function SeriesCard({ series, onPress }: { series: Series; onPress: () => void }) {
  return (
    <Pressable onPress={onPress} className="rounded-2xl border border-line bg-white p-5 active:border-green">
      <View className="flex-row flex-wrap items-center gap-x-6 gap-y-4">
        <View className="min-w-[150px]">
          <View className="flex-row items-center gap-1.5">
            <Repeat size={12} color={C.muted} />
            <T className="text-[11px] text-muted">{weekdayLabel(series.weekdays)}</T>
          </View>
          <T w="b" className="text-[24px] text-forest">{series.arrivalTime}</T>
          <T className="text-[11px] text-muted">Ankunft</T>
        </View>
        <View className="min-w-[200px] flex-1">
          <RouteLine ride={series} />
        </View>
        <Button title="Bearbeiten" variant="secondary" onPress={onPress} className="h-9 px-4" />
      </View>
      <View className="mt-5 flex-row flex-wrap items-center gap-4 border-t border-line pt-4">
        <View className="flex-row items-center gap-1.5">
          <Users size={14} color={C.green} />
          <T w="m" className="text-[12px] text-green">
            {series.seats} {series.seats === 1 ? "Platz" : "Plätze"}
          </T>
        </View>
        <T className="text-[12px] text-muted">
          Nächste: {day(series.nextDepartureAt)}, {time(series.nextDepartureAt)} Uhr · noch {series.upcomingRides}{" "}
          {series.upcomingRides === 1 ? "Termin" : "Termine"} bis {shortDate(series.validUntil)}
        </T>
      </View>
    </Pressable>
  );
}
