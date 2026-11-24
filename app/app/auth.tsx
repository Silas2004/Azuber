// Ziel der Microsoft-Weiterleitung in der App (azuber://auth). Den Login erledigt login.tsx, hier nur zurück zur Startseite.
import { Redirect } from "expo-router";

export default function AuthCallback() {
  return <Redirect href="/" />;
}
