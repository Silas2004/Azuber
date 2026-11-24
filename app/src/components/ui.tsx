// Basis-Bausteine nach dem Figma "azuber-Designkonzept" (DM Sans, Farben in tailwind.config.js).
import { X } from "lucide-react-native";
import { ComponentProps, ReactNode } from "react";
import {
  ActivityIndicator,
  Modal,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  TextProps,
  View,
  ViewProps,
} from "react-native";
import { initials } from "../format";

export const C = {
  ink: "#243b32",
  forest: "#194b3b",
  green: "#3b8065",
  muted: "#879087",
  line: "#e8ebe4",
  terracotta: "#aa6c4d",
  white: "#ffffff",
};

// Bei eigenen Fonts wählt React Native den Schnitt über fontFamily, nicht fontWeight.
const fonts = {
  r: "DMSans_400Regular",
  m: "DMSans_500Medium",
  sb: "DMSans_600SemiBold",
  b: "DMSans_700Bold",
  xb: "DMSans_800ExtraBold",
};

// Standardfarbe nur, wenn keine andere gesetzt ist (zwei Farbklassen gleichzeitig wären nicht eindeutig).
const hasColor = /\btext-(ink|forest|green|muted|white|terracotta|lime|mint|line|peach|soft)\b/;

export function T({ w = "r", style, className = "", ...p }: TextProps & { w?: keyof typeof fonts; className?: string }) {
  const cls = hasColor.test(className) ? className : `text-ink ${className}`;
  return <Text {...p} className={cls} style={[{ fontFamily: fonts[w] }, style]} />;
}

/** Kleine Überschrift in Versalien, z. B. "DEINE NÄCHSTE FAHRT" */
export const Eyebrow = ({ children, className }: { children: ReactNode; className?: string }) => (
  <T w="sb" className={`text-[10px] tracking-[1.6px] text-muted ${className ?? ""}`}>
    {children}
  </T>
);

export function Card({ className = "", ...p }: ViewProps & { className?: string }) {
  // Standard-Padding nur, wenn kein eigenes gesetzt ist.
  const pad = /(^|\s)p[xytblr]?-/.test(className) ? "" : "p-6";
  return <View {...p} className={`rounded-2xl border border-line bg-white ${pad} ${className}`} />;
}

type ButtonProps = {
  title: string;
  onPress?: () => void;
  variant?: "primary" | "secondary" | "danger";
  icon?: ReactNode;
  disabled?: boolean;
  loading?: boolean;
  className?: string;
};

export function Button({ title, onPress, variant = "primary", icon, disabled, loading, className = "" }: ButtonProps) {
  // Standardhöhe/-innenabstand nur, wenn nicht überschrieben (z. B. kleine Buttons mit "h-9 px-3").
  const size = `${/(^|\s)h-/.test(className) ? "" : "h-11"} ${/(^|\s)px-/.test(className) ? "" : "px-5"}`;
  const box = {
    primary: "bg-forest",
    secondary: "bg-white border border-line",
    danger: "bg-white border border-peach",
  }[variant];
  const text = { primary: "text-white", secondary: "text-forest", danger: "text-terracotta" }[variant];
  return (
    <Pressable
      onPress={onPress}
      disabled={disabled || loading}
      className={`${size} flex-row items-center justify-center gap-2 rounded-xl active:opacity-80 ${box} ${
        disabled ? "opacity-40" : ""
      } ${className}`}
    >
      {loading ? <ActivityIndicator color={variant === "primary" ? C.white : C.forest} /> : icon}
      <T w="sb" className={`text-[13px] ${text}`}>
        {title}
      </T>
    </Pressable>
  );
}

export function Field({ label, children, className }: { label: string; children: ReactNode; className?: string }) {
  return (
    <View className={`gap-2 ${className ?? ""}`}>
      <T w="sb" className="text-[10px] tracking-[1.2px] text-muted">
        {label.toUpperCase()}
      </T>
      {children}
    </View>
  );
}

export function Input({ icon, className, ...p }: ComponentProps<typeof TextInput> & { icon?: ReactNode; className?: string }) {
  return (
    <View className={`h-[42px] flex-row items-center gap-2 rounded-xl border border-line bg-white px-3 ${className ?? ""}`}>
      {icon}
      <TextInput
        placeholderTextColor={C.muted}
        {...p}
        className="h-full flex-1 text-[13px] text-ink"
        style={{ fontFamily: fonts.m, outlineStyle: "none" } as any}
      />
    </View>
  );
}

