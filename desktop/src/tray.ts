import { isAvailable, Tray, windows } from "nsh/desktop";
import logo from "../assets/jcc-logo.png";

function showMainWindow() {
  const main = windows()[0];
  if (main) {
    main.focus();
  }
}

export function initTray() {
  if (!isAvailable) {
    return;
  }
  try {
    Tray.set({
      icon: logo,
      tooltip: "金铲铲助手",
      menu: [
        { label: "显示主窗口", onSelect: showMainWindow },
        { type: "separator" },
        { label: "退出", role: "quit" },
      ],
      onClick: showMainWindow,
    });
  } catch {
    return;
  }
}
