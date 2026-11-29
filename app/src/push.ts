// Push-Nachrichten in der App. Für die Website gilt push.web.ts.
import * as Notifications from "expo-notifications";
import { useEffect } from "react";
import { Platform } from "react-native";
import { api } from "./api";

const PROJECT_ID = process.env.EXPO_PUBLIC_EXPO_PROJECT_ID;
let token: string | undefined;

// Auch bei geöffneter App anzeigen
Notifications.setNotificationHandler({
  handleNotification: async () => ({
    shouldShowBanner: true,
    shouldShowList: true,
    shouldPlaySound: true,
    shouldSetBadge: false,
  }),
});

export async function registerPush() {
  if (!PROJECT_ID) return;
  if (Platform.OS === "android") {
    await Notifications.setNotificationChannelAsync("default", {
      name: "azuber",
      importance: Notifications.AndroidImportance.HIGH,
    });
  }
  let { granted } = await Notifications.getPermissionsAsync();
  if (!granted) ({ granted } = await Notifications.requestPermissionsAsync());
  if (!granted) return;
  token = (await Notifications.getExpoPushTokenAsync({ projectId: PROJECT_ID })).data;
  await api("POST", "/me/push-tokens", { token, platform: Platform.OS });
}

export async function unregisterPush() {
  if (token) await api("DELETE", "/me/push-tokens", { token });
}

/** Neue Nachricht lädt die Listen neu, Antippen öffnet die Fahrt. */
export function usePush(onNew: () => void, openRide: (id: string) => void) {
  const tapped = Notifications.useLastNotificationResponse();

  useEffect(() => {
    const sub = Notifications.addNotificationReceivedListener(onNew);
    return () => sub.remove();
  }, []);

  useEffect(() => {
    const id = tapped?.notification.request.content.data?.rideId;
    if (typeof id !== "string") return;
    openRide(id);
    Notifications.clearLastNotificationResponse();
  }, [tapped]);
}
