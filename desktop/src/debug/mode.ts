import { signal, Storage } from "nsh";

const DEBUG_KEY = "debug-annotate";

export const NSH_PORT = 8793;

export const DEV_APP_DIR = "E:\\workspace\\golden-cc-wt-debug\\desktop";

export const debugMode = signal(false);

let chosen = false;

export function setDebugMode(value: boolean) {
  chosen = true;
  debugMode.set(value);
  const write = value ? Storage.setItem(DEBUG_KEY, "on") : Storage.removeItem(DEBUG_KEY);
  void write.catch(() => {});
}

export function initDebugMode() {
  void (async () => {
    const saved = await Storage.getItem(DEBUG_KEY).catch(() => null);
    if (chosen) return;
    if (saved !== "on") return;
    debugMode.set(true);
  })();
}
