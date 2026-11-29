// Passt app.json vor einem Store-Build an.
const fs = require("fs");
const number = Number(process.argv[2]);
const config = require("../app.json");

// Die Stores verlangen bei jedem Upload eine höhere Build-Nummer.
config.expo.android.versionCode = number;
config.expo.ios.buildNumber = String(number);
// Nötig für Push-Nachrichten auf Android
if (fs.existsSync("google-services.json")) config.expo.android.googleServicesFile = "./google-services.json";

fs.writeFileSync("app.json", JSON.stringify(config, null, 2));
