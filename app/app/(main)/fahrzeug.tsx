// Figma "Mein Fahrzeug"
import { Car } from "lucide-react-native";
import { View } from "react-native";
import { useApi, Vehicle } from "@/api";
import { Page, useWide } from "@/components/Shell";
import { Button, C, Card, Empty, Eyebrow, ErrorText, Loading, T } from "@/components/ui";
import { useDialog } from "@/dialogs/context";
import { fuelLabel } from "@/format";

export default function MyVehicle() {
  const wide = useWide();
  const { open } = useDialog();
  const { data, loading, error } = useApi<Vehicle[]>("/vehicles");

  return (
    <Page title="Dein Auto. Euer Weg." subtitle="Damit deine Mitfahrenden wissen, wonach sie Ausschau halten.">
      {loading && !data ? <Loading /> : null}
      <ErrorText>{error?.message}</ErrorText>
      {data && !data.length ? (
        <Empty
          title="Noch kein Fahrzeug angelegt."
          text="Leg dein Auto an, dann kannst du Fahrten anbieten."
          action={<Button title="Fahrzeug anlegen" onPress={() => open({ kind: "vehicle" })} />}
        />
      ) : null}

      {data?.map((v) => (
        <Card key={v.id} className={`gap-6 ${wide ? "flex-row items-center" : ""}`}>
          <View className="size-24 items-center justify-center rounded-2xl bg-soft">
            <Car size={44} color={C.green} strokeWidth={1.3} />
          </View>
          <View className="flex-1 gap-4">
            <View>
              <Eyebrow>DEIN FAHRZEUG</Eyebrow>
              <T w="b" className="text-[22px] text-forest">{v.name || "Dein Auto"}</T>
            </View>
            <View className="flex-row flex-wrap gap-6">
              <Info label="Sitzplätze" value={`${v.seats - 1} frei`} />
              <Info label="Verbrauch" value={`${String(v.consumption).replace(".", ",")} ${v.fuelType === "elektro" ? "kWh" : "l"} / 100 km`} />
              <Info label="Kraftstoff" value={fuelLabel[v.fuelType] ?? v.fuelType} />
              {v.color ? <Info label="Farbe" value={v.color} /> : null}
            </View>
          </View>
          <Button title="Fahrzeug bearbeiten" variant="secondary" onPress={() => open({ kind: "vehicle", vehicle: v })} />
        </Card>
      ))}

      {data?.length ? (
        <View className={`gap-4 rounded-2xl bg-soft p-6 ${wide ? "flex-row items-center justify-between" : ""}`}>
          <View className="flex-1 gap-1">
            <T w="sb" className="text-[15px] text-forest">Dein Auto bleibt dein Auto.</T>
            <T className="text-[13px] text-muted">Du entscheidest, wann du fährst und wen du mitnimmst.</T>
          </View>
          <View className="flex-row gap-3">
            <Button title="Weiteres Fahrzeug" variant="secondary" onPress={() => open({ kind: "vehicle" })} />
            <Button title="Fahrt planen" onPress={() => open({ kind: "offer" })} />
          </View>
        </View>
      ) : null}
    </Page>
  );
}

function Info({ label, value }: { label: string; value: string }) {
  return (
    <View className="gap-1">
      <T className="text-[11px] text-muted">{label}</T>
      <T w="sb" className="text-[14px] text-forest">{value}</T>
    </View>
  );
}
