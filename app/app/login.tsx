// Figma "Dialog Anmelden". Das Backend kennt nur Microsoft (Schulkonto) und den Demo-Login.
import { exchangeCodeAsync, makeRedirectUri, useAuthRequest, useAutoDiscovery } from "expo-auth-session";
import { Redirect } from "expo-router";
import { useState } from "react";
import { Platform, View } from "react-native";
import { ApiError } from "@/api";
import { useAuth } from "@/auth";
import { LegalLinks } from "@/components/LegalPage";
import { Logo } from "@/components/Shell";
import { Button, ErrorText, Field, Input, T } from "@/components/ui";

const CLIENT_ID = process.env.EXPO_PUBLIC_MS_CLIENT_ID ?? "";
const TENANT = process.env.EXPO_PUBLIC_MS_TENANT || "organizations";
const DEV_LOGIN = process.env.EXPO_PUBLIC_DEV_LOGIN === "true";

// Muss exakt zu Entra passen: Web → http://localhost:8081 (Single-Page), App → azuber://auth (Mobilgerät/Desktop).
const redirectUri = Platform.OS === "web" ? makeRedirectUri() : makeRedirectUri({ scheme: "azuber", path: "auth" });

export default function Login() {
  const { user, loginMicrosoft, loginDev } = useAuth();
  const discovery = useAutoDiscovery(`https://login.microsoftonline.com/${TENANT}/v2.0`);
  const [request, , promptAsync] = useAuthRequest(
    { clientId: CLIENT_ID, redirectUri, scopes: ["openid", "profile", "email"], usePKCE: true },
    discovery,
  );
  const [name, setName] = useState("");
  const [err, setErr] = useState<string>();
  const [busy, setBusy] = useState(false);

  if (user) return <Redirect href="/" />;

  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setErr(undefined);
    try {
      await fn();
    } catch (e) {
      setErr((e as ApiError).message ?? "Anmeldung fehlgeschlagen.");
    } finally {
      setBusy(false);
    }
  };

  const microsoft = () =>
    run(async () => {
      const res = await promptAsync();
      if (res.type !== "success") return;
      const tokens = await exchangeCodeAsync(
        { clientId: CLIENT_ID, redirectUri, code: res.params.code!, extraParams: { code_verifier: request!.codeVerifier! } },
        discovery!,
      );
      if (!tokens.idToken) throw new Error("Microsoft hat kein ID-Token geliefert.");
      await loginMicrosoft(tokens.idToken);
    });

  return (
    <View className="flex-1 items-center justify-center bg-canvas p-4">
      <View className="w-full max-w-[512px] gap-6 rounded-3xl border border-line bg-white p-8">
        <View className="gap-3">
          <Logo />
          <T w="b" className="mt-3 text-[24px] text-forest">Willkommen bei azuber</T>
          <T className="text-[14px] text-muted">Die Mitfahr-Community für Studis & Azubis. Melde dich mit deinem Schulkonto an.</T>
        </View>

        <Button
          title="Mit Microsoft fortfahren"
          variant="secondary"
          onPress={microsoft}
          disabled={!request || !CLIENT_ID}
          loading={busy}
          icon={
            <View className="size-5 flex-row flex-wrap gap-px">
              {["#f25022", "#7fba00", "#00a4ef", "#ffb900"].map((c) => (
                <View key={c} style={{ width: 9.5, height: 9.5, backgroundColor: c }} />
              ))}
            </View>
          }
        />
        {!CLIENT_ID ? <ErrorText>EXPO_PUBLIC_MS_CLIENT_ID fehlt in app/.env.</ErrorText> : null}

        {DEV_LOGIN ? (
          <View className="gap-4 border-t border-line pt-6">
            <Field label="Demo-Login (nur lokal)">
              <Input value={name} onChangeText={setName} placeholder="z. B. Lena_M" autoCapitalize="none" />
            </Field>
            <Button title="Als Demo anmelden" onPress={() => run(() => loginDev(name.trim()))} disabled={name.trim().length < 3} />
          </View>
        ) : null}

        <ErrorText>{err}</ErrorText>
      </View>
      <View className="mt-4">
        <LegalLinks />
      </View>
    </View>
  );
}
