export function cn(...classes: (string | false | undefined)[]) {
  return classes.filter(Boolean).join(" ");
}

export function applyQrSettings(instance: any, data: string, s: any) {
  const gradient = s.gradient
    ? {
        type: s.gradientType || "linear",
        rotation: ((Number(s.gradientAngle) || 0) * Math.PI) / 180,
        colorStops: [
          { offset: 0, color: s.dotsColor },
          { offset: 1, color: s.gradientColor2 },
        ],
      }
    : undefined;
  const cornerGradient = s.gradientCorners === false ? undefined : gradient;
  instance.update({
    data: data || " ",
    dotsOptions: {
      type: s.dotsType,
      color: gradient ? undefined : s.dotsColor,
      gradient,
    },
    backgroundOptions: { color: s.backgroundColor },
    cornersSquareOptions: { type: s.cornersType, color: s.dotsColor, gradient: cornerGradient },
    cornersDotOptions: { type: s.cornersType === "dot" ? "dot" : "square", color: s.dotsColor, gradient: cornerGradient },
    imageOptions: { imageSize: 0.3, margin: 6 },
    qrOptions: { errorCorrectionLevel: "H" },
    // brand logo in the center unless a custom one is set; H level keeps it scannable
    image: s.logo || "/qr-logo.svg",
  });
}

export function formatApiError(err: any, fallback: string) {
  const data = err?.response?.data;
  if (data?.error) {
    const details = data?.details;
    if (Array.isArray(details)) return details.join(" | ");
    return data.error;
  }
  return data?.message || fallback;
}

export function formatReadableDate(v: string | null | undefined) {
  if (!v) return "No expiry";
  const d = new Date(v);
  if (isNaN(d.getTime())) return "Invalid date";
  return d.toLocaleString();
}

export function saveRecent(item: { short: string; original: string; createdAt: string }) {
  try {
    const raw = localStorage.getItem("pendekin_recent");
    const arr = raw ? JSON.parse(raw) : [];
    const next = [item, ...arr.filter((x: any) => x.short !== item.short)].slice(0, 10);
    localStorage.setItem("pendekin_recent", JSON.stringify(next));
  } catch {}
}

export function loadRecent(): { short: string; original: string; createdAt: string }[] {
  try {
    const raw = localStorage.getItem("pendekin_recent");
    return raw ? JSON.parse(raw) : [];
  } catch {
    return [];
  }
}

// Mirrors the backend's NormalizeURL loosely: enough to decide whether the
// typed text can become a short link, for the live preview only.
export function plausibleUrl(input: string): boolean {
  const t = input.trim();
  if (!t || /^(javascript|data|file):/i.test(t)) return false;
  const withProto = /^https?:\/\//i.test(t) ? t : `https://${t}`;
  try {
    const { hostname } = new URL(withProto);
    const h = hostname.toLowerCase().replace(/\.$/, "");
    return h.includes(".") || h.startsWith("[");
  } catch {
    return false;
  }
}