/** Auswahl als Chips, z. B. Tage oder Kraftstoff */
export function Chips<V extends string | number>({
  options,
  value,
  onChange,
}: {
  options: { label: string; value: V }[];
  value: V;
  onChange: (v: V) => void;
}) {
  return (
    <View className="flex-row flex-wrap gap-2">
      {options.map((o) => {
        const on = o.value === value;
        return (
          <Pressable
            key={String(o.value)}
            onPress={() => onChange(o.value)}
            className={`rounded-full border px-4 py-2 ${on ? "border-forest bg-forest" : "border-line bg-white"}`}
          >
            <T w={on ? "sb" : "m"} className={`text-[12px] ${on ? "text-white" : "text-muted"}`}>
              {o.label}
            </T>
          </Pressable>
        );
      })}
    </View>
  );
}

export function Stepper({ value, min, max, onChange }: { value: number; min: number; max: number; onChange: (n: number) => void }) {
  const btn = "size-[42px] items-center justify-center rounded-xl border border-line bg-white active:bg-soft";
  return (
    <View className="flex-row items-center gap-3">
      <Pressable className={btn} onPress={() => onChange(Math.max(min, value - 1))}>
        <T w="b" className="text-lg text-forest">−</T>
      </Pressable>
      <T w="b" className="min-w-8 text-center text-lg text-forest">{value}</T>
      <Pressable className={btn} onPress={() => onChange(Math.min(max, value + 1))}>
        <T w="b" className="text-lg text-forest">+</T>
      </Pressable>
    </View>
  );
}

export function Avatar({ name, size = 36 }: { name: string; size?: number }) {
  return (
    <View className="items-center justify-center rounded-full bg-mint" style={{ width: size, height: size }}>
      <T w="b" className="text-forest" style={{ fontSize: size * 0.38 }}>
        {initials(name)}
      </T>
    </View>
  );
}

export function Badge({ label, tone = "green" }: { label: string; tone?: "green" | "peach" | "gray" }) {
  const bg = { green: "bg-soft", peach: "bg-peach", gray: "bg-line" }[tone];
  const fg = { green: "text-green", peach: "text-terracotta", gray: "text-muted" }[tone];
  return (
    <View className={`self-start rounded-md px-2 py-1 ${bg}`}>
      <T w="sb" className={`text-[10px] ${fg}`}>
        {label}
      </T>
    </View>
  );
}

export const Divider = () => <View className="my-5 h-px bg-line" />;

export function Loading() {
  return (
    <View className="items-center p-10">
      <ActivityIndicator color={C.green} />
    </View>
  );
}

export function Empty({ title, text, action }: { title: string; text?: string; action?: ReactNode }) {
  return (
    <Card className="items-center gap-2 py-10">
      <T w="sb" className="text-center text-[15px] text-forest">{title}</T>
      {text ? <T className="text-center text-[13px] text-muted">{text}</T> : null}
      {action ? <View className="mt-3">{action}</View> : null}
    </Card>
  );
}

export const ErrorText = ({ children }: { children?: ReactNode }) =>
  children ? <T className="text-[12px] text-terracotta">{children}</T> : null;

/** Dialog: auf Desktop zentriert (512 px), auf dem Handy volle Breite mit 16 px Rand. */
export function Dialog({
  open,
  onClose,
  title,
  subtitle,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  subtitle?: string;
  children: ReactNode;
}) {
  return (
    <Modal visible={open} transparent animationType="fade" onRequestClose={onClose}>
      <Pressable className="flex-1 items-center justify-center bg-black/30 p-4" onPress={onClose}>
        <Pressable className="max-h-full w-full max-w-[512px] rounded-3xl bg-white" onPress={() => {}}>
          <ScrollView contentContainerClassName="p-6 gap-5" keyboardShouldPersistTaps="handled">
            <View className="flex-row items-start gap-4">
              <View className="flex-1 gap-1">
                <T w="b" className="text-[22px] text-forest">{title}</T>
                {subtitle ? <T className="text-[13px] text-muted">{subtitle}</T> : null}
              </View>
              <Pressable onPress={onClose} hitSlop={10} className="size-9 items-center justify-center rounded-full bg-canvas">
                <X size={18} color={C.muted} />
              </Pressable>
            </View>
            {children}
          </ScrollView>
        </Pressable>
      </Pressable>
    </Modal>
  );
}
