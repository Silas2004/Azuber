// Rahmen um alle Seiten: Sidebar ab 1024 px, darunter Header mit Menü (Figma "Mobile / Navigation geöffnet").
import { router, usePathname } from "expo-router";
import { ArrowRight, Bell, Car, ChevronDown, ChevronRight, CircleHelp, LayoutGrid, Leaf, Menu, Route, Search, X } from "lucide-react-native";
import { ReactNode, useState } from "react";
import { Pressable, ScrollView, useWindowDimensions, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import Svg, { Path } from "react-native-svg";
import { Notification, useApi } from "../api";
import { useAuth } from "../auth";
import { useDialog } from "../dialogs/context";
import { LegalLinks } from "./LegalPage";
import { Avatar, Button, C, Eyebrow, T } from "./ui";

export const NAV = [
  { href: "/", label: "Übersicht", sub: "Dein Pendel-Update", Icon: LayoutGrid },
  { href: "/suchen", label: "Fahrt finden", sub: "Wohin geht’s für dich?", Icon: Search },
  { href: "/fahrten", label: "Meine Fahrten", sub: "Alles auf deinem Weg", Icon: Route },
  { href: "/fahrzeug", label: "Mein Fahrzeug", sub: "Dein Auto. Euer Weg.", Icon: Car },
] as const;

export const useWide = () => useWindowDimensions().width >= 1024;

export function Logo() {
  return (
    <View className="flex-row items-center gap-2.5">
      <View className="size-9 -rotate-6 items-center justify-center rounded-xl bg-lime">
        <Svg width={28} height={28} viewBox="0 0 28 28" fill="none">
          <Path
            d="M7 19C9 19 10 16 12 16C14 16 15 19 17 19C19 19 21 16 21 16M7 12C9 12 10 9 12 9C14 9 15 12 17 12C19 12 21 9 21 9"
            stroke={C.forest}
            strokeWidth={3}
            strokeLinecap="round"
          />
        </Svg>
      </View>
      <T w="xb" className="text-[30px] leading-9 tracking-[-1.5px] text-forest">
        azuber<T w="xb" className="text-green">.</T>
      </T>
    </View>
  );
}

function NavList({ onNavigate }: { onNavigate?: () => void }) {
  const path = usePathname();
  return (
    <View className="gap-2">
      {NAV.map(({ href, label, Icon }) => {
        const on = path === href;
        return (
          <Pressable
            key={href}
            onPress={() => (router.navigate(href), onNavigate?.())}
            className={`flex-row items-center gap-3 rounded-xl px-4 py-3.5 ${on ? "bg-soft" : ""}`}
          >
              <Icon size={19} color={on ? C.forest : C.muted} strokeWidth={1.4} />
              <T w={on ? "sb" : "m"} className={`flex-1 text-[13px] ${on ? "text-forest" : "text-muted"}`}>
                {label}
              </T>
              {on ? <View className="size-1.5 rounded-full bg-green" /> : null}
          </Pressable>
        );
      })}
    </View>
  );
}

function ProfileRow() {
  const { user } = useAuth();
  const { open } = useDialog();
  return (
    <View className="border-t border-line pt-2">
      <Pressable onPress={() => open({ kind: "profile" })} className="flex-row items-center gap-2.5 rounded-xl px-4 py-1 active:bg-soft">
        <Avatar name={user!.displayName} size={28} />
        <View className="flex-1">
          <T w="sb" className="text-[13px] leading-4 text-forest" numberOfLines={1}>{user!.displayName}</T>
          <T className="text-[11px] leading-4 text-muted" numberOfLines={1}>Profil & Abmelden</T>
        </View>
        <ChevronRight size={16} color={C.muted} />
      </Pressable>
    </View>
  );
}

function SidebarExtras() {
  const { open } = useDialog();
  return (
    <>
      <View className="rounded-2xl bg-soft p-4">
        <View className="size-9 items-center justify-center rounded-xl bg-white">
          <Leaf size={20} color={C.green} strokeWidth={1.5} />
        </View>
        <T w="sb" className="mt-3 text-[14px] text-forest">Kleine Fahrt. Große Wirkung.</T>
        <T className="mt-2 text-[12px] leading-5 text-muted">Weniger Autos. Mehr Miteinander. Mach deinen Weg grüner.</T>
        <Pressable onPress={() => open({ kind: "offer" })} className="mt-4 flex-row items-center gap-2">
          <T w="sb" className="text-[12px] text-forest">Fahrt anbieten</T>
          <ArrowRight size={14} color={C.forest} />
        </Pressable>
      </View>
      <Pressable onPress={() => open({ kind: "help" })} className="mt-6 flex-row items-center gap-3 rounded-xl px-4 py-3">
        <CircleHelp size={18} color={C.muted} strokeWidth={1.4} />
        <T className="text-[12px] text-muted">Hilfe & Feedback</T>
      </Pressable>
    </>
  );
}

function Sidebar() {
  return (
    <View className="w-[240px] border-r border-line bg-white px-5 py-8">
      <View className="gap-2 px-3">
        <Logo />
        <T className="text-[11px] tracking-[0.3px] text-muted">Zusammen fährt’s sich besser.</T>
      </View>
      <Eyebrow className="mb-4 mt-7 px-3">DEIN ALLTAG. DEIN WEG.</Eyebrow>
      <NavList />
      <View className="flex-1" />
      <SidebarExtras />
      <View className="h-4" />
      <ProfileRow />
    </View>
  );
}

function Header({ wide, onMenu }: { wide: boolean; onMenu: () => void }) {
  const path = usePathname();
  const { user } = useAuth();
  const { open } = useDialog();
  const { data } = useApi<{ unread: number; items: Notification[] }>("/me/notifications");
  const page = NAV.find((n) => n.href === path) ?? NAV[0];

  return (
    <View className={`flex-row items-center justify-between border-b border-line bg-white/80 ${wide ? "h-[60px] px-12" : "h-[48px] px-4"}`}>
      {wide ? (
        <View className="flex-row items-center gap-4">
          <T w="m" className="text-[14px] text-muted">{page.label}</T>
          <T className="text-[14px] text-line">/</T>
          <T className="text-[12px] text-muted">{page.sub}</T>
        </View>
      ) : (
        <View className="flex-row items-center gap-3">
          <Pressable onPress={onMenu} hitSlop={8} className="size-10 items-center justify-center rounded-xl border border-line">
            <Menu size={20} color={C.forest} />
          </Pressable>
          <Logo />
        </View>
      )}
      <View className="flex-row items-center gap-5">
        <Pressable onPress={() => open({ kind: "notifications" })} hitSlop={8}>
          <Bell size={20} color={C.ink} strokeWidth={1.5} />
          {data?.unread ? <View className="absolute -right-0.5 -top-0.5 size-2 rounded-full bg-terracotta" /> : null}
        </Pressable>
        {wide ? <View className="h-6 w-px bg-line" /> : null}
        <Pressable onPress={() => open({ kind: "profile" })} className="flex-row items-center gap-2.5">
          <Avatar name={user!.displayName} />
          {wide ? <ChevronDown size={12} color={C.muted} /> : null}
        </Pressable>
      </View>
    </View>
  );
}

function MobileNav({ onClose }: { onClose: () => void }) {
  return (
    <SafeAreaView className="absolute inset-0 bg-white">
      <View className="flex-1 px-5 py-6">
        <View className="mb-8 flex-row items-center justify-between">
          <Logo />
          <Pressable onPress={onClose} hitSlop={8} className="size-10 items-center justify-center rounded-xl border border-line">
            <X size={20} color={C.forest} />
          </Pressable>
        </View>
        <NavList onNavigate={onClose} />
        <View className="flex-1" />
        <SidebarExtras />
        <View className="h-4" />
        <ProfileRow />
      </View>
    </SafeAreaView>
  );
}

export function Shell({ children }: { children: ReactNode }) {
  const wide = useWide();
  const [menu, setMenu] = useState(false);
  return (
    <SafeAreaView className="flex-1 flex-row bg-canvas" edges={["top"]}>
      {wide ? <Sidebar /> : null}
      <View className="flex-1">
        <Header wide={wide} onMenu={() => setMenu(true)} />
        {children}
      </View>
      {!wide && menu ? <MobileNav onClose={() => setMenu(false)} /> : null}
    </SafeAreaView>
  );
}

/** Seitenkopf + scrollbarer Inhalt + Footer, wie auf allen Figma-Screens. */
export function Page({ title, subtitle, children }: { title: string; subtitle: string; children: ReactNode }) {
  const wide = useWide();
  const { open } = useDialog();
  return (
    <ScrollView contentContainerClassName={wide ? "px-12 py-10" : "px-4 py-6"}>
      <View className="w-full max-w-[1104px] self-center">
        <View className={`justify-between gap-4 ${wide ? "flex-row items-end" : ""}`}>
          <View className="gap-2">
            <View className="flex-row items-center gap-2">
              <View className="h-px w-5 bg-green" />
              <Eyebrow className="text-green">DEIN TAG BEGINNT GEMEINSAM</Eyebrow>
            </View>
            <T w="b" className={`text-forest ${wide ? "text-[32px] leading-10" : "text-[26px] leading-8"}`}>{title}</T>
            <T className="text-[14px] text-muted">{subtitle}</T>
          </View>
          <Button title="Fahrt anbieten" onPress={() => open({ kind: "offer" })} className={wide ? "" : "self-start"} />
        </View>
        <View className="mt-7 gap-6">{children}</View>
        <View className={`mt-10 gap-1 border-t border-line pt-5 ${wide ? "flex-row justify-between" : ""}`}>
          <T className="text-[11px] text-muted">Weniger Autos. Mehr Zusammen.</T>
          <LegalLinks />
          <T className="text-[11px] text-muted">Mitgedacht für Studis & Azubis</T>
        </View>
      </View>
    </ScrollView>
  );
}
