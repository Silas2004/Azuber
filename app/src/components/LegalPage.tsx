// Einfache Textseite für Impressum und Datenschutz, auch ohne Anmeldung erreichbar.
import { router } from "expo-router";
import { ArrowLeft } from "lucide-react-native";
import { Pressable, ScrollView, View } from "react-native";
import { Logo } from "./Shell";
import { C, T } from "./ui";

export function LegalPage({ title, sections }: { title: string; sections: [string, string][] }) {
  return (
    <ScrollView className="bg-canvas" contentContainerClassName="p-4 py-10">
      <View className="w-full max-w-[720px] gap-6 self-center">
        <Logo />
        <Pressable onPress={() => (router.canGoBack() ? router.back() : router.replace("/"))} className="flex-row items-center gap-2">
          <ArrowLeft size={16} color={C.forest} />
          <T w="sb" className="text-[13px] text-forest">Zurück</T>
        </Pressable>
        <T w="b" className="text-[28px] text-forest">{title}</T>
        {sections.map(([heading, text]) => (
          <View key={heading} className="gap-2">
            <T w="sb" className="text-[16px] text-forest">{heading}</T>
            <T className="text-[14px] leading-6">{text}</T>
          </View>
        ))}
      </View>
    </ScrollView>
  );
}

export function LegalLinks() {
  return (
    <View className="flex-row gap-4">
      <Pressable onPress={() => router.push("/impressum")}>
        <T className="text-[11px] text-muted underline">Impressum</T>
      </Pressable>
      <Pressable onPress={() => router.push("/datenschutz")}>
        <T className="text-[11px] text-muted underline">Datenschutz</T>
      </Pressable>
    </View>
  );
}
