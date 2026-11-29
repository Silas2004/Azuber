// Im Browser gibt es keine Push-Nachrichten, dort zeigt die Glocke alles an.
export async function registerPush() {}
export async function unregisterPush() {}
export function usePush(_onNew: () => void, _openRide: (id: string) => void) {}
