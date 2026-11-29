import { ReactNode, useState } from "react";
import { usePush } from "../push";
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
  const closeAndRefresh = () => {
    setD(null);
    refresh();
  };
  usePush(refresh, (id) => setD({ kind: "ride", id }));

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
