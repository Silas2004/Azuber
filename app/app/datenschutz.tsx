import { LegalPage } from "@/components/LegalPage";
import { BETREIBER as B } from "@/legal";

export default function Datenschutz() {
  return (
    <LegalPage
      title="Datenschutz"
      sections={[
        ["Verantwortlich", `${B.name}, ${B.strasse}, ${B.ort}\nE-Mail: ${B.email}`],
        [
          "Welche Daten wir speichern",
          "• Vom Microsoft-Login: deine E-Mail-Adresse und eine Kennung deines Kontos\n" +
            "• Dein Anzeigename\n" +
            "• Deine Fahrzeuge (Name, Farbe, Sitzplätze, Kraftstoff, Verbrauch)\n" +
            "• Deine Fahrten: Start, Ziel, Treffpunkt, Zeiten, Anfragen und Zusagen\n" +
            "• Bewertungen (Sterne und Kommentar) und Benachrichtigungen\n" +
            "• Technische Daten: Anmelde-Sitzungen und Server-Logs (IP-Adresse, Pfad, Statuscode, Zeit)",
        ],
        [
          "Wofür und auf welcher Grundlage",
          "Wir brauchen die Daten, um die Mitfahrbörse zu betreiben: Fahrten anbieten, Plätze anfragen, Spritgeld berechnen (Art. 6 Abs. 1 lit. b DSGVO). " +
            "Server-Logs dienen der Sicherheit und Fehlersuche (Art. 6 Abs. 1 lit. f DSGVO). Es gibt kein Tracking und keine Werbung.",
        ],
        [
          "Wer die Daten sieht",
          "Andere Nutzer sehen deinen Anzeigenamen, deine Bewertung, deine angebotenen Fahrten und die Farbe deines Autos. " +
            "Deine E-Mail-Adresse sieht niemand.",
        ],
        [
          "Dienste von Dritten",
          "• Microsoft: Anmeldung mit deinem Schulkonto. Dabei sprichst du direkt mit Microsoft.\n" +
            "• Google Maps Platform: Orte, die du eingibst, schickt unser Server an Google, um Vorschläge, Entfernung und Fahrzeit zu bekommen. Deine IP-Adresse geht dabei nicht an Google.\n" +
            "• Expo: Versand von Push-Nachrichten aufs Handy, wenn du sie erlaubst.\n" +
            `• Hosting: ${B.hosting}\n\n` +
            "Microsoft, Google und Expo können Daten in den USA verarbeiten. Grundlage ist das EU-US Data Privacy Framework.",
        ],
        [
          "Speicher im Browser",
          "Nach dem Login speichern wir ein Anmelde-Token im Browser (localStorage) bzw. sicher auf dem Handy. Ohne geht die Anmeldung nicht (§ 25 Abs. 2 TDDDG). Cookies setzen wir nicht. Schriften liegen auf unserem Server.",
        ],
        [
          "Wie lange",
          "Dein Konto bleibt, bis du es löschst. Sitzungen enden nach 30 Tagen ohne Nutzung, spätestens nach 90 Tagen. Benachrichtigungen löschen wir nach 90 Tagen.",
        ],
        [
          "Deine Rechte",
          "Du hast das Recht auf Auskunft, Berichtigung, Löschung, Einschränkung, Datenübertragbarkeit und Widerspruch. " +
            "Dein Konto löschst du selbst unter „Profil“ → „Konto löschen“. Für alles andere schreib uns. " +
            "Du kannst dich auch bei einer Datenschutz-Aufsichtsbehörde beschweren.",
        ],
      ]}
    />
  );
}
