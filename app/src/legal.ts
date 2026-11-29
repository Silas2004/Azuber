// Angaben für Impressum und Datenschutz, kommen beim Bauen aus der .env
export const BETREIBER = {
  name: process.env.EXPO_PUBLIC_IMPRESSUM_NAME || "[Vor- und Nachname]",
  strasse: process.env.EXPO_PUBLIC_IMPRESSUM_STRASSE || "[Straße Hausnummer]",
  ort: process.env.EXPO_PUBLIC_IMPRESSUM_ORT || "[PLZ Ort]",
  email: process.env.EXPO_PUBLIC_IMPRESSUM_EMAIL || "[E-Mail-Adresse]",
  hosting: process.env.EXPO_PUBLIC_HOSTING || "[Hosting-Anbieter, Anschrift]",
};
