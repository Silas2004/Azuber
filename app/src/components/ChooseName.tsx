import { useState } from "react";
import { View } from "react-native";
import { api, ApiError, User } from "../api";
import { useAuth } from "../auth";
import { Logo } from "./Shell";
import { Button, ErrorText, Field, Input, T } from "./ui";

// Nach der ersten Anmeldung braucht jeder einen Anzeigenamen
export function ChooseName() {
  const { setUser, logout } = useAuth();
  const [name, setName] = useState("");
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);

  const save = async () => {
    setBusy(true);
    try {
      setUser(await api<User>("PATCH", "/me", { displayName: name.trim() }));
    } catch (e) {
      setErr((e as ApiError).message);
      setBusy(false);
    }
  };

  return (
    <View className="flex-1 items-center justify-center bg-canvas p-4">
      <View className="w-full max-w-[512px] gap-6 rounded-3xl border border-line bg-white p-8">
        <Logo />
        <T w="b" className="text-[24px] text-forest">Wie sollen dich die anderen nennen?</T>
        <Field label="Anzeigename">
          <Input value={name} onChangeText={setName} maxLength={20} autoCapitalize="none" placeholder="z. B. Lena_M" />
          <T className="text-[11px] text-muted">3–20 Zeichen: Buchstaben, Zahlen, _ und .</T>
          <ErrorText>{err}</ErrorText>
        </Field>
        <Button title="Los geht’s" onPress={save} loading={busy} disabled={name.trim().length < 3} />
        <Button title="Abmelden" variant="secondary" onPress={logout} />
      </View>
    </View>
  );
}
