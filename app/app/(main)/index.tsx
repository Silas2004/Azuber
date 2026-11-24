// Figma "Desktop / Übersicht" und "Mobile / Übersicht"
import { router } from "expo-router";
import { ArrowRight, Car, ChevronRight, Leaf, Route, ShieldCheck, Users, Wallet } from "lucide-react-native";
import { Pressable, View } from "react-native";
import { qs, Ride, Stats, useApi } from "@/api";
import { useAuth } from "@/auth";
import { RideCard, RouteLine } from "@/components/RideCard";
import { SearchBox, whenToQuery } from "@/components/SearchBox";
import { Page, useWide } from "@/components/Shell";
import { Avatar, Badge, Button, C, Card, Empty, Eyebrow, Loading, T } from "@/components/ui";
import { useDialog } from "@/dialogs/context";
import { day, euro, firstName, time } from "@/format";

export default function Overview() {
  const wide = useWide();
  const { user } = useAuth();
  const { data: stats } = useApi<Stats>("/me/stats");
  const { data: rides, loading } = useApi<Ride[]>("/rides" + qs(whenToQuery("woche")));

  return (
    <Page title={`Moin, ${firstName(user!.displayName)}.`} subtitle="Neuer Tag, gleiche Richtung. Wer fährt heute mit dir?">
      <Hero />
      <View className={`gap-4 ${wide ? "flex-row" : ""}`}>
        <Stat Icon={Route} value={String(stats?.sharedRides ?? "–")} label="gemeinsame Fahrten" hint={`+${stats?.sharedThisMonth ?? 0} diesen Monat`} />
        <Stat Icon={Wallet} value={stats ? euro(stats.savedCents) : "–"} label="Spritgeld gespart" hint="Gut für dein Budget" />
        <Stat
          Icon={Leaf}
          value={stats ? `${stats.co2SavedKg.toFixed(1).replace(".", ",")} kg` : "–"}
          label="CO₂ vermieden"
          hint="Zusammen macht’s den Unterschied"
        />
      </View>
      <SearchBox
        initial={{ start: "", destination: "", when: "morgen" }}
        onSearch={(v) => router.push(`/suchen${qs(v)}` as any)}
      />
      <View className={`gap-6 ${wide ? "flex-row items-start" : ""}`}>
        <View className="flex-1 gap-4">
          <View>
            <T w="b" className="text-[20px] text-forest">Mitfahrgelegenheiten für dich</T>
            <T className="text-[12px] text-muted">{rides ? `${rides.length} Fahrten in den nächsten 7 Tagen` : " "}</T>
          </View>
          {loading && !rides ? <Loading /> : null}
          {rides && !rides.length ? (
            <Empty title="Gerade ist nichts unterwegs." text="Biete selbst eine Fahrt an, dann finden dich die anderen." />
          ) : null}
          {rides?.slice(0, 3).map((r) => <RideCard key={r.id} ride={r} />)}
          {rides && rides.length > 3 ? (
            <Button title={`Alle ${rides.length} Fahrten ansehen`} variant="secondary" onPress={() => router.push("/suchen")} />
          ) : null}
          <View className="flex-row items-center justify-center gap-2">
            <ShieldCheck size={14} color={C.muted} />
            <T className="text-[11px] text-muted">Von deiner Community. Für deinen Weg.</T>
          </View>
        </View>
        <View className={`gap-5 ${wide ? "w-[300px]" : ""}`}>
          <NextRide />
          <Community members={stats?.communityMembers} />
          <CalcTeaser />
        </View>
      </View>
    </Page>
  );
}

function Hero() {
  return (
    <View className="overflow-hidden rounded-2xl bg-forest p-8">
      <View className="flex-row items-center gap-1.5 self-start rounded-full bg-lime px-3 py-1.5">
        <Users size={14} color={C.forest} />
        <T w="sb" className="text-[10px] tracking-[1px] text-forest">FÜR STUDIS & AZUBIS</T>
      </View>
      <T w="b" className="mt-4 text-[32px] leading-10 text-white">Dein Weg zum Campus.{"\n"}Nur nicht allein.</T>
      <T className="mt-3 max-w-[320px] text-[14px] leading-5 text-mint">Teilt euch die Fahrt, nicht den Stress. Spart Sprit, Geld und CO₂.</T>
      <Pressable onPress={() => router.push("/suchen")} className="mt-5 flex-row items-center gap-2 self-start">
        <T w="sb" className="text-[13px] text-lime">Finde deine Fahrgemeinschaft</T>
        <ArrowRight size={16} color="#d6ed9c" />
      </Pressable>
    </View>
  );
}

