import "../global.css";
import {
  DMSans_400Regular,
  DMSans_500Medium,
  DMSans_600SemiBold,
  DMSans_700Bold,
  DMSans_800ExtraBold,
  useFonts,
} from "@expo-google-fonts/dm-sans";
import { Slot } from "expo-router";
import { StatusBar } from "expo-status-bar";
import * as WebBrowser from "expo-web-browser";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { AuthProvider, useAuth } from "@/auth";
import { ToastProvider } from "@/components/toast";
import { RefreshProvider } from "@/refresh";

// Schließt das Microsoft-Login-Popup im Browser nach der Weiterleitung.
WebBrowser.maybeCompleteAuthSession();

function Ready() {
  const { ready } = useAuth();
  return ready ? <Slot /> : null;
}

export default function RootLayout() {
  const [fonts] = useFonts({ DMSans_400Regular, DMSans_500Medium, DMSans_600SemiBold, DMSans_700Bold, DMSans_800ExtraBold });
  if (!fonts) return null;

  return (
    <SafeAreaProvider>
      <StatusBar style="dark" />
      <RefreshProvider>
        <AuthProvider>
          <ToastProvider>
            <Ready />
          </ToastProvider>
        </AuthProvider>
      </RefreshProvider>
    </SafeAreaProvider>
  );
}
