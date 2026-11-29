import { LegalPage } from "@/components/LegalPage";
import { BETREIBER as B, HINWEIS, NUR_VORSTELLUNG } from "@/legal";

export default function Datenschutz() {
  return (
    <LegalPage
      title="Datenschutz"
      sections={[
        NUR_VORSTELLUNG ? HINWEIS : ["Verantwortlich", `${B.name}, ${B.strasse}, ${B.ort}\nE-Mail: ${B.email}`],
        [
          "Welche Daten wir speichern",
          "• Vom Microsoft-Login: deine E-Mail-Adresse und eine Kennung deines Kontos\n" +
            "• Dein Anzeigename\n" +
            "• Nur in der App: eine Push-Kennung deines Geräts, wenn du Nachrichten erlaubst\n" +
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
            "Wer mit dir fährt, sieht auch, dass du mitfährst. Deine E-Mail-Adresse sehen andere Nutzer nicht.",
        ],
        [
          "Dienste von Dritten",
          "• Microsoft: Anmeldung mit deinem Schulkonto. Dabei sprichst du direkt mit Microsoft.\n" +
            "• Google Maps Platform: Orte, die du eingibst, schickt unser Server an Google, um Vorschläge, Entfernung und Fahrzeit zu bekommen. " +
            "Deine IP-Adresse geht dabei nicht an Google. Google ist dafür selbst verantwortlich (policies.google.com/privacy). " +
            "„In Maps öffnen“ ruft Google Maps direkt in deinem Browser auf.\n" +
            "• Expo: Versand von Push-Nachrichten aufs Handy über Apple bzw. Google, wenn du sie erlaubst.\n" +
            "• Cloudflare: Alle Aufrufe laufen verschlüsselt über Cloudflare zu unserem Server. Dabei verarbeitet Cloudflare auch deine IP-Adresse, in unserem Auftrag.\n" +
            `• Hosting: ${B.hosting}. Der Anbieter verarbeitet die Daten in unserem Auftrag (Art. 28 DSGVO).\n\n` +
            "Microsoft, Google, Expo und Cloudflare können Daten in den USA verarbeiten. Grundlage ist das EU-US Data Privacy Framework.",
        ],
        [
          "Speicher im Browser",
          "Nach dem Login speichern wir ein Anmelde-Token im Browser (localStorage) bzw. sicher auf dem Handy. Ohne geht die Anmeldung nicht (§ 25 Abs. 2 TDDDG). Cookies setzen wir nicht. Schriften liegen auf unserem Server.",
        ],
        [
          "Wie lange",
          "Dein Konto bleibt, bis du es löschst. Sitzungen enden nach 30 Tagen ohne Nutzung, spätestens nach 90 Tagen. Benachrichtigungen löschen wir nach 90 Tagen. " +
            "Datensicherungen werden nach 14 Tagen gelöscht. Server-Logs werden laufend überschrieben (höchstens 10 MB je Dienst).",
        ],
        [
          "Deine Rechte",
          "Du hast das Recht auf Auskunft, Berichtigung, Löschung, Einschränkung, Datenübertragbarkeit und Widerspruch. " +
            "Dein Konto löschst du selbst unter „Profil“ → „Konto löschen“. Für alles andere schreib uns. " +
            "Du kannst dich auch bei einer Datenschutz-Aufsichtsbehörde beschweren. " +
            "Ohne die genannten Daten kannst du azuber nicht nutzen.",
        ],
      ]}
    />
  );
}
