// Figma "Suche": VON · NACH · WANN · Fahrt finden
import { ArrowLeftRight, Search } from "lucide-react-native";
import { useState } from "react";
import { Pressable, View } from "react-native";
import { addDays } from "../format";
import { useWide } from "./Shell";
import { AddressInput } from "./AddressInput";
import { Button, C, Card, Chips, Field, T } from "./ui";

export type When = "heute" | "morgen" | "woche";
export type SearchValues = { start: string; destination: string; when: When };

/** Wandelt "WANN" in die Query-Parameter from/days der API um */
export function whenToQuery(w: When) {
  if (w === "woche") return { days: 7 };
  if (w === "heute") return { days: 1 };
  const d = addDays(1);
  d.setHours(0, 0, 0, 0);
  return { from: d.toISOString(), days: 1 };
}

export function SearchBox({ initial, onSearch }: { initial: SearchValues; onSearch: (v: SearchValues) => void }) {
  const wide = useWide();
  const [start, setStart] = useState(initial.start);
  const [destination, setDestination] = useState(initial.destination);
  const [when, setWhen] = useState<When>(initial.when);

  return (
    // z-index: react-native-web gibt jeder View zIndex 0, sonst liegt das Vorschlags-Dropdown unter den Karten darunter.
    <Card className="z-20">
      <View className="mb-5 flex-row items-center justify-between">
        <View className="flex-row items-center gap-2">
          <Search size={18} color={C.forest} />
          <T w="sb" className="text-[14px] text-forest">Wohin geht’s für dich?</T>
        </View>
        {wide ? <T className="text-[12px] text-muted">Dein Platz ist schon unterwegs</T> : null}
      </View>
      <View className={`z-10 gap-3 ${wide ? "flex-row items-end" : ""}`}>
        <Field label="Von" className={wide ? "z-30 flex-1" : "z-30"}>
          <AddressInput
            floating={wide}
            value={start}
            onChange={setStart}
            placeholder="Ort oder Treffpunkt"
            icon={<View className="size-2.5 rounded-full bg-green" />}
          />
        </Field>
        <Pressable
          onPress={() => (setStart(destination), setDestination(start))}
          className={`h-[42px] w-8 items-center justify-center ${wide ? "" : "self-center rotate-90"}`}
        >
          <ArrowLeftRight size={16} color={C.muted} />
        </Pressable>
        <Field label="Nach" className={wide ? "z-20 flex-1" : "z-20"}>
          <AddressInput floating={wide} value={destination} onChange={setDestination} placeholder="z. B. ATIW" />
        </Field>
        <Field label="Wann">
          <Chips
            options={[
              { value: "heute", label: "Heute" },
              { value: "morgen", label: "Morgen" },
              { value: "woche", label: "7 Tage" },
            ]}
            value={when}
            onChange={(w) => setWhen(w as When)}
          />
        </Field>
        <Button title="Fahrt finden" onPress={() => onSearch({ start: start.trim(), destination: destination.trim(), when })} />
      </View>
    </Card>
  );
}
