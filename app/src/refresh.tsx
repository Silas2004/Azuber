// Nach jeder Änderung refresh() aufrufen, dann laden alle useApi-Hooks neu. Einfacher als Cache-Invalidierung.
import { createContext, ReactNode, useContext, useState } from "react";

const Ctx = createContext({ key: 0, refresh: () => {} });

export function RefreshProvider({ children }: { children: ReactNode }) {
  const [key, setKey] = useState(0);
  return <Ctx.Provider value={{ key, refresh: () => setKey((k) => k + 1) }}>{children}</Ctx.Provider>;
}

export const useRefreshKey = () => useContext(Ctx).key;
export const useRefresh = () => useContext(Ctx).refresh;
