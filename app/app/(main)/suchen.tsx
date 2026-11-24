// Figma "Fahrt finden" (+ "Suchergebnis mit Filter", "kein Treffer")
import { router, useLocalSearchParams } from "expo-router";
import { View } from "react-native";
import { qs, Ride, useApi } from "@/api";
import { RideCard } from "@/components/RideCard";
import { SearchBox, SearchValues, When, whenToQuery } from "@/components/SearchBox";
import { Page } from "@/components/Shell";
import { Button, Chips, Empty, Loading, T } from "@/components/ui";

const TABS = [
  { value: "", label: "Alle Fahrten" },
  { value: "ATIW", label: "Zum ATIW" },
  { value: "Siemens", label: "Zu SEPE" },
];

export default function SearchScreen() {
  // Die Suche steht in der URL, damit Zurück/Teilen funktioniert und Übersicht → Suche einfach ist.
  const p = useLocalSearchParams<{ start?: string; destination?: string; when?: When; minSeats?: string }>();
  const values: SearchValues = { start: p.start ?? "", destination: p.destination ?? "", when: p.when ?? "woche" };
  const minSeats = Number(p.minSeats ?? 1);
  const set = (v: Partial<SearchValues & { minSeats: number }>) => router.setParams({ ...p, ...v } as any);

  const { data: rides, loading, error } = useApi<Ride[]>(
    "/rides" +
      qs({
        start: values.start,
        destination: values.destination,
        minSeats: minSeats > 1 ? minSeats : undefined,
        ...whenToQuery(values.when),
      }),
  );

  return (
    <Page title="Dein nächster Mitfahrmoment." subtitle="Weniger allein unterwegs. Mehr gemeinsam ankommen.">
      <SearchBox key={JSON.stringify(values)} initial={values} onSearch={set} />
      <View className="gap-4">
        <View>
          <T w="b" className="text-[20px] text-forest">Mitfahrgelegenheiten für dich</T>
          <T className="text-[12px] text-muted">{rides ? `${rides.length} ${rides.length === 1 ? "Fahrt" : "Fahrten"} gefunden` : " "}</T>
        </View>
        <View className="flex-row flex-wrap justify-between gap-3">
          <Chips options={TABS} value={TABS.some((t) => t.value === values.destination) ? values.destination : "-"} onChange={(d) => set({ destination: d })} />
          <Chips
            options={[1, 2, 3, 4].map((n) => ({ value: n, label: n === 1 ? "Alle Plätze" : `${n}+ Plätze` }))}
            value={minSeats}
            onChange={(n) => set({ minSeats: n })}
          />
        </View>
        {loading && !rides ? <Loading /> : null}
        {error ? <T className="text-terracotta">{error.message}</T> : null}
        {rides && !rides.length ? (
          <Empty
            title="Noch kein Match auf dieser Strecke."
            text="Versuche einen anderen Ort oder Zeitraum."
            action={<Button title="Alle Fahrten anzeigen" variant="secondary" onPress={() => router.setParams({ start: "", destination: "", when: "woche", minSeats: "1" })} />}
          />
        ) : null}
        {rides?.map((r) => <RideCard key={r.id} ride={r} />)}
      </View>
    </Page>
  );
}
