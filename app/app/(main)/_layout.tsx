import { Redirect, Slot } from "expo-router";
import { useAuth } from "@/auth";
import { ChooseName } from "@/components/ChooseName";
import { Shell } from "@/components/Shell";
import { DialogProvider } from "@/dialogs";

export default function MainLayout() {
  const { user } = useAuth();
  if (!user) return <Redirect href="/login" />;
  if (!user.displayName) return <ChooseName />;

  return (
    <DialogProvider>
      <Shell>
        <Slot />
      </Shell>
    </DialogProvider>
  );
}
