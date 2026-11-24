import { Redirect, Slot } from "expo-router";
import { useAuth } from "@/auth";
import { Shell } from "@/components/Shell";
import { DialogProvider } from "@/dialogs";

export default function MainLayout() {
  const { user } = useAuth();
  if (!user) return <Redirect href="/login" />;

  return (
    <DialogProvider>
      <Shell>
        <Slot />
      </Shell>
    </DialogProvider>
  );
}