function Stat({ Icon, value, label, hint }: { Icon: typeof Route; value: string; label: string; hint: string }) {
  return (
    <Card className="flex-1 flex-row items-center gap-4 p-5">
      <View className="size-11 items-center justify-center rounded-xl bg-soft">
        <Icon size={21} color={C.green} strokeWidth={1.5} />
      </View>
      <View className="gap-1">
        <View className="flex-row items-baseline gap-2">
          <T w="b" className="text-[20px] text-forest">{value}</T>
          <T className="text-[11px] text-muted">{label}</T>
        </View>
        <T className="text-[11px] text-green">{hint}</T>
      </View>
    </Card>
  );
}

/** Nächste bestätigte Mitfahrt oder eigene Fahrt */
function NextRide() {
  const { open } = useDialog();
  const { data } = useApi<{ asDriver: Ride[]; asPassenger: Ride[] }>("/me/rides");
  const now = Date.now();
  const next = data
    ? [...data.asDriver, ...data.asPassenger.filter((r) => r.myStatus === "bestaetigt")]
        .filter((r) => r.status === "geplant" && new Date(r.departureAt).getTime() > now)
        .sort((a, b) => a.departureAt.localeCompare(b.departureAt))[0]
    : undefined;

  if (!next) return null;
  return (
    <Card className="gap-5">
      <View className="flex-row items-center justify-between">
        <Eyebrow>DEINE NÄCHSTE FAHRT</Eyebrow>
        <Badge label={next.isDriver ? "Du fährst" : "Bestätigt"} />
      </View>
      <View className="flex-row items-end justify-between">
        <View>
          <T className="text-[12px] text-muted">{day(next.departureAt)}</T>
          <View className="flex-row items-baseline gap-1">
            <T w="b" className="text-[40px] leading-[48px] text-forest">{time(next.departureAt)}</T>
            <T className="text-[14px] text-muted">Uhr</T>
          </View>
        </View>
        <View className="size-10 items-center justify-center rounded-xl bg-soft">
          <Car size={20} color={C.green} strokeWidth={1.5} />
        </View>
      </View>
      <View className="h-px bg-line" />
      <RouteLine ride={next} />
      {!next.isDriver ? (
        <>
          <View className="h-px bg-line" />
          <View className="flex-row items-center gap-3">
            <Avatar name={next.driver.name} />
            <View>
              <T w="m" className="text-[13px]">Du fährst mit {firstName(next.driver.name)}</T>
              {next.vehicle.color ? <T className="text-[11px] text-muted">Auto: {next.vehicle.color}</T> : null}
            </View>
          </View>
        </>
      ) : null}
      <Pressable onPress={() => open({ kind: "ride", id: next.id })} className="h-10 flex-row items-center justify-center gap-2 rounded-xl bg-soft">
        <T w="sb" className="text-[13px] text-forest">Fahrtdetails ansehen</T>
        <ArrowRight size={14} color={C.forest} />
      </Pressable>
    </Card>
  );
}

function Community({ members }: { members?: number }) {
  return (
    <Card className="gap-2">
      <T w="sb" className="text-[14px] text-forest">Gleicher Weg. Neue Leute.</T>
      <T className="text-[12px] leading-5 text-muted">Deine nächste Fahrgemeinschaft ist vielleicht nur eine Anfrage entfernt.</T>
      {members ? (
        <View className="mt-2 flex-row items-center gap-2">
          <View className="size-1.5 rounded-full bg-green" />
          <T className="text-[11px] text-green">{members} Studis & Azubis sind dabei</T>
        </View>
      ) : null}
    </Card>
  );
}

function CalcTeaser() {
  const { open } = useDialog();
  return (
    <Pressable onPress={() => open({ kind: "calc" })} className="flex-row items-center gap-3 rounded-2xl border border-line bg-white p-4">
      <View className="size-10 items-center justify-center rounded-xl bg-peach">
        <Wallet size={20} color={C.terracotta} strokeWidth={1.5} />
      </View>
      <View className="flex-1">
        <T w="sb" className="text-[13px] text-forest">Fair teilen statt viel zahlen.</T>
        <T className="text-[11px] text-muted">Entdecke den Spritgeld-Rechner</T>
      </View>
      <ChevronRight size={16} color={C.muted} />
    </Pressable>
  );
}
