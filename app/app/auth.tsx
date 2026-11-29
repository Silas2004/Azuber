// Ziel der Microsoft-Weiterleitung in der App (azuber://auth)
import { Redirect } from "expo-router";

export default function AuthCallback() {
  return <Redirect href="/" />;
}
