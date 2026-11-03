export const APP_BASE_URL = import.meta.env.VITE_APP_BASE_URL || window.location.origin;
// Profile (name, email, password) lives in Nodryx; Pendekin only links out.
export const NODRYX_ACCOUNT_URL = import.meta.env.VITE_NODRYX_ACCOUNT_URL || "https://dash.nodryx.com";
export const QR_DEFAULT_SIZE = 1024;
export const QR_STYLES = ["square", "dots", "rounded", "classy", "extra-rounded"] as const;
export const CORNER_STYLES = ["square", "dot", "extra-rounded"] as const;
export const DEFAULT_SETTINGS = {
  dotsColor: "#0f172a",
  backgroundColor: "#ffffff",
  dotsType: "rounded" as string,
  cornersType: "extra-rounded" as string,
  gradient: false,
  gradientColor2: "#0ea5e9",
  gradientType: "linear" as string,
  gradientAngle: 45,
  gradientCorners: true,
};
export const GRADIENT_TYPES = ["linear", "radial"] as const;
export const GRADIENT_ANGLES = [
  { value: "0", label: "Horizontal →" },
  { value: "90", label: "Vertical ↓" },
  { value: "45", label: "Diagonal ↘" },
  { value: "135", label: "Diagonal ↙" },
];
export const RECENT_STORAGE_KEY = "pendekin_recent";
export const MAX_RECENT = 10;
