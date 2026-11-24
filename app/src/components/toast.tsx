import { CircleCheck } from "lucide-react-native";
import { createContext, ReactNode, useContext, useRef, useState } from "react";
import { View } from "react-native";
import { C, T } from "./ui";

const Ctx = createContext<(msg: string) => void>(() => {});
export const useToast = () => useContext(Ctx);

export function ToastProvider({ children }: { children: ReactNode }) {
  const [msg, setMsg] = useState<string | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  const show = (m: string) => {
    clearTimeout(timer.current);
    setMsg(m);
    timer.current = setTimeout(() => setMsg(null), 3500);
  };

  return (
    <Ctx.Provider value={show}>
      {children}
      {msg ? (
        <View pointerEvents="none" className="absolute bottom-8 left-4 right-4 items-center">
          <View className="max-w-[448px] flex-row items-center gap-3 rounded-2xl bg-forest px-5 py-4">
            <CircleCheck size={18} color={C.white} />
            <T w="m" className="shrink text-[13px] text-white">{msg}</T>
          </View>
        </View>
      ) : null}
    </Ctx.Provider>
  );
}
