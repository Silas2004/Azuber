// Ein Dialog zur Zeit, von überall öffenbar: useDialog().open({ kind: "ride", id }) usw.
import { ReactNode, useState } from "react";
import { useRefresh } from "../refresh";
import { DialogCtx, DialogState } from "./context";
import { OfferDialog } from "./OfferDialog";
import { RideDialog } from "./RideDialog";
import { SeriesDialog } from "./SeriesDialog";
import { CalcDialog, HelpDialog, NotificationsDialog, ProfileDialog, RateDialog } from "./small";
import { VehicleDialog } from "./VehicleDialog";

export function DialogProvider({ children }: { children: ReactNode }) {
  const [d, setD] = useState<DialogState | null>(null);
  const refresh = useRefresh();
  const close = () => setD(null);
  // Nach Dialogen, die etwas ändern, alles neu laden, damit Listen und Zähler stimmen.
  const closeAndRefresh = () => {
    setD(null);
    refresh();
  };

  return (
    <DialogCtx.Provider value={{ open: setD, close }}>
      {children}
      {d?.kind === "ride" && <RideDialog id={d.id} onClose={closeAndRefresh} />}
      {d?.kind === "offer" && <OfferDialog onClose={closeAndRefresh} />}
      {d?.kind === "series" && <SeriesDialog id={d.id} onClose={closeAndRefresh} />}
      {d?.kind === "vehicle" && <VehicleDialog vehicle={d.vehicle} onClose={closeAndRefresh} />}
      {d?.kind === "rate" && <RateDialog ride={d.ride} onClose={close} />}
      {d?.kind === "profile" && <ProfileDialog onClose={close} />}
      {d?.kind === "calc" && <CalcDialog onClose={close} />}
      {d?.kind === "notifications" && <NotificationsDialog onClose={closeAndRefresh} />}
      {d?.kind === "help" && <HelpDialog onClose={close} />}
    </DialogCtx.Provider>
  );
}
