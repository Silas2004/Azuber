import { createContext, useContext } from "react";
import type { Ride, Vehicle } from "../api";

export type DialogState =
  | { kind: "ride"; id: string }
  | { kind: "offer" }
  | { kind: "series"; id: string }
  | { kind: "vehicle"; vehicle?: Vehicle }
  | { kind: "rate"; ride: Ride }
  | { kind: "profile" }
  | { kind: "calc" }
  | { kind: "notifications" }
  | { kind: "help" };

export const DialogCtx = createContext<{ open: (d: DialogState) => void; close: () => void }>(null!);
export const useDialog = () => useContext(DialogCtx);
