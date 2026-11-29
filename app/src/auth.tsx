import * as SecureStore from "expo-secure-store";
import { createContext, ReactNode, useContext, useEffect, useState } from "react";
import { Platform } from "react-native";
import { api, setToken, setUnauthorizedHandler, User } from "./api";
import { registerPush, unregisterPush } from "./push";

const KEY = "azuber_token";

// SecureStore gibt es im Browser nicht, dort reicht localStorage.
const store = {
  get: () => (Platform.OS === "web" ? Promise.resolve(localStorage.getItem(KEY)) : SecureStore.getItemAsync(KEY)),
  set: (v: string) => (Platform.OS === "web" ? Promise.resolve(localStorage.setItem(KEY, v)) : SecureStore.setItemAsync(KEY, v)),
  clear: () => (Platform.OS === "web" ? Promise.resolve(localStorage.removeItem(KEY)) : SecureStore.deleteItemAsync(KEY)),
};

type Auth = {
  user: User | null;
  ready: boolean;
  loginMicrosoft: (idToken: string) => Promise<void>;
  loginDev: (name: string) => Promise<void>;
  logout: () => Promise<void>;
  setUser: (u: User) => void;
};

const Ctx = createContext<Auth>(null!);
export const useAuth = () => useContext(Ctx);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [ready, setReady] = useState(false);

  const reset = async () => {
    setToken(null);
    setUser(null);
    await store.clear();
  };

  useEffect(() => {
    setUnauthorizedHandler(reset);
    store
      .get()
      .then(async (t) => {
        if (!t) return;
        setToken(t);
        setUser(await api<User>("GET", "/me"));
      })
      // Bei 401 meldet api() selbst ab. Ist nur der Server weg, bleibt das Token gespeichert.
      .catch(() => {})
      .finally(() => setReady(true));
  }, []);

  useEffect(() => {
    if (user) registerPush().catch((e) => console.warn("Push nicht möglich:", e));
  }, [user?.id]);

  const finish = async (res: { token: string; user: User }) => {
    setToken(res.token);
    await store.set(res.token);
    setUser(res.user);
  };

  const value: Auth = {
    user,
    ready,
    setUser,
    loginMicrosoft: async (idToken) => finish(await api("POST", "/auth/login", { idToken })),
    loginDev: async (name) => finish(await api("POST", "/auth/dev-login", { name })),
    logout: async () => {
      await unregisterPush().catch(() => {});
      await api("POST", "/auth/logout").catch(() => {});
      await reset();
    },
  };
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}
