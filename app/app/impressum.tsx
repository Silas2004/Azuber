import { LegalPage } from "@/components/LegalPage";
import { BETREIBER as B, HINWEIS, NUR_VORSTELLUNG } from "@/legal";

export default function Impressum() {
  if (NUR_VORSTELLUNG) return <LegalPage title="Impressum" sections={[HINWEIS]} />;

  return (
    <LegalPage
      title="Impressum"
      sections={[
        ["Angaben gemäß § 5 DDG", `${B.name}\n${B.strasse}\n${B.ort}`],
        ["Kontakt", `E-Mail: ${B.email}`],
        ["Verantwortlich für den Inhalt nach § 18 Abs. 2 MStV", `${B.name}, Anschrift wie oben`],
        [
          "Inhalte der Nutzer",
          "Fahrten, Anzeigenamen und Bewertungen stammen von den Nutzern. Wir prüfen sie nicht vorab, entfernen rechtswidrige Inhalte aber, sobald wir davon erfahren.",
        ],
      ]}
    />
  );
}
