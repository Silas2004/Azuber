// Figma "Adresssuche mit Google Places": Textfeld mit Vorschlägen aus /places/autocomplete.
import { MapPin } from "lucide-react-native";
import { ReactNode, useEffect, useState } from "react";
import { Pressable, View } from "react-native";
import { api, qs } from "../api";
import { C, Input, T } from "./ui";

export function AddressInput({
  value,
  onChange,
  placeholder,
  icon,
  floating,
}: {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  icon?: ReactNode;
  /** Liste über dem Inhalt statt darunter einschieben (z. B. in der Suchzeile) */
  floating?: boolean;
}) {
  const [focused, setFocused] = useState(false);
  const [list, setList] = useState<string[]>([]);

  // 300 ms nach dem letzten Tastendruck fragen, nicht bei jedem Zeichen.
  useEffect(() => {
    if (!focused || value.trim().length < 3) return setList([]);
    let alive = true;
    const t = setTimeout(() => {
      api<string[]>("GET", "/places/autocomplete" + qs({ q: value.trim() }))
        .then((l) => alive && setList(l.filter((s) => s !== value)))
        .catch(() => alive && setList([]));
    }, 300);
    return () => {
      alive = false;
      clearTimeout(t);
    };
  }, [value, focused]);

  return (
    <View className={floating ? "z-20" : ""}>
      <Input
        value={value}
        onChangeText={onChange}
        placeholder={placeholder}
        icon={icon ?? <MapPin size={16} color={C.muted} />}
        onFocus={() => setFocused(true)}
        // Verzögert, damit ein Klick auf einen Vorschlag noch ankommt.
        onBlur={() => setTimeout(() => setFocused(false), 200)}
      />
      {focused && list.length ? (
        <View
          className={`mt-1 overflow-hidden rounded-xl border border-line bg-white ${floating ? "absolute left-0 right-0 top-full shadow-lg" : ""}`}
        >
          {list.slice(0, 5).map((s) => (
            <Pressable
              key={s}
              onPress={() => (onChange(s), setList([]))}
              className="flex-row items-center gap-2 border-b border-line px-3 py-2.5 active:bg-soft"
            >
              <MapPin size={14} color={C.green} />
              <T className="flex-1 text-[13px]" numberOfLines={1}>{s}</T>
            </Pressable>
          ))}
          <T className="px-3 py-1.5 text-right text-[10px] text-muted">Vorschläge von Google Maps</T>
        </View>
      ) : null}
    </View>
  );
}
