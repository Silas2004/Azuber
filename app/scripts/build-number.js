// Die Stores verlangen bei jedem Upload eine höhere Build-Nummer.
const fs = require("fs");
const number = Number(process.argv[2]);
const config = require("../app.json");

config.expo.android.versionCode = number;
config.expo.ios.buildNumber = String(number);
fs.writeFileSync("app.json", JSON.stringify(config, null, 2));
