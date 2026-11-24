// Figma "Dialog Fahrzeug bearbeiten": Name, Farbe, Sitze, Kraftstoff, Verbrauch.
import { useState } from "react";
import { View } from "react-native";
import { api, ApiError, FuelType, Vehicle, VehicleInput } from "../api";
import { useToast } from "../components/toast";
import { Button, Chips, Dialog, ErrorText, Field, Input, Stepper, T } from "../components/ui";
import { FUEL_OPTIONS } from "./small";

export function VehicleDialog({ vehicle, onClose }: { vehicle?: Vehicle; onClose: () => void }) {
  const toast = useToast();
  const [name, setName] = useState(vehicle?.name ?? "");
  const [color, setColor] = useState(vehicle?.color ?? "");
  const [seats, setSeats] = useState(vehicle?.seats ?? 5);
  const [fuel, setFuel] = useState<FuelType>(vehicle?.fuelType ?? "benzin");
  const [consumption, setConsumption] = useState(vehicle ? String(vehicle.consumption).replace(".", ",") : "6,5");
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);

  const submit = async (fn: () => Promise<unknown>, msg: string) => {
    setBusy(true);
    try {
      await fn();
      toast(msg);
      onClose();
    } catch (e) {
      setErr((e as ApiError).message);
      setBusy(false);
    }
  };

  const body: VehicleInput = { name: name.trim(), color: color.trim(), seats, fuelType: fuel, consumption: Number(consumption.replace(",", ".")) };
  const save = () =>
    submit(
      () => (vehicle ? api("PUT", `/vehicles/${vehicle.id}`, body) : api("POST", "/vehicles", body)),
      vehicle ? "Dein Fahrzeug wurde aktualisiert." : "Dein Fahrzeug ist angelegt.",
    );

  return (
    <Dialog
      open
      onClose={onClose}
      title={vehicle ? "Fahrzeug bearbeiten" : "Fahrzeug anlegen"}
      subtitle="So wissen deine Mitfahrenden, wonach sie Ausschau halten."
    >
      <Field label="Name">
        <Input value={name} onChangeText={setName} placeholder="z. B. Golf" maxLength={40} />
      </Field>
      <Field label="Farbe">
        <Input value={color} onChangeText={setColor} placeholder="z. B. Weiß" />
      </Field>
      <Field label="Sitzplätze inkl. Fahrer:in">
        <Stepper value={seats} min={2} max={9} onChange={setSeats} />
      </Field>
      <Field label="Kraftstoff">
        <Chips options={FUEL_OPTIONS} value={fuel} onChange={setFuel} />
      </Field>
      <Field label={fuel === "elektro" ? "Verbrauch (kWh / 100 km)" : "Verbrauch (l / 100 km)"}>
        <Input value={consumption} onChangeText={setConsumption} keyboardType="decimal-pad" />
      </Field>
      <ErrorText>{err}</ErrorText>
      <View className="gap-3">
        <Button title="Speichern" onPress={save} loading={busy} disabled={!(body.consumption > 0)} />
        {vehicle ? (
          <Button
            title="Fahrzeug löschen"
            variant="danger"
            onPress={() => submit(() => api("DELETE", `/vehicles/${vehicle.id}`), "Fahrzeug gelöscht.")}
          />
        ) : null}
      </View>
      {vehicle ? <T className="text-[11px] text-muted">Löschen geht erst, wenn keine Fahrten mehr geplant sind.</T> : null}
    </Dialog>
  );
}
