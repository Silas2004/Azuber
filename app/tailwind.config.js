// Farben aus dem Figma "azuber-Designkonzept"
/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["./app/**/*.{ts,tsx}", "./src/**/*.{ts,tsx}"],
  presets: [require("nativewind/preset")],
  // Die App ist nur hell. "media" wirft im Web "Cannot manually set color scheme".
  darkMode: "class",
  theme: {
    extend: {
      colors: {
        canvas: "#f6f7f2",
        ink: "#243b32",
        forest: "#194b3b",
        green: "#3b8065",
        lime: "#d6ed9c",
        mint: "#dce8d0",
        soft: "#eaf0df",
        muted: "#879087",
        line: "#e8ebe4",
        peach: "#f6e2d5",
        terracotta: "#aa6c4d",
      },
    },
  },
  plugins: [],
};
