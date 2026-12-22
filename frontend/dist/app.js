(() => {
  const $ = (id) => document.getElementById(id);

  const ICONS = {
    soundOn: `<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/><path d="M19.07 4.93a10 10 0 0 1 0 14.14"/></svg>`,
    soundOff: `<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><line x1="23" y1="9" x2="17" y2="15"/><line x1="17" y1="9" x2="23" y2="15"/></svg>`,
    hash: `<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="4" y1="9" x2="20" y2="9"/><line x1="4" y1="15" x2="20" y2="15"/><line x1="10" y1="3" x2="8" y2="21"/><line x1="16" y1="3" x2="14" y2="21"/></svg>`,
    file: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>`,
    copy: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>`,
    check: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>`,
    reply: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 17 4 12 9 7"/><path d="M20 18v-2a4 4 0 0 0-4-4H4"/></svg>`,
    star: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>`,
    starFill: `<svg width="13" height="13" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>`,
    ack: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>`,
    clock: `<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`,
    smile: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M8 14s1.5 2 4 2 4-2 4-2"/><line x1="9" y1="9" x2="9.01" y2="9"/><line x1="15" y1="9" x2="15.01" y2="9"/></svg>`,
    megaphone: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 11 18-5v12L3 13v-2z"/><path d="M11.6 16.8a3 3 0 1 1-5.8-1.6"/></svg>`,
    mail: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="20" height="16" x="2" y="4" rx="2"/><path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7"/></svg>`,
    more: `<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="5" cy="12" r="1.4" fill="currentColor"/><circle cx="12" cy="12" r="1.4" fill="currentColor"/><circle cx="19" cy="12" r="1.4" fill="currentColor"/></svg>`,
  };

  const AVATAR_PALETTE = [
    ["#638cff", "rgba(99,140,255,0.16)"],
    ["#34d399", "rgba(52,211,153,0.16)"],
    ["#f59e0b", "rgba(245,158,11,0.16)"],
    ["#a78bfa", "rgba(167,139,250,0.16)"],
    ["#fb7185", "rgba(251,113,133,0.16)"],
    ["#38bdf8", "rgba(56,189,248,0.16)"],
    ["#d97757", "rgba(217,119,87,0.18)"],
    ["#2dd4bf", "rgba(45,212,191,0.16)"],
  ];

  const DEFAULT_QUICK_EMOJIS = ["❤️", "😂", "👍", "😮", "😢", "🔥", "🙏", "🎉"];

  const EMOJI_CATALOG = {
    Smileys: [
      ["😀", "grin happy smile"], ["😁", "beam grin"], ["😂", "joy laugh tears"], ["🤣", "rofl laugh"],
      ["😊", "blush smile"], ["😇", "angel innocent"], ["🙂", "smile"], ["😉", "wink"],
      ["😍", "heart eyes love"], ["🥰", "love hearts"], ["😘", "kiss"], ["😋", "yum"],
      ["😎", "cool sunglasses"], ["🤩", "star struck"], ["🥳", "party celebrate"], ["😏", "smirk"],
      ["🤔", "think hmm"], ["🤨", "raised eyebrow"], ["😐", "neutral"], ["😑", "expressionless"],
      ["🙄", "eye roll"], ["😬", "grimace awkward"], ["😮", "wow surprised"], ["😳", "flushed shocked"],
      ["🥺", "pleading"], ["😢", "cry sad"], ["😭", "sob cry"], ["😤", "huff angry"],
      ["😡", "angry mad"], ["🤯", "mind blown"], ["😴", "sleep tired"], ["🤮", "sick"],
      ["🤡", "clown"], ["💀", "skull dead"], ["👻", "ghost"], ["🤖", "robot bot"],
    ],
    Gestures: [
      ["👍", "thumbs up yes ok"], ["👎", "thumbs down no"], ["👏", "clap applause"], ["🙌", "raise hands hooray"],
      ["🤝", "handshake deal"], ["🙏", "please thanks pray"], ["✌️", "peace victory"], ["🤞", "fingers crossed luck"],
      ["👌", "ok perfect"], ["🤙", "call shaka"], ["💪", "strong muscle flex"], ["🫡", "salute sir"],
      ["👋", "wave hello hi bye"], ["🫶", "heart hands love"], ["👀", "eyes looking watch"], ["🧠", "brain smart"],
    ],
    Hearts: [
      ["❤️", "red heart love"], ["🧡", "orange heart"], ["💛", "yellow heart"], ["💚", "green heart"],
      ["💙", "blue heart"], ["💜", "purple heart"], ["🖤", "black heart"], ["🤍", "white heart"],
      ["💔", "broken heart"], ["❤️‍🔥", "heart fire"], ["💖", "sparkling heart"], ["💯", "100 perfect"],
      ["✨", "sparkles"], ["⭐", "star"], ["🌟", "glowing star"], ["💥", "boom"],
    ],
    Work: [
      ["🔥", "fire lit hot"], ["🎉", "party tada"], ["🚀", "rocket ship launch"], ["⚡", "zap buzz fast"],
      ["✅", "check done yes"], ["❌", "cross no wrong"], ["⚠️", "warning alert"], ["📌", "pin"],
      ["📎", "paperclip attach"], ["📁", "folder"], ["📝", "memo note"], ["💻", "laptop code"],
      ["🐛", "bug"], ["🔧", "wrench fix"], ["☕", "coffee"], ["🍕", "pizza"],
      ["🍺", "beer cheers"], ["🎯", "target bullseye"], ["🏆", "trophy win"], ["⏰", "alarm clock time"],
    ],
  };

  function loadRecentEmojis() {
    try {
      const raw = localStorage.getItem("om_recent_emojis");
      const parsed = raw ? JSON.parse(raw) : null;
      if (Array.isArray(parsed) && parsed.length) return parsed.slice(0, 24);
    } catch (_) {}
    return [...DEFAULT_QUICK_EMOJIS];
  }

  function rememberEmoji(emoji) {
    if (!emoji) return;
    const list = state.recentEmojis.filter((e) => e !== emoji);
    list.unshift(emoji);
    state.recentEmojis = list.slice(0, 24);
    try {
      localStorage.setItem("om_recent_emojis", JSON.stringify(state.recentEmojis));
    } catch (_) {}
  }

  const TAB_TITLES = {
    all: "Messages",
    dms: "Direct Messages",
    rooms: "Chat Rooms",
    directory: "People",
    starred: "Starred Messages",
  };

  const FONT_STACKS = {
    system: '"Segoe UI Variable Text", "Segoe UI", -apple-system, BlinkMacSystemFont, "Inter", sans-serif',
    sans: '"Inter", "SF Pro Text", "Segoe UI", system-ui, sans-serif',
    mono: '"JetBrains Mono", "Cascadia Code", Consolas, ui-monospace, monospace',
    serif: 'Georgia, "Cambria", "Times New Roman", serif',
  };

  const state = {
    auth: { authenticated: false, host: "", port: 15121, username: "", myJid: "", displayName: "", remember: true, error: "" },
    messages: [],
    contacts: [],
    chatrooms: [],
    presets: [],
    availableMonths: [],
    loadedMonths: [],
    config: {
      theme: "ember",
      accent: "#e06738",
      bgColor: "",
      outgoingColor: "",
      chatPattern: "none",
      chatWallpaper: "",
      wallpaperDim: 55,
      wallpaperMatchSaturation: 35,
      wallpaperMatchBrightness: 12,
      fontFamily: "system",
      chatStyle: "bubbles",
      density: "comfortable",
      fontSize: 14,
      uiScale: 100,
      bubbleRadius: 15,
      sidebarWidth: 292,
      messageMaxWidth: 86,
      showAvatars: true,
      use24Hour: false,
      customCss: "",
      alwaysOnTop: false,
      closeToTray: true,
      autoStart: false,
      desktopNotifications: true,
      notificationPreview: true,
      doNotDisturb: false,
      dndUntil: 0,
      dndScheduleEnabled: false,
      dndStart: "22:00",
      dndEnd: "08:00",
      flashTaskbar: true,
      peopleOnlineOnly: true,
      soundEnabled: true,
      soundPreset: "chime",
      soundVolume: 75,
      buzzSound: "thunder",
      buzzAnimEnabled: true,
      buzzAnimStyle: "thunder",
      buzzBringToFront: true,
      showInlineImages: true,
      renderMarkdown: true,
      enterToSend: true,
      sendReadReceipts: true,
      sendTyping: true,
      alertTypes: [],
      starredKeys: [],
      pinnedConvos: [],
      mutedConvos: [],
      archivedConvos: [],
      convoNotifyModes: {},
      convoMuteUntil: {},
      quickEmojis: ["❤️", "😂", "👍", "😮", "😢", "🔥", "🙏"],
      autoCheckUpdates: true,
      includePrereleases: false,
    },
    draftConfig: null,
    status: { version: "0.2.0", repoUrl: "", selfName: "", myStatus: "Online", serverAddr: "" },
    update: null,
    tab: "all",
    archivedExpanded: false,
    unreadOnly: false,
    onlineOnly: true,
    activeConvo: "",
    search: "",
    chatSearch: "",
    chatSearchMatches: [],
    chatSearchIdx: 0,
    replyTo: null,
    needAck: false,
    drafts: new Map(),
    draftStorageKey: "",
    unreadDividerMsgKey: "",
    sending: false,
    typingSentTimer: null,
    typingSentActive: false,
    unreadByConvo: new Map(),
    readSentIds: new Set(),
    freshIds: new Set(),
    imageCache: new Map(),
    mdCache: new Map(),
    linkPreviews: new Map(),
    linkPreviewPending: new Set(),
    pendingAttaches: [],
    mdModalRaw: "",
    mdModalPath: "",
    pendingNewInView: 0,
    pinBottom: true,
    timelineWindow: 60,
    lightboxPath: "",
    paletteItems: [],
    paletteIndex: 0,
    reactPickerMsgKey: "",
    emojiPanelMode: "", // "compose" or "react"
    emojiPanelMsgKey: "",
    emojiCategory: "Recent",
    emojiCustomizing: false,
    emojiCustomSlot: 0,
    recentEmojis: [],
    inspectorOpen: false,
    inspectorTab: "media",
    inspectorSearch: "",
    inspectorSort: "newest",
    inspectorLimit: 48,
    inspectorConvoKey: "",
    inspectorHeroSig: "",
    typers: {},
    typingTimers: {},
    buzzBannerTimer: null,
    toastTimer: null,
  };
  state.recentEmojis = loadRecentEmojis();

  function clearTypingForConvo(convoKey) {
    const timers = state.typingTimers || {};
    const typersMap = state.typers || {};
    if (convoKey) {
      const k = String(convoKey).toLowerCase();
      if (timers[k]) {
        clearTimeout(timers[k]);
        delete timers[k];
      }
      if (typersMap[k]) delete typersMap[k];
    } else {
      for (const k of Object.keys(timers)) {
        clearTimeout(timers[k]);
        delete timers[k];
      }
      state.typers = {};
    }
    $("typingBar")?.classList.add("hidden");
  }

  function getUiScale() {
    const z = parseFloat(document.documentElement.style.zoom);
    return Number.isFinite(z) && z > 0 ? z : 1;
  }

  function uiViewport() {
    const z = getUiScale();
    return { z, w: window.innerWidth / z, h: window.innerHeight / z };
  }

  function uiRect(el) {
    const z = getUiScale();
    const r = el.getBoundingClientRect();
    return {
      left: r.left / z,
      top: r.top / z,
      right: r.right / z,
      bottom: r.bottom / z,
      width: r.width / z,
      height: r.height / z,
    };
  }

  function uiPoint(x, y) {
    const z = getUiScale();
    return { x: x / z, y: y / z };
  }

  function api() {
    return window.go && window.go.main && window.go.main.App;
  }

  function waitForWails(timeoutMs = 5000) {
    return new Promise((resolve, reject) => {
      const start = Date.now();
      (function check() {
        if (api()) return resolve(api());
        if (Date.now() - start > timeoutMs) {
          return reject(new Error("Wails backend bridge unavailable"));
        }
        setTimeout(check, 25);
      })();
    });
  }

  function esc(s) {
    return String(s ?? "").replace(/[&<>"']/g, (c) => ({
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;",
    }[c]));
  }

  function hashColor(str) {
    let h = 0;
    const s = String(str || "?");
    for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0;
    return AVATAR_PALETTE[h % AVATAR_PALETTE.length];
  }

  function initials(name) {
    const clean = String(name || "?").trim();
    const parts = clean.split(/\s+/).filter(Boolean);
    if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
    return clean.slice(0, 2).toUpperCase();
  }

  const TIMELINE_WINDOW_INIT = 60;
  const TIMELINE_WINDOW_STEP = 60;

  const avatarBlobCache = new Map();
  const contactAvatarMap = new Map();
  const roomAvatarMap = new Map();
  const missingImagePaths = new Set();

  function avatarFingerprint(str) {
    const s = String(str || "");
    const len = s.length;
    let h1 = 2166136261 >>> 0;
    let h2 = 5381 >>> 0;
    const step = Math.max(1, Math.floor(len / 256));
    for (let i = 0; i < len; i += step) {
      const ch = s.charCodeAt(i);
      h1 = Math.imul(h1 ^ ch, 16777619) >>> 0;
      h2 = (((h2 << 5) + h2) ^ ch) >>> 0;
    }
    return `${len}:${h1.toString(36)}:${h2.toString(36)}:${s.slice(0, 24)}:${s.slice(-16)}`;
  }

  function localMediaUrl(filePath, maxWidth = 0) {
    const p = String(filePath || "").trim();
    if (!p) return "";
    return `/om-media?p=${encodeURIComponent(p)}${maxWidth > 0 ? `&w=${maxWidth}` : ""}`;
  }

  function toAvatarBlobUrl(url) {
    if (!url || !String(url).startsWith("data:")) return url || "";
    const fp = avatarFingerprint(url);
    const existing = avatarBlobCache.get(fp);
    if (existing) return existing;
    const blobUrl = dataUrlToBlobUrl(url);
    if (blobUrl && blobUrl !== url) {
      avatarBlobCache.set(fp, blobUrl);
      return blobUrl;
    }
    return url;
  }

  function normalizeAvatarBlobUrls(contacts, rooms) {
    const prevBlobUrls = new Set();
    for (const u of contactAvatarMap.values()) {
      if (u && String(u).startsWith("blob:")) prevBlobUrls.add(u);
    }
    for (const u of roomAvatarMap.values()) {
      if (u && String(u).startsWith("blob:")) prevBlobUrls.add(u);
    }

    contactAvatarMap.clear();
    roomAvatarMap.clear();
    const activeBlobUrls = new Set();

    for (const c of contacts || []) {
      if (!c) continue;
      if (c.avatarUrl && String(c.avatarUrl).startsWith("data:")) {
        c.avatarUrl = toAvatarBlobUrl(c.avatarUrl);
      }
      if (c.avatarUrl) {
        if (String(c.avatarUrl).startsWith("blob:")) activeBlobUrls.add(c.avatarUrl);
        if (Number(c.serverUserId) > 0) {
          contactAvatarMap.set("uid:" + Number(c.serverUserId), c.avatarUrl);
        }
        const key = (c.displayName || "").trim().toLowerCase();
        if (key) contactAvatarMap.set(key, c.avatarUrl);
      }
    }
    for (const r of rooms || []) {
      if (!r) continue;
      if (r.avatarUrl && String(r.avatarUrl).startsWith("data:")) {
        r.avatarUrl = toAvatarBlobUrl(r.avatarUrl);
      }
      if (r.avatarUrl) {
        if (String(r.avatarUrl).startsWith("blob:")) activeBlobUrls.add(r.avatarUrl);
        const key = (r.name || "").trim().toLowerCase();
        if (key) roomAvatarMap.set(key, r.avatarUrl);
      }
    }

    for (const [fp, blobUrl] of avatarBlobCache.entries()) {
      if (prevBlobUrls.has(blobUrl) && !activeBlobUrls.has(blobUrl)) {
        try { URL.revokeObjectURL(blobUrl); } catch (_) {}
        avatarBlobCache.delete(fp);
      }
    }
  }

  function releaseDetachedImages(container) {
    if (!container) return;
    const imgs = container.querySelectorAll("img.img-preview, img.insp-media-thumb");
    for (const img of imgs) {
      img.onload = null;
      img.onerror = null;
      img.removeAttribute("src");
    }
  }

  const MD_FILE_CACHE_MAX = 40;
  function mdFileCacheSet(key, val) {
    if (state.mdCache.has(key)) state.mdCache.delete(key);
    state.mdCache.set(key, val);
    if (state.mdCache.size > MD_FILE_CACHE_MAX) {
      const oldest = state.mdCache.keys().next().value;
      if (oldest !== undefined) state.mdCache.delete(oldest);
    }
  }

  function getContactAvatar(name, serverUserId = 0) {
    const uid = Number(serverUserId || 0);
    if (uid > 0) {
      const uidKey = "uid:" + uid;
      const hitByUid = contactAvatarMap.get(uidKey);
      if (hitByUid) return hitByUid;
      const cByUid = state.contacts.find((u) => Number(u.serverUserId) === uid);
      if (cByUid && cByUid.avatarUrl) {
        const blob = toAvatarBlobUrl(cByUid.avatarUrl);
        contactAvatarMap.set(uidKey, blob);
        const lowName = (cByUid.displayName || "").trim().toLowerCase();
        if (lowName) contactAvatarMap.set(lowName, blob);
        return blob;
      }
    }
    if (!name) return "";
    const raw = String(name).trim();
    if (raw.startsWith("uid:")) {
      const hit = contactAvatarMap.get(raw);
      if (hit) return hit;
    }
    const low = raw.toLowerCase();
    const hit = contactAvatarMap.get(low);
    if (hit) return hit;
    const c = state.contacts.find((u) => (u.displayName || "").trim().toLowerCase() === low);
    if (c && c.avatarUrl) {
      const blob = toAvatarBlobUrl(c.avatarUrl);
      contactAvatarMap.set(low, blob);
      if (Number(c.serverUserId) > 0) contactAvatarMap.set("uid:" + Number(c.serverUserId), blob);
      return blob;
    }
    return "";
  }

  function getRoomAvatar(name) {
    if (!name) return "";
    const low = String(name).trim().toLowerCase();
    const hit = roomAvatarMap.get(low);
    if (hit) return hit;
    const r = (state.chatrooms || []).find((x) => (x.name || "").trim().toLowerCase() === low);
    if (r && r.avatarUrl) {
      const blob = toAvatarBlobUrl(r.avatarUrl);
      roomAvatarMap.set(low, blob);
      return blob;
    }
    return "";
  }

  function avatarInner(name, isRoom = false, explicitUrl = "", serverUserId = 0) {
    const rawUrl = explicitUrl || (isRoom ? getRoomAvatar(name) : getContactAvatar(name, serverUserId));
    const url = rawUrl ? toAvatarBlobUrl(rawUrl) : "";
    if (!url && isRoom) return ICONS.hash;
    if (url) {
      return `<img src="${esc(url)}" alt="" loading="lazy" decoding="async" data-fallback="${esc(initials(name))}" onerror="this.replaceWith(document.createTextNode(this.dataset.fallback||''))" />`;
    }
    return esc(initials(name));
  }

  function parseHHMMMinutes(str, fallbackMin) {
    const m = /^(\d{2}):(\d{2})$/.exec(String(str || "").trim());
    if (!m) return fallbackMin;
    const hh = Number(m[1]);
    const mm = Number(m[2]);
    if (hh < 0 || hh > 23 || mm < 0 || mm > 59) return fallbackMin;
    return hh * 60 + mm;
  }

  function isDndActive(cfg = state.config) {
    if (!cfg) return false;
    if (cfg.doNotDisturb) return true;
    const nowSec = Math.floor(Date.now() / 1000);
    if (Number(cfg.dndUntil || 0) > nowSec) return true;
    if (cfg.dndScheduleEnabled) {
      const startMin = parseHHMMMinutes(cfg.dndStart, 22 * 60);
      const endMin = parseHHMMMinutes(cfg.dndEnd, 8 * 60);
      if (startMin !== endMin) {
        const now = new Date();
        const nowMin = now.getHours() * 60 + now.getMinutes();
        if (startMin < endMin) {
          if (nowMin >= startMin && nowMin < endMin) return true;
        } else {
          if (nowMin >= startMin || nowMin < endMin) return true;
        }
      }
    }
    return false;
  }

  function pushPersistentNotif({ convoKey = "", sender = "Outpost Phoenix", text = "", urgent = false }) {
    if (isDndActive()) return;
    if (!urgent && state.config.desktopNotifications === false) return;

    const showFull = state.config.notificationPreview !== false;
    const isFocused = document.hasFocus() && !document.hidden;
    const title = showFull
      ? (urgent ? `⚡ BUZZ from ${sender}` : sender)
      : "Outpost Phoenix";
    const body = showFull
      ? (text || (urgent ? "Sent you an urgent Buzz!" : "New message"))
      : "";

    // Unified notification routing:
    // Always use the bottom sticky Windows desktop toast when unfocused OR viewing a different chat.
    // Suppress completely when focused on the exact same conversation (unless urgent Buzz).
    const normKey = String(convoKey || "").trim().toLowerCase();
    const activeKey = String(state.activeConvo || "").trim().toLowerCase();
    if (isFocused && !urgent && normKey && activeKey && normKey === activeKey) return;

    api()?.NotifyUser(title, body, urgent, convoKey || "");
  }

  const READ_SENT_IDS_MAX = 2000;
  function markReadSentId(id) {
    if (!id) return;
    if (state.readSentIds.has(id)) state.readSentIds.delete(id);
    state.readSentIds.add(id);
    while (state.readSentIds.size > READ_SENT_IDS_MAX) {
      const oldest = state.readSentIds.values().next().value;
      if (oldest === undefined) break;
      state.readSentIds.delete(oldest);
    }
  }

  function sendReadReceiptsForConvo(key) {
    if (!key || state.config.sendReadReceipts === false) return;
    const cur = getActiveConversationObj();
    if (!cur || cur.key !== key) return;
    const unreadIds = [];
    for (const m of state.messages) {
      if (messageConvoKey(m) !== key) continue;
      if (m.isOutgoing || !m.messageId) continue;
      if (state.readSentIds.has(m.messageId)) continue;
      if (m.isUnread || !m.seenDate) {
        unreadIds.push(m.messageId);
      }
    }
    if (!unreadIds.length) return;
    const batch = unreadIds.slice(-25);
    for (const id of batch) markReadSentId(id);
    api()?.MarkMessagesRead(cur.chatKey || "", cur.title, cur.isRoom, batch).catch(() => {});
  }

  function stripHtmlText(raw, isHtml = false) {
    if (!raw) return "";
    const s = String(raw);
    const fixTabs = (t) => t.replace(/\u0000/g, "").replace(/\t{11,}/g, "\t".repeat(10)).replace(/\t/g, "\t ");
    if (!isHtml && !/<[a-z][\s\S]*>/i.test(s)) return fixTabs(s.replace(/&lt;/g, "<").replace(/&gt;/g, ">")).trim();
    const withBreaks = s
      .replace(/<br\s*\/?>/gi, "\n")
      .replace(/<\/(p|div|li)>/gi, "\n");
    const doc = new DOMParser().parseFromString(withBreaks, "text/html");
    return fixTabs((doc.body.textContent || s).replace(/\n{3,}/g, "\n\n")).trim();
  }

  function parseMessageEnvelope(m) {
    const raw = (m && m.message) ? String(m.message).trim() : "";
    if (raw.startsWith("{") && raw.includes('"UsersMessages"')) {
      try {
        const parsed = JSON.parse(raw);
        if (parsed && Array.isArray(parsed.UsersMessages)) {
          const q = parsed.UsersMessages[0] || null;
          const unescapeEnv = (s) => String(s || "").replace(/&lt;/g, "<").replace(/&gt;/g, ">");
          const quote = q
            ? {
                from: q.Displayname || q.CreatedName || "Message",
                text: unescapeEnv(q.Message || "").replace(/<br\s*\/?>/gi, "\n").trim() || (q.IsFile === "1" ? "Attachment" : ""),
                date: q.Date || "",
              }
            : null;
          const body = stripHtmlText(unescapeEnv(parsed.Message || ""), Boolean(m.isHtml));
          return { body, quote };
        }
      } catch (_) {}
    }
    return { body: stripHtmlText(raw, Boolean(m && m.isHtml)), quote: null };
  }

  function cleanBody(m) {
    return parseMessageEnvelope(m).body;
  }

  function isDeletedMessage(m) {
    return Boolean(
      m &&
      m.isEdit &&
      !cleanBody(m) &&
      !m.isFile &&
      !m.filePath &&
      !m.isBuzz &&
      !m.isVoiceCall
    );
  }

  function linkifyEscaped(text) {
    return esc(text).replace(
      /\b(https?:\/\/[^\s<]+)/gi,
      '<a href="$1" data-ext-url="$1">$1</a>'
    );
  }

  function isMarkdownPath(p) {
    return /\.(md|markdown|mdown|mkd)$/i.test(String(p || ""));
  }

  const MD_CACHE_MAX = 2500;
  const mdHtmlCache = new Map();
  const INLINE_MD_HINT = /[`*_~[\]]/;
  const RE_MD_TABLE_SEP = /^\s*\|?\s*:?-{1,}:?\s*(\|\s*:?-{1,}:?\s*)+\|?\s*$/;
  const RE_MD_BLOCK_TOKEN = /^\u0000BLOCK(\d+)\u0000$/;
  const RE_MD_HR = /^(?:[-*_]\s*){3,}$/;
  const RE_MD_HEADING = /^(#{1,6})\s+(\S.*)$/;
  const RE_MD_HEADING_START = /^#{1,6}\s+/;
  const RE_MD_QUOTE = /^\s*>\s?/;
  const RE_MD_UL = /^\s*[-*+]\s+/;
  const RE_MD_OL = /^\s*\d+\.\s+/;
  const RE_MD_TASK = /^\[([ xX])\]\s+([\s\S]*)$/;
  const RE_MD_SINGLE_BLOCK = /^(?:#|>|\s*[-*+]|\s*\d+\.)/;
  const RE_MD_FENCE = /```(?:([a-zA-Z0-9_#+-]*)[ \t]*\n)?([\s\S]*?)```/g;

  function mdCacheGet(key) {
    const val = mdHtmlCache.get(key);
    if (val !== undefined) {
      mdHtmlCache.delete(key);
      mdHtmlCache.set(key, val);
    }
    return val;
  }

  function mdCacheSet(key, val) {
    if (mdHtmlCache.has(key)) mdHtmlCache.delete(key);
    mdHtmlCache.set(key, val);
    if (mdHtmlCache.size > MD_CACHE_MAX) {
      const oldest = mdHtmlCache.keys().next().value;
      if (oldest !== undefined) mdHtmlCache.delete(oldest);
    }
  }

  function isMdTableSep(ln) {
    return ln.includes("-") && ln.includes("|") && RE_MD_TABLE_SEP.test(ln);
  }

  function splitMdTableRow(ln) {
    let s = ln.trim();
    if (s.startsWith("|")) s = s.slice(1);
    if (s.endsWith("|") && !s.endsWith("\\|")) s = s.slice(0, -1);
    const cells = [];
    let cur = "";
    let inCode = false;
    for (let k = 0; k < s.length; k++) {
      const ch = s[k];
      if (ch === "\\" && k + 1 < s.length && s[k + 1] === "|") {
        cur += "|";
        k++;
        continue;
      }
      if (ch === "`") inCode = !inCode;
      if (ch === "|" && !inCode) {
        cells.push(cur.trim());
        cur = "";
        continue;
      }
      cur += ch;
    }
    cells.push(cur.trim());
    return cells;
  }

  function parseMdTableAligns(ln) {
    return splitMdTableRow(ln).map((c) => {
      const left = c.startsWith(":");
      const right = c.endsWith(":");
      if (left && right) return "center";
      if (right) return "right";
      if (left) return "left";
      return "";
    });
  }

  function isMdBlockBoundary(ln, trimmed, nextLn) {
    if (!trimmed) return true;
    const c0 = trimmed.charCodeAt(0);
    if (c0 === 0 && RE_MD_BLOCK_TOKEN.test(trimmed)) return true;
    if (c0 === 35 && RE_MD_HEADING.test(ln)) return true;
    if (c0 === 62 && RE_MD_QUOTE.test(ln)) return true;
    if ((c0 === 45 || c0 === 42 || c0 === 43) && (RE_MD_UL.test(ln) || RE_MD_HR.test(trimmed))) return true;
    if (c0 === 95 && RE_MD_HR.test(trimmed)) return true;
    if (c0 >= 48 && c0 <= 57 && RE_MD_OL.test(ln)) return true;
    if (nextLn !== undefined && ln.includes("|") && isMdTableSep(nextLn)) return true;
    return false;
  }

  let _mentionCacheKey = "";
  let _mentionCacheSet = null;

  function mentionNameSet() {
    const contacts = state.contacts || [];
    const rooms = state.chatrooms || [];
    const key = `${contacts.length}:${rooms.length}`;
    if (_mentionCacheSet && _mentionCacheKey === key) return _mentionCacheSet;
    const set = new Set();
    for (const c of contacts) {
      const n = (c.displayName || "").trim().toLowerCase();
      if (n) set.add(n);
    }
    for (const r of rooms) {
      for (const m of r.members || []) {
        const n = (m.displayName || "").trim().toLowerCase();
        if (n) set.add(n);
      }
    }
    _mentionCacheKey = key;
    _mentionCacheSet = set;
    return set;
  }

  function renderInlineMd(raw) {
    const str = String(raw || "");
    if (!str) return "";
    const hasLink = str.includes("http") || str.includes("file://");
    if (!hasLink && !INLINE_MD_HINT.test(str) && !str.includes("@")) return esc(str);

    const codeTokens = [];
    const mentionTokens = [];
    let s = str.includes("`")
      ? str.replace(/`([^`\n]+)`/g, (_, code) => {
          const idx = codeTokens.length;
          codeTokens.push(`<code class="md-inline-code">${esc(code)}</code>`);
          return `\u0000CODE${idx}\u0000`;
        })
      : str;
    s = esc(s);
    if (s.includes("@")) {
      const names = mentionNameSet();
      if (names.size) {
        s = s.replace(/(\B@&quot;([\s\S]*?)&quot;)|(\B@([^\s<]*\b))/gi, (m0, _q, quoted, _u, plain) => {
          let nm = quoted !== undefined ? quoted : (plain || "");
          nm = nm.replace(/&quot;/g, '"').replace(/&#39;/g, "'").replace(/&lt;/g, "<").replace(/&gt;/g, ">").replace(/&amp;/g, "&").trim();
          if (!nm || !names.has(nm.toLowerCase())) return m0;
          const idx = mentionTokens.length;
          mentionTokens.push(`<span class="mention-user" data-mention="${encodeURIComponent(nm)}">@${esc(nm)}</span>`);
          return `\u0000MEN${idx}\u0000`;
        });
      }
    }
    if (s.includes("http") || s.includes("file://")) {
      const linkTokens = [];
      // Render local file:// markdown links cleanly as inline code labels instead of spilling raw paths
      s = s.replace(/\[([^\]]+)\]\(file:\/\/[^)\s]+\)/gi, (_, label) => {
        const idx = linkTokens.length;
        linkTokens.push(`<code class="md-inline-code">${label}</code>`);
        return `\u0000LNK${idx}\u0000`;
      });
      // Protect Markdown links [label](https://...) before bare-URL auto-linking
      s = s.replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/gi, (_, label, url) => {
        const idx = linkTokens.length;
        linkTokens.push(`<a href="${url}" data-ext-url="${url}">${label}</a>`);
        return `\u0000LNK${idx}\u0000`;
      });
      s = s.replace(/(^|[\s(>])(https?:\/\/[^\s<)]+)/gi, '$1<a href="$2" data-ext-url="$2">$2</a>');
      for (let i = 0; i < linkTokens.length; i++) {
        s = s.replace(`\u0000LNK${i}\u0000`, linkTokens[i]);
      }
    }
    if (s.includes("*")) {
      s = s.replace(/\*\*\*([^*\n]+)\*\*\*/g, "<strong><em>$1</em></strong>");
      s = s.replace(/\*\*([^*\n]+)\*\*/g, "<strong>$1</strong>");
      s = s.replace(/(^|[^*])\*([^*\n]+)\*(?!\*)/g, "$1<em>$2</em>");
    }
    if (s.includes("__")) {
      s = s.replace(/__([^_\n]+)__/g, "<strong>$1</strong>");
    }
    if (s.includes("~~")) {
      s = s.replace(/~~([^~\n]+)~~/g, "<del>$1</del>");
    }
    if (codeTokens.length) {
      s = s.replace(/\u0000CODE(\d+)\u0000/g, (_, i) => codeTokens[Number(i)] || "");
    }
    if (mentionTokens.length) {
      s = s.replace(/\u0000MEN(\d+)\u0000/g, (_, i) => mentionTokens[Number(i)] || "");
    }
    return s;
  }

  function renderMarkdown(raw) {
    const rawStr = String(raw || "");
    if (!rawStr.trim()) return "";
    const cached = mdCacheGet(rawStr);
    if (cached !== undefined) return cached;

    const text = rawStr.includes("\r") ? rawStr.replace(/\r\n/g, "\n") : rawStr;

    // Fast path for plain single-line messages with no block markdown markers
    if (!text.includes("\n") && !text.includes("```") && !RE_MD_SINGLE_BLOCK.test(text)) {
      const quick = `<p>${renderInlineMd(text)}</p>`;
      mdCacheSet(rawStr, quick);
      return quick;
    }

    // Extract fenced code blocks first (no giant data attribute — copy reads <code> textContent)
    const blocks = [];
    const placeholderText = text.includes("```")
      ? text.replace(RE_MD_FENCE, (_, lang, code) => {
          const idx = blocks.length;
          const cleanCode = code.replace(/\n$/, "");
          const langLabel = lang ? esc(lang) : "code";
          const codeHtml = window.OutpostHighlight
            ? window.OutpostHighlight.highlight(cleanCode, lang)
            : esc(cleanCode);
          const langClass = lang ? ` language-${esc(lang.toLowerCase().replace(/[^a-z0-9_-]/g, ""))}` : "";
          blocks.push(
            `<div class="md-code-block"><div class="md-code-head"><span>${langLabel}</span><button type="button" class="md-code-copy" data-copy-code="1">Copy</button></div><pre><code class="hljs${langClass}">${codeHtml}</code></pre></div>`
          );
          return `\n\u0000BLOCK${idx}\u0000\n`;
        })
      : text;

    const lines = placeholderText.split("\n");
    const out = [];
    let i = 0;

    while (i < lines.length) {
      const line = lines[i];
      const trimmed = line.trim();

      if (!trimmed) {
        i++;
        continue;
      }

      const c0 = trimmed.charCodeAt(0);
      if (c0 === 0) {
        const blkMatch = trimmed.match(RE_MD_BLOCK_TOKEN);
        if (blkMatch) {
          out.push(blocks[Number(blkMatch[1])] || "");
          i++;
          continue;
        }
      }

      // Horizontal rule
      if ((c0 === 45 || c0 === 42 || c0 === 95) && RE_MD_HR.test(trimmed)) {
        out.push("<hr />");
        i++;
        continue;
      }

      // Headings
      if (c0 === 35) {
        const hMatch = line.match(RE_MD_HEADING);
        if (hMatch) {
          const lvl = hMatch[1].length;
          out.push(`<h${lvl}>${renderInlineMd(hMatch[2].trim())}</h${lvl}>`);
          i++;
          continue;
        }
      }

      // GFM Table
      if (line.includes("|") && i + 1 < lines.length && isMdTableSep(lines[i + 1])) {
        const headers = splitMdTableRow(line);
        const aligns = parseMdTableAligns(lines[i + 1]);
        i += 2;
        const rows = [];
        while (i < lines.length && lines[i].trim() && lines[i].includes("|")) {
          rows.push(splitMdTableRow(lines[i]));
          i++;
        }
        const alignAttr = (ci) => (aligns[ci] ? ` style="text-align:${aligns[ci]}"` : "");
        const th = headers.map((h, ci) => `<th${alignAttr(ci)}>${renderInlineMd(h)}</th>`).join("");
        const tb = rows
          .map((r) => `<tr>${headers.map((_, ci) => `<td${alignAttr(ci)}>${renderInlineMd(r[ci] || "")}</td>`).join("")}</tr>`)
          .join("");
        out.push(`<div class="md-table-wrap"><table><thead><tr>${th}</tr></thead><tbody>${tb}</tbody></table></div>`);
        continue;
      }

      // Blockquote
      if (c0 === 62 && RE_MD_QUOTE.test(line)) {
        const qLines = [];
        while (i < lines.length && RE_MD_QUOTE.test(lines[i])) {
          qLines.push(lines[i].replace(RE_MD_QUOTE, ""));
          i++;
        }
        out.push(`<blockquote>${qLines.map((ql) => renderInlineMd(ql)).join("<br />")}</blockquote>`);
        continue;
      }

      // Unordered / task list
      if ((c0 === 45 || c0 === 42 || c0 === 43) && RE_MD_UL.test(line)) {
        const items = [];
        while (i < lines.length && RE_MD_UL.test(lines[i])) {
          const itemText = lines[i].replace(RE_MD_UL, "");
          const task = itemText.charCodeAt(0) === 91 ? itemText.match(RE_MD_TASK) : null;
          if (task) {
            const done = task[1].toLowerCase() === "x";
            items.push(`<li class="md-task"><span class="md-check">${done ? "☑" : "☐"}</span><span>${renderInlineMd(task[2])}</span></li>`);
          } else {
            items.push(`<li>${renderInlineMd(itemText)}</li>`);
          }
          i++;
        }
        out.push(`<ul>${items.join("")}</ul>`);
        continue;
      }

      // Ordered list
      if (c0 >= 48 && c0 <= 57 && RE_MD_OL.test(line)) {
        const items = [];
        while (i < lines.length && RE_MD_OL.test(lines[i])) {
          items.push(`<li>${renderInlineMd(lines[i].replace(RE_MD_OL, ""))}</li>`);
          i++;
        }
        out.push(`<ol>${items.join("")}</ol>`);
        continue;
      }

      // Paragraph (accumulate consecutive plain lines)
      const startIdx = i;
      const pLines = [];
      while (i < lines.length) {
        const ln = lines[i];
        const tr = ln.trim();
        if (i > startIdx && isMdBlockBoundary(ln, tr, i + 1 < lines.length ? lines[i + 1] : undefined)) break;
        pLines.push(renderInlineMd(ln));
        i++;
      }
      if (pLines.length) {
        out.push(`<p>${pLines.join("<br />")}</p>`);
      } else if (i === startIdx) {
        // Defensive forward-progress fallback so no malformed line can ever stall the parser.
        out.push(`<p>${renderInlineMd(line)}</p>`);
        i++;
      }
    }

    const result = out.join("");
    mdCacheSet(rawStr, result);
    return result;
  }

  function mdPreviewSlice(raw, limit = 1600) {
    const s = String(raw || "");
    if (s.length <= limit) return s;
    const cut = s.lastIndexOf("\n", limit);
    return s.slice(0, cut > limit * 0.5 ? cut : limit) + "\n\n*…*";
  }

  function resizeComposerInput(el) {
    if (!el) return;
    const maxH = 120;
    const val = el.value || "";
    if (!val) {
      if (el.style.height !== "auto") el.style.height = "auto";
      return;
    }
    // Avoid collapsing to "auto" (which shakes the timeline) when already capped on large pasted text
    if (val.length > 350 && el.offsetHeight >= maxH) {
      if (el.style.height !== maxH + "px") el.style.height = maxH + "px";
      return;
    }
    const prevH = el.style.height;
    el.style.height = "auto";
    const nextH = Math.min(el.scrollHeight, maxH) + "px";
    if (nextH !== prevH) {
      el.style.height = nextH;
    } else {
      el.style.height = prevH;
    }
  }

  function openMdPreviewModal(path, name, rawText) {
    state.mdModalPath = path || "";
    state.mdModalRaw = rawText || "";
    $("mdPreviewTitle").textContent = name || "Markdown Document";
    $("mdPreviewMeta").textContent = path || "Formatted Markdown";
    $("mdPreviewBody").innerHTML = renderMarkdown(rawText || "");
    $("mdOpenFileBtn").classList.toggle("hidden", !path);
    $("mdPreviewBackdrop").classList.remove("hidden");
  }

  function renderAttachQueue() {
    const list = state.pendingAttaches || [];
    const strip = $("attachStrip");
    if (!list.length) {
      strip.classList.add("hidden");
      $("attachQueue").innerHTML = "";
      $("sendAsMdBtn").classList.add("hidden");
      return;
    }
    $("attachQueue").innerHTML = list
      .map(
        (att, idx) => `
          <div class="attach-chip${att.uploading ? " is-uploading" : ""}" data-att-idx="${idx}">
            <div class="attach-chip-thumb">
              ${att.thumbUrl ? `<img src="${esc(att.thumbUrl)}" alt="" />` : ICONS.file}
              ${
                !att.uploading && isImagePath(att.path || att.name)
                  ? `<button type="button" class="attach-chip-edit" data-att-edit="${idx}" title="Edit image"><svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg></button>`
                  : ""
              }
            </div>
            <div class="attach-chip-info">
              <span class="attach-chip-name" title="${esc(att.name)}">${esc(att.name)}</span>
              <span class="attach-chip-sub">${esc(att.uploading ? "Uploading…" : (att.sub || "Ready"))}</span>
              ${att.uploading ? `<div class="attach-chip-progress" role="progressbar" aria-label="Uploading ${esc(att.name)}"><div class="attach-chip-progress-bar"></div></div>` : ""}
            </div>
            ${att.uploading ? "" : `<button type="button" class="attach-chip-rm" data-att-rm="${idx}" title="Remove">✕</button>`}
          </div>`
      )
      .join("");
    const singleMd =
      list.length === 1 &&
      (isMarkdownPath(list[0].name || list[0].path) || /\.txt$/i.test(list[0].name || list[0].path || ""));
    $("sendAsMdBtn").classList.toggle("hidden", !singleMd);
    strip.classList.remove("hidden");
  }

  const IMAGE_CACHE_MAX = 80;

  function dataUrlToBlobUrl(dataUrl) {
    if (!dataUrl || !String(dataUrl).startsWith("data:")) return dataUrl || "";
    try {
      const comma = dataUrl.indexOf(",");
      if (comma < 0) return dataUrl;
      const meta = dataUrl.slice(5, comma);
      const mime = meta.split(";")[0] || "application/octet-stream";
      if (!meta.includes(";base64")) return dataUrl;
      const bin = atob(dataUrl.slice(comma + 1));
      const len = bin.length;
      const bytes = new Uint8Array(len);
      for (let i = 0; i < len; i++) bytes[i] = bin.charCodeAt(i);
      return URL.createObjectURL(new Blob([bytes], { type: mime }));
    } catch (_) {
      return dataUrl;
    }
  }

  function setImageCache(key, url) {
    if (!key) return "";
    const stored = url ? dataUrlToBlobUrl(url) : "";
    if (state.imageCache.has(key)) {
      const prev = state.imageCache.get(key);
      if (prev && prev !== stored && String(prev).startsWith("blob:")) {
        try { URL.revokeObjectURL(prev); } catch (_) {}
      }
      state.imageCache.delete(key);
    }
    state.imageCache.set(key, stored);
    if (state.imageCache.size > IMAGE_CACHE_MAX) {
      const activeWp = ((state.draftConfig || state.config)?.chatWallpaper || "").trim();
      for (const [k, v] of state.imageCache) {
        if (state.imageCache.size <= IMAGE_CACHE_MAX) break;
        if (k === activeWp) continue;
        state.imageCache.delete(k);
        if (v && String(v).startsWith("blob:")) {
          try { URL.revokeObjectURL(v); } catch (_) {}
        }
      }
    }
    return stored;
  }

  function revokeAttachmentThumb(att) {
    if (att && att._revokeThumb && att.thumbUrl && String(att.thumbUrl).startsWith("blob:")) {
      try { URL.revokeObjectURL(att.thumbUrl); } catch (_) {}
      att._revokeThumb = false;
    }
  }

  function addPendingAttachment(att) {
    if (!att || (!att.path && !att._tempId)) return;
    if (att.path && state.pendingAttaches.some((x) => x.path === att.path)) return;
    state.pendingAttaches.push(att);
    renderAttachQueue();
  }

  function clearPendingAttachments() {
    for (const att of state.pendingAttaches || []) revokeAttachmentThumb(att);
    state.pendingAttaches = [];
    renderAttachQueue();
  }

  function blobToBase64(blob) {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => {
        const out = String(reader.result || "");
        resolve(out.slice(out.indexOf(",") + 1));
      };
      reader.onerror = () => reject(reader.error || new Error("could not read image data"));
      reader.readAsDataURL(blob);
    });
  }

  function editedFileName(name, type) {
    const base = String(name || "image").replace(/\.[^.]+$/, "");
    const ext = type === "image/jpeg" ? "jpg" : type === "image/webp" ? "webp" : "png";
    return `${base}-edited.${ext}`;
  }

  async function editAttachment(idx) {
    const att = state.pendingAttaches[idx];
    if (!att) return;
    if (att.savePromise) {
      try { await att.savePromise; } catch (_) {}
    }
    if (!att.path) return;
    const editor = window.OutpostImageEditor;
    if (!editor) {
      showToast("Image editor failed to load", "error");
      return;
    }
    let dataUrl = att.thumbUrl && (String(att.thumbUrl).startsWith("data:") || String(att.thumbUrl).startsWith("blob:")) ? att.thumbUrl : "";
    if (!dataUrl) {
      try {
        dataUrl = setImageCache(att.path, await api().GetImageDataURL(att.path));
      } catch (err) {
        showToast("Could not open that image", "error");
        return;
      }
    }
    let blob = null;
    try {
      blob = await editor.open({ dataUrl, name: att.name });
    } catch (err) {
      showToast("Could not open the editor: " + String(err).replace(/^Error:\s*/i, ""), "error");
      return;
    }
    if (!blob) return;
    try {
      const b64 = await blobToBase64(blob);
      const name = editedFileName(att.name, blob.type);
      const path = await api().SavePastedFile(name, b64);
      const curIdx = state.pendingAttaches.indexOf(att);
      if (curIdx === -1) return;
      revokeAttachmentThumb(att);
      const thumbUrl = URL.createObjectURL(blob);
      state.pendingAttaches[curIdx] = {
        ...att,
        path,
        name,
        thumbUrl,
        _revokeThumb: true,
        sub: `${Math.max(1, Math.round(blob.size / 1024))} KB`,
      };
      renderAttachQueue();
      showToast(`Edited ${name}`, "success", 1600);
    } catch (err) {
      showToast("Could not save the edit: " + String(err).replace(/^Error:\s*/i, ""), "error");
    }
  }

  function formatLocalTimestamp(date = new Date()) {
    const d = date instanceof Date ? date : new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")} ${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}:${String(d.getSeconds()).padStart(2, "0")}`;
  }

  function formatReactionTime(ts) {
    const s = String(ts || "").trim();
    if (!s) return "";
    const m = s.match(/^(\d{4}-\d{2}-\d{2})[T ](\d{1,2}:\d{2})(?::\d{2})?/);
    if (!m) return formatClock(s);
    const day = formatDayLabel(m[1]);
    const clk = formatClock(m[2]);
    if (!day || day === "Today") return clk;
    return `${day} · ${clk}`;
  }

  function parseReactions(raw) {
    if (!raw) return [];
    const groups = new Map();
    const selfLower = (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();
    const entries = String(raw).split(";").map((s) => s.trim()).filter(Boolean);
    for (const entry of entries) {
      const parts = entry.split("||");
      if (parts.length >= 2) {
        const user = (parts[0] || "").trim();
        const emoji = (parts[1] || "").trim();
        const ts = (parts[2] || "").trim();
        if (!emoji) continue;
        if (!groups.has(emoji)) {
          groups.set(emoji, { emoji, count: 0, users: [], entries: [], mine: false, _seen: new Map() });
        }
        const g = groups.get(emoji);
        const isMe = Boolean(selfLower && user.toLowerCase() === selfLower);
        const key = user.toLowerCase();
        const item = { user, ts, mine: isMe };
        if (key && g._seen.has(key)) {
          const prevIdx = g._seen.get(key);
          g.entries[prevIdx] = item;
          g.users[prevIdx] = ts ? `${user} (${ts})` : user;
        } else {
          if (key) g._seen.set(key, g.entries.length);
          g.entries.push(item);
          g.users.push(ts ? `${user} (${ts})` : user);
          g.count++;
        }
        if (isMe) g.mine = true;
      }
    }
    return Array.from(groups.values()).map(({ _seen, ...g }) => g);
  }

  function normalizeDateStr(d) {
    const s = String(d || "").trim();
    const match = s.match(/(\d{4})-(\d{2})-(\d{2})/);
    if (match) return `${match[1]}-${match[2]}-${match[3]}`;
    return s.split(" ")[0] || "";
  }

  function formatDayLabel(dateStr) {
    const iso = normalizeDateStr(dateStr);
    if (!iso) return "";
    const parts = iso.split("-").map(Number);
    if (parts.length !== 3 || parts.some(Number.isNaN)) return iso;
    const d = new Date(parts[0], parts[1] - 1, parts[2]);
    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
    const diffDays = Math.round((today - d) / 86400000);
    if (diffDays === 0) return "Today";
    if (diffDays === 1) return "Yesterday";
    if (diffDays > 1 && diffDays < 7) {
      return d.toLocaleDateString(undefined, { weekday: "long" });
    }
    return d.toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: d.getFullYear() === now.getFullYear() ? undefined : "numeric",
    });
  }

  function formatClock(timeStr) {
    const s = String(timeStr || "").trim();
    const m = s.match(/^(\d{1,2}):(\d{2})(?::\d{2})?\s*(AM|PM)?$/i);
    if (!m) return s;
    let h = parseInt(m[1], 10);
    const min = m[2];
    if (state.config.use24Hour) {
      if (m[3]) {
        const up = m[3].toUpperCase();
        if (up === "PM" && h < 12) h += 12;
        if (up === "AM" && h === 12) h = 0;
      }
      return `${String(h).padStart(2, "0")}:${min}`;
    }
    if (m[3]) return `${h}:${min} ${m[3].toUpperCase()}`;
    const ampm = h >= 12 ? "PM" : "AM";
    h = h % 12 || 12;
    return `${h}:${min} ${ampm}`;
  }

  function formatShortStamp(dateStr, timeStr) {
    const day = formatDayLabel(dateStr);
    if (day === "Today") return formatClock(timeStr);
    return day || formatClock(timeStr);
  }

  function parseMinutes(timeStr) {
    const m = String(timeStr || "").trim().match(/^(\d{1,2}):(\d{2})(?::\d{2})?\s*(AM|PM)?/i);
    if (!m) return null;
    let h = parseInt(m[1], 10);
    const min = parseInt(m[2], 10);
    const ap = (m[3] || "").toUpperCase();
    if (ap === "PM" && h < 12) h += 12;
    if (ap === "AM" && h === 12) h = 0;
    return h * 60 + min;
  }

  function isImagePath(p) {
    return /\.(png|jpe?g|jfif|gif|webp|bmp|avif|ico|svg)$/i.test(String(p || ""));
  }

  function isVideoPath(p) {
    return /\.(mp4|webm|mov)$/i.test(String(p || ""));
  }

  function isAudioPath(p) {
    return /\.(mp3|wav|ogg|m4a|flac|opus|aac)$/i.test(String(p || ""));
  }

  function normalizeStatusLabel(s) {
    const raw = String(s || "").trim();
    const v = raw.toLowerCase();
    if (!v) return "";
    if (v === "f" || v === "false" || v === "0" || v === "offline" || v === "unavailable") return "Offline";
    if (v === "t" || v === "true" || v === "1" || v === "available" || v === "online" || v === "chat" || v === "none") return "Online";
    if (v === "xa" || v === "idle") return "Idle";
    if (v === "away" || v.includes("step")) return "Away";
    if (v === "lunch") return "Lunch";
    if (v === "meet" || v.includes("meeting")) return "Meeting";
    if (v === "dnd" || v === "busy" || v.includes("disturb")) return "Busy";
    if (v === "mobile") return "Mobile";
    if (v === "invisible") return "Invisible";
    return raw;
  }

  function statusClass(s) {
    const v = normalizeStatusLabel(s).toLowerCase();
    if (v === "online" || v === "mobile") return "online";
    if (v === "away" || v === "idle" || v === "lunch") return "away";
    if (v === "busy" || v === "meeting") return "dnd";
    return "";
  }

  function dmConvoKeyForContact(c) {
    if (c && Number(c.serverUserId) > 0) {
      return "dm:uid:" + Number(c.serverUserId);
    }
    return "dm:" + String(c?.displayName || "").trim().toLowerCase();
  }

  function findContactForDmKey(key) {
    if (!key || !String(key).startsWith("dm:")) return null;
    const contacts = state.contacts || [];
    if (key.startsWith("dm:uid:")) {
      const uid = Number(key.slice(7));
      if (uid > 0) {
        const byUid = contacts.find((c) => Number(c.serverUserId) === uid);
        if (byUid) return byUid;
      }
    }
    const rawName = key.slice(3).trim().toLowerCase();
    if (!rawName) return null;
    return contacts.find((c) => (c.displayName || "").trim().toLowerCase() === rawName) || null;
  }

  function messageConvoKey(m) {
    if (m.convoKey && (m.convoKey.startsWith("room:") || m.convoKey.startsWith("dm:uid:"))) {
      return m.convoKey;
    }
    if (m.room || m.isChatroom || m.isGroupchat) {
      return "room:" + (m.groupChatKey || m.room || "group");
    }
    if (Number(m.userId) > 0) {
      return "dm:uid:" + Number(m.userId);
    }
    if (m.convoKey) return m.convoKey;
    const peer = m.peerName || (m.isOutgoing ? m.to : m.from) || "unknown";
    return "dm:" + peer.trim().toLowerCase();
  }

  function messageConvoTitle(m) {
    if (m.room) return m.room;
    if (m.isChatroom || m.isGroupchat) return m.groupChatKey || "Group Chat";
    return m.peerName || (m.isOutgoing ? m.to : m.from) || "Unknown";
  }

  function showToast(text, kind = "", durationMs = 2800) {
    const el = $("toast");
    if (!el) return;
    clearTimeout(state.toastTimer);
    el.textContent = text;
    el.className = `toast ${kind}`.trim();
    if (durationMs > 0) {
      state.toastTimer = setTimeout(() => el.classList.add("hidden"), durationMs);
    }
  }

  let sharedAudioCtx = null;
  function getAudioCtx() {
    if (!sharedAudioCtx) {
      sharedAudioCtx = new (window.AudioContext || window.webkitAudioContext)();
    }
    if (sharedAudioCtx.state === "suspended") {
      sharedAudioCtx.resume().catch(() => {});
    }
    return sharedAudioCtx;
  }

  function playMessageSound(force = false) {
    if (!force && (isDndActive() || !state.config.soundEnabled)) return;
    const cfg = state.draftConfig || state.config;
    const preset = cfg.soundPreset || "chime";
    const vol = Math.max(0.1, Math.min(1, Number(cfg.soundVolume || 75) / 100));
    try {
      const ctx = getAudioCtx();
      const now = ctx.currentTime;
      const playTone = (type, freq, start, dur, peak, endFreq = null) => {
        const osc = ctx.createOscillator();
        const gain = ctx.createGain();
        osc.type = type;
        osc.frequency.setValueAtTime(freq, start);
        if (endFreq != null) osc.frequency.exponentialRampToValueAtTime(endFreq, start + dur);
        gain.gain.setValueAtTime(0.0001, start);
        gain.gain.linearRampToValueAtTime(peak * vol, start + 0.01);
        gain.gain.exponentialRampToValueAtTime(0.0008, start + dur);
        osc.connect(gain).connect(ctx.destination);
        osc.start(start);
        osc.stop(start + dur + 0.02);
      };
      if (preset === "pop") {
        playTone("sine", 540, now, 0.09, 0.28);
        playTone("sine", 820, now + 0.045, 0.12, 0.22);
      } else if (preset === "marimba") {
        // Warm woody mallet double-tap (G5 -> D6)
        playTone("triangle", 783.99, now, 0.14, 0.30);
        playTone("sine", 1567.98, now, 0.07, 0.10);
        playTone("triangle", 1174.66, now + 0.09, 0.19, 0.28);
        playTone("sine", 2349.32, now + 0.09, 0.08, 0.09);
      } else if (preset === "woodtap") {
        // Quiet tactile double wood-block tap (Slack Knock Brush vibe)
        [
          [0.00, 620, 440, 0.055, 0.28],
          [0.075, 790, 560, 0.065, 0.24],
        ].forEach(([st, f1, f2, d, pk]) => {
          playTone("triangle", f1, now + st, d, pk, f2);
          playTone("sine", f1 * 2.1, now + st, d * 0.45, pk * 0.32, f2 * 1.8);
        });
      } else if (preset === "bloop") {
        // Round, friendly two-note upward synth pluck (F5 -> C6)
        const lp = ctx.createBiquadFilter();
        lp.type = "lowpass";
        lp.frequency.setValueAtTime(1600, now);
        lp.connect(ctx.destination);
        [
          [0.00, 698.46, 0.11, 0.26],
          [0.075, 1046.5, 0.17, 0.28],
        ].forEach(([st, f, d, pk]) => {
          const osc = ctx.createOscillator();
          const g = ctx.createGain();
          osc.type = "sine";
          osc.frequency.setValueAtTime(f * 0.94, now + st);
          osc.frequency.exponentialRampToValueAtTime(f, now + st + 0.025);
          g.gain.setValueAtTime(0.0001, now + st);
          g.gain.linearRampToValueAtTime(pk * vol, now + st + 0.01);
          g.gain.exponentialRampToValueAtTime(0.0008, now + st + d);
          osc.connect(g).connect(lp);
          osc.start(now + st);
          osc.stop(now + st + d + 0.02);
        });
      } else if (preset === "chord") {
        // Soft electric-piano major-7th pluck (C5 + G5 + B5)
        [
          [0.00, 523.25, 0.30, 0.16],
          [0.02, 783.99, 0.28, 0.14],
          [0.04, 987.77, 0.26, 0.12],
        ].forEach(([st, f, d, pk]) => {
          playTone("sine", f, now + st, d, pk);
          playTone("triangle", f * 2, now + st, d * 0.35, pk * 0.22);
        });
      } else {
        // Crisp two-tone desktop messenger chime (C6 -> G6)
        playTone("triangle", 1046.5, now, 0.16, 0.24);
        playTone("triangle", 1567.98, now + 0.085, 0.24, 0.26);
      }
    } catch (_) {}
  }

  function normalizeSoundPreset(raw) {
    const k = String(raw || "chime").toLowerCase();
    return ["chime", "pop", "marimba", "woodtap", "bloop", "chord"].includes(k) ? k : "chime";
  }

  function normalizeBuzzSound(raw) {
    const k = String(raw || "thunder").toLowerCase();
    if (k === "classic") return "bees";
    if (k === "sonar") return "firestorm";
    if (k === "doorbell" || k === "knock") return "quake";
    if (k === "retro") return "glitch";
    return ["thunder", "bees", "klaxon", "firestorm", "quake", "glitch"].includes(k) ? k : "thunder";
  }

  function normalizeBuzzAnim(raw) {
    const k = String(raw || "thunder").toLowerCase();
    if (k === "classic" || k === "shake") return "bees";
    if (k === "pulse" || k === "sonar") return "firestorm";
    if (k === "doorbell" || k === "knock") return "quake";
    if (k === "retro") return "glitch";
    return ["thunder", "bees", "klaxon", "firestorm", "quake", "glitch", "none"].includes(k) ? k : "thunder";
  }

  function playBuzzSound(force = false) {
    if (!force && (isDndActive() || !state.config.soundEnabled)) return;
    const cfg = state.draftConfig || state.config;
    const preset = normalizeBuzzSound(cfg.buzzSound);
    const vol = Math.max(0.1, Math.min(1, Number(cfg.soundVolume || 75) / 100));
    try {
      const ctx = getAudioCtx();
      const now = ctx.currentTime;
      const playTone = (type, freq, start, dur, peak, endFreq = null) => {
        const osc = ctx.createOscillator();
        const gain = ctx.createGain();
        osc.type = type;
        osc.frequency.setValueAtTime(freq, start);
        if (endFreq != null) osc.frequency.exponentialRampToValueAtTime(endFreq, start + dur);
        gain.gain.setValueAtTime(0.0008, start);
        gain.gain.linearRampToValueAtTime(peak * vol, start + 0.012);
        gain.gain.exponentialRampToValueAtTime(0.0008, start + dur);
        osc.connect(gain).connect(ctx.destination);
        osc.start(start);
        osc.stop(start + dur + 0.02);
      };

      if (preset === "thunder") {
        // Sharp multi-strike crackling lightning + long rolling multi-wave thunder (~4.0s)
        const dur = 4.0;
        const sr = ctx.sampleRate;
        const len = Math.floor(sr * dur);

        // 1. Sharp crackling lightning strikes (multiple crisp bursts + micro-crackles)
        const crackBuf = ctx.createBuffer(1, len, sr);
        const crackData = crackBuf.getChannelData(0);
        const strikes = [
          [0.00, 1.00, 42],
          [0.06, 0.85, 55],
          [0.14, 0.95, 34],
          [0.29, 0.72, 48],
          [0.48, 0.90, 30],
          [0.74, 0.65, 40],
          [1.12, 0.50, 28],
        ];
        for (let i = 0; i < len; i++) {
          const t = i / sr;
          let env = 0;
          for (const [st, amp, decay] of strikes) {
            if (t >= st && t < st + 0.25) {
              env += amp * Math.exp(-(t - st) * decay);
            }
          }
          // Add sporadic sharp electric crackle sparks during the first 1.6s
          if (t < 1.6 && Math.random() < 0.006) {
            env += 0.65 * (1 - t / 1.6);
          }
          const w = Math.random() * 2 - 1;
          crackData[i] = Math.max(-1, Math.min(1, w * env));
        }
        const crackSrc = ctx.createBufferSource();
        crackSrc.buffer = crackBuf;
        const crackHP = ctx.createBiquadFilter();
        crackHP.type = "highpass";
        crackHP.frequency.setValueAtTime(650, now);
        const crackPeak = ctx.createBiquadFilter();
        crackPeak.type = "peaking";
        crackPeak.frequency.setValueAtTime(2400, now);
        crackPeak.Q.setValueAtTime(1.1, now);
        crackPeak.gain.setValueAtTime(9, now);
        const shaper = ctx.createWaveShaper();
        const curve = new Float32Array(256);
        for (let k = 0; k < 256; k++) {
          const x = (k * 2) / 256 - 1;
          curve[k] = Math.tanh(x * 3.2);
        }
        shaper.curve = curve;
        const crackGain = ctx.createGain();
        crackGain.gain.setValueAtTime(0.82 * vol, now);
        crackGain.gain.exponentialRampToValueAtTime(0.001, now + 2.0);
        crackSrc.connect(crackHP).connect(crackPeak).connect(shaper).connect(crackGain).connect(ctx.destination);
        crackSrc.start(now);

        // 2. Deep rolling multi-wave thunder rumble (brown noise with undulating echoes out to 4.0s)
        const rumbleBuf = ctx.createBuffer(1, len, sr);
        const rumbleData = rumbleBuf.getChannelData(0);
        let brown = 0;
        for (let i = 0; i < len; i++) {
          const t = i / sr;
          brown = (brown + 0.032 * (Math.random() * 2 - 1)) / 1.032;
          const wave1 = Math.exp(-Math.pow((t - 0.28) / 0.45, 2)) * 1.0;
          const wave2 = Math.exp(-Math.pow((t - 0.95) / 0.55, 2)) * 0.85;
          const wave3 = Math.exp(-Math.pow((t - 1.85) / 0.65, 2)) * 0.65;
          const wave4 = Math.exp(-Math.pow((t - 2.85) / 0.75, 2)) * 0.40;
          const tail = t < 0.05 ? t / 0.05 : Math.exp(-(t - 0.05) * 0.72);
          const swell = (wave1 + wave2 + wave3 + wave4) * 0.7 + tail * 0.45;
          rumbleData[i] = Math.max(-1, Math.min(1, brown * 4.8 * swell));
        }
        const rumbleSrc = ctx.createBufferSource();
        rumbleSrc.buffer = rumbleBuf;
        const rumbleLP = ctx.createBiquadFilter();
        rumbleLP.type = "lowpass";
        rumbleLP.frequency.setValueAtTime(420, now);
        rumbleLP.frequency.exponentialRampToValueAtTime(160, now + 0.9);
        rumbleLP.frequency.exponentialRampToValueAtTime(85, now + 3.8);
        const rumbleGain = ctx.createGain();
        rumbleGain.gain.setValueAtTime(0.95 * vol, now);
        rumbleGain.gain.exponentialRampToValueAtTime(0.001, now + dur);
        rumbleSrc.connect(rumbleLP).connect(rumbleGain).connect(ctx.destination);
        rumbleSrc.start(now);

        // 3. Sub-bass chest-thump impacts synced to primary strikes
        playTone("sine", 86, now + 0.02, 1.4, 0.55, 26);
        playTone("triangle", 68, now + 0.48, 1.7, 0.42, 22);
        playTone("sine", 52, now + 1.12, 1.9, 0.28, 20);
      } else if (preset === "klaxon") {
        // 3 urgent dual-harmonic Red Alert blasts with rising pitch bite + sub throb
        [0, 0.52, 1.04].forEach((offset) => {
          playTone("sawtooth", 390, now + offset, 0.40, 0.34, 660);
          playTone("square", 195, now + offset, 0.40, 0.22, 330);
          playTone("sawtooth", 780, now + offset, 0.36, 0.14, 1320);
          playTone("sine", 92, now + offset, 0.42, 0.28, 72);
        });
      } else if (preset === "firestorm") {
        // Roaring flame whoosh + bright crackling ember sparks (~2.4s)
        const dur = 2.4;
        const sr = ctx.sampleRate;
        const len = Math.floor(sr * dur);
        const roarBuf = ctx.createBuffer(1, len, sr);
        const roarData = roarBuf.getChannelData(0);
        let pink = 0;
        for (let i = 0; i < len; i++) {
          const t = i / sr;
          pink = 0.92 * pink + (Math.random() * 2 - 1) * 0.25;
          const swell = t < 0.22 ? t / 0.22 : Math.exp(-(t - 0.22) * 1.15);
          const surge = 1 + 0.35 * Math.sin(t * 7.5);
          roarData[i] = Math.max(-1, Math.min(1, pink * 3.4 * swell * surge));
        }
        const roarSrc = ctx.createBufferSource();
        roarSrc.buffer = roarBuf;
        const bp = ctx.createBiquadFilter();
        bp.type = "bandpass";
        bp.frequency.setValueAtTime(280, now);
        bp.frequency.exponentialRampToValueAtTime(920, now + 0.30);
        bp.frequency.exponentialRampToValueAtTime(320, now + dur);
        bp.Q.setValueAtTime(0.85, now);
        const rg = ctx.createGain();
        rg.gain.setValueAtTime(0.85 * vol, now);
        rg.gain.exponentialRampToValueAtTime(0.001, now + dur);
        roarSrc.connect(bp).connect(rg).connect(ctx.destination);
        roarSrc.start(now);

        // Crisp fire crackle pops
        const popBuf = ctx.createBuffer(1, len, sr);
        const popData = popBuf.getChannelData(0);
        for (let i = 0; i < len; i++) {
          const t = i / sr;
          if (Math.random() < 0.0045 * (1 - t / dur)) {
            popData[i] = (Math.random() * 2 - 1) * 0.95;
          }
        }
        const popSrc = ctx.createBufferSource();
        popSrc.buffer = popBuf;
        const hp = ctx.createBiquadFilter();
        hp.type = "highpass";
        hp.frequency.setValueAtTime(1800, now);
        const pg = ctx.createGain();
        pg.gain.setValueAtTime(0.65 * vol, now);
        popSrc.connect(hp).connect(pg).connect(ctx.destination);
        popSrc.start(now);

        playTone("sine", 110, now, 0.75, 0.36, 42);
      } else if (preset === "quake") {
        // Heavy seismic sub-bass rumble + twin impact thuds + falling gravel grit (~2.5s)
        const dur = 2.5;
        const sr = ctx.sampleRate;
        const len = Math.floor(sr * dur);
        const qBuf = ctx.createBuffer(1, len, sr);
        const qData = qBuf.getChannelData(0);
        let brown = 0;
        for (let i = 0; i < len; i++) {
          const t = i / sr;
          brown = (brown + 0.036 * (Math.random() * 2 - 1)) / 1.036;
          const shake1 = Math.exp(-Math.pow((t - 0.35) / 0.42, 2));
          const shake2 = Math.exp(-Math.pow((t - 1.15) / 0.50, 2)) * 0.9;
          const tremor = 0.75 + 0.25 * Math.sin(t * 28);
          qData[i] = Math.max(-1, Math.min(1, brown * 5.6 * (shake1 + shake2) * tremor));
        }
        const qSrc = ctx.createBufferSource();
        qSrc.buffer = qBuf;
        const lp = ctx.createBiquadFilter();
        lp.type = "lowpass";
        lp.frequency.setValueAtTime(190, now);
        lp.frequency.exponentialRampToValueAtTime(75, now + dur);
        const qg = ctx.createGain();
        qg.gain.setValueAtTime(0.95 * vol, now);
        qg.gain.exponentialRampToValueAtTime(0.001, now + dur);
        qSrc.connect(lp).connect(qg).connect(ctx.destination);
        qSrc.start(now);

        // Heavy seismic impact thuds + crumbling debris crackle
        playTone("sine", 78, now + 0.02, 0.65, 0.58, 24);
        playTone("triangle", 64, now + 0.85, 0.80, 0.52, 20);
        const gritBuf = ctx.createBuffer(1, Math.floor(sr * 1.8), sr);
        const gritData = gritBuf.getChannelData(0);
        for (let i = 0; i < gritData.length; i++) {
          const t = i / sr;
          if (Math.random() < 0.012 * (1 - t / 1.8)) {
            gritData[i] = (Math.random() * 2 - 1) * 0.7;
          }
        }
        const gritSrc = ctx.createBufferSource();
        gritSrc.buffer = gritBuf;
        const gbp = ctx.createBiquadFilter();
        gbp.type = "bandpass";
        gbp.frequency.setValueAtTime(950, now);
        gbp.Q.setValueAtTime(0.9, now);
        const gg = ctx.createGain();
        gg.gain.setValueAtTime(0.45 * vol, now + 0.12);
        gg.gain.exponentialRampToValueAtTime(0.001, now + 1.9);
        gritSrc.connect(gbp).connect(gg).connect(ctx.destination);
        gritSrc.start(now + 0.12);
      } else if (preset === "glitch") {
        // Cyberpunk digital glitch burst: rapid FM data-chirps + static snaps + power-drop
        const chirps = [
          [0.00, 1420, 0.055, 640],
          [0.06, 880, 0.045, 2240],
          [0.12, 2600, 0.050, 920],
          [0.21, 520, 0.070, 1850],
          [0.31, 1980, 0.045, 420],
          [0.40, 1240, 0.060, 2900],
          [0.52, 920, 0.140, 240],
          [0.74, 2100, 0.050, 740],
          [0.82, 1320, 0.045, 2600],
          [0.92, 680, 0.360, 110],
        ];
        chirps.forEach(([offset, f1, d, f2]) => {
          playTone("square", f1, now + offset, d, 0.26, f2);
          playTone("sawtooth", f1 * 0.5, now + offset, d, 0.18, f2 * 0.5);
        });
        // Crisp digital static bursts
        const sr = ctx.sampleRate;
        [0.04, 0.28, 0.58, 0.88].forEach((offset) => {
          const nLen = Math.floor(sr * 0.07);
          const nBuf = ctx.createBuffer(1, nLen, sr);
          const nData = nBuf.getChannelData(0);
          let hold = 0;
          for (let i = 0; i < nLen; i++) {
            if (i % 7 === 0) hold = Math.random() * 2 - 1;
            nData[i] = hold * (1 - i / nLen);
          }
          const src = ctx.createBufferSource();
          src.buffer = nBuf;
          const hp = ctx.createBiquadFilter();
          hp.type = "highpass";
          hp.frequency.setValueAtTime(1400, now + offset);
          const g = ctx.createGain();
          g.gain.setValueAtTime(0.32 * vol, now + offset);
          g.gain.exponentialRampToValueAtTime(0.001, now + offset + 0.068);
          src.connect(hp).connect(g).connect(ctx.destination);
          src.start(now + offset);
        });
      } else {
        // Bees Swarm: layered detuned insect buzz with wing-beat AM & Doppler swells (~2.0s)
        const dur = 2.0;
        const freqs = [164, 172, 246];
        freqs.forEach((baseF, idx) => {
          const osc = ctx.createOscillator();
          const mod = ctx.createOscillator();
          const modGain = ctx.createGain();
          const bp = ctx.createBiquadFilter();
          const gain = ctx.createGain();

          osc.type = idx === 2 ? "triangle" : "sawtooth";
          osc.frequency.setValueAtTime(baseF * 0.92, now);
          osc.frequency.linearRampToValueAtTime(baseF * 1.12, now + 0.55);
          osc.frequency.linearRampToValueAtTime(baseF * 0.96, now + 1.15);
          osc.frequency.linearRampToValueAtTime(baseF * 1.08, now + 1.55);
          osc.frequency.linearRampToValueAtTime(baseF * 0.86, now + dur);

          mod.type = "sine";
          mod.frequency.setValueAtTime(24 + idx * 5, now);
          modGain.gain.setValueAtTime(28 + idx * 8, now);
          mod.connect(modGain).connect(osc.frequency);

          bp.type = "bandpass";
          bp.frequency.setValueAtTime(520 + idx * 240, now);
          bp.Q.setValueAtTime(1.4, now);

          gain.gain.setValueAtTime(0.001, now);
          gain.gain.linearRampToValueAtTime((idx === 2 ? 0.16 : 0.24) * vol, now + 0.18);
          gain.gain.setValueAtTime((idx === 2 ? 0.18 : 0.28) * vol, now + 1.25);
          gain.gain.exponentialRampToValueAtTime(0.001, now + dur);

          osc.connect(bp).connect(gain).connect(ctx.destination);
          mod.start(now);
          osc.start(now);
          mod.stop(now + dur + 0.02);
          osc.stop(now + dur + 0.02);
        });
      }
    } catch (_) {}
  }

  function stopBuzzFxCanvas() {
    if (state.buzzFxRaf) {
      cancelAnimationFrame(state.buzzFxRaf);
      state.buzzFxRaf = 0;
    }
    const fx = $("buzzFxOverlay");
    if (fx) {
      fx.className = "buzz-fx-overlay hidden";
      fx.innerHTML = "";
    }
  }

  function buildLightningBolt(x1, y1, x2, y2, disp, depth) {
    let segs = [[x1, y1, x2, y2]];
    let d = disp;
    for (let i = 0; i < depth; i++) {
      const next = [];
      for (const [ax, ay, bx, by] of segs) {
        const mx = (ax + bx) * 0.5 + (Math.random() - 0.5) * d;
        const my = (ay + by) * 0.5 + (Math.random() - 0.5) * d * 0.35;
        next.push([ax, ay, mx, my], [mx, my, bx, by]);
      }
      segs = next;
      d *= 0.54;
    }
    const branches = [];
    for (let i = 2; i < segs.length - 3; i += Math.max(3, Math.floor(segs.length / 5))) {
      if (Math.random() < 0.72) {
        const [, , sx, sy] = segs[i];
        const dir = Math.random() < 0.5 ? -1 : 1;
        const len = 70 + Math.random() * 140;
        const bx = sx + dir * (45 + Math.random() * 110);
        const by = sy + len * (0.65 + Math.random() * 0.45);
        branches.push(buildLightningBranch(sx, sy, bx, by, disp * 0.42, 3));
      }
    }
    const sparks = [];
    for (let i = 0; i < 16; i++) {
      const ang = -Math.PI * Math.random();
      const spd = 90 + Math.random() * 240;
      sparks.push({ x: x2, y: y2, vx: Math.cos(ang) * spd, vy: Math.sin(ang) * spd - 40, life: 0.25 + Math.random() * 0.35 });
    }
    return { segs, branches, sparks, endX: x2, endY: y2 };
  }

  function buildLightningBranch(x1, y1, x2, y2, disp, depth) {
    let segs = [[x1, y1, x2, y2]];
    let d = disp;
    for (let i = 0; i < depth; i++) {
      const next = [];
      for (const [ax, ay, bx, by] of segs) {
        const mx = (ax + bx) * 0.5 + (Math.random() - 0.5) * d;
        const my = (ay + by) * 0.5 + (Math.random() - 0.5) * d * 0.35;
        next.push([ax, ay, mx, my], [mx, my, bx, by]);
      }
      segs = next;
      d *= 0.55;
    }
    return segs;
  }

  function playBuzzFxCanvas(animStyle) {
    const fx = $("buzzFxOverlay");
    if (!fx) return;
    stopBuzzFxCanvas();

    const w = Math.max(320, window.innerWidth);
    const h = Math.max(240, window.innerHeight);
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const canvas = document.createElement("canvas");
    canvas.className = "buzz-fx-canvas";
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(h * dpr);
    canvas.style.width = `${w}px`;
    canvas.style.height = `${h}px`;
    fx.innerHTML = "";
    fx.appendChild(canvas);
    fx.className = "buzz-fx-overlay";

    const ctx = canvas.getContext("2d");
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    const start = performance.now();

    if (animStyle === "thunder") {
      const strikes = [
        { t0: 0.00, dur: 0.52, intensity: 1.0, bolt: buildLightningBolt(w * (0.28 + Math.random() * 0.44), 0, w * (0.25 + Math.random() * 0.50), h * (0.72 + Math.random() * 0.22), Math.min(w, h) * 0.24, 5) },
        { t0: 0.56, dur: 0.56, intensity: 0.92, bolt: buildLightningBolt(w * (0.18 + Math.random() * 0.64), 0, w * (0.20 + Math.random() * 0.60), h * (0.68 + Math.random() * 0.25), Math.min(w, h) * 0.22, 5) },
        { t0: 1.32, dur: 0.62, intensity: 0.72, bolt: buildLightningBolt(w * (0.22 + Math.random() * 0.56), 0, w * (0.22 + Math.random() * 0.56), h * (0.60 + Math.random() * 0.25), Math.min(w, h) * 0.20, 4) },
      ];
      const totalDur = 2.35;

      const drawSegs = (segs, color, width, blur, frac = 1, jitter = 0) => {
        const count = Math.max(1, Math.floor(segs.length * frac));
        ctx.save();
        ctx.strokeStyle = color;
        ctx.lineWidth = width;
        ctx.lineCap = "round";
        ctx.lineJoin = "round";
        ctx.shadowColor = "rgba(120, 185, 255, 0.95)";
        ctx.shadowBlur = blur;
        ctx.beginPath();
        let prevJx = 0, prevJy = 0;
        for (let i = 0; i < count; i++) {
          const [ax, ay, bx, by] = segs[i];
          const jx = jitter ? (Math.random() - 0.5) * jitter : 0;
          const jy = jitter ? (Math.random() - 0.5) * jitter : 0;
          ctx.moveTo(ax + prevJx, ay + prevJy);
          ctx.lineTo(bx + jx, by + jy);
          prevJx = jx;
          prevJy = jy;
        }
        ctx.stroke();
        ctx.restore();
      };

      const frame = (now) => {
        const t = (now - start) / 1000;
        if (t >= totalDur) {
          stopBuzzFxCanvas();
          return;
        }
        ctx.clearRect(0, 0, w, h);

        // Brief stormy darkening vignette during strikes
        const stormFade = t < 0.12 ? t / 0.12 : Math.max(0, 1 - (t - 0.12) / (totalDur - 0.12));
        const vig = ctx.createRadialGradient(w * 0.5, h * 0.45, Math.min(w, h) * 0.18, w * 0.5, h * 0.5, Math.max(w, h) * 0.75);
        vig.addColorStop(0, "rgba(10, 16, 36, 0)");
        vig.addColorStop(1, `rgba(8, 14, 34, ${(0.34 * stormFade).toFixed(3)})`);
        ctx.fillStyle = vig;
        ctx.fillRect(0, 0, w, h);

        for (const s of strikes) {
          const lt = t - s.t0;
          if (lt < 0 || lt > s.dur) continue;
          const p = lt / s.dur;
          // Bolt tears downward over first 65ms, then flickers & crackles
          const grow = Math.min(1, lt / 0.065);
          const flicker = p < 0.12 ? 1.0 : p < 0.22 ? 0.32 : p < 0.32 ? 0.96 : Math.pow(Math.max(0, 1 - (p - 0.32) / 0.68), 1.75);
          const alpha = Math.min(1, flicker * s.intensity);
          const jitter = grow >= 1 ? 3.2 * (1 - p) : 1.5;

          // Sky illumination around bolt origin & impact
          const sky = ctx.createRadialGradient(s.bolt.endX, h * 0.25, 10, s.bolt.endX, h * 0.35, Math.max(w, h) * 0.65);
          sky.addColorStop(0, `rgba(215, 238, 255, ${(0.34 * alpha).toFixed(3)})`);
          sky.addColorStop(0.45, `rgba(110, 170, 255, ${(0.14 * alpha).toFixed(3)})`);
          sky.addColorStop(1, "rgba(30, 60, 140, 0)");
          ctx.fillStyle = sky;
          ctx.fillRect(0, 0, w, h);

          // Main bolt: wide glow -> plasma -> white-hot core
          drawSegs(s.bolt.segs, `rgba(105, 175, 255, ${(0.42 * alpha).toFixed(3)})`, 14, 24, grow, jitter);
          drawSegs(s.bolt.segs, `rgba(185, 228, 255, ${(0.82 * alpha).toFixed(3)})`, 5, 12, grow, jitter * 0.7);
          drawSegs(s.bolt.segs, `rgba(255, 255, 255, ${alpha.toFixed(3)})`, 2.2, 4, grow, jitter * 0.4);

          // Forked branches appear once bolt passes them
          if (grow > 0.35) {
            const brFrac = Math.min(1, (grow - 0.35) / 0.65);
            for (const br of s.bolt.branches) {
              drawSegs(br, `rgba(120, 185, 255, ${(0.32 * alpha).toFixed(3)})`, 6, 12, brFrac, jitter * 0.5);
              drawSegs(br, `rgba(240, 248, 255, ${(0.82 * alpha).toFixed(3)})`, 1.4, 3, brFrac, jitter * 0.3);
            }
          }

          // Impact flash & sparks trigger once bolt lands
          if (grow >= 1) {
            const impT = lt - 0.065;
            const impR = 18 + impT * 140;
            const imp = ctx.createRadialGradient(s.bolt.endX, s.bolt.endY, 2, s.bolt.endX, s.bolt.endY, impR);
            imp.addColorStop(0, `rgba(255, 255, 255, ${(0.85 * alpha).toFixed(3)})`);
            imp.addColorStop(0.4, `rgba(140, 200, 255, ${(0.45 * alpha).toFixed(3)})`);
            imp.addColorStop(1, "rgba(100, 160, 255, 0)");
            ctx.fillStyle = imp;
            ctx.beginPath();
            ctx.arc(s.bolt.endX, s.bolt.endY, impR, 0, Math.PI * 2);
            ctx.fill();

            for (const sp of s.bolt.sparks) {
              if (impT < 0 || impT > sp.life) continue;
              const sa = (1 - impT / sp.life) * s.intensity;
              const sx = sp.x + sp.vx * impT;
              const sy = sp.y + sp.vy * impT + 280 * impT * impT;
              ctx.fillStyle = `rgba(225, 242, 255, ${sa.toFixed(3)})`;
              ctx.beginPath();
              ctx.arc(sx, sy, 1.8, 0, Math.PI * 2);
              ctx.fill();
            }
          }
        }
        state.buzzFxRaf = requestAnimationFrame(frame);
      };
      state.buzzFxRaf = requestAnimationFrame(frame);
      return;
    }

    if (animStyle === "bees") {
      const totalDur = 2.35;
      const beeCount = 16;
      const bees = Array.from({ length: beeCount }, (_, i) => {
        const fromLeft = i % 2 === 0;
        const startX = fromLeft ? -40 - Math.random() * 140 : w + 40 + Math.random() * 140;
        const endX = fromLeft ? w + 60 + Math.random() * 120 : -60 - Math.random() * 120;
        const baseY = h * (0.14 + Math.random() * 0.72);
        return {
          fromLeft,
          startX,
          endX,
          baseY,
          ampY: 28 + Math.random() * 68,
          freqY: 2.2 + Math.random() * 2.8,
          phase: Math.random() * Math.PI * 2,
          delay: Math.random() * 0.42,
          dur: 1.45 + Math.random() * 0.55,
          scale: 0.78 + Math.random() * 0.48,
          trail: [],
        };
      });

      const drawBee = (x, y, angle, sc, wingFlap, alpha) => {
        ctx.save();
        ctx.translate(x, y);
        ctx.rotate(angle);
        ctx.scale(sc, sc);
        ctx.globalAlpha = alpha;

        // Fluttering translucent wings
        ctx.save();
        ctx.fillStyle = "rgba(235, 246, 255, 0.78)";
        ctx.strokeStyle = "rgba(180, 210, 235, 0.9)";
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.ellipse(-2, -9 - wingFlap * 4, 6.5, 4.2, -0.35 - wingFlap * 0.25, 0, Math.PI * 2);
        ctx.fill();
        ctx.stroke();
        ctx.beginPath();
        ctx.ellipse(3, -8 - wingFlap * 3.5, 5.2, 3.4, 0.2 + wingFlap * 0.2, 0, Math.PI * 2);
        ctx.fill();
        ctx.stroke();
        ctx.restore();

        // Stinger
        ctx.fillStyle = "#1c1917";
        ctx.beginPath();
        ctx.moveTo(-11, 0);
        ctx.lineTo(-15.5, -1.6);
        ctx.lineTo(-15.5, 1.6);
        ctx.closePath();
        ctx.fill();

        // Body
        ctx.fillStyle = "#facc15";
        ctx.beginPath();
        ctx.ellipse(0, 0, 11, 7.2, 0, 0, Math.PI * 2);
        ctx.fill();

        // Black stripes clipped to body
        ctx.save();
        ctx.beginPath();
        ctx.ellipse(0, 0, 11, 7.2, 0, 0, Math.PI * 2);
        ctx.clip();
        ctx.fillStyle = "#1c1917";
        ctx.fillRect(-6.5, -8, 3.2, 16);
        ctx.fillRect(-0.8, -8, 3.2, 16);
        ctx.fillRect(4.8, -8, 2.6, 16);
        ctx.restore();

        // Outline + eye
        ctx.strokeStyle = "#1c1917";
        ctx.lineWidth = 1.2;
        ctx.beginPath();
        ctx.ellipse(0, 0, 11, 7.2, 0, 0, Math.PI * 2);
        ctx.stroke();

        ctx.fillStyle = "#ffffff";
        ctx.beginPath();
        ctx.arc(7.8, -1.8, 1.5, 0, Math.PI * 2);
        ctx.fill();
        ctx.fillStyle = "#111827";
        ctx.beginPath();
        ctx.arc(8.3, -1.8, 0.85, 0, Math.PI * 2);
        ctx.fill();

        ctx.restore();
      };

      const frame = (now) => {
        const t = (now - start) / 1000;
        if (t >= totalDur) {
          stopBuzzFxCanvas();
          return;
        }
        ctx.clearRect(0, 0, w, h);

        for (const b of bees) {
          const lt = t - b.delay;
          if (lt < 0 || lt > b.dur) continue;
          const p = lt / b.dur;
          const x = b.startX + (b.endX - b.startX) * p + Math.sin(lt * 9 + b.phase) * 14;
          const y = b.baseY + Math.sin(lt * b.freqY * Math.PI + b.phase) * b.ampY + Math.cos(lt * 13 + b.phase) * 5;
          const prev = b.trail.length ? b.trail[b.trail.length - 1] : [b.startX, b.baseY];
          const ang = Math.atan2(y - prev[1], x - prev[0]);

          b.trail.push([x, y]);
          if (b.trail.length > 14) b.trail.shift();

          const alpha = p < 0.08 ? p / 0.08 : p > 0.85 ? (1 - p) / 0.15 : 1;

          // Dashed golden flight trail
          if (b.trail.length > 2) {
            ctx.save();
            ctx.strokeStyle = `rgba(250, 204, 21, ${(0.38 * alpha).toFixed(3)})`;
            ctx.lineWidth = 1.6;
            ctx.setLineDash([4, 5]);
            ctx.beginPath();
            ctx.moveTo(b.trail[0][0], b.trail[0][1]);
            for (let k = 1; k < b.trail.length; k++) {
              ctx.lineTo(b.trail[k][0], b.trail[k][1]);
            }
            ctx.stroke();
            ctx.restore();
          }

          const wingFlap = Math.sin(now * 0.16 + b.phase);
          drawBee(x, y, ang, b.scale, wingFlap, alpha);
        }
        state.buzzFxRaf = requestAnimationFrame(frame);
      };
      state.buzzFxRaf = requestAnimationFrame(frame);
      return;
    }

    if (animStyle === "klaxon") {
      // Alert: sleek crimson peripheral glow + sweeping soft spotlight + minimal corner HUD brackets
      const totalDur = 2.15;
      const frame = (now) => {
        const t = (now - start) / 1000;
        if (t >= totalDur) {
          stopBuzzFxCanvas();
          return;
        }
        const env = t < 0.12 ? t / 0.12 : t > totalDur - 0.35 ? (totalDur - t) / 0.35 : 1;
        const pulse = 0.45 + 0.55 * (0.5 + 0.5 * Math.sin(t * Math.PI * 3.8));
        ctx.clearRect(0, 0, w, h);

        // Clean crimson peripheral vignette
        const vig = ctx.createRadialGradient(w * 0.5, h * 0.5, Math.min(w, h) * 0.28, w * 0.5, h * 0.5, Math.max(w, h) * 0.72);
        vig.addColorStop(0, "rgba(220, 38, 38, 0)");
        vig.addColorStop(1, `rgba(220, 38, 38, ${(0.36 * env * pulse).toFixed(3)})`);
        ctx.fillStyle = vig;
        ctx.fillRect(0, 0, w, h);

        // Subtle sweeping spotlight glow from top-center
        const beamLen = Math.hypot(w, h) * 0.95;
        ctx.save();
        ctx.translate(w * 0.5, -10);
        ctx.rotate(Math.PI * 0.5 + Math.sin(t * 3.8) * 0.78);
        const grad = ctx.createLinearGradient(0, 0, beamLen, 0);
        grad.addColorStop(0, `rgba(239, 68, 68, ${(0.28 * env).toFixed(3)})`);
        grad.addColorStop(0.55, `rgba(239, 68, 68, ${(0.08 * env).toFixed(3)})`);
        grad.addColorStop(1, "rgba(239, 68, 68, 0)");
        ctx.fillStyle = grad;
        ctx.beginPath();
        ctx.moveTo(0, 0);
        ctx.lineTo(beamLen, -beamLen * 0.18);
        ctx.lineTo(beamLen, beamLen * 0.18);
        ctx.closePath();
        ctx.fill();
        ctx.restore();

        // Crisp thin corner HUD brackets
        const m = 18;
        const bLen = 28;
        ctx.save();
        ctx.strokeStyle = `rgba(248, 113, 113, ${(0.88 * env * pulse).toFixed(3)})`;
        ctx.lineWidth = 2.2;
        ctx.shadowColor = "rgba(239, 68, 68, 0.85)";
        ctx.shadowBlur = 12;
        ctx.beginPath();
        // Top-left
        ctx.moveTo(m, m + bLen); ctx.lineTo(m, m); ctx.lineTo(m + bLen, m);
        // Top-right
        ctx.moveTo(w - m - bLen, m); ctx.lineTo(w - m, m); ctx.lineTo(w - m, m + bLen);
        // Bottom-left
        ctx.moveTo(m, h - m - bLen); ctx.lineTo(m, h - m); ctx.lineTo(m + bLen, h - m);
        // Bottom-right
        ctx.moveTo(w - m - bLen, h - m); ctx.lineTo(w - m, h - m); ctx.lineTo(w - m, h - m - bLen);
        ctx.stroke();
        ctx.restore();

        state.buzzFxRaf = requestAnimationFrame(frame);
      };
      state.buzzFxRaf = requestAnimationFrame(frame);
      return;
    }

    if (animStyle === "firestorm") {
      // Firestorm: heat-wave inferno glow at bottom + 60 rising glowing embers & swirling sparks
      const totalDur = 2.4;
      const embers = Array.from({ length: 64 }, () => ({
        x: Math.random() * w,
        y: h + 10 + Math.random() * 110,
        vx: (Math.random() - 0.5) * 95,
        vy: -(160 + Math.random() * 340),
        size: 1.6 + Math.random() * 4.2,
        wobble: Math.random() * Math.PI * 2,
        wobbleFreq: 4 + Math.random() * 6,
        delay: Math.random() * 0.55,
        hot: Math.random(),
      }));
      const plumes = Array.from({ length: 12 }, (_, i) => ({
        x: (i / 11) * w,
        phase: Math.random() * Math.PI * 2,
        r: 90 + Math.random() * 110,
      }));

      const frame = (now) => {
        const t = (now - start) / 1000;
        if (t >= totalDur) {
          stopBuzzFxCanvas();
          return;
        }
        const env = t < 0.18 ? t / 0.18 : t > totalDur - 0.55 ? (totalDur - t) / 0.55 : 1;
        ctx.clearRect(0, 0, w, h);

        // Warm inferno horizon glow at bottom
        const horizon = ctx.createLinearGradient(0, h, 0, h * 0.35);
        horizon.addColorStop(0, `rgba(234, 88, 12, ${(0.52 * env).toFixed(3)})`);
        horizon.addColorStop(0.35, `rgba(249, 115, 22, ${(0.24 * env).toFixed(3)})`);
        horizon.addColorStop(0.75, `rgba(251, 146, 60, ${(0.06 * env).toFixed(3)})`);
        horizon.addColorStop(1, "rgba(251, 146, 60, 0)");
        ctx.fillStyle = horizon;
        ctx.fillRect(0, 0, w, h);

        // Flickering flame tongues along bottom edge
        for (const pl of plumes) {
          const flick = 0.72 + 0.28 * Math.sin(t * 11 + pl.phase);
          const pr = pl.r * flick;
          const pg = ctx.createRadialGradient(pl.x, h + 12, 8, pl.x, h - pr * 0.25, pr);
          pg.addColorStop(0, `rgba(254, 240, 138, ${(0.45 * env * flick).toFixed(3)})`);
          pg.addColorStop(0.45, `rgba(249, 115, 22, ${(0.26 * env * flick).toFixed(3)})`);
          pg.addColorStop(1, "rgba(220, 38, 38, 0)");
          ctx.fillStyle = pg;
          ctx.beginPath();
          ctx.arc(pl.x, h - pr * 0.12, pr, 0, Math.PI * 2);
          ctx.fill();
        }

        // Rising glowing embers & streaks
        ctx.save();
        for (const e of embers) {
          const lt = t - e.delay;
          if (lt < 0) continue;
          const x = e.x + e.vx * lt + Math.sin(lt * e.wobbleFreq + e.wobble) * 26;
          const y = e.y + e.vy * lt - 28 * lt * lt;
          if (y < -20) continue;
          const lifeAlpha = Math.max(0, 1 - lt / (totalDur - e.delay)) * env;
          const col = e.hot > 0.65 ? `rgba(254, 249, 195, ${lifeAlpha.toFixed(3)})`
            : e.hot > 0.3 ? `rgba(251, 146, 60, ${lifeAlpha.toFixed(3)})`
            : `rgba(239, 68, 68, ${lifeAlpha.toFixed(3)})`;
          ctx.fillStyle = col;
          ctx.shadowColor = "rgba(249, 115, 22, 0.9)";
          ctx.shadowBlur = 10;
          ctx.beginPath();
          ctx.ellipse(x, y, e.size * 0.7, e.size * 1.45, -e.vx * 0.002, 0, Math.PI * 2);
          ctx.fill();
        }
        ctx.restore();

        state.buzzFxRaf = requestAnimationFrame(frame);
      };
      state.buzzFxRaf = requestAnimationFrame(frame);
      return;
    }

    if (animStyle === "quake") {
      // Quake: twin seismic shakes + falling rock/debris chunks from top + rising dust clouds at bottom
      const totalDur = 2.35;
      const rocks = Array.from({ length: 34 }, () => {
        const sides = 5 + Math.floor(Math.random() * 3);
        const r = 3 + Math.random() * 7.5;
        const pts = Array.from({ length: sides }, (_, idx) => {
          const ang = (idx / sides) * Math.PI * 2;
          const rr = r * (0.68 + Math.random() * 0.45);
          return [Math.cos(ang) * rr, Math.sin(ang) * rr];
        });
        return {
          x: Math.random() * w,
          y: -15 - Math.random() * 90,
          vx: (Math.random() - 0.5) * 60,
          vy: 120 + Math.random() * 210,
          rot: Math.random() * Math.PI * 2,
          vrot: (Math.random() - 0.5) * 8,
          delay: Math.random() * 0.95,
          pts,
          shade: Math.floor(110 + Math.random() * 75),
        };
      });
      const dust = Array.from({ length: 18 }, (_, i) => ({
        x: (i / 17) * w + (Math.random() - 0.5) * 40,
        r: 45 + Math.random() * 75,
        vy: -(18 + Math.random() * 30),
        delay: Math.random() * 0.5,
      }));
      const shell = $("appShell");
      let secondShakeFired = false;

      const frame = (now) => {
        const t = (now - start) / 1000;
        if (t >= totalDur) {
          stopBuzzFxCanvas();
          return;
        }
        if (!secondShakeFired && t >= 0.85) {
          secondShakeFired = true;
          api()?.ShakeWindow?.();
          if (shell) {
            shell.classList.remove("buzzing");
            void shell.offsetWidth;
            shell.classList.add("buzzing");
          }
        }
        const env = t < 0.10 ? t / 0.10 : t > totalDur - 0.5 ? (totalDur - t) / 0.5 : 1;
        ctx.clearRect(0, 0, w, h);

        // Rising seismic dust clouds along bottom
        for (const d of dust) {
          const lt = t - d.delay;
          if (lt < 0) continue;
          const a = Math.max(0, 1 - lt / 1.8) * 0.26 * env;
          const rad = d.r * (0.85 + lt * 0.45);
          const cy = h + 10 + d.vy * lt;
          const g = ctx.createRadialGradient(d.x, cy, 4, d.x, cy, rad);
          g.addColorStop(0, `rgba(180, 165, 145, ${a.toFixed(3)})`);
          g.addColorStop(1, "rgba(140, 125, 108, 0)");
          ctx.fillStyle = g;
          ctx.beginPath();
          ctx.arc(d.x, cy, rad, 0, Math.PI * 2);
          ctx.fill();
        }

        // Falling jagged debris chunks & dust streaks from top edge
        for (const rk of rocks) {
          const lt = t - rk.delay;
          if (lt < 0) continue;
          const x = rk.x + rk.vx * lt;
          const y = rk.y + rk.vy * lt + 420 * lt * lt;
          if (y > h + 30) continue;
          const a = Math.min(1, env * 0.92);
          ctx.save();
          ctx.translate(x, y);
          ctx.rotate(rk.rot + rk.vrot * lt);
          ctx.fillStyle = `rgba(${rk.shade}, ${rk.shade - 8}, ${rk.shade - 18}, ${a.toFixed(3)})`;
          ctx.strokeStyle = `rgba(40, 36, 32, ${(0.55 * a).toFixed(3)})`;
          ctx.lineWidth = 1;
          ctx.beginPath();
          ctx.moveTo(rk.pts[0][0], rk.pts[0][1]);
          for (let i = 1; i < rk.pts.length; i++) ctx.lineTo(rk.pts[i][0], rk.pts[i][1]);
          ctx.closePath();
          ctx.fill();
          ctx.stroke();
          ctx.restore();
        }

        state.buzzFxRaf = requestAnimationFrame(frame);
      };
      state.buzzFxRaf = requestAnimationFrame(frame);
      return;
    }

    if (animStyle === "glitch") {
      // Cyberpunk Glitch: CRT scanlines + slicing RGB chromatic bars + neon pixel blocks
      const totalDur = 1.85;
      const colors = ["#22d3ee", "#f43f5e", "#a3e635", "#e879f9", "#ffffff"];

      const frame = (now) => {
        const t = (now - start) / 1000;
        if (t >= totalDur) {
          stopBuzzFxCanvas();
          return;
        }
        const env = t < 0.08 ? t / 0.08 : Math.pow(Math.max(0, 1 - (t - 0.08) / (totalDur - 0.08)), 1.25);
        ctx.clearRect(0, 0, w, h);

        // Subtle CRT scanlines
        ctx.fillStyle = `rgba(6, 10, 22, ${(0.18 * env).toFixed(3)})`;
        for (let y = 0; y < h; y += 4) {
          ctx.fillRect(0, y, w, 2);
        }

        // Horizontal RGB chromatic-aberration tear bars
        const barCount = Math.max(3, Math.floor(11 * env));
        for (let i = 0; i < barCount; i++) {
          const y = Math.random() * h;
          const bh = 3 + Math.random() * 24;
          const x = Math.random() * w * 0.35;
          const bw = w * (0.25 + Math.random() * 0.75);
          const shift = (Math.random() - 0.5) * 32 * env;
          ctx.fillStyle = `rgba(34, 211, 238, ${(0.34 * env).toFixed(3)})`;
          ctx.fillRect(x + shift, y, bw, bh);
          ctx.fillStyle = `rgba(244, 63, 94, ${(0.30 * env).toFixed(3)})`;
          ctx.fillRect(x - shift, y + 1.5, bw, bh * 0.8);
        }

        // Neon pixel glitch blocks
        const blockCount = Math.floor(24 * env);
        for (let i = 0; i < blockCount; i++) {
          const bx = Math.floor((Math.random() * w) / 12) * 12;
          const by = Math.floor((Math.random() * h) / 12) * 12;
          const bw = (1 + Math.floor(Math.random() * 5)) * 10;
          const bh = (1 + Math.floor(Math.random() * 2)) * 8;
          ctx.fillStyle = colors[Math.floor(Math.random() * colors.length)];
          ctx.globalAlpha = (0.25 + Math.random() * 0.55) * env;
          ctx.fillRect(bx, by, bw, bh);
        }
        ctx.globalAlpha = 1;

        // Brief HUD glitch border flash
        ctx.strokeStyle = t % 0.14 < 0.07 ? `rgba(34, 211, 238, ${(0.65 * env).toFixed(3)})` : `rgba(244, 63, 94, ${(0.65 * env).toFixed(3)})`;
        ctx.lineWidth = 4;
        ctx.strokeRect(3, 3, w - 6, h - 6);

        state.buzzFxRaf = requestAnimationFrame(frame);
      };
      state.buzzFxRaf = requestAnimationFrame(frame);
    }
  }

  function triggerBuzzAlert(senderName, forceSound = false, hideSettingsDuringPreview = false, convoKey = "") {
    const cfg = state.draftConfig || state.config;
    const settingsEl = $("settingsBackdrop");
    const shouldTemporarilyHide = hideSettingsDuringPreview && settingsEl && !settingsEl.classList.contains("hidden");
    if (shouldTemporarilyHide) {
      settingsEl.classList.add("buzz-preview-hide");
      clearTimeout(state.buzzPreviewRestoreTimer);
      state.buzzPreviewRestoreTimer = setTimeout(() => {
        settingsEl.classList.remove("buzz-preview-hide");
      }, 2400);
    }

    playBuzzSound(forceSound);

    if (!hideSettingsDuringPreview && convoKey && convoKey !== state.activeConvo) {
      selectConversation(convoKey);
    }

    if (!hideSettingsDuringPreview && cfg.buzzBringToFront !== false && !isDndActive(cfg)) {
      api()?.PopWindowForBuzz?.();
    }

    const animOn = cfg.buzzAnimEnabled !== false;
    const animStyle = normalizeBuzzAnim(cfg.buzzAnimStyle);
    if (animOn && animStyle !== "none") {
      if (animStyle === "thunder" || animStyle === "bees" || animStyle === "klaxon" || animStyle === "quake" || animStyle === "glitch") {
        api()?.ShakeWindow?.();
        const shell = $("appShell");
        shell.classList.remove("buzzing");
        void shell.offsetWidth;
        shell.classList.add("buzzing");
        setTimeout(() => shell.classList.remove("buzzing"), 560);
      }
      playBuzzFxCanvas(animStyle);
    }

    $("buzzBannerText").textContent = `${senderName || "Someone"} buzzed you!`;
    $("buzzBanner").classList.remove("hidden");
    clearTimeout(state.buzzBannerTimer);
    state.buzzBannerTimer = setTimeout(() => $("buzzBanner").classList.add("hidden"), 8000);
  }

  // Extract Opera GX-style matching dark/light background & vibrant accent from a wallpaper image.
  // Sampling is cached per wallpaper path so dragging the color strength / brightness sliders
  // recomputes background + contrast-safe accent synchronously with zero lag.
  const wallpaperPaletteCache = new Map();

  function rgbToHsl(r, g, b) {
    const rn = r / 255, gn = g / 255, bn = b / 255;
    const max = Math.max(rn, gn, bn), min = Math.min(rn, gn, bn);
    const l = (max + min) / 2;
    if (max === min) return { h: 0, s: 0, l };
    const d = max - min;
    const s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
    let h = 0;
    if (max === rn) h = ((gn - bn) / d + (gn < bn ? 6 : 0)) * 60;
    else if (max === gn) h = ((bn - rn) / d + 2) * 60;
    else h = ((rn - gn) / d + 4) * 60;
    return { h, s, l };
  }

  function hslToRgb(h, s, l) {
    const hn = ((h % 360) + 360) % 360 / 360;
    if (s <= 0) {
      const v = Math.round(Math.max(0, Math.min(1, l)) * 255);
      return [v, v, v];
    }
    const q = l < 0.5 ? l * (1 + s) : l + s - l * s;
    const p = 2 * l - q;
    const hue2rgb = (t) => {
      if (t < 0) t += 1;
      if (t > 1) t -= 1;
      if (t < 1 / 6) return p + (q - p) * 6 * t;
      if (t < 1 / 2) return q;
      if (t < 2 / 3) return p + (q - p) * (2 / 3 - t) * 6;
      return p;
    };
    return [
      Math.round(Math.max(0, Math.min(1, hue2rgb(hn + 1 / 3))) * 255),
      Math.round(Math.max(0, Math.min(1, hue2rgb(hn))) * 255),
      Math.round(Math.max(0, Math.min(1, hue2rgb(hn - 1 / 3))) * 255),
    ];
  }

  function relLuminance(r, g, b) {
    const lin = (v) => {
      const c = v / 255;
      return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
    };
    return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
  }

  function contrastRatio(rgbA, rgbB) {
    const l1 = relLuminance(rgbA[0], rgbA[1], rgbA[2]);
    const l2 = relLuminance(rgbB[0], rgbB[1], rgbB[2]);
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
  }

  function rgbToHex(r, g, b) {
    return "#" + [r, g, b].map((v) => Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, "0")).join("");
  }

  function isVideoWallpaperPath(filePath) {
    return /\.(mp4|webm)$/i.test(String(filePath || "").trim());
  }

  function extractPaletteFromDrawable(drawable) {
    const w = 64, h = 64;
    const canvas = document.createElement("canvas");
    canvas.width = w;
    canvas.height = h;
    const ctx = canvas.getContext("2d", { willReadFrequently: true });
    ctx.drawImage(drawable, 0, 0, w, h);
    const { data } = ctx.getImageData(0, 0, w, h);

    let bgR = 0, bgG = 0, bgB = 0, bgCount = 0;
    const buckets = new Map();
    for (let i = 0; i < data.length; i += 4) {
      const a = data[i + 3];
      if (a < 180) continue;
      const r = data[i], g = data[i + 1], b = data[i + 2];
      bgR += r; bgG += g; bgB += b; bgCount++;

      const max = Math.max(r, g, b), min = Math.min(r, g, b);
      const sat = max === 0 ? 0 : (max - min) / max;
      const lum = (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255;
      if (sat < 0.22 || lum < 0.16 || lum > 0.90) continue;
      const key = `${r >> 4},${g >> 4},${b >> 4}`;
      const cur = buckets.get(key) || { r: 0, g: 0, b: 0, score: 0, n: 0 };
      cur.r += r; cur.g += g; cur.b += b; cur.n++;
      cur.score += sat * sat * (1 - Math.abs(lum - 0.56));
      buckets.set(key, cur);
    }
    if (!bgCount) throw new Error("Empty image");

    const avgR = bgR / bgCount, avgG = bgG / bgCount, avgB = bgB / bgCount;
    const avgLum = relLuminance(avgR, avgG, avgB);
    const bgHsl = rgbToHsl(avgR, avgG, avgB);

    let best = null;
    for (const b of buckets.values()) {
      if (!best || b.score > best.score) best = b;
    }
    const accR = best ? best.r / best.n : avgR;
    const accG = best ? best.g / best.n : avgG;
    const accB = best ? best.b / best.n : avgB;
    const accHsl = rgbToHsl(accR, accG, accB);

    return {
      bgH: bgHsl.s < 0.05 && accHsl.s >= 0.08 ? accHsl.h : bgHsl.h,
      bgS: bgHsl.s,
      bgL: bgHsl.l,
      avgLum,
      accH: accHsl.h,
      accS: accHsl.s,
      accL: accHsl.l,
    };
  }

  function sampleWallpaperPaletteFromImageUrl(url) {
    return new Promise((resolve, reject) => {
      const img = new Image();
      img.onload = () => {
        try {
          resolve(extractPaletteFromDrawable(img));
        } catch (e) {
          reject(e);
        }
      };
      img.onerror = () => reject(new Error("Could not decode wallpaper"));
      img.src = url;
    });
  }

  function sampleWallpaperPaletteFromVideoUrl(url) {
    return new Promise((resolve, reject) => {
      const vid = document.createElement("video");
      let settled = false;
      const cleanup = () => {
        clearTimeout(timer);
        vid.onloadeddata = null;
        vid.onerror = null;
        vid.pause();
        vid.removeAttribute("src");
        vid.load();
      };
      const done = (fn, val) => {
        if (settled) return;
        settled = true;
        cleanup();
        fn(val);
      };
      const timer = setTimeout(() => done(reject, new Error("Timed out decoding video wallpaper")), 6000);
      vid.muted = true;
      vid.playsInline = true;
      vid.preload = "auto";
      vid.onloadeddata = () => {
        try {
          done(resolve, extractPaletteFromDrawable(vid));
        } catch (e) {
          done(reject, e);
        }
      };
      vid.onerror = () => done(reject, new Error("Could not decode video wallpaper"));
      vid.src = url;
    });
  }

  function computeWallpaperThemeColors(palette, satPct, brightPct) {
    const sat = Math.max(0, Math.min(100, Number(satPct ?? 35))) / 100;
    const bright = Math.max(0, Math.min(100, Number(brightPct ?? 12))) / 100;

    // 0% saturation = pure neutral black/gray/white; 100% = strong wallpaper hue tint.
    const maxBgSat = palette.bgS < 0.04 && palette.accS < 0.04 ? 0 : Math.min(0.92, Math.max(palette.bgS, 0.55));
    const bgS = sat === 0 ? 0 : sat * maxBgSat;
    const bgRgb = hslToRgb(palette.bgH, bgS, bright);
    const bgLum = relLuminance(bgRgb[0], bgRgb[1], bgRgb[2]);
    const isLight = bgLum >= 0.36;

    // Recalculate accent for WCAG >= 4.5:1 contrast against the resulting background.
    const accS = palette.accS < 0.08 ? palette.accS : Math.max(0.55, Math.min(0.88, palette.accS * 1.15));
    const preferredL = isLight ? 0.38 : 0.64;
    let bestPassing = null;
    let bestFallback = null;
    for (let step = 2; step <= 48; step++) {
      const candL = step * 0.02;
      const candRgb = hslToRgb(palette.accH, accS, candL);
      const cr = contrastRatio(candRgb, bgRgb);
      if (!bestFallback || cr > bestFallback.cr) {
        bestFallback = { rgb: candRgb, cr, l: candL };
      }
      if (cr >= 4.5) {
        const dist = Math.abs(candL - preferredL);
        if (!bestPassing || dist < bestPassing.dist) {
          bestPassing = { rgb: candRgb, cr, dist };
        }
      }
    }
    const chosenAcc = (bestPassing || bestFallback).rgb;

    return {
      bgColor: rgbToHex(bgRgb[0], bgRgb[1], bgRgb[2]),
      accent: rgbToHex(chosenAcc[0], chosenAcc[1], chosenAcc[2]),
      isLight,
    };
  }

  async function getWallpaperPalette(wallpaperPath) {
    if (wallpaperPaletteCache.has(wallpaperPath)) {
      return wallpaperPaletteCache.get(wallpaperPath);
    }
    let palette = null;
    if (isVideoWallpaperPath(wallpaperPath)) {
      const stage = $("timeline")?.closest(".chat-stage");
      const activeVid = stage?.dataset.wpPath === wallpaperPath ? stage.querySelector(":scope > video.chat-wp-video") : null;
      if (activeVid && activeVid.readyState >= 2) {
        palette = extractPaletteFromDrawable(activeVid);
      } else {
        const videoUrl = localMediaUrl(wallpaperPath);
        if (!videoUrl) return null;
        palette = await sampleWallpaperPaletteFromVideoUrl(videoUrl);
      }
    } else {
      const thumbUrl = localMediaUrl(wallpaperPath, 256);
      if (!thumbUrl) return null;
      palette = await sampleWallpaperPaletteFromImageUrl(thumbUrl);
    }
    if (!palette) return null;
    wallpaperPaletteCache.set(wallpaperPath, palette);
    return palette;
  }

  function applyComputedWallpaperColors(palette, satPct, brightPct, silent = false, liveOnly = false) {
    if (!palette || !state.draftConfig) return;
    const { bgColor, accent, isLight } = computeWallpaperThemeColors(palette, satPct, brightPct);
    const curTheme = String(state.draftConfig.theme || "obsidian").toLowerCase();
    const curIsLight = ["porcelain", "light", "latte", "solarized", "sakura"].includes(curTheme);
    if (isLight && !curIsLight) {
      state.draftConfig.theme = "light";
    } else if (!isLight && curIsLight) {
      state.draftConfig.theme = "obsidian";
    }
    state.draftConfig.bgColor = bgColor;
    state.draftConfig.accent = accent;
    if (liveOnly) {
      applyThemeColorVars(state.draftConfig);
      if ($("accentInput")) $("accentInput").value = accent;
      if ($("accentHexLabel")) $("accentHexLabel").textContent = accent.toLowerCase();
      if ($("bgColorInput")) $("bgColorInput").value = bgColor;
      if ($("bgHexLabel")) $("bgHexLabel").textContent = bgColor.toLowerCase();
      if ($("outgoingColorInput") && !state.draftConfig.outgoingColor) $("outgoingColorInput").value = accent;
      return;
    }
    syncSettingsUI(state.draftConfig);
    applyAppearance(state.draftConfig);
    if (!silent) showToast(`Matched ${isLight ? "light" : "dark"} colors: ${bgColor} / ${accent}`, "success", 2200);
  }

  async function applyAutoThemeFromWallpaper(wallpaperPath, silent = false, mode = "auto") {
    if (!wallpaperPath || !state.draftConfig) return;
    try {
      const palette = await getWallpaperPalette(wallpaperPath);
      if (!palette) return;
      if (mode === "dark") {
        state.draftConfig.wallpaperMatchBrightness = 12;
      } else if (mode === "light") {
        state.draftConfig.wallpaperMatchBrightness = 90;
      } else if (mode === "auto") {
        state.draftConfig.wallpaperMatchBrightness = palette.avgLum >= 0.40 ? 90 : 12;
      }
      const sat = state.draftConfig.wallpaperMatchSaturation ?? 35;
      const bright = state.draftConfig.wallpaperMatchBrightness ?? 12;
      applyComputedWallpaperColors(palette, sat, bright, silent);
    } catch (err) {
      if (!silent) showToast("Could not extract colors from wallpaper", "error", 2400);
    }
  }

  async function resolveCustomCssLocalUrls(cssText) {
    const re = /url\(\s*(['"]?)(?:file:\/\/\/)?([a-zA-Z]:[\\/][^'")]+)\1\s*\)/gi;
    const matches = Array.from(cssText.matchAll(re));
    if (!matches.length) return cssText;
    let out = cssText;
    for (const m of matches) {
      const full = m[0];
      const localPath = m[2].replace(/\//g, "\\");
      try {
        let dataUrl = state.imageCache.get(localPath);
        if (dataUrl === undefined) {
          dataUrl = await api()?.GetImageDataURL?.(localPath);
          if (dataUrl) state.imageCache.set(localPath, dataUrl);
        }
        if (dataUrl) {
          out = out.replace(full, `url("${dataUrl}")`);
        }
      } catch (_) {}
    }
    return out;
  }

  function computeWallpaperTint(cfg) {
    const dim = Math.max(0, Math.min(90, Number(cfg.wallpaperDim ?? 55))) / 100;
    const customBg = String(cfg.bgColor || "").trim();
    let isLight = ["porcelain", "light", "latte", "solarized", "sakura"].includes(cfg.theme);
    if (/^#[0-9a-f]{6}$/i.test(customBg)) {
      const lum = 0.299 * parseInt(customBg.slice(1, 3), 16) + 0.587 * parseInt(customBg.slice(3, 5), 16) + 0.114 * parseInt(customBg.slice(5, 7), 16);
      isLight = lum >= 138;
    }
    return isLight ? `rgba(255, 255, 255, ${dim})` : `rgba(10, 12, 18, ${dim})`;
  }

  function removeVideoWallpaper(stage) {
    if (!stage) return;
    const vid = stage.querySelector(":scope > video.chat-wp-video");
    if (vid) {
      vid.pause();
      vid.removeAttribute("src");
      vid.load();
      vid.remove();
    }
    const tint = stage.querySelector(":scope > .chat-wp-tint");
    if (tint) tint.remove();
  }

  let wallpaperReqToken = 0;
  async function applyChatWallpaper(cfg) {
    const tl = $("timeline");
    const stage = tl ? tl.closest(".chat-stage") : null;
    if (!tl || !stage) return;
    const path = (cfg.chatWallpaper || "").trim();
    if (!path) {
      removeVideoWallpaper(stage);
      delete stage.dataset.wpPath;
      tl.classList.remove("has-wallpaper");
      stage.classList.remove("has-wallpaper");
      stage.style.removeProperty("--wp-tint");
      stage.style.removeProperty("background-image");
      stage.style.removeProperty("background-size");
      stage.style.removeProperty("background-position");
      tl.style.removeProperty("background-image");
      tl.style.removeProperty("background-size");
      tl.style.removeProperty("background-position");
      return;
    }
    stage.style.setProperty("--wp-tint", computeWallpaperTint(cfg));
    if (stage.dataset.wpPath === path && stage.classList.contains("has-wallpaper")) {
      return;
    }
    ++wallpaperReqToken;
    stage.dataset.wpPath = path;
    stage.style.setProperty("--wp-tint", computeWallpaperTint(cfg));
    tl.classList.add("has-wallpaper");
    stage.classList.add("has-wallpaper");
    tl.style.removeProperty("background-image");

    if (isVideoWallpaperPath(path)) {
      removeVideoWallpaper(stage);
      stage.style.removeProperty("background-image");
      stage.style.removeProperty("background-size");
      stage.style.removeProperty("background-position");

      const vid = document.createElement("video");
      vid.className = "chat-wp-video";
      vid.autoplay = true;
      vid.loop = true;
      vid.muted = true;
      vid.playsInline = true;
      vid.disablePictureInPicture = true;
      vid.preload = "auto";
      vid.setAttribute("aria-hidden", "true");
      vid.src = localMediaUrl(path);

      const tint = document.createElement("div");
      tint.className = "chat-wp-tint";
      tint.setAttribute("aria-hidden", "true");

      stage.prepend(tint);
      stage.prepend(vid);
      if (!document.hidden) {
        vid.play().catch(() => {});
      }
      return;
    }

    removeVideoWallpaper(stage);
    const wpUrl = localMediaUrl(path, 1600);
    // Anchor wallpaper to fixed-height .chat-stage so typing bar / reply strip never shifts it
    stage.style.backgroundImage = `linear-gradient(var(--wp-tint), var(--wp-tint)), url("${wpUrl}")`;
    stage.style.backgroundSize = "cover";
    stage.style.backgroundPosition = "center";
  }

  document.addEventListener("visibilitychange", () => {
    const vid = document.querySelector(".chat-stage > video.chat-wp-video");
    if (vid) {
      if (document.hidden) vid.pause();
      else vid.play().catch(() => {});
    }
    document.querySelectorAll("video.gif-embed-video").forEach((gv) => {
      if (document.hidden) {
        gv.pause();
      } else if (gv.dataset.userPaused !== "1" && gv.dataset.inView !== "0") {
        gv.play().catch(() => {});
      }
    });
  });

  let gifVideoObserver = null;
  function observeGifVideos() {
    if (typeof IntersectionObserver === "undefined") return;
    if (!gifVideoObserver) {
      gifVideoObserver = new IntersectionObserver(
        (entries) => {
          for (const entry of entries) {
            const v = entry.target;
            v.dataset.inView = entry.isIntersecting ? "1" : "0";
            if (!entry.isIntersecting || document.hidden) {
              v.pause();
            } else if (v.dataset.userPaused !== "1") {
              v.play().catch(() => {});
            }
          }
        },
        { rootMargin: "120px 0px" }
      );
    }
    document.querySelectorAll("video.gif-embed-video:not([data-gif-obs])").forEach((v) => {
      v.dataset.gifObs = "1";
      gifVideoObserver.observe(v);
    });
  }

  function parseStandaloneGifUrl(raw) {
    const trimmed = String(raw || "").trim();
    if (!trimmed || /\s/.test(trimmed)) return null;
    try {
      const u = new URL(trimmed);
      if (u.protocol !== "https:") return null;
      const host = u.hostname.toLowerCase();
      const trustedHost =
        host === "static.klipy.com" ||
        host.endsWith(".klipy.com") ||
        /^media\d*\.giphy\.com$/.test(host) ||
        host === "i.giphy.com";
      if (!trustedHost) return null;
      const p = u.pathname.toLowerCase();
      if (p.endsWith(".mp4") || p.endsWith(".webm")) {
        return { url: u.href, kind: "video" };
      }
      if (p.endsWith(".gif") || p.endsWith(".webp")) {
        return { url: u.href, kind: "image" };
      }
    } catch {
      return null;
    }
    return null;
  }

  function applyThemeColorVars(cfg) {
    const root = document.documentElement;
    const theme = cfg.theme || "ember";
    if (root.getAttribute("data-theme") !== theme) {
      root.setAttribute("data-theme", theme);
    }
    root.style.setProperty("--accent", cfg.accent || "#e06738");
    const bgVars = [
      "--bg-app", "--bg-rail", "--bg-sidebar", "--bg-canvas", "--bg-surface",
      "--bg-elevated", "--bg-hover", "--bg-input", "--border", "--border-strong",
      "--text-1", "--text-2", "--text-3", "--bubble-in"
    ];
    const customBg = String(cfg.bgColor || "").trim();
    if (/^#[0-9a-f]{6}$/i.test(customBg)) {
      const r = parseInt(customBg.slice(1, 3), 16);
      const g = parseInt(customBg.slice(3, 5), 16);
      const b = parseInt(customBg.slice(5, 7), 16);
      const lum = 0.299 * r + 0.587 * g + 0.114 * b;
      const isLight = lum >= 138;
      root.style.setProperty("--bg-canvas", customBg);
      if (isLight) {
        root.style.setProperty("--bg-app", `color-mix(in srgb, ${customBg} 94%, #000)`);
        root.style.setProperty("--bg-rail", `color-mix(in srgb, ${customBg} 90%, #000)`);
        root.style.setProperty("--bg-sidebar", `color-mix(in srgb, ${customBg} 96%, #000)`);
        root.style.setProperty("--bg-surface", `color-mix(in srgb, ${customBg} 60%, #fff)`);
        root.style.setProperty("--bg-elevated", "#ffffff");
        root.style.setProperty("--bg-hover", `color-mix(in srgb, ${customBg} 92%, #000)`);
        root.style.setProperty("--bg-input", `color-mix(in srgb, ${customBg} 70%, #fff)`);
        root.style.setProperty("--border", "rgba(15, 23, 42, 0.10)");
        root.style.setProperty("--border-strong", "rgba(15, 23, 42, 0.18)");
        root.style.setProperty("--text-1", "#0f172a");
        root.style.setProperty("--text-2", "#475569");
        root.style.setProperty("--text-3", "#64748b");
        root.style.setProperty("--bubble-in", `color-mix(in srgb, ${customBg} 55%, #fff)`);
      } else {
        root.style.setProperty("--bg-app", `color-mix(in srgb, ${customBg} 86%, #000)`);
        root.style.setProperty("--bg-rail", `color-mix(in srgb, ${customBg} 78%, #000)`);
        root.style.setProperty("--bg-sidebar", `color-mix(in srgb, ${customBg} 92%, #000)`);
        root.style.setProperty("--bg-surface", `color-mix(in srgb, ${customBg} 90%, #fff)`);
        root.style.setProperty("--bg-elevated", `color-mix(in srgb, ${customBg} 84%, #fff)`);
        root.style.setProperty("--bg-hover", `color-mix(in srgb, ${customBg} 88%, #fff)`);
        root.style.setProperty("--bg-input", `color-mix(in srgb, ${customBg} 93%, #fff)`);
        root.style.setProperty("--border", "rgba(255, 255, 255, 0.08)");
        root.style.setProperty("--border-strong", "rgba(255, 255, 255, 0.14)");
        root.style.setProperty("--text-1", "#eef2f7");
        root.style.setProperty("--text-2", "#a3b0c4");
        root.style.setProperty("--text-3", "#6f7d94");
        root.style.setProperty("--bubble-in", `color-mix(in srgb, ${customBg} 88%, #fff)`);
      }
    } else {
      for (const v of bgVars) root.style.removeProperty(v);
    }
    const tl = $("timeline");
    const stage = tl ? tl.closest(".chat-stage") : null;
    if (stage && stage.classList.contains("has-wallpaper")) {
      stage.style.setProperty("--wp-tint", computeWallpaperTint(cfg));
    }
  }

  function applyAppearance(cfg) {
    const root = document.documentElement;
    root.setAttribute("data-density", cfg.density || "comfortable");
    root.setAttribute("data-style", cfg.chatStyle || "bubbles");
    root.setAttribute("data-pattern", cfg.chatPattern || "none");
    root.setAttribute("data-avatars", cfg.showAvatars === false ? "false" : "true");
    applyThemeColorVars(cfg);
    root.style.setProperty("--font-size", (cfg.fontSize || 14) + "px");
    const uiScale = Math.max(85, Math.min(120, Number(cfg.uiScale || 100)));
    const z = uiScale / 100;
    root.style.zoom = uiScale !== 100 ? String(z) : "";
    root.style.width = uiScale !== 100 ? `calc(100vw / ${z})` : "";
    root.style.height = uiScale !== 100 ? `calc(100vh / ${z})` : "";
    root.style.setProperty("--font-family", FONT_STACKS[cfg.fontFamily] || FONT_STACKS.system);
    root.style.setProperty("--bubble-radius", (cfg.bubbleRadius || 15) + "px");
    root.style.setProperty("--sidebar-width", (cfg.sidebarWidth || 292) + "px");
    root.style.setProperty("--msg-max-width", (cfg.messageMaxWidth || 86) + "%");

    if (cfg.outgoingColor) {
      root.style.setProperty("--bubble-out", `color-mix(in srgb, ${cfg.outgoingColor} 28%, var(--bg-surface))`);
      root.style.setProperty("--bubble-out-border", `color-mix(in srgb, ${cfg.outgoingColor} 48%, transparent)`);
    } else {
      root.style.removeProperty("--bubble-out");
      root.style.removeProperty("--bubble-out-border");
    }

    const customStyleEl = $("customUserCss");
    if (customStyleEl) {
      const rawCss = cfg.customCss || "";
      customStyleEl.textContent = rawCss;
      // Resolve local Windows file paths in Custom CSS url("C:\...") via Go backend since WebView2 blocks file://
      if (/url\(\s*['"]?(?:file:\/\/\/)?[a-zA-Z]:[\\/]/i.test(rawCss)) {
        resolveCustomCssLocalUrls(rawCss).then((resolved) => {
          if (customStyleEl && (state.draftConfig || state.config).customCss === rawCss) {
            customStyleEl.textContent = resolved;
          }
        });
      }
    }

    applyChatWallpaper(cfg);

    $("soundToggleBtn").innerHTML = cfg.soundEnabled ? ICONS.soundOn : ICONS.soundOff;
    $("soundToggleBtn").classList.toggle("active", Boolean(cfg.soundEnabled));
    $("pinBtn").classList.toggle("active", Boolean(cfg.alwaysOnTop));

    // Sync live Windows taskbar & tray icon to active theme and accent
    clearTimeout(state.iconPreviewTimer);
    state.iconPreviewTimer = setTimeout(() => {
      api()?.PreviewAppIcon(cfg.theme || "ember", cfg.accent || "#e06738");
    }, 80);
  }

  function isConvoPinned(key) {
    return (state.config.pinnedConvos || []).includes(key);
  }

  let expireMuteSaveTimer = null;

  function scheduleExpireMuteSave() {
    clearTimeout(expireMuteSaveTimer);
    expireMuteSaveTimer = setTimeout(() => {
      api()?.SaveConfig(state.config)?.catch?.(() => {});
    }, 300);
  }

  function getConvoNotifyMode(key) {
    if (!key) return "all";
    const modes = state.config.convoNotifyModes || {};
    const mutes = state.config.convoMuteUntil || {};
    let mode = modes[key] || ((state.config.mutedConvos || []).includes(key) ? "muted" : "all");
    if (mode === "muted") {
      const until = Number(mutes[key] || 0);
      if (until > 0 && Date.now() / 1000 >= until) {
        if (state.config.convoNotifyModes) delete state.config.convoNotifyModes[key];
        if (state.config.convoMuteUntil) delete state.config.convoMuteUntil[key];
        state.config.mutedConvos = (state.config.mutedConvos || []).filter((k) => k !== key);
        scheduleExpireMuteSave();
        return "all";
      }
    }
    return mode === "muted" || mode === "mentions" ? mode : "all";
  }

  function isConvoMuted(key) {
    return getConvoNotifyMode(key) === "muted";
  }

  function formatMuteRemaining(untilSec) {
    const rem = Math.max(0, Math.ceil((Number(untilSec || 0) - Date.now() / 1000) / 60));
    if (rem <= 0) return "";
    if (rem < 60) return `${rem}m left`;
    const hrs = Math.ceil(rem / 60);
    return `${hrs}h left`;
  }

  function doesMessageMentionMe(msg) {
    const body = cleanBody(msg);
    if (!body || !body.includes("@")) return false;
    const tokens = ["all", "everyone"];
    const candidates = [
      state.status?.selfName,
      state.auth?.displayName,
      state.auth?.username,
      state.config?.username,
    ];
    for (const c of candidates) {
      const t = String(c || "").trim();
      if (t) tokens.push(t);
    }
    const escRe = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    for (const tok of tokens) {
      const re = new RegExp(`(?:^|[\\s([{"'.,!?;:])@${escRe(tok)}(?=$|[\\s)\\]}"'.,!?;:])`, "i");
      if (re.test(body)) return true;
    }
    return false;
  }

  function shouldNotifyForMessage(msg, key) {
    if (isDndActive()) return false;
    const mode = getConvoNotifyMode(key);
    if (mode === "muted") return false;
    if (mode === "mentions") return doesMessageMentionMe(msg);
    return true;
  }

  async function setConvoNotifyMode(key, mode, durationSec = 0) {
    if (!key) return;
    if (!state.config.convoNotifyModes || typeof state.config.convoNotifyModes !== "object") {
      state.config.convoNotifyModes = {};
    }
    if (!state.config.convoMuteUntil || typeof state.config.convoMuteUntil !== "object") {
      state.config.convoMuteUntil = {};
    }
    const list = new Set(state.config.mutedConvos || []);
    let toastMsg = "Notifications: All messages";
    if (mode === "muted") {
      state.config.convoNotifyModes[key] = "muted";
      const until = durationSec > 0 ? Math.floor(Date.now() / 1000) + durationSec : 0;
      if (until > 0) {
        state.config.convoMuteUntil[key] = until;
        const hrs = Math.round(durationSec / 3600);
        toastMsg = `Muted for ${hrs} hour${hrs === 1 ? "" : "s"}`;
      } else {
        delete state.config.convoMuteUntil[key];
        toastMsg = "Muted until unmuted";
      }
      list.add(key);
    } else if (mode === "mentions") {
      state.config.convoNotifyModes[key] = "mentions";
      delete state.config.convoMuteUntil[key];
      list.delete(key);
      toastMsg = "Notifications: Mentions only";
    } else {
      delete state.config.convoNotifyModes[key];
      delete state.config.convoMuteUntil[key];
      list.delete(key);
    }
    state.config.mutedConvos = Array.from(list);
    renderSidebar();
    if (state.inspectorOpen) renderInspector();
    syncTaskbarUnreadBadge();
    showToast(toastMsg, "success", 1800);
    await api()?.SaveConfig(state.config);
  }

  function buildNotifySubmenuItems(key) {
    const mode = getConvoNotifyMode(key);
    const until = Number(state.config.convoMuteUntil?.[key] || 0);
    return [
      { label: "All messages", checked: mode === "all", action: () => setConvoNotifyMode(key, "all", 0) },
      { label: "Mentions only", checked: mode === "mentions", action: () => setConvoNotifyMode(key, "mentions", 0) },
      { sep: true },
      { label: "Mute for 1 hour", action: () => setConvoNotifyMode(key, "muted", 3600) },
      { label: "Mute for 8 hours", action: () => setConvoNotifyMode(key, "muted", 8 * 3600) },
      { label: "Mute for 24 hours", action: () => setConvoNotifyMode(key, "muted", 24 * 3600) },
      { label: "Mute until unmuted", checked: mode === "muted" && !until, action: () => setConvoNotifyMode(key, "muted", 0) },
    ];
  }

  function getNotifyMenuMeta(key) {
    const mode = getConvoNotifyMode(key);
    if (mode === "mentions") return "@";
    if (mode === "muted") {
      const until = Number(state.config.convoMuteUntil?.[key] || 0);
      return until > 0 ? formatMuteRemaining(until) : "Muted";
    }
    return "";
  }

  function isConvoArchived(key) {
    return String(key || "").startsWith("dm:") && (state.config.archivedConvos || []).includes(key);
  }

  async function setConvoArchived(key, archived, silent = false) {
    if (!key || !String(key).startsWith("dm:")) return;
    const list = new Set(state.config.archivedConvos || []);
    const had = list.has(key);
    if (archived) list.add(key);
    else list.delete(key);
    if (had === archived) return;
    state.config.archivedConvos = Array.from(list);
    renderSidebar();
    if (!silent) {
      showToast(archived ? "Chat archived" : "Chat unarchived", "success", 1800);
    }
    await api()?.SaveConfig(state.config);
  }

  async function togglePinConvo(key) {
    const list = new Set(state.config.pinnedConvos || []);
    if (list.has(key)) list.delete(key);
    else list.add(key);
    state.config.pinnedConvos = Array.from(list);
    renderSidebar();
    await api()?.SaveConfig(state.config);
  }

  function syncTaskbarUnreadBadge() {
    let total = 0;
    for (const [k, v] of state.unreadByConvo.entries()) {
      if (v > 0 && !isConvoMuted(k)) total += v;
    }
    try {
      api()?.SetUnreadBadge?.(total);
    } catch (_) {}
  }

  async function exportConversation(convoKey, title, format) {
    if (!convoKey) return;
    const fn = api()?.ExportConversation;
    if (!fn) {
      showToast("Export is not available yet.", "error", 2800);
      return;
    }
    try {
      const res = await fn({ convoKey, title: title || "", format });
      if (!res || res.canceled) return;
      const count = Number(res.count ?? res.messageCount ?? 0);
      const label = format === "json" ? "JSON" : "Markdown";
      showToast(
        count > 0 ? `Exported ${count} message${count === 1 ? "" : "s"} (${label})` : `Chat exported (${label})`,
        "success",
        2600
      );
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, "") || "Export failed", "error", 3600);
    }
  }

  async function toggleMuteConvo(key) {
    const next = isConvoMuted(key) ? "all" : "muted";
    await setConvoNotifyMode(key, next, 0);
  }

  function looksLikeRawGroupKey(s) {
    const t = String(s || "").trim();
    if (!t) return true;
    if (t.includes("@conference.") || t.includes("@groupfile.")) return true;
    if (/^\d+@[a-z0-9.-]+$/i.test(t) || /^\d+$/.test(t)) return true;
    if (!t.includes(" ") && t.length >= 16 && /^[a-z0-9._-]+$/i.test(t)) return true;
    if (/^(a_|gc_|grp_|room_)[a-z0-9._-]{6,}$/i.test(t)) return true;
    return false;
  }

  let convoCache = null;
  let convoCacheEpoch = 0;

  function invalidateConvoCache() {
    convoCache = null;
    convoCacheEpoch++;
  }

  function buildConversations(forceRebuild = false) {
    const msgs = state.messages;
    const lastRef = msgs.length ? msgs[msgs.length - 1] : null;
    const pinnedRef = state.config.pinnedConvos;
    const leftRef = state.config.leftRooms;
    if (
      !forceRebuild &&
      convoCache &&
      convoCache.epoch === convoCacheEpoch &&
      convoCache.msgs === msgs &&
      convoCache.msgLen === msgs.length &&
      convoCache.lastRef === lastRef &&
      convoCache.contacts === state.contacts &&
      convoCache.chatrooms === state.chatrooms &&
      convoCache.pinnedRef === pinnedRef &&
      convoCache.leftRef === leftRef
    ) {
      return convoCache.list;
    }
    const map = new Map();
    const contactByName = new Map();
    const contactByServerId = new Map();
    const contactByBare = new Map();
    for (const c of state.contacts) {
      if (c.displayName) contactByName.set(c.displayName.toLowerCase(), c);
      if (c.serverUserId) contactByServerId.set(String(c.serverUserId), c);
      if (c.userKey) {
        const bare = String(c.userKey).toLowerCase().split("/")[0];
        if (bare) contactByBare.set(bare, c);
        const local = bare.split("@")[0];
        if (/^\d+$/.test(local) && !contactByServerId.has(local)) contactByServerId.set(local, c);
      }
    }
    const roomByKey = new Map();
    for (const r of state.chatrooms) {
      if (r.key) roomByKey.set("room:" + r.key, r);
      if (r.newKey) roomByKey.set("room:" + r.newKey, r);
    }
    const selfLow = (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();

    for (let i = 0; i < state.messages.length; i++) {
      const m = state.messages[i];
      let key = messageConvoKey(m);
      const isRoom = key.startsWith("room:");
      let title = messageConvoTitle(m);
      let contact = null;
      if (!isRoom) {
        if (key.startsWith("dm:uid:")) {
          const uid = key.slice(7).trim();
          if (uid) contact = contactByServerId.get(uid) || null;
        }
        if (!contact && Number(m.userId) > 0) {
          contact = contactByServerId.get(String(Number(m.userId))) || null;
        }
        if (!contact && m.chatKey) {
          const bare = String(m.chatKey).toLowerCase().split("/")[0];
          contact = contactByBare.get(bare) || contactByServerId.get(bare.split("@")[0]) || null;
        }
        if (!contact && /^\d+$/.test(title.trim())) {
          contact = contactByServerId.get(title.trim()) || null;
        }
        if (!contact) {
          contact = contactByName.get(title.trim().toLowerCase()) || null;
        }
        if (contact) {
          const canonicalKey = dmConvoKeyForContact(contact);
          if (canonicalKey.startsWith("dm:uid:")) {
            key = canonicalKey;
            m.convoKey = key;
          }
          if (contact.displayName && (/^\d+$/.test(title.trim()) || /^dm:\d+$/.test(key))) {
            title = contact.displayName;
            if (!key.startsWith("dm:uid:")) {
              key = canonicalKey;
              m.convoKey = key;
            }
            m.peerName = contact.displayName;
            if (!m.isOutgoing && /^\d+$/.test(String(m.from || "").trim())) m.from = contact.displayName;
            if (m.isOutgoing && /^\d+$/.test(String(m.to || "").trim())) m.to = contact.displayName;
          }
        }
      }
      let entry = map.get(key);
      if (!entry) {
        const room = isRoom ? roomByKey.get(key) : null;
        const leftRooms = Array.isArray(state.config.leftRooms) ? state.config.leftRooms : [];
        if (isRoom && ((room && room.isActive === false) || leftRooms.some((lr) => lr.toLowerCase() === key.toLowerCase()))) continue;
        entry = {
          key,
          chatKey: room ? (room.key || room.newKey || "") : contact ? (contact.userKey || "") : (m.chatKey || ""),
          serverUserId: !isRoom ? (contact ? Number(contact.serverUserId || 0) : Number(m.userId || 0)) : 0,
          title: room ? room.name : contact ? contact.displayName : title,
          isRoom,
          group: contact ? contact.groupName : m.peerGroup || "",
          status: contact ? contact.status : m.peerStatus || "",
          personalMessage: contact ? contact.personalMessage : "",
          pinMessage: room ? room.pinMessage : contact ? contact.pinMessage : "",
          members: room ? room.members || [] : [],
          allowLeave: room ? room.allowLeave !== false : true,
          participants: new Set(),
          lastMsg: m,
          lastIndex: i,
          count: 0,
          starredCount: 0,
        };
        if (room && Array.isArray(room.members)) {
          for (const mem of room.members) {
            const dn = (mem.displayName || "").trim();
            if (dn && dn.toLowerCase() !== selfLow) entry.participants.add(dn);
          }
        }
        map.set(key, entry);
      }
      if (isRoom) {
        // Resolve raw bare JIDs like "88@a" or numeric IDs on group messages to real contact names
        if (!m.isOutgoing && m.from) {
          const rawFrom = String(m.from).trim();
          const bareFrom = rawFrom.toLowerCase();
          const numMatch = rawFrom.match(/^(\d+)(?:@|$)/);
          const resolved = contactByBare.get(bareFrom) || (numMatch ? contactByServerId.get(numMatch[1]) : null);
          if (resolved && resolved.displayName) {
            m.from = resolved.displayName;
          }
        }
        // If room has no directory title yet, adopt a clean outgoing room name (m.to) rather than mixing it with participants
        if (looksLikeRawGroupKey(entry.title) && m.isOutgoing && m.to && !looksLikeRawGroupKey(m.to)) {
          const cleanTo = String(m.to).trim();
          if (cleanTo && cleanTo.toLowerCase() !== selfLow && !/,\s*\d+@/.test(cleanTo)) {
            entry.title = cleanTo;
          }
        }
        const addNames = (raw) => {
          if (!raw) return;
          for (const part of String(raw).split(/[,;]+/)) {
            const n = part.trim();
            if (!n || n.toLowerCase() === selfLow || n.toLowerCase() === "system" || looksLikeRawGroupKey(n)) continue;
            entry.participants.add(n);
          }
        };
        addNames(m.from);
        addNames(m.ccName);
      }
      entry.lastMsg = m;
      entry.lastIndex = i;
      entry.count++;
      if (m.isStarred) entry.starredCount++;
    }

    // For unnamed ad-hoc groups whose title is a raw key, display participant names cleanly
    for (const entry of map.values()) {
      if (entry.isRoom && looksLikeRawGroupKey(entry.title)) {
        const names = Array.from(entry.participants || []);
        if (names.length > 0) {
          entry.title = names.length <= 3
            ? names.join(", ")
            : `${names.slice(0, 3).join(", ")} +${names.length - 3}`;
        } else {
          entry.title = "Group Chat";
        }
      }
    }

    // Ensure active chatrooms appear even with 0 messages in loaded months
    for (const r of state.chatrooms) {
      const key = "room:" + (r.key || r.newKey);
      if (!map.has(key) && r.isActive) {
        map.set(key, {
          key,
          chatKey: r.key || r.newKey || "",
          title: r.name || r.key,
          isRoom: true,
          group: "",
          status: "",
          personalMessage: "",
          pinMessage: r.pinMessage || "",
          members: r.members || [],
          allowLeave: r.allowLeave !== false,
          lastMsg: null,
          lastIndex: -1,
          count: 0,
          starredCount: 0,
        });
      }
    }

    const list = Array.from(map.values()).sort((a, b) => {
      const pa = isConvoPinned(a.key) ? 1 : 0;
      const pb = isConvoPinned(b.key) ? 1 : 0;
      if (pa !== pb) return pb - pa;
      return b.lastIndex - a.lastIndex;
    });
    const byKey = new Map();
    for (const c of list) byKey.set(c.key, c);
    convoCache = {
      epoch: convoCacheEpoch,
      msgs,
      msgLen: msgs.length,
      lastRef,
      contacts: state.contacts,
      chatrooms: state.chatrooms,
      pinnedRef,
      leftRef,
      list,
      byKey,
    };
    return list;
  }

  function getActiveConversationObj() {
    if (!state.activeConvo) return null;
    buildConversations();
    const found = convoCache && convoCache.byKey.get(state.activeConvo);
    if (found) return found;
    if (state.activeConvo.startsWith("dm:")) {
      const contact = findContactForDmKey(state.activeConvo);
      if (contact) {
        const canonicalKey = dmConvoKeyForContact(contact);
        const byCanonical = convoCache && convoCache.byKey.get(canonicalKey);
        if (byCanonical) return byCanonical;
        return {
          key: canonicalKey,
          chatKey: contact.userKey || "",
          serverUserId: Number(contact.serverUserId || 0),
          title: contact.displayName,
          isRoom: false,
          group: contact.groupName || "",
          status: contact.status || "",
          personalMessage: contact.personalMessage || "",
          pinMessage: contact.pinMessage || "",
          members: [],
          lastMsg: null,
          count: 0,
        };
      }
    }
    if (state.activeConvo.startsWith("room:")) {
      const rk = state.activeConvo.slice(5).toLowerCase();
      const room = (state.chatrooms || []).find(
        (r) =>
          r &&
          ((r.key || "").toLowerCase() === rk ||
            (r.newKey || "").toLowerCase() === rk)
      );
      if (room) {
        return {
          key: state.activeConvo,
          chatKey: room.key || room.newKey || rk,
          title: room.name || room.key || room.newKey || rk,
          isRoom: true,
          group: "",
          status: "",
          personalMessage: "",
          pinMessage: room.pinMessage || "",
          members: room.members || [],
          allowLeave: room.allowLeave !== false,
          lastMsg: null,
          count: 0,
        };
      }
    }
    return null;
  }

  function formatLoginError(raw) {
    const s = String(raw || "").replace(/^Error:\s*/i, "").trim();
    if (!s) return "Sign-in failed. Please try again.";
    const low = s.toLowerCase();
    if (low.includes("not-authorized") || low.includes("invalid") || low.includes("incorrect") || low.includes("wrong password") || low.includes("credentials")) {
      return "Incorrect username or password. Please check your credentials and try again.";
    }
    if (low.includes("timeout") || low.includes("deadline exceeded")) {
      return "Connection timed out. Check the server IP/port and make sure you're on the right network or VPN.";
    }
    if (low.includes("refused")) {
      return "Connection refused by server. Verify the server host and port (default 15121).";
    }
    if (low.includes("no such host") || low.includes("lookup")) {
      return "Server host could not be found. Check the IP address or hostname.";
    }
    if (low.includes("resource bind") || low.includes("active elsewhere")) {
      return "Server rejected login — this account may already be active on another session.";
    }
    if (low === "eof" || low.includes("unexpected eof") || low.includes("forcibly closed")) {
      return "Server closed the connection unexpectedly. Verify the host/port and try again.";
    }
    return s;
  }

  function showLoginBanner(text, isInfo = false) {
    const el = $("loginError");
    if (!el) return;
    el.textContent = text;
    el.classList.remove("hidden", "info", "shake");
    if (isInfo) {
      el.classList.add("info");
    } else {
      void el.offsetWidth;
      el.classList.add("shake");
    }
  }

  function renderAuthView() {
    const a = state.auth || {};
    const loggedIn = Boolean(a.authenticated);
    const wasHidden = $("appShell").classList.contains("hidden");
    $("loginScreen").classList.toggle("hidden", loggedIn);
    $("appShell").classList.toggle("hidden", !loggedIn);

    const ver = "v" + ((state.status && state.status.version) || "0.2.0").replace(/^v/, "");
    $("loginVersionBadge").textContent = ver;

    if (!loggedIn) {
      if (a.host) {
        const port = Number(a.port) || 15121;
        $("loginHost").value = port !== 15121 && !a.host.includes(":") ? `${a.host}:${port}` : a.host;
      } else if (!$("loginHost").value) {
        $("loginHost").value = "127.0.0.1";
      }
      if (a.username && !$("loginUser").value) $("loginUser").value = a.username;
      $("loginRemember").checked = a.remember !== false;
      const submitBtn = $("loginSubmitBtn");
      const submitLabel = $("loginSubmitLabel");
      const spinner = $("loginSpinner");
      if (submitBtn) {
        submitBtn.disabled = Boolean(a.autoLoggingIn);
        submitBtn.classList.toggle("loading", Boolean(a.autoLoggingIn));
      }
      if (submitLabel) {
        submitLabel.textContent = a.autoLoggingIn ? "Signing in…" : "Sign In";
      }
      if (spinner) {
        spinner.classList.toggle("hidden", !a.autoLoggingIn);
      }
      if (a.error && !a.autoLoggingIn) {
        showLoginBanner(formatLoginError(a.error), false);
      } else if (a.autoLoggingIn) {
        showLoginBanner(a.error || "Signing in automatically with saved credentials…", true);
      } else {
        $("loginError").classList.add("hidden");
      }
      if (!a.autoLoggingIn) {
        setTimeout(() => {
          if (!$("loginHost").value) $("loginHost").focus();
          else if (!$("loginUser").value) $("loginUser").focus();
          else $("loginPass").focus();
        }, 30);
      }
    } else {
      $("settingsAccountTitle").textContent = a.displayName || a.username || "Signed in";
      $("settingsAccountSub").textContent = `${a.myJid || a.username} · ${a.host}:${a.port || 15121}`;
      if (wasHidden) {
        state.pinBottom = true;
        scrollToBottom(false);
        setTimeout(() => {
          if (state.pinBottom) scrollToBottom(false);
        }, 80);
      }
    }
  }

  function renderStatus() {
    const s = state.status || {};
    const dot = $("statusDot");
    dot.className = "live-dot " + (s.connected ? "connected" : s.error ? "error" : "");
    dot.title = s.connected ? `Connected · ${s.activeTable || ""}` : s.error || "Disconnected";

    $("statusSub").textContent = s.connected
      ? `${s.serverAddr || "Connected"}`
      : s.error
        ? "Disconnected"
        : "Connecting…";

    $("versionBadge").textContent = "v" + (s.version || "0.2.0").replace(/^v/, "");

    const meName = s.selfName || state.auth.displayName || state.auth.username || "Me";
    const selfContact = (state.contacts || []).find((c) => {
      const ck = (c.userKey || "").toLowerCase().split("/")[0];
      const myJ = (state.auth?.myJid || "").toLowerCase().split("/")[0];
      return (myJ && ck === myJ) || (meName && (c.displayName || "").toLowerCase() === meName.toLowerCase());
    });
    const meAvatar = (selfContact && selfContact.avatarUrl) || getContactAvatar(meName);
    $("myAvatarInitials").innerHTML = meAvatar ? `<img src="${esc(meAvatar)}" alt="" />` : esc(initials(meName));
    $("statusPopoverUser").textContent = `${meName} · ${normalizeStatusLabel(s.myStatus || "Online")}`;
    const mySc = statusClass(s.myStatus || "Online");
    $("myStatusDot").className = `avatar-presence ${mySc}`;
    const pmNote = (s.personalMessage || (selfContact && selfContact.personalMessage) || "").trim();
    $("myStatusBtn").title = pmNote
      ? `${meName} (${normalizeStatusLabel(s.myStatus || "Online")}) — "${pmNote}"`
      : `${meName} (${normalizeStatusLabel(s.myStatus || "Online")}) — Click to change status`;
    if ($("personalMsgInput") && document.activeElement !== $("personalMsgInput")) {
      $("personalMsgInput").value = pmNote;
    }

    const errBanner = $("errorBanner");
    if (s.error && !s.connected) {
      const friendlyErr = typeof formatLoginError === "function" ? formatLoginError(s.error) : s.error;
      errBanner.innerHTML = `<span class="error-banner-text">${esc(friendlyErr)}</span><button type="button" class="error-reconnect-btn" id="errorReconnectBtn">Reconnect</button>`;
      const rBtn = $("errorReconnectBtn");
      if (rBtn) {
        rBtn.onclick = () => {
          rBtn.disabled = true;
          rBtn.textContent = "Reconnecting…";
          api()?.TriggerReconnect?.();
        };
      }
      errBanner.classList.remove("hidden");
    } else {
      errBanner.classList.add("hidden");
    }
  }

  function renderUpdateIndicators() {
    const u = state.update;
    const has = Boolean(u && u.hasUpdate);
    $("railUpdateDot").classList.toggle("hidden", !has);
    $("topUpdateBtn").classList.toggle("hidden", !has);
    if (has) {
      $("topUpdateLabel").textContent = `Update v${u.latestVersion}`;
    }
  }

  function renderSidebar() {
    const q = state.search.trim().toLowerCase();
    const convos = buildConversations(false);

    // Update total unread badge on rail
    let totalUnread = 0;
    for (const v of state.unreadByConvo.values()) totalUnread += v;
    const badge = $("totalUnreadBadge");
    badge.textContent = totalUnread > 99 ? "99+" : String(totalUnread);
    badge.classList.toggle("hidden", totalUnread === 0);

    $("sidebarTitle").textContent = TAB_TITLES[state.tab] || "Messages";
    $("unreadOnlyBtn").classList.toggle("active", state.unreadOnly);
    $("unreadOnlyBtn").classList.toggle("hidden", state.tab === "directory" || state.tab === "starred");
    if ($("newGroupBtn")) $("newGroupBtn").classList.toggle("hidden", state.tab !== "rooms");
    $("onlineOnlyBtn").classList.toggle("hidden", state.tab !== "directory");
    $("onlineOnlyBtn").classList.toggle("active", state.onlineOnly);

    if (state.tab === "directory") {
      renderRecentTabs(convos);
      const visibleContacts = state.contacts.filter((c) => !c.isHidden);
      const onlineTotal = visibleContacts.filter((c) => Boolean(statusClass(c.status))).length;
      $("onlineOnlyBtn").textContent = state.onlineOnly ? `Online (${onlineTotal})` : `All (${visibleContacts.length})`;

      const people = visibleContacts.filter((c) => {
        if (state.onlineOnly && !statusClass(c.status)) return false;
        if (!q) return true;
        return (
          (c.displayName || "").toLowerCase().includes(q) ||
          (c.groupName || "").toLowerCase().includes(q) ||
          (c.email || "").toLowerCase().includes(q)
        );
      });

      if (!people.length) {
        $("convoList").innerHTML = `<div class="sidebar-empty">${
          q
            ? `No contacts match "${esc(state.search)}"`
            : state.onlineOnly
              ? `No contacts online right now`
              : `No contacts available`
        }</div>`;
        return;
      }

      // Segregate by role / department (groupName)
      const groups = new Map();
      for (const c of people) {
        const role = (c.groupName || "").trim() || "General";
        if (!groups.has(role)) groups.set(role, []);
        groups.get(role).push(c);
      }
      const sortedRoles = Array.from(groups.keys()).sort((a, b) => {
        if (a === "General") return 1;
        if (b === "General") return -1;
        return a.localeCompare(b);
      });

      const chunks = [];
      for (const role of sortedRoles) {
        const list = groups.get(role).sort((a, b) => {
          const oa = statusClass(a.status) ? 0 : 1;
          const ob = statusClass(b.status) ? 0 : 1;
          if (oa !== ob) return oa - ob;
          return (a.displayName || "").localeCompare(b.displayName || "");
        });
        chunks.push(
          `<div class="dir-group-header"><span>${esc(role)}</span><span class="dir-group-count">${list.length}</span></div>`
        );
        for (const c of list) {
          const key = dmConvoKeyForContact(c);
          const active = state.activeConvo === key ? "active" : "";
          const unread = state.unreadByConvo.get(key) || 0;
          const [fg, bg] = hashColor(c.displayName);
          const sc = statusClass(c.status);
          chunks.push(`
            <button class="convo-row ${active}" data-convo="${esc(key)}">
              <div class="avatar-wrap">
                <div class="avatar" style="color:${fg};background:${bg};">${avatarInner(c.displayName, false, c.avatarUrl)}</div>
                ${sc ? `<span class="avatar-presence ${sc}"></span>` : ""}
              </div>
              <div class="convo-main">
                <div class="convo-top">
                  <span class="convo-title">${esc(c.displayName)}</span>
                  ${unread > 0 ? `<span class="unread-badge">${unread}</span>` : ""}
                </div>
                <div class="convo-bottom">
                  <span class="convo-preview">${esc(c.personalMessage || normalizeStatusLabel(c.status) || "Offline")}</span>
                </div>
              </div>
            </button>`);
        }
      }
      $("convoList").innerHTML = chunks.join("");
      return;
    }

    if (state.tab === "starred") {
      renderRecentTabs(convos);
      const convoTitleMap = new Map(convos.map((c) => [c.key, c]));
      const starredMsgs = state.messages
        .filter((m) => {
          if (!m.isStarred) return false;
          if (!q) return true;
          const body = cleanBody(m).toLowerCase();
          const cObj = convoTitleMap.get(messageConvoKey(m));
          return (
            body.includes(q) ||
            (m.from || "").toLowerCase().includes(q) ||
            (m.fileName || "").toLowerCase().includes(q) ||
            (cObj && cObj.title.toLowerCase().includes(q))
          );
        })
        .slice()
        .reverse();

      if (!starredMsgs.length) {
        $("convoList").innerHTML = `<div class="sidebar-empty">${
          q
            ? `No starred messages match "${esc(state.search)}"`
            : "No starred messages yet — click ⋯ (or right-click) on any message and choose Star Message."
        }</div>`;
        return;
      }

      $("convoList").innerHTML = starredMsgs
        .map((m) => {
          const key = messageConvoKey(m);
          const cObj = convoTitleMap.get(key);
          const title = cObj ? cObj.title : m.from || "Chat";
          const isRoom = key.startsWith("room:");
          const [fg, bg] = hashColor(title);
          const body = cleanBody(m) || (m.fileName ? `📎 ${m.fileName}` : "Message");
          const stamp = formatShortStamp(m.date, m.time);
          const msgKey = `${m.table}:${m.logId}`;
          return `
            <button class="convo-row ${state.activeConvo === key ? "active" : ""}" data-convo="${esc(key)}" data-jump-id="${esc(m.messageId || "")}" data-jump-key="${esc(msgKey)}">
              <div class="avatar-wrap">
                <div class="avatar" style="color:${fg};background:${bg};">${avatarInner(title, isRoom)}</div>
              </div>
              <div class="convo-main">
                <div class="convo-top">
                  <span class="convo-title">★ ${esc(title)}</span>
                  <span class="convo-time">${esc(stamp)}</span>
                </div>
                <div class="convo-bottom">
                  <span class="convo-preview">${esc((m.isOutgoing ? "You: " : `${m.from}: `) + body)}</span>
                </div>
              </div>
            </button>`;
        })
        .join("");
      return;
    }

    const filtered = convos.filter((c) => {
      if (state.tab === "rooms" && !c.isRoom) return false;
      if (state.unreadOnly && !(state.unreadByConvo.get(c.key) > 0)) return false;
      if (!q) return true;
      const preview = c.lastMsg ? cleanBody(c.lastMsg).toLowerCase() : "";
      return (
        c.title.toLowerCase().includes(q) ||
        c.group.toLowerCase().includes(q) ||
        preview.includes(q)
      );
    });

    const activeRows = [];
    const archivedRows = [];
    for (const c of filtered) {
      if (state.tab === "all" && isConvoArchived(c.key)) archivedRows.push(c);
      else activeRows.push(c);
    }

    if (!activeRows.length && !archivedRows.length) {
      $("convoList").innerHTML = `<div class="sidebar-empty">${
        state.unreadOnly ? "All caught up — no unread chats" : "No matching conversations"
      }</div>`;
      renderRecentTabs(convos);
      return;
    }

    const renderConvoRowHtml = (c) => {
      const active = state.activeConvo === c.key ? "active" : "";
      const unread = state.unreadByConvo.get(c.key) || 0;
      const [fg, bg] = hashColor(c.title);
      const sc = !c.isRoom ? statusClass(c.status) : "";
      const notifyMode = getConvoNotifyMode(c.key);
      let notifyFlagHtml = "";
      if (notifyMode === "muted") {
        const until = Number(state.config.convoMuteUntil?.[c.key] || 0);
        const rem = until > 0 ? formatMuteRemaining(until) : "";
        const tip = rem ? `Muted (${rem})` : "Muted";
        notifyFlagHtml = `<span class="convo-flag convo-flag-muted" title="${esc(tip)}">🔇</span>`;
      } else if (notifyMode === "mentions") {
        notifyFlagHtml = `<span class="convo-flag convo-flag-mentions" title="Mentions only">@</span>`;
      }
      let preview = "No messages yet";
      let stamp = "";
      if (c.lastMsg) {
        const body = cleanBody(c.lastMsg);
        const prefix = c.lastMsg.isOutgoing
          ? "You: "
          : c.isRoom
            ? `${c.lastMsg.from}: `
            : "";
        preview = body
          ? prefix + body
          : c.lastMsg.fileName
            ? `${prefix}📎 ${c.lastMsg.fileName}`
            : c.lastMsg.isVoiceCall
              ? `${prefix}Voice call`
              : "Message";
        stamp = formatShortStamp(c.lastMsg.date, c.lastMsg.time);
      }

      return `
        <button class="convo-row ${active} ${unread > 0 ? "unread" : ""}" data-convo="${esc(c.key)}">
          <div class="avatar-wrap">
            <div class="avatar" style="color:${fg};background:${bg};">
              ${avatarInner(c.title, c.isRoom)}
            </div>
            ${sc ? `<span class="avatar-presence ${sc}"></span>` : ""}
          </div>
          <div class="convo-main">
            <div class="convo-top">
              <span class="convo-title">${esc(c.title)}</span>
              <span class="convo-time">${esc(stamp)}</span>
            </div>
            <div class="convo-bottom">
              <span class="convo-preview">${esc(preview)}</span>
              <span class="convo-badges">
                ${isConvoPinned(c.key) ? `<span class="convo-flag" title="Pinned">📌</span>` : ""}
                ${notifyFlagHtml}
                ${unread > 0 ? `<span class="unread-pill">${unread}</span>` : ""}
              </span>
            </div>
          </div>
        </button>`;
    };

    let listHtml = activeRows.map(renderConvoRowHtml).join("");
    if (archivedRows.length > 0) {
      const expanded = Boolean(state.archivedExpanded || q);
      listHtml += `
        <button type="button" class="archived-toggle-row ${expanded ? "open" : ""}" data-toggle-archived="1" aria-expanded="${expanded ? "true" : "false"}">
          <span class="archived-toggle-left">
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="21 8 21 21 3 21 3 8"/><rect x="1" y="3" width="22" height="5"/><line x1="10" y1="12" x2="14" y2="12"/></svg>
            <span>Archived (${archivedRows.length})</span>
          </span>
          <span class="archived-chevron">▸</span>
        </button>
        ${expanded ? `<div class="archived-convo-list">${archivedRows.map(renderConvoRowHtml).join("")}</div>` : ""}`;
    }
    $("convoList").innerHTML = listHtml;
    renderRecentTabs(convos);
  }

  function parsePinMessage(raw) {
    const s = String(raw || "").trim();
    if (!s) return null;
    if (s.startsWith("{")) {
      try {
        const obj = JSON.parse(s);
        if (obj && typeof obj === "object") {
          const unescPin = (s) => String(s || "").replace(/&lt;/g, "<").replace(/&gt;/g, ">");
          const text = unescPin(obj.Message || obj.message || "").trim();
          const sender = unescPin(obj.DisplayName || obj.displayName || "").trim();
          const msgId = String(obj.MessageID || obj.messageId || "").trim();
          const date = String(obj.Date || obj.date || obj.MessageDate || obj.messageDate || "").trim();
          if (text || msgId) {
            return { text: text || "Pinned message", sender, msgId, date, userId: Number(obj.UserID || 0) };
          }
        }
      } catch (_) {}
    }
    return { text: s, sender: "", msgId: "", date: "", userId: 0 };
  }

  async function jumpToPinnedMessage(pin) {
    if (!pin) return;
    if (pin.msgId) {
      const findInDom = () => document.querySelector(`.msg-group[data-msg-id="${CSS.escape(pin.msgId)}"]`);
      if (findInDom()) {
        jumpToMessage(pin.msgId, "");
        return;
      }
      // If pinned message is from an older unloaded month, load older months until found
      let guard = 0;
      while (!findInDom() && state.loadedMonths.length < state.availableMonths.length && guard < 18) {
        guard++;
        try {
          const data = await api().LoadOlderMonth();
          if (data) hydrate(data, false);
          else break;
        } catch (_) {
          break;
        }
        if (findInDom()) {
          jumpToMessage(pin.msgId, "");
          return;
        }
      }
      if (pin.date && /^\d{4}-\d{2}-\d{2}/.test(pin.date)) {
        await jumpToDate(pin.date.slice(0, 10));
        return;
      }
      showToast("Pinned message is not in loaded history", "info", 2200);
      return;
    }
    if (pin.date && /^\d{4}-\d{2}-\d{2}/.test(pin.date)) {
      await jumpToDate(pin.date.slice(0, 10));
    }
  }

  async function pinOrUnpinMessage(m, unpin = false) {
    const cur = getActiveConversationObj();
    if (!cur) return;
    try {
      const payload = {
        targetName: cur.title || "",
        targetKey: cur.chatKey || (cur.isRoom ? String(cur.key || "").replace(/^room:/, "") : ""),
        isRoom: Boolean(cur.isRoom),
        unpin: Boolean(unpin),
      };
      if (!unpin && m) {
        let body = cleanBody(m) || "";
        if (m.isFile) {
          if (!body && m.fileName) body = m.fileName;
          if (m.fileDescription) body = `${body}, ${m.fileDescription}`;
        }
        const sender = m.isOutgoing ? (state.status.selfName || state.auth.displayName || "You") : (m.from || m.peerName || "");
        payload.messageId = m.messageId || "";
        payload.message = body;
        payload.displayName = sender;
        payload.userId = Number(m.userId || 0);
        if (m.date && m.time) payload.date = `${m.date} ${m.time}`;
      }
      await api().PinMessage(payload);
      showToast(unpin ? "Message unpinned" : "Message pinned", "success", 1600);
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3200);
    }
  }

  function openJumpDateModal(initialDate = "") {
    if (!state.auth.authenticated || !state.activeConvo) {
      showToast("Open a conversation first", "info", 1800);
      return;
    }
    const inp = $("jumpDateInput");
    if (!inp) return;
    const today = new Date();
    const pad = (n) => String(n).padStart(2, "0");
    const todayStr = `${today.getFullYear()}-${pad(today.getMonth() + 1)}-${pad(today.getDate())}`;
    inp.max = todayStr;
    inp.value = /^\d{4}-\d{2}-\d{2}$/.test(initialDate) ? initialDate : todayStr;
    const hint = $("jumpDateHint");
    if (hint) {
      const avail = state.availableMonths.length;
      hint.textContent = avail > 1
        ? `Pick any date (${avail} months available · Ctrl+G)`
        : "Pick a date to jump in this conversation (Ctrl+G)";
    }
    $("jumpDateBackdrop").classList.remove("hidden");
    inp.focus();
  }

  function closeJumpDateModal() {
    $("jumpDateBackdrop")?.classList.add("hidden");
  }

  async function jumpToDate(isoDate) {
    const target = String(isoDate || "").trim().slice(0, 10);
    if (!/^\d{4}-\d{2}-\d{2}$/.test(target) || !state.activeConvo) return;
    const targetTable = "M" + target.slice(0, 4) + target.slice(5, 7);
    const hasMonthOnDisk = state.availableMonths.includes(targetTable);
    let guard = 0;
    while (
      state.loadedMonths.length < state.availableMonths.length &&
      guard < 24 &&
      ((hasMonthOnDisk && !state.loadedMonths.includes(targetTable)) ||
        (!hasMonthOnDisk && state.loadedMonths.length > 0 && state.loadedMonths[0] > targetTable))
    ) {
      guard++;
      try {
        const data = await api().LoadOlderMonth();
        if (data) hydrate(data, false);
        else break;
      } catch (_) {
        break;
      }
    }
    const visible = getVisibleMessages();
    if (!visible.length) {
      showToast("No messages in this conversation", "info", 2000);
      return;
    }
    // Find first message on or after target date; if none, fall back to closest earlier message
    let hit = visible.find((m) => (m.date || "") >= target);
    if (!hit) {
      for (let i = visible.length - 1; i >= 0; i--) {
        if ((visible[i].date || "") <= target) {
          hit = visible[i];
          break;
        }
      }
    }
    if (!hit) hit = visible[0];
    closeJumpDateModal();
    setTimeout(() => {
      jumpToMessage(hit.messageId || "", `${hit.table}:${hit.logId}`);
    }, 30);
  }

  function renderHeader() {
    const cur = getActiveConversationObj();
    const presence = $("headerPresence");
    const presenceDot = $("headerPresenceDot");
    const pinBanner = $("pinBanner");

    if (!cur) {
      $("headerTitle").textContent = "Select a conversation";
      $("headerSubtitle").textContent = "Choose a person or room from the sidebar";
      $("headerAvatar").textContent = "OP";
      $("headerAvatar").style.cssText = "";
      const hdrInfo = $("chatHeaderInfo");
      if (hdrInfo) {
        hdrInfo.classList.remove("clickable");
        hdrInfo.removeAttribute("title");
        hdrInfo.removeAttribute("role");
        hdrInfo.removeAttribute("tabindex");
      }
      $("buzzBtn")?.classList.add("hidden");
      presence.classList.add("hidden");
      presenceDot.classList.add("hidden");
      pinBanner._pinData = null;
      pinBanner.classList.add("hidden");
      $("composerInput").placeholder = "Select a conversation to message…";
      if (state.inspectorOpen) renderInspector();
      return;
    }

    const [fg, bg] = hashColor(cur.title);
    $("headerTitle").textContent = cur.title;
    const hdrInfo = $("chatHeaderInfo");
    if (hdrInfo) {
      hdrInfo.classList.add("clickable");
      hdrInfo.setAttribute("role", "button");
      hdrInfo.setAttribute("tabindex", "0");
      hdrInfo.title = cur.isRoom ? "View group members & info" : "View contact profile";
    }
    $("headerAvatar").innerHTML = avatarInner(cur.title, cur.isRoom);
    $("headerAvatar").style.color = fg;
    $("headerAvatar").style.background = bg;

    const subParts = [];
    if (cur.isRoom) {
      const activeMembers = (cur.members || []).filter((m) => m.isActive !== false && m.displayName);
      if (activeMembers.length) {
        const names = activeMembers.slice(0, 4).map((m) => m.displayName.split(" ")[0]);
        const extra = activeMembers.length > 4 ? ` +${activeMembers.length - 4}` : "";
        subParts.push(`${activeMembers.length} members · ${names.join(", ")}${extra}`);
      } else {
        subParts.push("Group chat");
      }
    } else {
      if (cur.group) subParts.push(cur.group);
      if (cur.personalMessage) subParts.push(cur.personalMessage);
    }
    $("headerSubtitle").textContent = subParts.join(" · ") || "Direct message";

    const statusLabel = !cur.isRoom ? normalizeStatusLabel(cur.status) : "";
    const sc = statusLabel ? statusClass(statusLabel) : "";
    if (statusLabel && !cur.isRoom) {
      presence.textContent = statusLabel;
      presence.className = `presence-pill ${sc}`;
      presence.classList.remove("hidden");
      if (sc) {
        presenceDot.className = `avatar-presence ${sc}`;
        presenceDot.classList.remove("hidden");
      } else {
        presenceDot.classList.add("hidden");
      }
    } else {
      presence.classList.add("hidden");
      presenceDot.classList.add("hidden");
    }

    $("buzzBtn").classList.toggle("hidden", cur.isRoom);

    const parsedPin = parsePinMessage(cur.pinMessage);
    if (parsedPin) {
      const metaParts = ["Pinned"];
      if (parsedPin.sender) metaParts.push(`by ${parsedPin.sender}`);
      if (parsedPin.date) metaParts.push(parsedPin.date.slice(0, 10));
      const metaEl = $("pinBannerMeta");
      if (metaEl) metaEl.textContent = metaParts.join(" · ");
      $("pinBannerText").textContent = parsedPin.text;
      pinBanner._pinData = parsedPin;
      pinBanner.classList.remove("hidden");
    } else {
      pinBanner._pinData = null;
      pinBanner.classList.add("hidden");
    }

    $("composerInput").placeholder = `Message ${cur.isRoom ? "#" : ""}${cur.title}…`;
    if (state.inspectorOpen) renderInspector();
  }

  function cleanDisplayFileName(rawName) {
    const s = String(rawName || "File");
    // Strip leading 13-digit epoch timestamp prefix added on pasted/saved files (e.g. 1796647174708_audit.md)
    return s.replace(/^\d{10,14}_/, "");
  }

  async function hydrateInspectorMedia() {
    // Inspector thumbnails stream directly via /om-media?p=...&w=240 with loading="lazy".
  }

  function getFileTypeIconMeta(fileName) {
    const clean = cleanDisplayFileName(fileName || "");
    const lower = clean.toLowerCase();
    const base = lower.split(/[\\/]/).pop() || "";
    let ext = "";
    if (base === "dockerfile") ext = "dock";
    else if (base === "makefile") ext = "make";
    else if (base.startsWith(".env")) ext = "env";
    else {
      const idx = base.lastIndexOf(".");
      if (idx > 0 && idx < base.length - 1) ext = base.slice(idx + 1);
    }

    const icons = {
      code: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/></svg>`,
      braces: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5a2 2 0 0 0 2 2h1"/><path d="M16 3h1a2 2 0 0 1 2 2v5a2 2 0 0 0 2 2 2 2 0 0 0-2 2v5a2 2 0 0 1-2 2h-1"/></svg>`,
      terminal: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/></svg>`,
      db: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"/><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"/></svg>`,
      doc: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>`,
      sheet: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2"/><line x1="3" y1="9" x2="21" y2="9"/><line x1="3" y1="15" x2="21" y2="15"/><line x1="9" y1="3" x2="9" y2="21"/></svg>`,
      slide: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="3" width="20" height="14" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>`,
      archive: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M21 8v13H3V8"/><path d="M1 3h22v5H1z"/><path d="M10 12h4"/></svg>`,
      pkg: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M16.5 9.4 7.55 4.24"/><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/><polyline points="3.27 6.96 12 12.01 20.73 6.96"/><line x1="12" y1="22.08" x2="12" y2="12"/></svg>`,
      video: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="16" rx="2"/><polygon points="10 9 15 12 10 15 10 9"/></svg>`,
      audio: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/></svg>`,
      file: `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>`,
    };

    const label = ext ? ext.slice(0, 4).toUpperCase() : "";
    if (["js", "mjs", "cjs", "jsx"].includes(ext)) return { svg: icons.code, color: "#eab308", label };
    if (["ts", "tsx", "mts", "cts"].includes(ext)) return { svg: icons.code, color: "#3b82f6", label };
    if (ext === "go") return { svg: icons.code, color: "#06b6d4", label: "GO" };
    if (["py", "pyw", "ipynb"].includes(ext)) return { svg: icons.code, color: "#38bdf8", label: ext === "ipynb" ? "NB" : "PY" };
    if (ext === "rs") return { svg: icons.code, color: "#f97316", label: "RS" };
    if (["html", "htm", "xml", "svg"].includes(ext)) return { svg: icons.code, color: "#fb923c", label };
    if (["css", "scss", "sass", "less"].includes(ext)) return { svg: icons.code, color: "#38bdf8", label };
    if (["c", "h", "cpp", "hpp", "cc", "cs", "java", "kt", "swift", "rb", "php", "lua", "dart", "vue", "svelte", "zig"].includes(ext)) {
      return { svg: icons.code, color: "#818cf8", label };
    }
    if (["json", "jsonc", "yaml", "yml", "toml", "ini", "env", "conf", "cfg", "lock"].includes(ext)) {
      return { svg: icons.braces, color: "#10b981", label };
    }
    if (["sh", "bash", "zsh", "ps1", "bat", "cmd", "dock", "make"].includes(ext)) {
      return { svg: icons.terminal, color: "#22c55e", label };
    }
    if (["sql", "db", "db3", "sqlite", "sqlite3"].includes(ext)) {
      return { svg: icons.db, color: "#a855f7", label };
    }
    if (["md", "mdx", "rst"].includes(ext)) return { svg: icons.doc, color: "#38bdf8", label };
    if (ext === "pdf") return { svg: icons.doc, color: "#ef4444", label: "PDF" };
    if (["doc", "docx", "odt", "rtf"].includes(ext)) return { svg: icons.doc, color: "#3b82f6", label };
    if (["xls", "xlsx", "csv", "tsv", "ods"].includes(ext)) return { svg: icons.sheet, color: "#22c55e", label };
    if (["ppt", "pptx", "odp", "key"].includes(ext)) return { svg: icons.slide, color: "#f97316", label };
    if (["zip", "rar", "7z", "tar", "gz", "tgz", "bz2", "xz"].includes(ext)) return { svg: icons.archive, color: "#f59e0b", label };
    if (["exe", "msi", "apk", "dmg", "deb", "rpm", "iso", "appimage"].includes(ext)) return { svg: icons.pkg, color: "#8b5cf6", label };
    if (["mp4", "mkv", "mov", "avi", "webm", "wmv"].includes(ext)) return { svg: icons.video, color: "#ec4899", label };
    if (["mp3", "wav", "flac", "ogg", "m4a", "aac"].includes(ext)) return { svg: icons.audio, color: "#d946ef", label };
    if (["txt", "log"].includes(ext)) return { svg: icons.doc, color: "#94a3b8", label };
    return { svg: icons.file, color: "#94a3b8", label };
  }

  function normalizeSeenDate(val) {
    const s = String(val || "").trim();
    if (!s) return "";
    const lower = s.toLowerCase();
    if (
      lower === "null" ||
      lower === "0" ||
      s.startsWith("1900-01-01") ||
      s.startsWith("0001-01-01") ||
      s.startsWith("0000-00-00") ||
      s.startsWith("1970-01-01")
    ) {
      return "";
    }
    return s;
  }

  function getFileTransferStatus(m) {
    const mode = String((m && m.fileMode) || "").trim().toLowerCase();
    if (!mode || mode === "file sent" || mode === "file received" || mode === "sent" || mode === "received") {
      return { state: "ok", label: "" };
    }
    if (mode === "timeout" || mode === "timed out") {
      return { state: "failed", label: "Timed out" };
    }
    if (mode === "cancelled" || mode === "canceled") {
      return { state: "failed", label: "Cancelled" };
    }
    if (mode === "rejected") {
      return { state: "failed", label: "Rejected" };
    }
    if (mode === "failed" || mode === "error") {
      return { state: "failed", label: "Failed" };
    }
    if (mode === "pending") {
      const ts = m && m.date ? Date.parse(`${m.date}T${(m.time || "00:00:00").slice(0, 8)}`) : NaN;
      if (!isNaN(ts) && Date.now() - ts < 120000) {
        return { state: "pending", label: "Sending…" };
      }
      return { state: "failed", label: "Failed" };
    }
    return { state: "ok", label: "" };
  }

  function parseByteSize(str) {
    if (!str) return 0;
    const m = String(str).trim().match(/^([\d.]+)\s*(B|KB|MB|GB|TB)?$/i);
    if (!m) return 0;
    const val = parseFloat(m[1]) || 0;
    const unit = (m[2] || "B").toUpperCase();
    const mult = unit === "TB" ? 1e12 : unit === "GB" ? 1e9 : unit === "MB" ? 1e6 : unit === "KB" ? 1e3 : 1;
    return val * mult;
  }

  function getInspectorSortOptions(tab) {
    if (tab === "members") {
      return [
        { id: "newest", label: "Role (Owners first)" },
        { id: "name_asc", label: "Name (A → Z)" },
        { id: "name_desc", label: "Name (Z → A)" },
      ];
    }
    if (tab === "files" || tab === "media") {
      return [
        { id: "newest", label: "Newest first" },
        { id: "oldest", label: "Oldest first" },
        { id: "name_asc", label: "Name (A → Z)" },
        { id: "name_desc", label: "Name (Z → A)" },
        { id: "size_desc", label: "Largest first" },
        { id: "size_asc", label: "Smallest first" },
      ];
    }
    return [
      { id: "newest", label: "Newest first" },
      { id: "oldest", label: "Oldest first" },
      { id: "name_asc", label: "A → Z" },
      { id: "name_desc", label: "Z → A" },
    ];
  }

  function getInspectorSearchPlaceholder(tab) {
    if (tab === "media") return "Search photos…";
    if (tab === "files") return "Search files…";
    if (tab === "links") return "Search links…";
    if (tab === "starred") return "Search starred…";
    if (tab === "members") return "Search members…";
    return "Search…";
  }

  function buildInspectorData(cur) {
    const convoMsgs = state.messages.filter((m) => messageConvoKey(m) === cur.key);
    const allFiles = convoMsgs.filter((m) => m.filePath || m.isFile).slice().reverse();
    const media = allFiles.filter((m) => m.filePath && isImagePath(m.filePath || m.fileName));
    const files = allFiles.filter((m) => !(m.filePath && isImagePath(m.filePath || m.fileName)));
    const starred = convoMsgs.filter((m) => m.isStarred).slice().reverse();

    const links = [];
    const seenUrls = new Set();
    const urlRe = /https?:\/\/[^\s<>"')\]]+/gi;
    for (let i = convoMsgs.length - 1; i >= 0; i--) {
      const m = convoMsgs[i];
      const matches = cleanBody(m).match(urlRe);
      if (!matches) continue;
      for (const u of matches) {
        if (seenUrls.has(u)) continue;
        seenUrls.add(u);
        let host = u;
        try { host = new URL(u).hostname.replace(/^www\./, ""); } catch (_) {}
        links.push({ url: u, host, from: m.from, stamp: formatShortStamp(m.date, m.time), key: `${m.table}:${m.logId}` });
      }
    }

    const tabs = [
      { id: "media", label: "Media", count: media.length },
      { id: "files", label: "Files", count: files.length },
      { id: "links", label: "Links", count: links.length },
      { id: "starred", label: "Starred", count: starred.length },
    ];
    if (cur.isRoom) {
      tabs.unshift({ id: "members", label: "Members", count: cur.members.length });
    }
    if (!tabs.some((t) => t.id === state.inspectorTab)) {
      state.inspectorTab = tabs[0].id;
    }
    return { media, files, links, starred, tabs };
  }

  function getSelfRoomRole(cur) {
    if (!cur || !cur.isRoom) return "";
    const members = Array.isArray(cur.members) ? cur.members : [];
    if (!members.length) return "";
    const myBare = String(state.auth?.myJid || "").trim().toLowerCase().split("/")[0];
    const myLocal = myBare.split("@")[0];
    const selfId = /^\d+$/.test(myLocal) ? Number(myLocal) : Number(state.auth?.serverUserId || state.auth?.userId || 0);
    const selfLow = (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();
    const hit = members.find((m) => {
      if (!m) return false;
      const uid = Number(m.serverUserId || m.userId || 0);
      if (selfId > 0 && uid === selfId) return true;
      return Boolean(selfLow && (m.displayName || "").trim().toLowerCase() === selfLow);
    });
    return hit ? String(hit.role || "M").trim().toUpperCase() : "";
  }

  function renderInspectorPanel(cur, data) {
    const panel = $("inspPanel");
    if (!panel) return;
    const opts = getInspectorSortOptions(state.inspectorTab);
    if (!opts.some((o) => o.id === state.inspectorSort)) {
      state.inspectorSort = opts[0].id;
    }
    const sortBtn = $("inspSortBtn");
    if (sortBtn) {
      const activeOpt = opts.find((o) => o.id === state.inspectorSort) || opts[0];
      sortBtn.classList.toggle("active", state.inspectorSort !== "newest");
      sortBtn.title = `Sort: ${activeOpt.label}`;
    }

    const q = (state.inspectorSearch || "").trim().toLowerCase();
    const sort = state.inspectorSort;
    const cmpText = (a, b) => String(a || "").localeCompare(String(b || ""), undefined, { numeric: true, sensitivity: "base" });
    let html = "";
    let totalCount = 0;
    let filteredCount = 0;
    let shownCount = 0;

    if (state.inspectorTab === "members" && cur.isRoom) {
      totalCount = cur.members.length;
      let items = cur.members.slice();
      if (q) {
        items = items.filter((m) => {
          const roleLabel = m.role === "O" ? "owner" : m.role === "M" ? "member" : String(m.role || "member").toLowerCase();
          return (m.displayName || "").toLowerCase().includes(q) || String(m.serverUserId || "").includes(q) || roleLabel.includes(q);
        });
      }
      if (sort === "newest") {
        items.sort((a, b) => (b.role === "O" ? 1 : 0) - (a.role === "O" ? 1 : 0) || cmpText(a.displayName, b.displayName));
      } else if (sort === "name_asc") {
        items.sort((a, b) => cmpText(a.displayName, b.displayName));
      } else if (sort === "name_desc") {
        items.sort((a, b) => cmpText(b.displayName, a.displayName));
      }
      filteredCount = items.length;
      const sliced = items.slice(0, state.inspectorLimit);
      shownCount = sliced.length;
      if (!sliced.length) {
        html = `<div class="insp-empty">${q ? "No matching members" : "No members"}</div>`;
      } else {
        const selfRole = getSelfRoomRole(cur);
        const canManage = selfRole === "O" || selfRole === "A";
        const selfLow = (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();
        const myLocal = String(state.auth?.myJid || "").trim().toLowerCase().split("@")[0];
        const selfId = /^\d+$/.test(myLocal) ? Number(myLocal) : 0;
        html = sliced
          .map((m) => {
            const mRole = String(m.role || "M").trim().toUpperCase();
            const uid = Number(m.serverUserId || m.userId || 0);
            const isSelfMember = (selfId > 0 && uid === selfId) || Boolean(selfLow && (m.displayName || "").trim().toLowerCase() === selfLow);
            const canKick = canManage && !isSelfMember && mRole !== "O" && (selfRole === "O" || mRole !== "A");
            const roleLabel = mRole === "O" ? "Owner" : mRole === "A" ? "Admin" : mRole === "M" ? "Member" : (m.role || "Member");
            return `
          <div class="member-row">
            <span>${esc(m.displayName || "User #" + m.serverUserId)}</span>
            <span class="member-row-right">
              <span class="value-tag">${esc(roleLabel)}</span>
              ${canKick ? `<button type="button" class="member-kick-btn" data-kick-uid="${uid}" data-kick-name="${esc(m.displayName || "")}" title="Remove member">✕</button>` : ""}
            </span>
          </div>`;
          })
          .join("");
      }
    } else if (state.inspectorTab === "media") {
      totalCount = data.media.length;
      let items = data.media.slice();
      if (q) {
        items = items.filter((m) => {
          const fname = cleanDisplayFileName(m.fileName || (m.filePath ? m.filePath.split(/[\\/]/).pop() : "")).toLowerCase();
          return fname.includes(q) || (m.from || "").toLowerCase().includes(q) || (m.date || "").toLowerCase().includes(q);
        });
      }
      if (sort === "oldest") items.reverse();
      else if (sort === "name_asc") items.sort((a, b) => cmpText(cleanDisplayFileName(a.fileName || a.filePath), cleanDisplayFileName(b.fileName || b.filePath)));
      else if (sort === "name_desc") items.sort((a, b) => cmpText(cleanDisplayFileName(b.fileName || b.filePath), cleanDisplayFileName(a.fileName || a.filePath)));
      else if (sort === "size_desc") items.sort((a, b) => parseByteSize(b.fileSize) - parseByteSize(a.fileSize));
      else if (sort === "size_asc") items.sort((a, b) => parseByteSize(a.fileSize) - parseByteSize(b.fileSize));
      filteredCount = items.length;
      const sliced = items.slice(0, state.inspectorLimit);
      shownCount = sliced.length;
      if (!sliced.length) {
        html = `<div class="insp-empty">${q ? "No matching photos" : "No shared photos yet"}</div>`;
      } else {
        html = `<div class="insp-media-grid">` + sliced
          .map((m) => {
            const fname = cleanDisplayFileName(m.fileName || (m.filePath ? m.filePath.split(/[\\/]/).pop() : "Image"));
            return `
              <button class="insp-media-tile" data-insp-img="${esc(m.filePath)}" data-insp-img-name="${esc(fname)}" title="${esc(fname)} · ${esc(formatShortStamp(m.date, m.time))}">
                <img class="insp-media-thumb" data-img-path="${esc(m.filePath)}" src="${esc(localMediaUrl(m.filePath, 240))}" alt="${esc(fname)}" loading="lazy" decoding="async" />
              </button>`;
          })
          .join("") + `</div>`;
      }
    } else if (state.inspectorTab === "files") {
      totalCount = data.files.length;
      let items = data.files.slice();
      if (q) {
        items = items.filter((f) => {
          const rawName = (f.fileName || (f.filePath ? f.filePath.split(/[\\/]/).pop() : "")).toLowerCase();
          return rawName.includes(q) || (f.from || "").toLowerCase().includes(q) || (f.fileSize || "").toLowerCase().includes(q) || (f.date || "").toLowerCase().includes(q);
        });
      }
      if (sort === "oldest") items.reverse();
      else if (sort === "name_asc") items.sort((a, b) => cmpText(cleanDisplayFileName(a.fileName || a.filePath), cleanDisplayFileName(b.fileName || b.filePath)));
      else if (sort === "name_desc") items.sort((a, b) => cmpText(cleanDisplayFileName(b.fileName || b.filePath), cleanDisplayFileName(a.fileName || a.filePath)));
      else if (sort === "size_desc") items.sort((a, b) => parseByteSize(b.fileSize) - parseByteSize(a.fileSize));
      else if (sort === "size_asc") items.sort((a, b) => parseByteSize(a.fileSize) - parseByteSize(b.fileSize));
      filteredCount = items.length;
      const sliced = items.slice(0, state.inspectorLimit);
      shownCount = sliced.length;
      if (!sliced.length) {
        html = `<div class="insp-empty">${q ? "No matching files" : "No shared files yet"}</div>`;
      } else {
        html = sliced
          .map((f) => {
            const rawName = f.fileName || (f.filePath ? f.filePath.split(/[\\/]/).pop() : "File");
            const fname = cleanDisplayFileName(rawName);
            const sub = [f.fileSize, formatShortStamp(f.date, f.time)].filter(Boolean).join(" · ");
            const ft = getFileTypeIconMeta(fname);
            const fStatus = getFileTransferStatus(f);
            const statusSpan = fStatus.label
              ? ` · <span class="insp-file-status ${fStatus.state}">${esc(fStatus.label)}</span>`
              : "";
            const msgKey = `${f.table}:${f.logId}`;
            return `
              <div class="inspector-file-row ${f.filePath ? "" : "no-path"} ${fStatus.state === "failed" ? "failed" : ""}" ${f.filePath ? `data-insp-open="${esc(f.filePath)}"` : ""} data-insp-file-name="${esc(fname)}" data-insp-msg-key="${esc(msgKey)}" title="${esc(fname)}${f.filePath ? " — click to open, right-click for options" : ""}">
                <div class="insp-file-icon" style="--ft-color:${ft.color}">
                  ${ft.svg}
                  ${ft.label ? `<span class="insp-file-ext">${esc(ft.label)}</span>` : ""}
                </div>
                <div class="insp-file-meta">
                  <span class="inspector-file-name">${esc(fname)}</span>
                  <small>${esc(sub || "Attachment")}${statusSpan}</small>
                </div>
                ${f.filePath ? `<div class="insp-row-actions"><button class="insp-row-icon-btn" data-insp-reveal="${esc(f.filePath)}" title="Show in folder" aria-label="Show in folder"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg></button></div>` : ""}
              </div>`;
          })
          .join("");
      }
    } else if (state.inspectorTab === "links") {
      totalCount = data.links.length;
      let items = data.links.slice();
      if (q) {
        items = items.filter((l) =>
          l.host.toLowerCase().includes(q) || l.url.toLowerCase().includes(q) || (l.from || "").toLowerCase().includes(q) || (l.stamp || "").toLowerCase().includes(q)
        );
      }
      if (sort === "oldest") items.reverse();
      else if (sort === "name_asc") items.sort((a, b) => cmpText(a.host + a.url, b.host + b.url));
      else if (sort === "name_desc") items.sort((a, b) => cmpText(b.host + b.url, a.host + a.url));
      filteredCount = items.length;
      const sliced = items.slice(0, state.inspectorLimit);
      shownCount = sliced.length;
      if (!sliced.length) {
        html = `<div class="insp-empty">${q ? "No matching links" : "No shared links yet"}</div>`;
      } else {
        html = sliced
          .map(
            (l) => `
            <div class="insp-link-row" data-insp-url="${esc(l.url)}" data-insp-msg-key="${esc(l.key)}" title="${esc(l.url)}">
              <div class="insp-link-icon">
                <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
              </div>
              <div class="insp-link-main">
                <strong>${esc(l.host)}</strong>
                <span>${esc(l.url)}</span>
                <small>${esc(l.from)} · ${esc(l.stamp)}</small>
              </div>
              <div class="insp-row-actions">
                <button class="insp-row-icon-btn" data-insp-jump="${esc(l.key)}" title="Jump to message" aria-label="Jump to message">
                  <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 14 4 9 9 4"/><path d="M20 20v-7a4 4 0 0 0-4-4H4"/></svg>
                </button>
              </div>
            </div>`
          )
          .join("");
      }
    } else if (state.inspectorTab === "starred") {
      totalCount = data.starred.length;
      let items = data.starred.slice();
      if (q) {
        items = items.filter((s) =>
          cleanBody(s).toLowerCase().includes(q) || (s.fileName || "").toLowerCase().includes(q) || (s.from || "").toLowerCase().includes(q)
        );
      }
      if (sort === "oldest") items.reverse();
      else if (sort === "name_asc") items.sort((a, b) => cmpText(cleanBody(a) || a.fileName, cleanBody(b) || b.fileName));
      else if (sort === "name_desc") items.sort((a, b) => cmpText(cleanBody(b) || b.fileName, cleanBody(a) || a.fileName));
      filteredCount = items.length;
      const sliced = items.slice(0, state.inspectorLimit);
      shownCount = sliced.length;
      if (!sliced.length) {
        html = `<div class="insp-empty">${q ? "No matching starred messages" : "No starred messages in this chat"}</div>`;
      } else {
        html = sliced
          .map(
            (s) => `
            <div class="inspector-kv" style="cursor:pointer" data-insp-jump="${esc(`${s.table}:${s.logId}`)}">
              <small>★ ${esc(s.from)} · ${esc(formatShortStamp(s.date, s.time))}</small>
              <span>${esc(cleanBody(s).slice(0, 110) || s.fileName || "Message")}</span>
            </div>`
          )
          .join("");
      }
    }

    if (shownCount > 0 && (shownCount < filteredCount || (q && filteredCount !== totalCount))) {
      const note = shownCount < filteredCount
        ? `Showing ${shownCount} of ${filteredCount} · scroll for more`
        : `${filteredCount} of ${totalCount} matching`;
      html += `<div class="insp-panel-foot">${esc(note)}</div>`;
    }

    panel.dataset.inspTotal = String(filteredCount);
    releaseDetachedImages(panel);
    panel.innerHTML = html;
  }

  function renderInspector() {
    const drawer = $("inspectorDrawer");
    const shell = $("appShell");
    const btn = $("inspectorToggleBtn");
    drawer.classList.toggle("hidden", !state.inspectorOpen);
    shell.classList.toggle("with-inspector", state.inspectorOpen);
    btn.classList.toggle("active", state.inspectorOpen);
    if (!state.inspectorOpen) return;

    const cur = getActiveConversationObj();
    if (!cur) {
      state.inspectorConvoKey = "";
      state.inspectorHeroSig = "";
      $("inspectorBody").innerHTML = `<div class="sidebar-empty">Select a conversation to view shared media & files.</div>`;
      return;
    }

    const data = buildInspectorData(cur);
    const pinned = isConvoPinned(cur.key);
    const notifyMode = getConvoNotifyMode(cur.key);
    const notifyActive = notifyMode !== "all";
    const notifyLabel = notifyMode === "muted" ? "Muted" : notifyMode === "mentions" ? "Mentions" : "Mute";
    const notifyTitle = notifyMode === "muted" ? "Notification settings (Muted)" : notifyMode === "mentions" ? "Notification settings (Mentions only)" : "Notification settings";
    const selfRole = cur.isRoom ? getSelfRoomRole(cur) : "";
    const isRoomOwner = selfRole === "O";
    const isRoomAdmin = selfRole === "O" || selfRole === "A";
    const heroSig = `${cur.key}|${cur.title}|${cur.isRoom ? `${cur.members.length}|${selfRole}|${cur.allowLeave !== false}` : (cur.status || "")}`;
    const tabsHtml = data.tabs
      .map(
        (t) => `<button class="insp-tab ${state.inspectorTab === t.id ? "active" : ""}" data-insp-tab="${t.id}">${t.label}${t.count ? ` <span>${t.count}</span>` : ""}</button>`
      )
      .join("");

    if (state.inspectorConvoKey !== cur.key || state.inspectorHeroSig !== heroSig || !$("inspPanel")) {
      const [fg, bg] = hashColor(cur.title);
      const statusLabel = !cur.isRoom ? normalizeStatusLabel(cur.status) : "";
      state.inspectorConvoKey = cur.key;
      state.inspectorHeroSig = heroSig;
      const roomDangerBtns = [];
      if (cur.isRoom && cur.allowLeave !== false) {
        roomDangerBtns.push(`<button class="insp-act-btn ghost" data-insp-act="leave-room" title="Leave group chat">Leave group</button>`);
      }
      if (cur.isRoom && isRoomOwner) {
        roomDangerBtns.push(`<button class="insp-act-btn ghost danger-text" data-insp-act="delete-room" title="Delete group chat and clear local history">Delete chat</button>`);
      }
      $("inspectorBody").innerHTML = `
        <div class="inspector-hero compact">
          <div class="inspector-avatar" style="color:${fg};background:${bg};">
            ${avatarInner(cur.title, cur.isRoom)}
          </div>
          <div class="inspector-name">${esc(cur.title)}</div>
          <div class="inspector-sub">${esc(cur.isRoom ? `${cur.members.length} members` : ([cur.group, statusLabel].filter(Boolean).join(" · ") || "Direct message"))}</div>
          <div class="insp-actions">
            <button class="insp-act-btn ${pinned ? "active" : ""}" data-insp-act="pin" title="${pinned ? "Unpin" : "Pin to top"}">${pinned ? "Pinned" : "Pin"}</button>
            <button class="insp-act-btn ${notifyActive ? "active" : ""}" data-insp-act="mute" title="${notifyTitle}">${notifyLabel}</button>
            <button class="insp-act-btn" data-insp-act="search" title="Search in chat (Ctrl+F)">Search</button>
            ${cur.isRoom
              ? (isRoomAdmin
                  ? `<button class="insp-act-btn" data-insp-act="edit-room" title="Edit group photo, name, and members">Edit group</button>
                     <button class="insp-act-btn" data-insp-act="add-member" title="Invite people to this group">Invite</button>`
                  : "")
              : `<button class="insp-act-btn" data-insp-act="buzz" title="Send Buzz">Buzz</button>`}
          </div>
          <div class="insp-actions">
            <button class="insp-act-btn ghost" data-insp-act="export-md" title="Export chat as Markdown">Export MD</button>
            <button class="insp-act-btn ghost" data-insp-act="export-json" title="Export chat as JSON">Export JSON</button>
          </div>
          ${roomDangerBtns.length ? `<div class="insp-actions insp-actions-danger">${roomDangerBtns.join("")}</div>` : ""}
        </div>
        <div class="insp-tabs" id="inspTabs">${tabsHtml}</div>
        <div class="insp-toolbar">
          <div class="insp-search-wrap">
            <svg class="insp-search-icon" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
            <input class="insp-search-input" id="inspSearchInput" type="text" value="${esc(state.inspectorSearch)}" placeholder="${esc(getInspectorSearchPlaceholder(state.inspectorTab))}" autocomplete="off" spellcheck="false" />
            <button class="insp-search-clear ${state.inspectorSearch ? "" : "hidden"}" id="inspSearchClearBtn" title="Clear search" aria-label="Clear search">✕</button>
          </div>
          <button class="insp-sort-btn" id="inspSortBtn" title="Sort" aria-label="Sort">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><line x1="4" y1="6" x2="15" y2="6"/><line x1="4" y1="12" x2="12" y2="12"/><line x1="4" y1="18" x2="9" y2="18"/><polyline points="16 15 19 18 22 15"/><line x1="19" y1="6" x2="19" y2="18"/></svg>
          </button>
        </div>
        <div class="insp-panel" id="inspPanel"></div>`;

      const searchEl = $("inspSearchInput");
      if (searchEl) {
        searchEl.oninput = () => {
          state.inspectorSearch = searchEl.value;
          state.inspectorLimit = 48;
          const clearBtn = $("inspSearchClearBtn");
          if (clearBtn) clearBtn.classList.toggle("hidden", !searchEl.value);
          const activeCur = getActiveConversationObj();
          if (activeCur) renderInspectorPanel(activeCur, buildInspectorData(activeCur));
        };
      }
      const panelEl = $("inspPanel");
      if (panelEl) {
        panelEl.onscroll = () => {
          const total = parseInt(panelEl.dataset.inspTotal || "0", 10);
          if (state.inspectorLimit >= total) return;
          if (panelEl.scrollTop + panelEl.clientHeight >= panelEl.scrollHeight - 140) {
            const prevTop = panelEl.scrollTop;
            state.inspectorLimit += 48;
            const activeCur = getActiveConversationObj();
            if (activeCur) {
              renderInspectorPanel(activeCur, buildInspectorData(activeCur));
              panelEl.scrollTop = prevTop;
            }
          }
        };
      }
    } else {
      const tabsEl = $("inspTabs");
      if (tabsEl) tabsEl.innerHTML = tabsHtml;
      const pinBtn = $("inspectorBody").querySelector('[data-insp-act="pin"]');
      if (pinBtn) {
        pinBtn.classList.toggle("active", pinned);
        pinBtn.textContent = pinned ? "Pinned" : "Pin";
        pinBtn.title = pinned ? "Unpin" : "Pin to top";
      }
      const muteBtn = $("inspectorBody").querySelector('[data-insp-act="mute"]');
      if (muteBtn) {
        muteBtn.classList.toggle("active", notifyActive);
        muteBtn.textContent = notifyLabel;
        muteBtn.title = notifyTitle;
      }
      const searchEl = $("inspSearchInput");
      if (searchEl) {
        searchEl.placeholder = getInspectorSearchPlaceholder(state.inspectorTab);
        if (searchEl.value !== state.inspectorSearch) searchEl.value = state.inspectorSearch;
      }
      const clearBtn = $("inspSearchClearBtn");
      if (clearBtn) clearBtn.classList.toggle("hidden", !state.inspectorSearch);
    }

    renderInspectorPanel(cur, data);
  }

  function getVisibleMessages() {
    if (!state.activeConvo) return [];
    return state.messages.filter((m) => messageConvoKey(m) === state.activeConvo);
  }

  let msgByIdCache = { msgs: null, len: -1, lastRef: null, map: new Map(), byKey: new Map() };

  function ensureMsgCaches() {
    const msgs = state.messages;
    const lastRef = msgs.length ? msgs[msgs.length - 1] : null;
    if (msgByIdCache.msgs === msgs && msgByIdCache.len === msgs.length && msgByIdCache.lastRef === lastRef) {
      return msgByIdCache;
    }
    const map = new Map();
    const byKey = new Map();
    for (const m of msgs) {
      if (m.messageId) map.set(m.messageId, m);
      byKey.set(`${m.table}:${m.logId}`, m);
    }
    msgByIdCache = { msgs, len: msgs.length, lastRef, map, byKey };
    return msgByIdCache;
  }

  function buildMsgByIdMap() {
    return ensureMsgCaches().map;
  }

  function getMessageByKey(freshKey) {
    if (!freshKey) return null;
    return ensureMsgCaches().byKey.get(freshKey) || null;
  }

  function buildMsgActionsHTML(m, freshKey, sameSender) {
    const { body: text } = parseMessageEnvelope(m);
    const dupFileLabel = Boolean((m.isFile || m.filePath) && m.fileName && text.trim() === m.fileName.trim());
    const displayText = dupFileLabel ? "" : text;
    const clock = formatClock(m.time);
    return `<div class="msg-actions">
      ${sameSender ? `<span class="hover-time">${esc(clock)}</span>` : ""}
      ${m.messageId ? `<button class="mini-action" data-react-open="${esc(freshKey)}" title="Add reaction">${ICONS.smile}</button>` : ""}
      <button class="mini-action" data-reply-key="${esc(freshKey)}" title="Quote reply">${ICONS.reply}</button>
      ${!m.isOutgoing && m.messageId
        ? (m.isAcknowledged
            ? `<button class="mini-action acked" disabled title="Acknowledged">${ICONS.ack}</button>`
            : `<button class="mini-action" data-ack-key="${esc(freshKey)}" title="Acknowledge message">${ICONS.ack}</button>`)
        : ""}
      ${!displayText && !(m.fileDescription && m.fileDescription.trim()) && m.filePath
        ? `<button class="mini-action" data-copy-file="${esc(m.filePath)}" data-copy-fallback="${esc(m.fileName || "")}" title="Copy file">${ICONS.copy}</button>`
        : `<button class="mini-action" data-copy="${esc(displayText || (m.fileDescription || "").replace(/&lt;/g, "<").replace(/&gt;/g, ">") || text || m.fileName)}" title="Copy text">${ICONS.copy}</button>`}
      <button class="mini-action" data-more-key="${esc(freshKey)}" title="More actions" aria-label="More message actions">${ICONS.more}</button>
    </div>`;
  }

  function seenReadersList(raw) {
    return Array.from(
      new Set(
        String(raw || "")
          .split(",")
          .map((s) => s.trim())
          .filter(Boolean)
      )
    );
  }

  function seenByPillHtml(readers) {
    const shown = readers.slice(0, 3);
    const stack = shown
      .map((name) => {
        const [fg, bg] = hashColor(name);
        return `<span class="seen-stack-av" style="color:${fg};background:${bg};">${avatarInner(name, false)}</span>`;
      })
      .join("");
    const extra = readers.length > 3 ? ` <span class="seen-more">+${readers.length - 3}</span>` : "";
    return `<span class="seen-stack" aria-hidden="true">${stack}</span><span class="seen-pill-label">Seen${extra}</span>`;
  }

  function applySeenByPill(el, readers) {
    el.className = "msg-status-sub seen seen-pill";
    el.removeAttribute("title");
    el.setAttribute("role", "button");
    el.setAttribute("tabindex", "0");
    el.setAttribute("aria-label", `Seen by ${readers.join(", ")}`);
    el.dataset.seenReaders = JSON.stringify(readers);
    el.innerHTML = seenByPillHtml(readers);
  }

  function clearSeenPillAttrs(el) {
    el.removeAttribute("role");
    el.removeAttribute("tabindex");
    el.removeAttribute("aria-label");
    delete el.dataset.seenReaders;
  }

  let seenReadersPopover = null;
  let seenReadersPinned = false;
  let seenReadersAnchor = null;

  function getSeenReadersPopover() {
    if (seenReadersPopover && document.body.contains(seenReadersPopover)) return seenReadersPopover;
    let el = $("seenReadersPopover");
    if (!el) {
      el = document.createElement("div");
      el.id = "seenReadersPopover";
      el.className = "seen-readers-popover hidden";
      el.setAttribute("role", "dialog");
      el.setAttribute("aria-label", "Seen by");
      document.body.appendChild(el);
    }
    seenReadersPopover = el;
    return el;
  }

  function hideSeenReadersPopover() {
    seenReadersPinned = false;
    seenReadersAnchor = null;
    if (seenReadersPopover) {
      seenReadersPopover.classList.add("hidden");
      seenReadersPopover.classList.remove("is-pinned");
    }
  }

  function showSeenReadersPopover(anchor, pinned = false) {
    let readers = [];
    try {
      readers = JSON.parse(anchor.dataset.seenReaders || "[]");
    } catch (_) {
      return;
    }
    if (!Array.isArray(readers) || !readers.length) return;
    const pop = getSeenReadersPopover();
    seenReadersAnchor = anchor;
    seenReadersPinned = Boolean(pinned);
    pop.classList.toggle("is-pinned", seenReadersPinned);
    pop.innerHTML =
      `<div class="seen-pop-head">` +
      `<div class="seen-pop-title">Seen by (${readers.length})</div>` +
      (seenReadersPinned
        ? `<button type="button" class="seen-pop-close" data-close-seen-pop="1" title="Close" aria-label="Close">✕</button>`
        : "") +
      `</div>` +
      `<div class="seen-pop-list">` +
      readers
        .map((name) => {
          const [fg, bg] = hashColor(name);
          return `<div class="seen-pop-row"><span class="seen-pop-av" style="color:${fg};background:${bg};">${avatarInner(name, false)}</span><span class="seen-pop-name">${esc(name)}</span></div>`;
        })
        .join("") +
      `</div>`;
    pop.classList.remove("hidden");
    pop.style.visibility = "hidden";
    const vp = uiViewport();
    const rect = uiRect(anchor);
    const w = pop.offsetWidth || 200;
    const h = pop.offsetHeight || 120;
    let top = rect.top - h - 8;
    if (top < 8) top = rect.bottom + 8;
    if (top + h > vp.h - 8) top = Math.max(8, vp.h - h - 8);
    let left = rect.right - w;
    left = Math.max(8, Math.min(left, vp.w - w - 8));
    pop.style.top = `${Math.round(top)}px`;
    pop.style.left = `${Math.round(left)}px`;
    pop.style.visibility = "";
  }

  function computeSeenDisplayState(messages) {
    const groupSeenByMsg = new Map();
    const seenAssigned = new Set();
    let lastOutgoing = null;
    let lastSeenOutgoing = null;
    for (let i = messages.length - 1; i >= 0; i--) {
      const m = messages[i];
      if (!m || !m.isOutgoing) continue;
      if (!lastOutgoing) lastOutgoing = m;
      if (m.isChatroom) {
        const readers = seenReadersList(m.readUsers);
        if (readers.length) {
          const latestHere = [];
          for (const r of readers) {
            const k = r.toLowerCase();
            if (!seenAssigned.has(k)) {
              seenAssigned.add(k);
              latestHere.push(r);
            }
          }
          if (latestHere.length) {
            groupSeenByMsg.set(m, latestHere);
          }
        }
      } else if (!lastSeenOutgoing) {
        if (normalizeSeenDate(m.seenDate) || normalizeSeenDate(m.messageReadDate)) {
          lastSeenOutgoing = m;
        }
      }
    }
    return { groupSeenByMsg, lastOutgoing, lastSeenOutgoing };
  }

  function buildStatusSubHTML(m, seenState) {
    if (!m || !m.isOutgoing || !seenState) return "";
    if (m.isChatroom) {
      const readers = seenState.groupSeenByMsg.get(m) || [];
      if (readers.length) {
        return `<div class="msg-status-sub seen seen-pill" role="button" tabindex="0" aria-label="Seen by ${esc(readers.join(", "))}" data-seen-readers="${esc(JSON.stringify(readers))}">${seenByPillHtml(readers)}</div>`;
      }
      if (m === seenState.lastOutgoing) {
        if (m.isDelivered) return `<div class="msg-status-sub delivered" title="Delivered to recipient"><span>✓✓ Delivered</span></div>`;
        if (m.isServerDelivered) return `<div class="msg-status-sub" title="Sent to server"><span>✓ Sent</span></div>`;
        return `<div class="msg-status-sub"><span>Sending…</span></div>`;
      }
      return "";
    }
    if (m === seenState.lastSeenOutgoing) {
      const seenRaw = normalizeSeenDate(m.seenDate) || normalizeSeenDate(m.messageReadDate);
      const timePart = seenRaw ? (seenRaw.includes(" ") ? seenRaw.split(" ").pop() : seenRaw) : "";
      const isMidnightPlaceholder = !timePart || /^00:00(:00)?$/.test(timePart.trim());
      const seenLabel = isMidnightPlaceholder ? "Seen" : `Seen ${formatClock(timePart) || seenRaw}`;
      let peerMiniAv = `<span class="st-pill-dot"></span>`;
      if (m.peerName) {
        const [pfg, pbg] = hashColor(m.peerName);
        peerMiniAv = `<span class="seen-mini-av" style="color:${pfg};background:${pbg};">${avatarInner(m.peerName, false)}</span>`;
      }
      return `<div class="msg-status-sub seen" title="${esc(`Seen ${seenRaw}`)}">${peerMiniAv}<span>${esc(seenLabel)}</span></div>`;
    }
    if (m === seenState.lastOutgoing) {
      if (m.isDelivered) return `<div class="msg-status-sub delivered" title="Delivered to recipient"><span>✓✓ Delivered</span></div>`;
      if (m.isServerDelivered) return `<div class="msg-status-sub" title="Sent to server"><span>✓ Sent</span></div>`;
      return `<div class="msg-status-sub"><span>Sending…</span></div>`;
    }
    return "";
  }

  function syncTimelineSeenIndicators() {
    const tl = $("timeline");
    if (!tl || !state.activeConvo) return;
    const allVisible = getVisibleMessages();
    if (!allVisible.length) return;
    const seenState = computeSeenDisplayState(allVisible);
    const byKey = new Map();
    for (const m of allVisible) {
      if (m.isOutgoing) byKey.set(`${m.table}:${m.logId}`, m);
    }
    const rows = tl.querySelectorAll(".msg-group.outgoing[data-msg-key]");
    for (const rowEl of rows) {
      const m = byKey.get(rowEl.dataset.msgKey);
      if (!m) continue;
      const bub = rowEl.querySelector(".bubble");
      if (bub) {
        bub.classList.remove("receipt-sending", "receipt-sent", "receipt-delivered", "receipt-seen");
        const liveSeen = normalizeSeenDate(m.seenDate) || normalizeSeenDate(m.messageReadDate) || (m.isChatroom && m.readUsers);
        if (liveSeen) bub.classList.add("receipt-seen");
        else if (m.isDelivered) bub.classList.add("receipt-delivered");
        else if (m.isServerDelivered) bub.classList.add("receipt-sent");
        else bub.classList.add("receipt-sending");
      }
      const col = rowEl.querySelector(".msg-col");
      if (!col) continue;
      const existing = col.querySelector(".msg-status-sub");
      const nextHtml = buildStatusSubHTML(m, seenState);
      if (!nextHtml) {
        if (existing) {
          if (seenReadersPopover && !seenReadersPopover.classList.contains("hidden")) hideSeenReadersPopover();
          existing.remove();
        }
        continue;
      }
      if (existing && existing.outerHTML === nextHtml) continue;
      const tmp = document.createElement("div");
      tmp.innerHTML = nextHtml;
      const nextEl = tmp.firstElementChild;
      if (existing) existing.replaceWith(nextEl);
      else col.appendChild(nextEl);
    }
  }

  function renderMessageHTML(m, idx, prev, msgById, next = null, seenState = null) {
    const day = formatDayLabel(m.date);
    const prevDay = prev ? formatDayLabel(prev.date) : "";
    const curMin = parseMinutes(m.time);
    const prevMin = prev ? parseMinutes(prev.time) : null;
    const sameSender =
      prev &&
      day === prevDay &&
      prev.from === m.from &&
      prev.isOutgoing === m.isOutgoing &&
      curMin !== null &&
      prevMin !== null &&
      Math.abs(curMin - prevMin) <= 4;

    const freshKey = `${m.table}:${m.logId}`;
    const isFresh = state.freshIds.has(freshKey);
    const [fg, bg] = hashColor(m.from);
    const clock = formatClock(m.time);
    const { body: text, quote: embeddedQuote } = parseMessageEnvelope(m);

    const groupCls = [
      "msg-group",
      m.isOutgoing ? "outgoing" : "incoming",
      sameSender ? "tight" : "",
      isFresh ? "fresh" : "",
    ].filter(Boolean).join(" ");

    const avatarHtml = sameSender
      ? ""
      : `<div class="msg-avatar" style="color:${fg};background:${bg};">${avatarInner(m.isOutgoing ? (state.status.selfName || m.from) : m.from, false)}</div>`;

    let receiptCls = "";
    let statusSubHtml = "";
    if (m.isOutgoing) {
      const seenRaw = normalizeSeenDate(m.seenDate) || normalizeSeenDate(m.messageReadDate);
      if (seenRaw || (m.isChatroom && m.readUsers)) {
        receiptCls = "receipt-seen";
      } else if (m.isDelivered) {
        receiptCls = "receipt-delivered";
      } else if (m.isServerDelivered) {
        receiptCls = "receipt-sent";
      } else {
        receiptCls = "receipt-sending";
      }
      statusSubHtml = buildStatusSubHTML(m, seenState);
    }

    const metaHtml = sameSender
      ? ""
      : `<div class="msg-meta">
          <span class="msg-sender"${!m.isOutgoing && m.isChatroom ? ` style="color:${fg}"` : ""}>${esc(m.isOutgoing ? "You" : m.from)}</span>
          <span>${esc(clock)}</span>
        </div>`;

    // Reply quote block: prefer loaded original message (for jump), fallback to embedded UsersMessages JSON quote
    let replyHtml = "";
    const orig = m.replyMessageId ? msgById.get(m.replyMessageId) : null;
    if (orig) {
      replyHtml = `
        <div class="reply-quote" role="button" tabindex="0" data-jump-msg="${esc(m.replyMessageId)}" title="Jump to replied message">
          <strong>${esc(orig.from)}</strong>
          <span>${esc(cleanBody(orig).slice(0, 120) || orig.fileName || "Attachment")}</span>
        </div>`;
    } else if (embeddedQuote) {
      replyHtml = `
        <div class="reply-quote" ${m.replyMessageId ? `role="button" tabindex="0" data-jump-msg="${esc(m.replyMessageId)}"` : ""}>
          <strong>${esc(embeddedQuote.from)}</strong>
          <span>${esc((embeddedQuote.text || "Attachment").slice(0, 120))}</span>
        </div>`;
    }

    let subjectHtml = "";
    if (m.isAnnouncement) {
      subjectHtml = `<div class="msg-subject">${ICONS.megaphone}<span>${esc(m.subject || "Announcement")}</span></div>`;
    } else if (m.isMail || m.subject) {
      subjectHtml = `<div class="msg-subject mail-subj">${ICONS.mail}<span>${esc(m.subject || "Mail")}</span></div>`;
    }

    const isDeleted = isDeletedMessage(m);
    const isBuzzMsg = !isDeleted && (m.isBuzz || text.toUpperCase() === "BUZZ!");
    const dupFileLabel = Boolean((m.isFile || m.filePath) && m.fileName && text.trim() === m.fileName.trim());
    const displayText = isDeleted || dupFileLabel ? "" : text;
    const standaloneGif = !isDeleted && !isBuzzMsg && !(m.isFile || m.filePath) ? parseStandaloneGifUrl(displayText) : null;
    const isLongMsg = !isDeleted && !isBuzzMsg && !standaloneGif && displayText.length > 1800;
    const formatBody = (s) =>
      state.config.renderMarkdown === false
        ? `<p>${esc(s).replace(/\n/g, "<br />")}</p>`
        : renderMarkdown(s);
    const bodyHtml = isDeleted
      ? `<div class="msg-deleted">This message has been removed</div>`
      : isBuzzMsg
      ? `<div class="buzz-card"><span>⚡</span><span>BUZZ!</span></div>`
      : standaloneGif
      ? standaloneGif.kind === "video"
        ? `<div class="gif-embed-card" data-gif-toggle="1" title="Click to pause or resume"><video class="gif-embed-video" autoplay loop muted playsinline preload="metadata" src="${esc(standaloneGif.url)}"></video><span class="gif-embed-badge">GIF</span></div>`
        : `<div class="gif-embed-card"><img class="gif-embed-img" src="${esc(standaloneGif.url)}" alt="GIF" loading="lazy" decoding="async" /><span class="gif-embed-badge">GIF</span></div>`
      : displayText
        ? isLongMsg
          ? `<div class="md-long-wrap"><div class="msg-text md-body md-long-preview">${formatBody(mdPreviewSlice(displayText, 1800))}${m.isEdit ? '<span class="edited-tag">(edited)</span>' : ""}</div><button type="button" class="md-read-more-btn" data-msg-expand="${esc(freshKey)}">Read full message (${Math.ceil(displayText.length / 1024)} KB)</button></div>`
          : `<div class="msg-text md-body">${formatBody(displayText)}${m.isEdit ? '<span class="edited-tag">(edited)</span>' : ""}</div>`
        : m.isVoiceCall
          ? `<div class="msg-text" style="color:var(--text-2);font-style:italic;">Voice call</div>`
          : "";

    let fileHtml = "";
    if (m.isFile || m.filePath) {
      const fname = m.fileName || (m.filePath ? m.filePath.split(/[\\/]/).pop() : "Attachment");
      const mediaTarget = m.filePath || "";
      if (mediaTarget && isVideoPath(mediaTarget || fname)) {
        fileHtml += `
          <div class="chat-video-card">
            <video class="chat-video" controls preload="metadata" src="${esc(localMediaUrl(mediaTarget))}"></video>
            <div class="chat-video-foot">
              <span class="chat-media-name" title="${esc(fname)}">${esc(fname)}</span>
              <div class="chat-media-actions">
                <button type="button" class="attach-btn" data-open-file="${esc(mediaTarget)}">Open</button>
                <button type="button" class="attach-btn" data-reveal-file="${esc(mediaTarget)}">Show</button>
              </div>
            </div>
          </div>`;
      } else if (mediaTarget && isAudioPath(mediaTarget || fname)) {
        fileHtml += `
          <div class="chat-audio-card">
            <div class="chat-audio-head">
              <span class="chat-media-name" title="${esc(fname)}">${esc(fname)}</span>
              <div class="chat-media-actions">
                <button type="button" class="audio-speed-btn" data-audio-speed="1" title="Cycle playback speed">1×</button>
                <button type="button" class="attach-btn" data-open-file="${esc(mediaTarget)}">Open</button>
                <button type="button" class="attach-btn" data-reveal-file="${esc(mediaTarget)}">Show</button>
              </div>
            </div>
            <audio class="chat-audio" controls preload="metadata" src="${esc(localMediaUrl(mediaTarget))}"></audio>
          </div>`;
      } else {
        const imgSource = m.filePath || (isImagePath(fname) ? fname : "");
        if (state.config.showInlineImages && imgSource && isImagePath(imgSource) && !missingImagePaths.has(imgSource)) {
          const imgDimAttr = Number(m.imgWidth) > 0 && Number(m.imgHeight) > 0 ? ` width="${m.imgWidth}" height="${m.imgHeight}"` : "";
          fileHtml += `
            <div class="img-preview-wrap" data-lightbox-path="${esc(imgSource)}" data-lightbox-name="${esc(fname)}" title="Click to enlarge">
              <img class="img-preview" data-img-path="${esc(imgSource)}" src="${esc(localMediaUrl(imgSource, 560))}" alt="${esc(fname)}" loading="lazy" decoding="async"${imgDimAttr} />
            </div>`;
        }
        const fStatus = getFileTransferStatus(m);
        const subParts = [m.fileSize || (fStatus.state === "ok" ? "Local attachment" : "")].filter(Boolean);
        const statusHtml = fStatus.label
          ? `<span class="attach-status ${fStatus.state}">${esc(fStatus.label)}</span>`
          : "";
        const subHtml = [subParts.length ? esc(subParts.join(" · ")) : "", statusHtml].filter(Boolean).join(" · ");
        const retryBtn = fStatus.state === "failed" && m.isOutgoing && m.filePath
          ? `<button class="attach-btn retry" data-retry-file="${esc(m.filePath)}">Retry</button>`
          : "";
        const fetchBtn = !m.filePath && m.messageId
          ? `<button class="attach-btn" data-fetch-file="${esc(m.messageId)}">Download</button>`
          : "";
        fileHtml += `
          <div class="attach-card ${fStatus.state !== "ok" ? fStatus.state : ""}">
            <div class="attach-icon">${ICONS.file}</div>
            <div class="attach-info">
              <span class="attach-name" title="${esc(fname)}">${esc(fname)}</span>
              <span class="attach-sub">${subHtml || (!m.filePath ? "Not downloaded yet" : "Attachment")}</span>
            </div>
            ${retryBtn}
            ${fetchBtn}
            ${m.filePath ? `<button class="attach-btn" data-open-file="${esc(m.filePath)}">Open</button><button class="attach-btn" data-reveal-file="${esc(m.filePath)}">Show</button>` : ""}
          </div>`;
        if (m.filePath && isMarkdownPath(fname || m.filePath)) {
          fileHtml += `
            <div class="md-file-preview" data-md-path="${esc(m.filePath)}" data-md-name="${esc(fname)}">
              <div class="md-file-head">
                <span>Markdown Preview · ${esc(fname)}</span>
                <button type="button" class="attach-btn" data-md-expand="${esc(m.filePath)}" data-md-name="${esc(fname)}">Expand</button>
              </div>
              <div class="md-file-body md-body">Loading preview…</div>
            </div>`;
        }
      }
      const fileDesc = String(m.fileDescription || "").replace(/&lt;/g, "<").replace(/&gt;/g, ">").trim();
      if (fileDesc && fileDesc !== displayText.trim()) {
        fileHtml += `<div class="msg-text md-body file-caption">${formatBody(fileDesc)}</div>`;
      }
    }

    const firstUrl = !isDeleted && !isBuzzMsg && !standaloneGif && displayText ? extractFirstUrl(displayText) : "";
    let linkPreviewHtml = "";
    if (firstUrl) {
      if (state.linkPreviews.has(firstUrl)) {
        const cachedPreview = state.linkPreviews.get(firstUrl);
        if (cachedPreview) linkPreviewHtml = buildLinkPreviewCardHTML(firstUrl, cachedPreview);
      } else {
        linkPreviewHtml = `<div class="link-preview-slot" data-unfurl-url="${esc(firstUrl)}"></div>`;
      }
    }

    // Parsed emoji reaction chips (clickable to add/toggle/remove)
    const reactions = parseReactions(m.reactedUsers);
    const reactionsHtml = reactions.length
      ? `<div class="reactions-row">${reactions
          .map(
            (r) =>
              `<button class="reaction-chip ${r.mine ? "mine" : ""}" data-react-key="${esc(freshKey)}" data-react-emoji="${esc(r.emoji)}" data-react-group-emoji="${esc(r.emoji)}">${esc(r.emoji)}<span class="rx-count">${r.count}</span></button>`
          )
          .join("")}</div>`
      : "";

    // Status pills (priority, polls) + side indicator icons (star, ack) + actionable ack button
    const pills = [];
    if (m.priority && m.priority !== "0" && m.priority.toLowerCase() !== "normal") {
      pills.push(`<span class="mini-pill">Priority: ${esc(m.priority)}</span>`);
    }
    let ackFooterHtml = "";
    const sideFlags = [];
    if (m.isStarred) {
      sideFlags.push(`<span class="side-flag star" data-tip="Starred">${ICONS.starFill}</span>`);
    }
    if (m.isAcknowledgement || m.acknowledgedUsers) {
      const ackList = parseAckUsers(m.acknowledgedUsers);
      const selfName = (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();
      const selfAcked = !m.isOutgoing && (m.isAcknowledged || ackList.some((a) => a.name.toLowerCase() === selfName));
      if (!m.isOutgoing && m.isAcknowledgement && !selfAcked && m.messageId) {
        ackFooterHtml = `<div class="ack-footer"><button type="button" class="ack-action-btn" data-ack-key="${esc(freshKey)}" title="Send acknowledgement">${ICONS.ack}<span>Acknowledge</span></button></div>`;
      } else if (ackList.length) {
        const tip = "Acknowledged by " + ackList.map((a) => (a.time ? `${a.name} (${a.time})` : a.name)).join(", ");
        sideFlags.push(`<span class="side-flag ack-done" data-tip="${esc(tip)}">${ICONS.ack}</span>`);
      } else if (m.isAcknowledged) {
        sideFlags.push(`<span class="side-flag ack-done" data-tip="Acknowledged">${ICONS.ack}</span>`);
      } else {
        sideFlags.push(`<span class="side-flag ack-pending" data-tip="Awaiting acknowledgement">${ICONS.clock}</span>`);
      }
    }
    if (m.votedUsers) {
      pills.push(`<span class="mini-pill">Votes: ${esc(m.votedUsers)}</span>`);
    }
    const pillsRow = pills.length ? `<div class="msg-badges-row">${pills.join("")}</div>` : "";
    const sideFlagsHtml = sideFlags.length ? `<div class="msg-side-flags">${sideFlags.join("")}</div>` : "";

    let out = "";
    if (day && day !== prevDay) {
      out += `<div class="day-divider"><span>${esc(day)}</span></div>`;
    }
    if (
      state.unreadDividerMsgKey &&
      (state.unreadDividerMsgKey === freshKey || (m.messageId && state.unreadDividerMsgKey === m.messageId))
    ) {
      out += `<div class="unread-divider"><span>New messages</span></div>`;
    }

    out += `
      <div class="${groupCls}" data-msg-id="${esc(m.messageId || "")}" data-msg-key="${esc(freshKey)}">
        <div class="msg-avatar-col">${avatarHtml}</div>
        <div class="msg-col">
          ${metaHtml}
          <div class="bubble-row">
            <div class="bubble ${receiptCls}${isDeleted ? " is-deleted" : ""}">
              ${isDeleted ? "" : replyHtml}
              ${isDeleted ? "" : subjectHtml}
              ${bodyHtml}
              ${isDeleted ? "" : linkPreviewHtml}
              ${isDeleted ? "" : fileHtml}
              ${isDeleted ? "" : pillsRow}
              ${isDeleted ? "" : ackFooterHtml}
            </div>
            ${isDeleted ? "" : sideFlagsHtml}
          </div>
          ${isDeleted ? "" : reactionsHtml}
          ${statusSubHtml}
        </div>
      </div>`;

    return out;
  }

  function isNearBottom() {
    const el = $("timeline");
    return el.scrollHeight - el.scrollTop - el.clientHeight < 90;
  }

  let programmaticScroll = false;

  function scrollToBottom(smooth = false) {
    const el = $("timeline");
    if (!el) return;
    programmaticScroll = true;
    if (smooth) {
      el.scrollTo({ top: el.scrollHeight, behavior: "smooth" });
      requestAnimationFrame(() => { programmaticScroll = false; });
    } else {
      el.scrollTop = el.scrollHeight;
      requestAnimationFrame(() => {
        el.scrollTop = el.scrollHeight;
        programmaticScroll = false;
      });
    }
    state.pendingNewInView = 0;
    state.pinBottom = true;
    $("jumpBottomBtn").classList.add("hidden");
  }

  let inChatSearchExpand = false;
  function runChatSearch(jumpToCurrent = true, preserveCurrentHit = false) {
    const q = state.chatSearch.trim().toLowerCase();
    const prevHitKey = preserveCurrentHit && state.chatSearchMatches.length
      ? state.chatSearchMatches[state.chatSearchIdx] || ""
      : "";
    document.querySelectorAll(".msg-group.search-hit").forEach((el) => el.classList.remove("search-hit"));
    if (!q) {
      state.chatSearchMatches = [];
      state.chatSearchIdx = 0;
      $("chatSearchCount").textContent = "";
      return;
    }
    const visible = getVisibleMessages();
    const matches = [];
    for (const m of visible) {
      const body = cleanBody(m).toLowerCase();
      if (body.includes(q) || (m.from || "").toLowerCase().includes(q) || (m.fileName || "").toLowerCase().includes(q)) {
        matches.push(`${m.table}:${m.logId}`);
      }
    }
    state.chatSearchMatches = matches;
    if (!matches.length) {
      state.chatSearchIdx = 0;
      $("chatSearchCount").textContent = "0 matches";
      return;
    }
    if (preserveCurrentHit) {
      const keptIdx = prevHitKey ? matches.indexOf(prevHitKey) : -1;
      state.chatSearchIdx = keptIdx >= 0 ? keptIdx : matches.length - 1;
    } else {
      if (state.chatSearchIdx >= matches.length) state.chatSearchIdx = matches.length - 1;
      if (state.chatSearchIdx < 0) state.chatSearchIdx = 0;
    }
    $("chatSearchCount").textContent = `${state.chatSearchIdx + 1} / ${matches.length}`;
    const hitKey = matches[state.chatSearchIdx];
    let el = document.querySelector(`.msg-group[data-msg-key="${CSS.escape(hitKey)}"]`);
    if (!el) {
      const targetIdx = visible.findIndex((m) => `${m.table}:${m.logId}` === hitKey);
      if (targetIdx >= 0) {
        const needed = visible.length - targetIdx + 30;
        if (needed > (state.timelineWindow || TIMELINE_WINDOW_INIT)) {
          state.timelineWindow = needed;
          inChatSearchExpand = true;
          try {
            renderTimeline(false, true);
          } finally {
            inChatSearchExpand = false;
          }
        }
      }
      el = document.querySelector(`.msg-group[data-msg-key="${CSS.escape(hitKey)}"]`);
    }
    if (el) {
      el.classList.add("search-hit");
      if (jumpToCurrent) {
        state.pinBottom = false;
        el.scrollIntoView({ behavior: "smooth", block: "center" });
      }
    }
  }

  function buildReactionsRowHTML(msg) {
    const freshKey = `${msg.table}:${msg.logId}`;
    const reactions = parseReactions(msg.reactedUsers);
    if (!reactions.length) return "";
    return `<div class="reactions-row">${reactions
      .map(
        (r) =>
          `<button class="reaction-chip ${r.mine ? "mine" : ""}" data-react-key="${esc(freshKey)}" data-react-emoji="${esc(r.emoji)}" data-react-group-emoji="${esc(r.emoji)}">${esc(r.emoji)}<span class="rx-count">${r.count}</span></button>`
      )
      .join("")}</div>`;
  }

  function patchMessageReactionsInDOM(msg) {
    if (!msg || !state.activeConvo || messageConvoKey(msg) !== state.activeConvo) return;
    hideReactionPopover();
    const key = `${msg.table}:${msg.logId}`;
    const groupEl = document.querySelector(`.msg-group[data-msg-key="${CSS.escape(key)}"]`);
    if (!groupEl) return;
    const colEl = groupEl.querySelector(".msg-col");
    if (!colEl) return;
    const existing = colEl.querySelector(".reactions-row");
    const html = buildReactionsRowHTML(msg);
    if (!html) {
      if (existing) existing.remove();
      return;
    }
    const tmp = document.createElement("div");
    tmp.innerHTML = html;
    const nextRow = tmp.firstElementChild;
    if (existing) {
      existing.replaceWith(nextRow);
    } else {
      const statusSub = colEl.querySelector(".msg-status-sub");
      if (statusSub) colEl.insertBefore(nextRow, statusSub);
      else colEl.appendChild(nextRow);
    }
  }

  let hoveredMsgGroup = null;
  function clearHoveredMsgActions() {
    if (hoveredMsgGroup) {
      hoveredMsgGroup.querySelector(".msg-actions")?.remove();
      hoveredMsgGroup = null;
    }
  }

  function renderTimeline(forceScrollBottom = false, skipHeader = false) {
    hideReactionPopover();
    clearHoveredMsgActions();
    if (!skipHeader) renderHeader();
    const tl = $("timeline");
    const prevScrollTop = tl.scrollTop;
    const wasAtBottom = forceScrollBottom || isNearBottom();

    // When scrolled up, anchor to the first visible message so rebuilds never jump
    let anchorKey = "";
    let anchorOffset = 0;
    if (!wasAtBottom) {
      const tlTop = tl.getBoundingClientRect().top;
      const groups = tl.querySelectorAll(".msg-group[data-msg-key]");
      for (const g of groups) {
        const rect = g.getBoundingClientRect();
        if (rect.bottom > tlTop + 4) {
          anchorKey = g.dataset.msgKey || "";
          anchorOffset = rect.top - tlTop;
          break;
        }
      }
    }

    const allVisible = getVisibleMessages();

    if (!state.activeConvo) {
      releaseDetachedImages(tl);
      tl.innerHTML = `
        <div class="empty-state">
          <h3>No conversation selected</h3>
          <p>Pick a person or room from the sidebar, or press Ctrl+K to jump anywhere.</p>
        </div>`;
      return;
    }

    if (!allVisible.length) {
      releaseDetachedImages(tl);
      tl.innerHTML = `
        <div class="empty-state">
          <h3>No messages here yet</h3>
          <p>Messages in this conversation will appear automatically.</p>
        </div>`;
      return;
    }

    const windowLimit = Math.max(TIMELINE_WINDOW_INIT, state.timelineWindow || TIMELINE_WINDOW_INIT);
    const startIdx = allVisible.length > windowLimit ? allVisible.length - windowLimit : 0;
    const visible = startIdx > 0 ? allVisible.slice(startIdx) : allVisible;

    const msgById = buildMsgByIdMap();
    const seenState = computeSeenDisplayState(allVisible);
    const parts = ['<div class="timeline-inner">'];
    if (startIdx > 0) {
      parts.push(`<div class="load-older-inline"><button id="inlineShowEarlierBtn">Show earlier messages (${startIdx} more)</button></div>`);
    } else if (state.loadedMonths.length < state.availableMonths.length) {
      parts.push(`<div class="load-older-inline"><button id="inlineLoadOlderBtn">Show previous messages</button></div>`);
    }
    let prev = startIdx > 0 ? allVisible[startIdx - 1] : null;
    for (let i = 0; i < visible.length; i++) {
      const next = i + 1 < visible.length ? visible[i + 1] : null;
      parts.push(renderMessageHTML(visible[i], startIdx + i, prev, msgById, next, seenState));
      prev = visible[i];
    }
    parts.push("</div>");

    programmaticScroll = true;
    releaseDetachedImages(tl);
    tl.innerHTML = parts.join("");
    if (wasAtBottom) {
      state.pinBottom = true;
      scrollToBottom(false);
    } else {
      state.pinBottom = false;
      if (anchorKey) {
        const el = tl.querySelector(`.msg-group[data-msg-key="${CSS.escape(anchorKey)}"]`);
        if (el) {
          const tlTop = tl.getBoundingClientRect().top;
          tl.scrollTop += el.getBoundingClientRect().top - tlTop - anchorOffset;
        } else {
          tl.scrollTop = prevScrollTop;
        }
      } else {
        tl.scrollTop = prevScrollTop;
      }
      requestAnimationFrame(() => { programmaticScroll = false; });
    }
    hydrateInlineImages();
    hydrateMarkdownPreviews();
    hydrateLinkPreviews();
    observeGifVideos();
    autoRequestMissingFiles();
    if (state.chatSearch && !inChatSearchExpand) runChatSearch(false);
  }

  const autoFetchedFileIds = new Set();
  function autoRequestMissingFiles() {
    if (!state.auth.authenticated || !state.status.connected || !state.activeConvo) return;
    if (typeof api()?.RequestFileFetch !== "function") return;
    const visible = getVisibleMessages();
    let requested = 0;
    for (let i = visible.length - 1; i >= 0 && requested < 5; i--) {
      const m = visible[i];
      if (!m || !m.isFile || m.filePath || m.isOutgoing || !m.messageId) continue;
      if (autoFetchedFileIds.has(m.messageId)) continue;
      autoFetchedFileIds.add(m.messageId);
      requested++;
      api().RequestFileFetch(m.messageId).catch(() => {});
    }
  }

  function appendMessageToTimeline(msg) {
    const inner = $("timeline").querySelector(".timeline-inner");
    if (!inner) {
      renderTimeline(true);
      return;
    }
    const visible = getVisibleMessages();
    const prev = visible.length >= 2 ? visible[visible.length - 2] : null;
    const msgById = buildMsgByIdMap();
    const seenState = computeSeenDisplayState(visible);
    const chunk = renderMessageHTML(msg, visible.length - 1, prev, msgById, null, seenState);
    inner.insertAdjacentHTML("beforeend", chunk);
    if (msg.isOutgoing) syncTimelineSeenIndicators();
    hydrateInlineImages();
    hydrateMarkdownPreviews();
    hydrateLinkPreviews();
    observeGifVideos();
  }

  function extractFirstUrl(text) {
    const m = String(text || "").match(/https?:\/\/[^\s<>()"`']+/i);
    if (!m) return "";
    return m[0].replace(/[.,;:!?)\]}]+$/, "");
  }

  function buildLinkPreviewCardHTML(url, preview) {
    if (!preview || (!preview.title && !preview.description)) return "";
    const targetUrl = preview.url && /^https?:\/\//i.test(preview.url) ? preview.url : url;
    let site = String(preview.site || "").trim();
    if (!site) {
      try { site = new URL(targetUrl).hostname.replace(/^www\./i, ""); } catch (_) {}
    }
    const hasThumb = Boolean(preview.image && /^https?:\/\//i.test(preview.image));
    return `
      <div class="link-preview-card" role="button" tabindex="0" data-link-preview-url="${esc(targetUrl)}" title="${esc(targetUrl)}">
        <div class="link-preview-body">
          ${site ? `<div class="link-preview-site">${esc(site)}</div>` : ""}
          ${preview.title ? `<div class="link-preview-title">${esc(preview.title)}</div>` : ""}
          ${preview.description ? `<div class="link-preview-desc">${esc(preview.description)}</div>` : ""}
        </div>
        ${hasThumb ? `<div class="link-preview-thumb"><img src="${esc(preview.image)}" alt="" loading="lazy" decoding="async" /></div>` : ""}
      </div>`;
  }

  function patchLinkPreviewSlots(url, preview) {
    const tl = $("timeline");
    if (!tl) return;
    const slots = Array.from(tl.querySelectorAll(".link-preview-slot[data-unfurl-url]")).filter(
      (el) => el.dataset.unfurlUrl === url
    );
    if (!slots.length) return;
    const html = preview ? buildLinkPreviewCardHTML(url, preview) : "";
    const wasAtBottom = state.pinBottom || isNearBottom();
    const prevScrollTop = tl.scrollTop;
    const prevScrollHeight = tl.scrollHeight;

    for (const slot of slots) {
      if (html) {
        const tmp = document.createElement("div");
        tmp.innerHTML = html.trim();
        const card = tmp.firstElementChild;
        if (card) slot.replaceWith(card);
        else slot.remove();
      } else {
        slot.remove();
      }
    }

    if (wasAtBottom) {
      tl.scrollTop = tl.scrollHeight;
    } else {
      const delta = tl.scrollHeight - prevScrollHeight;
      if (delta !== 0) {
        const firstSlotAbove = slots.some((s) => s.offsetTop < prevScrollTop);
        if (firstSlotAbove) tl.scrollTop = prevScrollTop + delta;
      }
    }
  }

  const linkPreviewQueue = [];
  let linkPreviewActive = 0;

  const LINK_PREVIEW_CACHE_MAX = 256;
  function setLinkPreviewCache(url, val) {
    if (state.linkPreviews.has(url)) state.linkPreviews.delete(url);
    state.linkPreviews.set(url, val);
    while (state.linkPreviews.size > LINK_PREVIEW_CACHE_MAX) {
      const oldest = state.linkPreviews.keys().next().value;
      if (oldest === undefined) break;
      state.linkPreviews.delete(oldest);
    }
  }

  function pumpLinkPreviewQueue() {
    if (typeof api()?.UnfurlURL !== "function") {
      linkPreviewQueue.length = 0;
      state.linkPreviewPending.clear();
      return;
    }
    while (linkPreviewActive < 3 && linkPreviewQueue.length > 0) {
      const url = linkPreviewQueue.shift();
      if (!url || state.linkPreviews.has(url)) {
        state.linkPreviewPending.delete(url);
        continue;
      }
      linkPreviewActive++;
      api().UnfurlURL(url)
        .then((res) => {
          const valid = res && (res.title || res.description) ? res : null;
          setLinkPreviewCache(url, valid);
          patchLinkPreviewSlots(url, valid);
        })
        .catch(() => {
          setLinkPreviewCache(url, null);
          patchLinkPreviewSlots(url, null);
        })
        .finally(() => {
          state.linkPreviewPending.delete(url);
          linkPreviewActive--;
          pumpLinkPreviewQueue();
        });
    }
  }

  function hydrateLinkPreviews() {
    const tl = $("timeline");
    if (!tl) return;
    const slots = tl.querySelectorAll(".link-preview-slot[data-unfurl-url]");
    if (!slots.length) return;
    for (const slot of slots) {
      const url = slot.dataset.unfurlUrl;
      if (!url) continue;
      if (state.linkPreviews.has(url)) {
        patchLinkPreviewSlots(url, state.linkPreviews.get(url));
      } else if (!state.linkPreviewPending.has(url)) {
        state.linkPreviewPending.add(url);
        linkPreviewQueue.push(url);
      }
    }
    pumpLinkPreviewQueue();
  }

  async function hydrateInlineImages() {
    // Inline chat previews stream directly via /om-media?p=...&w=720 with loading="lazy".
  }

  let mdHydrateToken = 0;
  async function hydrateMarkdownPreviews() {
    const token = ++mdHydrateToken;
    const boxes = Array.from(document.querySelectorAll(".md-file-preview[data-md-path]"));
    if (!boxes.length) return;
    const nextFrame = () => new Promise((resolve) => requestAnimationFrame(resolve));
    for (const box of boxes) {
      if (token !== mdHydrateToken) return;
      if (box.dataset.mdLoaded === "1") continue;
      box.dataset.mdLoaded = "1";
      const p = box.dataset.mdPath;
      const bodyEl = box.querySelector(".md-file-body");
      if (!p || !bodyEl) continue;
      let rawText;
      if (state.mdCache.has(p)) {
        rawText = state.mdCache.get(p);
        mdFileCacheSet(p, rawText);
      } else {
        try {
          rawText = await api().GetTextFileContent(p);
          mdFileCacheSet(p, rawText);
        } catch (err) {
          mdFileCacheSet(p, "");
          if (token !== mdHydrateToken) return;
          bodyEl.innerHTML = `<span style="color:var(--text-3)">${esc(String(err).replace(/^Error:\s*/i, "") || "Preview unavailable")}</span>`;
          continue;
        }
      }
      if (token !== mdHydrateToken) return;
      await nextFrame();
      if (token !== mdHydrateToken) return;
      if (!rawText) {
        bodyEl.innerHTML = `<span style="color:var(--text-3)">File not found on disk</span>`;
      } else {
        const limit = 48 * 1024;
        const truncated = rawText.length > limit;
        const content = truncated ? rawText.slice(0, limit) : rawText;
        bodyEl.innerHTML =
          renderMarkdown(content) +
          (truncated ? `<p style="color:var(--text-3);font-size:11.5px;margin-top:8px;">Preview capped at 48 KB — click Expand to read the full document.</p>` : "");
        if (state.pinBottom) scrollToBottom(false);
      }
    }
  }

  function expandTimelineWindow() {
    const tl = $("timeline");
    const allVisible = getVisibleMessages();
    const curLimit = Math.max(TIMELINE_WINDOW_INIT, state.timelineWindow || TIMELINE_WINDOW_INIT);
    if (allVisible.length <= curLimit) return false;
    const prevHeight = tl.scrollHeight;
    const prevTop = tl.scrollTop;
    state.timelineWindow = curLimit + TIMELINE_WINDOW_STEP;
    renderTimeline(false);
    const delta = tl.scrollHeight - prevHeight;
    if (delta > 0) tl.scrollTop = prevTop + delta;
    return true;
  }

  function jumpToMessage(msgId, msgKey) {
    let el = null;
    if (msgId) {
      el = document.querySelector(`.msg-group[data-msg-id="${CSS.escape(msgId)}"]`);
    }
    if (!el && msgKey) {
      el = document.querySelector(`.msg-group[data-msg-key="${CSS.escape(msgKey)}"]`);
    }
    if (!el) {
      const allVisible = getVisibleMessages();
      const targetIdx = allVisible.findIndex((m) =>
        (msgId && m.messageId === msgId) || (msgKey && `${m.table}:${m.logId}` === msgKey)
      );
      if (targetIdx >= 0) {
        const needed = allVisible.length - targetIdx + 30;
        if (needed > (state.timelineWindow || TIMELINE_WINDOW_INIT)) {
          state.timelineWindow = needed;
          renderTimeline(false);
        }
        if (msgId) el = document.querySelector(`.msg-group[data-msg-id="${CSS.escape(msgId)}"]`);
        if (!el && msgKey) el = document.querySelector(`.msg-group[data-msg-key="${CSS.escape(msgKey)}"]`);
      }
    }
    if (!el) return;
    el.scrollIntoView({ behavior: "smooth", block: "center" });
    el.classList.remove("jump-highlight");
    void el.offsetWidth;
    el.classList.add("jump-highlight");
  }

  function collectActiveConvoGallery() {
    const items = [];
    const seen = new Set();
    for (const m of getVisibleMessages()) {
      if (!m.isFile && !m.filePath) continue;
      const fname = m.fileName || (m.filePath ? m.filePath.split(/[\\/]/).pop() : "Image");
      const imgSource = m.filePath || (isImagePath(fname) ? fname : "");
      if (!imgSource || !isImagePath(imgSource) || missingImagePaths.has(imgSource)) continue;
      if (seen.has(imgSource)) continue;
      seen.add(imgSource);
      items.push({
        src: localMediaUrl(imgSource),
        title: cleanDisplayFileName(fname) || "Image Preview",
        path: imgSource,
      });
    }
    return items;
  }

  function openLightbox(filePath, fileName) {
    if (!filePath || missingImagePaths.has(filePath)) {
      if (filePath) api()?.OpenFile(filePath).catch(() => {});
      return;
    }
    const src = localMediaUrl(filePath);
    const title = fileName || "Image Preview";
    state.lightboxPath = filePath;
    if (window.OutpostPhotoViewer) {
      const items = collectActiveConvoGallery();
      let index = items.findIndex((it) => it.path === filePath);
      if (index < 0) {
        items.push({ src, title, path: filePath });
        index = items.length - 1;
      }
      window.OutpostPhotoViewer.open(src, title, {
        items,
        index,
        onChange: (item) => {
          if (item && item.path) state.lightboxPath = item.path;
        },
      });
    } else {
      $("lightboxTitle").textContent = title;
      $("lightboxImg").src = src;
      $("lightboxBackdrop").classList.remove("hidden");
    }
  }

  function renderAll(forceScrollBottom = false) {
    renderStatus();
    renderUpdateIndicators();
    renderSidebar();
    renderTimeline(forceScrollBottom);
  }

  function getDraftStorageKey() {
    const host = (state.config?.serverHost || state.auth?.host || "").toLowerCase();
    const user = (state.auth?.username || state.config?.username || "").toLowerCase();
    return `outpost_phoenix_drafts::${host}::${user}`;
  }

  function persistDrafts() {
    const storageKey = getDraftStorageKey();
    if (!storageKey || storageKey === "outpost_phoenix_drafts::::") return;
    try {
      const obj = {};
      for (const [k, d] of state.drafts.entries()) {
        if (!d) continue;
        const text = String(d.text || "");
        const replyTo = d.replyTo
          ? {
              messageId: d.replyTo.messageId || "",
              from: d.replyTo.from || "",
              message: d.replyTo.message || cleanBody(d.replyTo) || "",
            }
          : null;
        if (text || replyTo) {
          obj[k] = { text, replyTo };
        }
      }
      if (Object.keys(obj).length) {
        localStorage.setItem(storageKey, JSON.stringify(obj));
      } else {
        localStorage.removeItem(storageKey);
      }
    } catch (_) {}
  }

  function loadPersistedDrafts() {
    const storageKey = getDraftStorageKey();
    if (!storageKey || storageKey === "outpost_phoenix_drafts::::") return false;
    if (state.draftStorageKey === storageKey) return false;
    state.draftStorageKey = storageKey;
    state.drafts.clear();
    try {
      const raw = localStorage.getItem(storageKey);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (parsed && typeof parsed === "object") {
          for (const [k, v] of Object.entries(parsed)) {
            if (!v || typeof v !== "object") continue;
            const text = typeof v.text === "string" ? v.text : "";
            const r = v.replyTo && typeof v.replyTo === "object"
              ? {
                  messageId: String(v.replyTo.messageId || ""),
                  from: String(v.replyTo.from || ""),
                  message: String(v.replyTo.message || ""),
                }
              : null;
            if (text || r) {
              state.drafts.set(k, { text, replyTo: r, pendingAttaches: [] });
            }
          }
        }
      }
    } catch (_) {}
    return true;
  }

  function saveDraftForConvo(key) {
    if (!key) return;
    const text = $("composerInput")?.value || "";
    const replyTo = state.replyTo || null;
    const pendingAttaches = state.pendingAttaches.length ? [...state.pendingAttaches] : [];
    if (text || replyTo || pendingAttaches.length) {
      state.drafts.set(key, { text, replyTo, pendingAttaches });
    } else {
      state.drafts.delete(key);
    }
    persistDrafts();
  }

  function restoreDraftForConvo(key) {
    const d = state.drafts.get(key);
    const inp = $("composerInput");
    if (inp) {
      inp.value = d ? d.text : "";
      inp.style.height = "auto";
      if (inp.value) inp.style.height = Math.min(inp.scrollHeight, 120) + "px";
    }
    setReplyTarget(d ? d.replyTo : null);
    state.pendingAttaches = d && Array.isArray(d.pendingAttaches) ? [...d.pendingAttaches] : [];
    renderAttachQueue();
  }

  function renderRecentTabs(convosArg) {
    const bar = $("recentTabsBar");
    const listEl = $("recentTabsList");
    const clearBtn = $("clearRecentTabsBtn");
    if (!bar || !listEl) return;
    if (listEl.classList.contains("dragging-tabs")) return;

    const recentKeys = Array.isArray(state.config.recentConvos) ? state.config.recentConvos : [];
    if (!recentKeys.length) {
      listEl.innerHTML = "";
      if (clearBtn) clearBtn.classList.add("hidden");
      return;
    }

    const convos = convosArg || buildConversations();
    const byKey = new Map(convos.map((c) => [c.key, c]));
    const seenTabKeys = new Set();
    const items = [];
    for (const rk of recentKeys) {
      if (byKey.has(rk)) {
        if (!seenTabKeys.has(rk)) {
          seenTabKeys.add(rk);
          items.push(byKey.get(rk));
        }
      } else if (rk.startsWith("dm:")) {
        const contact = findContactForDmKey(rk);
        if (contact) {
          const canonicalKey = dmConvoKeyForContact(contact);
          if (seenTabKeys.has(canonicalKey)) continue;
          seenTabKeys.add(canonicalKey);
          if (byKey.has(canonicalKey)) {
            items.push(byKey.get(canonicalKey));
          } else {
            items.push({
              key: canonicalKey,
              title: contact.displayName,
              isRoom: false,
              status: contact.status || "",
              avatarUrl: contact.avatarUrl || "",
              serverUserId: Number(contact.serverUserId || 0),
            });
          }
        }
      }
    }

    if (!items.length) {
      listEl.innerHTML = "";
      if (clearBtn) clearBtn.classList.add("hidden");
      return;
    }

    if (clearBtn) clearBtn.classList.toggle("hidden", items.length < 3);

    listEl.innerHTML = items
      .map((c) => {
        const active = state.activeConvo === c.key ? "active" : "";
        const unread = state.unreadByConvo.get(c.key) || 0;
        const [fg, bg] = hashColor(c.title);
        const sc = !c.isRoom ? statusClass(c.status) : "";
        const avHtml = avatarInner(c.title, c.isRoom, c.avatarUrl);
        return `
          <div class="recent-tab ${active}" role="tab" aria-selected="${active ? "true" : "false"}" tabindex="0" data-rtab="${esc(c.key)}" title="${esc(c.title)}">
            <span class="recent-tab-av-wrap">
              <span class="recent-tab-av" style="color:${fg};background:${bg};">${avHtml}</span>
              ${sc ? `<span class="recent-tab-dot ${sc}"></span>` : ""}
            </span>
            <span class="recent-tab-name">${esc(c.title)}</span>
            ${unread > 0 ? `<span class="recent-tab-unread">${unread > 99 ? "99+" : unread}</span>` : ""}
            <span class="recent-tab-close" data-rtab-close="${esc(c.key)}" role="button" tabindex="0" aria-label="Close tab"><svg width="10" height="10" viewBox="0 0 12 12" aria-hidden="true"><path d="M2.75 2.75L9.25 9.25M9.25 2.75L2.75 9.25" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg></span>
          </div>`;
      })
      .join("");
  }

  const RECENT_TABS_MAX = 8;
  const RECENT_TAB_IDLE_MS = 45 * 60 * 1000;
  const recentTabLastUsed = new Map();

  function pruneIdleRecentTabs() {
    const prev = Array.isArray(state.config.recentConvos) ? state.config.recentConvos : [];
    if (!prev.length) return;
    const now = Date.now();
    const next = prev.filter((k) => {
      if (k === state.activeConvo) return true;
      if ((state.unreadByConvo.get(k) || 0) > 0) return true;
      const last = recentTabLastUsed.get(k);
      if (!last) {
        recentTabLastUsed.set(k, now);
        return true;
      }
      return now - last < RECENT_TAB_IDLE_MS;
    });
    if (next.length !== prev.length) {
      state.config.recentConvos = next;
      api()?.SaveConfig?.(state.config).catch(() => {});
      renderRecentTabs();
    }
  }
  setInterval(pruneIdleRecentTabs, 5 * 60 * 1000);

  let recentSaveTimer = 0;

  function scheduleSaveRecentConfig() {
    if (recentSaveTimer) clearTimeout(recentSaveTimer);
    recentSaveTimer = setTimeout(() => {
      recentSaveTimer = 0;
      api()?.SaveConfig?.(state.config).catch(() => {});
    }, 350);
  }

  function touchRecentConvo(key, bringToFrontIfNew = true, moveToFrontOnAction = false) {
    if (!key) return false;
    recentTabLastUsed.set(key, Date.now());
    const prev = Array.isArray(state.config.recentConvos) ? state.config.recentConvos : [];
    const alreadyIn = prev.includes(key);
    if (alreadyIn && !moveToFrontOnAction) {
      // Viewing an already-open tab keeps its current position so tabs don't jump under the cursor
      return false;
    }
    if (!alreadyIn && !bringToFrontIfNew) return false;
    let next = moveToFrontOnAction
      ? [key, ...prev.filter((x) => x !== key)]
      : [...prev.filter((x) => x !== key), key];
    if (next.length > RECENT_TABS_MAX) {
      // Evict the least-recently-used inactive tab (never the newly opened or active one)
      while (next.length > RECENT_TABS_MAX) {
        let evictIdx = -1;
        let oldestTs = Infinity;
        for (let i = 0; i < next.length; i++) {
          const k = next[i];
          if (k === key || k === state.activeConvo) continue;
          const ts = recentTabLastUsed.get(k) || 0;
          if (ts < oldestTs) {
            oldestTs = ts;
            evictIdx = i;
          }
        }
        if (evictIdx === -1) evictIdx = next[0] === key ? next.length - 1 : 0;
        next.splice(evictIdx, 1);
      }
    }
    state.config.recentConvos = next;
    scheduleSaveRecentConfig();
    return true;
  }

  function updateActiveSelectionInSidebar(prevKey, nextKey) {
    const list = $("convoList");
    if (list) {
      if (prevKey) {
        const oldRow = list.querySelector(`.convo-row.active`);
        if (oldRow) oldRow.classList.remove("active");
      }
      if (nextKey) {
        const newRow = list.querySelector(`.convo-row[data-convo="${CSS.escape(nextKey)}"]`);
        if (newRow) newRow.classList.add("active");
      }
    }
    const rList = $("recentTabsList");
    if (rList) {
      const oldTab = rList.querySelector(`.recent-tab.active`);
      if (oldTab) {
        oldTab.classList.remove("active");
        oldTab.setAttribute("aria-selected", "false");
      }
      if (nextKey) {
        const newTab = rList.querySelector(`.recent-tab[data-rtab="${CSS.escape(nextKey)}"]`);
        if (newTab) {
          newTab.classList.add("active");
          newTab.setAttribute("aria-selected", "true");
        }
      }
    }
  }

  function closeRecentTab(key) {
    if (!key) return;
    const prev = Array.isArray(state.config.recentConvos) ? state.config.recentConvos : [];
    const next = prev.filter((x) => x !== key);
    state.config.recentConvos = next;
    scheduleSaveRecentConfig();
    renderRecentTabs();
  }

  let convoSwitchRaf = 0;
  let convoSwitchTimer = 0;
  let pendingConvoSwitch = null;
  let lastConvoSwitchAt = 0;

  function flushPendingConvoSwitch() {
    convoSwitchRaf = 0;
    convoSwitchTimer = 0;
    const req = pendingConvoSwitch;
    pendingConvoSwitch = null;
    if (!req || state.activeConvo !== req.key) return;
    renderTimeline(!req.jumpMsgId && !req.jumpMsgKey, true);
    if (req.jumpMsgId || req.jumpMsgKey) {
      setTimeout(() => jumpToMessage(req.jumpMsgId, req.jumpMsgKey), 40);
    }
  }

  function selectConversation(key, jumpMsgId = "", jumpMsgKey = "") {
    if (!key) return;
    if (state.activeConvo === key && !jumpMsgId && !jumpMsgKey) {
      return;
    }
    const prevKey = state.activeConvo;
    if (prevKey && prevKey !== key) {
      saveDraftForConvo(prevKey);
      sendTypingState(false);
      state.inspectorSearch = "";
      state.inspectorLimit = 48;
      state.timelineWindow = TIMELINE_WINDOW_INIT;
    }
    state.activeConvo = key;
    const recentChanged = touchRecentConvo(key);
    const unreadCount = state.unreadByConvo.get(key) || 0;
    const hadUnread = unreadCount > 0;
    if (hadUnread) {
      const incoming = state.messages.filter((m) => messageConvoKey(m) === key && !m.isOutgoing);
      const firstUnread = incoming.length ? incoming[Math.max(0, incoming.length - unreadCount)] : null;
      state.unreadDividerMsgKey = firstUnread
        ? (firstUnread.table && firstUnread.logId ? `${firstUnread.table}:${firstUnread.logId}` : (firstUnread.messageId || ""))
        : "";
      state.unreadByConvo.delete(key);
      syncTaskbarUnreadBadge();
    } else if (prevKey !== key) {
      state.unreadDividerMsgKey = "";
    }
    $("typingBar")?.classList.add("hidden");
    restoreDraftForConvo(key);

    if (hadUnread) {
      renderSidebar();
    } else {
      updateActiveSelectionInSidebar(prevKey, key);
      if (recentChanged) renderRecentTabs();
    }
    renderHeader();
    sendReadReceiptsForConvo(key);

    // Normal clicks render on the next animation frame (~16ms); rapid tab-switch
    // spam (<180ms between clicks) settles for 75ms so throwaway chats are not
    // parsed into DOM or decoded as images.
    const now = performance.now();
    const isRapid = now - lastConvoSwitchAt < 180;
    lastConvoSwitchAt = now;
    pendingConvoSwitch = { key, jumpMsgId, jumpMsgKey };
    if (convoSwitchRaf) { cancelAnimationFrame(convoSwitchRaf); convoSwitchRaf = 0; }
    if (convoSwitchTimer) { clearTimeout(convoSwitchTimer); convoSwitchTimer = 0; }
    if (isRapid && !jumpMsgId && !jumpMsgKey) {
      convoSwitchTimer = setTimeout(() => {
        convoSwitchTimer = 0;
        convoSwitchRaf = requestAnimationFrame(flushPendingConvoSwitch);
      }, 75);
    } else {
      convoSwitchRaf = requestAnimationFrame(flushPendingConvoSwitch);
    }
  }

  function setReplyTarget(m) {
    if (!m) {
      state.replyTo = null;
      if (!state.editTarget) $("replyStrip").classList.add("hidden");
      return;
    }
    state.editTarget = null;
    state.replyTo = m;
    $("replyTargetSender").textContent = m.from;
    $("replyTargetText").textContent = cleanBody(m).slice(0, 100) || m.fileName || "Message";
    $("replyStrip").classList.remove("hidden");
    $("composerInput").focus();
  }

  function setEditTarget(m) {
    if (!m) {
      const wasEditing = Boolean(state.editTarget);
      state.editTarget = null;
      if (!state.replyTo) $("replyStrip").classList.add("hidden");
      if (wasEditing) {
        $("composerInput").value = "";
        $("composerInput").style.height = "auto";
      }
      return;
    }
    if (!m.isOutgoing || !m.messageId || isDeletedMessage(m) || m.isFile || m.filePath || m.isBuzz || m.isVoiceCall) return;
    state.replyTo = null;
    state.editTarget = m;
    const orig = cleanBody(m);
    $("replyTargetSender").textContent = "Editing message";
    $("replyTargetText").textContent = orig.slice(0, 100) || "Message";
    $("replyStrip").classList.remove("hidden");
    const inp = $("composerInput");
    inp.value = orig;
    inp.style.height = "auto";
    inp.style.height = Math.min(inp.scrollHeight, 120) + "px";
    inp.focus();
    inp.setSelectionRange(inp.value.length, inp.value.length);
  }

  function sendTypingState(typing) {
    if (typing && state.config.sendTyping === false) return;
    const cur = getActiveConversationObj();
    if (!cur || !state.auth.authenticated) return;
    const now = Date.now();
    if (typing && state.typingSentActive && now - (state.typingLastSentAt || 0) < 3000) return;
    state.typingSentActive = typing;
    if (typing) {
      state.typingLastSentAt = now;
      api()?.SendTyping?.(cur.title, cur.chatKey || "", !!cur.isRoom, true);
    }
  }

  function resolveAckActorName(rawName) {
    const s = String(rawName || "").trim();
    if (!s) return "";
    if (/^\d+$/.test(s)) {
      const num = Number(s);
      const hit = (state.contacts || []).find((c) => Number(c.serverUserId) === num || Number(c.userId) === num);
      if (hit && hit.displayName) return hit.displayName;
    }
    return s;
  }

  function parseAckUsers(raw) {
    if (!raw) return [];
    const out = [];
    const seen = new Set();
    for (const part of String(raw).split(/[;,]/)) {
      const trimmed = part.trim();
      if (!trimmed) continue;
      const pieces = trimmed.split("||");
      const name = resolveAckActorName(pieces[0] || "");
      const time = (pieces[1] || "").trim();
      if (!name) continue;
      const key = name.toLowerCase();
      if (seen.has(key)) continue;
      seen.add(key);
      out.push({ name, time });
    }
    return out;
  }

  async function acknowledgeMessageByKey(msgKey) {
    const m = state.messages.find((x) => `${x.table}:${x.logId}` === msgKey);
    if (!m || !m.messageId) return;
    const cur = getActiveConversationObj();
    const chatKey = m.chatKey || (cur && cur.chatKey) || "";
    const mode = m.isOutgoing ? "request" : "send";
    try {
      await api().AcknowledgeMessage({
        chatKey,
        messageId: m.messageId,
        table: m.table || "",
        isRoom: Boolean(m.isChatroom),
        mode,
      });
      showToast(mode === "request" ? "Acknowledgement requested" : "Acknowledged", "success", 1400);
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3200);
    }
  }

  let confirmResolver = null;

  function showConfirmDialog({ title = "Confirm", message = "", preview = "", confirmLabel = "Confirm", danger = false } = {}) {
    return new Promise((resolve) => {
      if (confirmResolver) confirmResolver(false);
      confirmResolver = resolve;
      $("confirmTitle").textContent = title;
      $("confirmDesc").textContent = message;
      const pw = $("confirmPreviewWrap");
      if (preview) {
        $("confirmPreview").innerHTML = `<span>${esc(preview)}</span>`;
        pw.classList.remove("hidden");
      } else {
        pw.classList.add("hidden");
      }
      const okBtn = $("confirmOkBtn");
      okBtn.textContent = confirmLabel;
      okBtn.classList.toggle("btn-danger", Boolean(danger));
      $("confirmBackdrop").classList.remove("hidden");
      okBtn.focus();
    });
  }

  function resolveConfirmDialog(val) {
    $("confirmBackdrop").classList.add("hidden");
    if (confirmResolver) {
      const fn = confirmResolver;
      confirmResolver = null;
      fn(Boolean(val));
    }
  }

  async function deleteMessageByKey(msgKey) {
    const m = state.messages.find((x) => `${x.table}:${x.logId}` === msgKey);
    if (!m || !m.messageId || !m.isOutgoing || isDeletedMessage(m)) return;
    const snippet = (m.isFile || m.filePath)
      ? `📎 ${m.fileName || "Attachment"}`
      : cleanBody(m).slice(0, 140);
    const ok = await showConfirmDialog({
      title: "Delete message?",
      message: "This will remove the message for everyone in this conversation.",
      preview: snippet,
      confirmLabel: "Delete",
      danger: true,
    });
    if (!ok) return;
    const cur = getActiveConversationObj();
    const chatKey = m.chatKey || (cur && cur.chatKey) || "";
    try {
      await api().DeleteMessage({
        chatKey,
        messageId: m.messageId,
        table: m.table || "",
        isRoom: Boolean(m.isChatroom),
        isFile: Boolean(m.isFile || m.filePath),
      });
      showToast("Message removed", "success", 1500);
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3200);
    }
  }

  let forwardState = { msg: null, selected: new Set(), query: "", sending: false };

  function buildForwardCandidates() {
    const convos = buildConversations();
    const seen = new Set();
    const out = [];
    for (const c of convos) {
      if (!c.chatKey) continue;
      const id = c.isRoom ? `room:${c.chatKey.toLowerCase()}` : (c.key || `dm:${c.chatKey.toLowerCase()}`);
      if (seen.has(id)) continue;
      seen.add(id);
      out.push({ id, title: c.title, chatKey: c.chatKey, isRoom: Boolean(c.isRoom), status: c.status || "", sub: c.isRoom ? "Chatroom" : (c.group || normalizeStatusLabel(c.status) || "Direct message") });
    }
    for (const ct of state.contacts || []) {
      const ck = ct.userKey || (ct.serverUserId ? `${ct.serverUserId}@a` : "");
      if (!ck || !ct.displayName) continue;
      const id = dmConvoKeyForContact(ct);
      if (seen.has(id)) continue;
      seen.add(id);
      out.push({ id, title: ct.displayName, chatKey: ck, isRoom: false, status: ct.status || "", sub: ct.groupName || normalizeStatusLabel(ct.status) || "Contact" });
    }
    return out;
  }

  function renderForwardList() {
    const listEl = $("forwardList");
    if (!listEl) return;
    const q = forwardState.query.trim().toLowerCase();
    const items = buildForwardCandidates().filter((it) => !q || it.title.toLowerCase().includes(q) || it.sub.toLowerCase().includes(q));
    if (!items.length) {
      listEl.innerHTML = `<div class="empty-inline" style="padding:18px;text-align:center;color:var(--text-3);font-size:12px;">No matching recipients</div>`;
    } else {
      listEl.innerHTML = items.map((it) => {
        const sel = forwardState.selected.has(it.id);
        const stCls = it.isRoom ? "" : statusClass(it.status);
        return `
          <button type="button" class="forward-row ${sel ? "selected" : ""}" data-fwd-id="${esc(it.id)}">
            <span class="forward-check">${sel ? "✓" : ""}</span>
            ${it.isRoom ? `<span class="st-dot" style="background:var(--accent)"></span>` : `<span class="st-dot ${stCls}"></span>`}
            <div class="forward-row-info">
              <span class="forward-row-name">${esc(it.title)}</span>
              <span class="forward-row-sub">${esc(it.sub)}</span>
            </div>
          </button>`;
      }).join("");
    }
    const n = forwardState.selected.size;
    if ($("forwardCountLabel")) $("forwardCountLabel").textContent = n ? `${n} recipient${n > 1 ? "s" : ""} selected` : "Select recipients";
    if ($("confirmForwardBtn")) {
      $("confirmForwardBtn").disabled = forwardState.sending || n === 0;
      $("confirmForwardBtn").textContent = forwardState.sending ? "Forwarding…" : (n > 1 ? `Forward (${n})` : "Forward");
    }
  }

  // ================= GROUP CHAT CREATE / INVITE / LEAVE =================
  let groupModalState = { mode: "create", roomKey: "", excludeIds: new Set(), selected: new Set(), query: "", submitting: false };

  function renderGroupMemberList() {
    const listEl = $("groupMemberList");
    if (!listEl) return;
    const q = groupModalState.query.trim().toLowerCase();
    const myBare = (state.auth?.myJid || "").toLowerCase().split("/")[0];
    const selfName = (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();
    const contacts = (state.contacts || []).filter((c) => {
      if (!c.serverUserId || c.isHidden) return false;
      const bare = (c.userKey || "").toLowerCase().split("/")[0];
      if (myBare && bare === myBare) return false;
      if (selfName && (c.displayName || "").trim().toLowerCase() === selfName) return false;
      if (groupModalState.excludeIds.has(Number(c.serverUserId))) return false;
      if (!q) return true;
      return (c.displayName || "").toLowerCase().includes(q) || (c.groupName || "").toLowerCase().includes(q);
    });
    contacts.sort((a, b) => {
      const sa = groupModalState.selected.has(Number(a.serverUserId)) ? 0 : 1;
      const sb = groupModalState.selected.has(Number(b.serverUserId)) ? 0 : 1;
      if (sa !== sb) return sa - sb;
      const oa = statusClass(a.status) ? 0 : 1;
      const ob = statusClass(b.status) ? 0 : 1;
      if (oa !== ob) return oa - ob;
      return (a.displayName || "").localeCompare(b.displayName || "");
    });
    listEl.innerHTML = contacts.length
      ? contacts.map((c) => {
          const uid = Number(c.serverUserId);
          const sel = groupModalState.selected.has(uid);
          const stCls = statusClass(c.status);
          const [fg, bg] = hashColor(c.displayName);
          return `
            <button type="button" class="forward-row ${sel ? "selected" : ""}" data-grp-uid="${uid}">
              <span class="forward-check">${sel ? "✓" : ""}</span>
              <div class="avatar-wrap small"><div class="avatar" style="color:${fg};background:${bg};">${avatarInner(c.displayName, false, c.avatarUrl)}</div>${stCls ? `<span class="avatar-presence ${stCls}"></span>` : ""}</div>
              <div class="forward-row-info">
                <span class="forward-row-name">${esc(c.displayName)}</span>
                <span class="forward-row-sub">${esc(c.groupName || normalizeStatusLabel(c.status) || "Offline")}</span>
              </div>
            </button>`;
        }).join("")
      : `<div class="sidebar-empty">No matching contacts</div>`;
    const n = groupModalState.selected.size;
    if ($("groupCountLabel")) {
      $("groupCountLabel").textContent = n ? `${n} ${n === 1 ? "person" : "people"} selected` : "Select people";
    }
    const btn = $("confirmGroupModalBtn");
    if (btn) {
      btn.disabled = groupModalState.submitting || n === 0;
      if (groupModalState.mode === "invite") {
        btn.textContent = groupModalState.submitting ? "Inviting…" : (n > 0 ? `Invite (${n})` : "Invite");
      } else {
        btn.textContent = groupModalState.submitting ? "Creating…" : (n > 0 ? `Create Group (${n})` : "Create Group");
      }
    }
  }

  function openGroupChatModal(mode = "create", roomKey = "", preselectIds = [], excludeIds = []) {
    groupModalState = {
      mode,
      roomKey: roomKey || "",
      excludeIds: new Set((excludeIds || []).map(Number).filter((x) => x > 0)),
      selected: new Set((preselectIds || []).map(Number).filter((x) => x > 0)),
      query: "",
      submitting: false,
    };
    const isInvite = mode === "invite";
    if ($("groupModalTitle")) $("groupModalTitle").textContent = isInvite ? "Add People to Group" : "New Group Chat";
    if ($("groupModalDesc")) $("groupModalDesc").textContent = isInvite ? "Invite colleagues to join this conversation" : "Select people to start a group conversation";
    if ($("groupNameInput")) {
      $("groupNameInput").value = "";
      $("groupNameInput").classList.toggle("hidden", isInvite);
    }
    if ($("groupSearchInput")) $("groupSearchInput").value = "";
    renderGroupMemberList();
    $("groupChatBackdrop").classList.remove("hidden");
    (isInvite ? $("groupSearchInput") : $("groupNameInput"))?.focus();
  }

  function closeGroupChatModal() {
    $("groupChatBackdrop")?.classList.add("hidden");
    groupModalState.selected.clear();
  }

  async function submitGroupChatModal() {
    if (groupModalState.submitting || groupModalState.selected.size === 0) return;
    const memberIds = [...groupModalState.selected];
    groupModalState.submitting = true;
    renderGroupMemberList();
    try {
      if (groupModalState.mode === "invite") {
        const res = await api().InviteToGroupChat({ roomKey: groupModalState.roomKey, memberIds });
        closeGroupChatModal();
        showToast(res.detail || "Invited members", "success", 2000);
        renderInspector();
      } else {
        const name = ($("groupNameInput")?.value || "").trim();
        const res = await api().CreateGroupChat({ name, memberIds });
        closeGroupChatModal();
        showToast(res.detail || "Group chat created", "success", 2000);
        if (res && res.convoKey) {
          setActiveRailTab("all");
          // The om:directory event can land after this returns; register
          // the empty group locally right away so it appears (and can be
          // selected) instead of waiting for that event.
          if (res.roomKey) {
            const rk = String(res.roomKey).toLowerCase();
            const known = (state.chatrooms || []).some(
              (r) =>
                r &&
                ((r.key || "").toLowerCase() === rk ||
                  (r.newKey || "").toLowerCase() === rk)
            );
            if (!known) {
              state.chatrooms = state.chatrooms || [];
              state.chatrooms.unshift({
                chatroomId: 0,
                key: res.roomKey,
                newKey: res.roomKey,
                name: res.name || res.roomKey,
                isActive: true,
                allowLeave: true,
                members: [],
              });
              invalidateConvoCache();
            }
          }
          renderSidebar();
          selectConversation(res.convoKey);
          document
            .querySelector(".convo-row.active")
            ?.scrollIntoView({ block: "center" });
        }
      }
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3500);
    } finally {
      groupModalState.submitting = false;
      renderGroupMemberList();
    }
  }

  async function leaveActiveGroupChat(cur) {
    if (!cur || !cur.isRoom) return;
    const ok = await showConfirmDialog({
      title: "Leave Group Chat?",
      message: `You will stop receiving messages from "${cur.title}".`,
      confirmLabel: "Leave Group",
      danger: true,
    });
    if (!ok) return;
    try {
      const roomKey = cur.chatKey || String(cur.key || "").replace(/^room:/, "");
      await api().LeaveGroupChat(roomKey);
      for (const r of state.chatrooms || []) {
        if (r.key === roomKey || r.newKey === roomKey) r.isActive = false;
      }
      if (!Array.isArray(state.config.leftRooms)) state.config.leftRooms = [];
      if (!state.config.leftRooms.includes(cur.key)) state.config.leftRooms.push(cur.key);
      invalidateConvoCache();
      closeRecentTab(cur.key);
      const nextConvos = buildConversations();
      state.activeConvo = nextConvos.length ? nextConvos[0].key : "";
      renderSidebar();
      renderTimeline(false);
      renderInspector();
      showToast("Left group chat", "success", 2000);
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3500);
    }
  }

  async function deleteActiveGroupChat(cur) {
    if (!cur || !cur.isRoom) return;
    const ok = await showConfirmDialog({
      title: "Delete Group Chat?",
      message: `Delete "${cur.title}" on the server (if you are the owner) and remove its local chat history from Outpost Phoenix?`,
      confirmLabel: "Delete Group",
      danger: true,
    });
    if (!ok) return;
    try {
      const roomKey = cur.chatKey || String(cur.key || "").replace(/^room:/, "");
      const normKey = String(roomKey).toLowerCase();
      await api().DeleteGroupChat(roomKey);
      state.chatrooms = (state.chatrooms || []).filter(
        (r) => String(r.key || "").toLowerCase() !== normKey && String(r.newKey || "").toLowerCase() !== normKey
      );
      state.messages = (state.messages || []).filter(
        (m) => messageConvoKey(m) !== cur.key && !(m.isChatroom && String(m.chatKey || "").toLowerCase() === normKey)
      );
      if (!Array.isArray(state.config.leftRooms)) state.config.leftRooms = [];
      if (!state.config.leftRooms.includes(cur.key)) state.config.leftRooms.push(cur.key);
      invalidateConvoCache();
      closeRecentTab(cur.key);
      const nextConvos = buildConversations();
      state.activeConvo = nextConvos.length ? nextConvos[0].key : "";
      renderSidebar();
      renderTimeline(false);
      renderInspector();
      showToast("Group chat deleted", "success", 2000);
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3500);
    }
  }

  // ================= EDIT CHAT ROOM DIALOG =================
  let editRoom = null;

  function editRoomSelfName() {
    return (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();
  }

  function editRoomFindRoom(chatKey) {
    const want = String(chatKey || "").toLowerCase().split("/")[0];
    return (state.chatrooms || []).find((r) => {
      const k1 = String(r.key || r.roomKey || "").toLowerCase().split("/")[0];
      const k2 = String(r.newKey || "").toLowerCase().split("/")[0];
      return k1 === want || k2 === want;
    }) || null;
  }

  function openEditRoomModal(cur) {
    const chatKey = cur.chatKey || String(cur.key || "").replace(/^room:/, "");
    const room = editRoomFindRoom(chatKey);
    const selfLow = editRoomSelfName();
    const selected = new Set();
    const roleById = new Map();
    for (const m of cur.members || []) {
      const id = Number(m.serverUserId || 0);
      if (!id) continue;
      roleById.set(id, String(m.role || "").toUpperCase());
      if ((m.displayName || "").trim().toLowerCase() === selfLow) continue;
      selected.add(id);
    }
    editRoom = {
      chatKey,
      name: (room && room.name) || cur.title || "",
      selected,
      roleById,
      photoPath: "",
      previewUrl: "",
      removePhoto: false,
      avatarUrl: (room && room.avatarUrl) || "",
    };
    if ($("editRoomNameInput")) $("editRoomNameInput").value = editRoom.name;
    if ($("editRoomAdminOnly")) $("editRoomAdminOnly").checked = Boolean(room && room.adminOnly);
    if ($("editRoomAllowLeave")) $("editRoomAllowLeave").checked = !(room && room.allowLeave === false);
    if ($("editRoomAvailSearch")) $("editRoomAvailSearch").value = "";
    if ($("editRoomSelSearch")) $("editRoomSelSearch").value = "";
    updateEditRoomPhotoPreview();
    renderEditRoomLists();
    $("editRoomBackdrop")?.classList.remove("hidden");
    setTimeout(() => {
      const inp = $("editRoomNameInput");
      inp?.focus();
      inp?.select();
    }, 20);
  }

  function closeEditRoomModal() {
    $("editRoomBackdrop")?.classList.add("hidden");
  }

  function updateEditRoomPhotoPreview() {
    const wrap = $("editRoomPhotoWrap");
    const stateEl = $("editRoomPhotoState");
    if (!wrap || !editRoom) return;
    const url = editRoom.removePhoto ? "" : (editRoom.previewUrl || editRoom.avatarUrl);
    wrap.innerHTML = avatarInner(editRoom.name, true, url);
    if (stateEl) {
      stateEl.textContent = editRoom.removePhoto ? "Photo will be removed" : editRoom.photoPath ? "New photo selected" : "";
    }
  }

  function editRoomPersonRow(person, locked) {
    const [fg, bg] = hashColor(person.name);
    const role = person.role === "O" ? "Owner" : person.role === "A" ? "Admin" : "";
    return `<div class="edit-room-row${locked ? " locked" : ""}" data-edit-uid="${person.id}" title="${locked ? esc(person.name) : "Click to move"}">
      <span class="avatar" style="color:${fg};background:${bg};">${avatarInner(person.name, false, person.avatarUrl || "")}</span>
      <span>${esc(person.name)}</span>
      ${role ? `<span class="edit-room-role">${role}</span>` : ""}
    </div>`;
  }

  function renderEditRoomLists() {
    if (!editRoom) return;
    const selfLow = editRoomSelfName();
    const availQ = ($("editRoomAvailSearch")?.value || "").trim().toLowerCase();
    const selQ = ($("editRoomSelSearch")?.value || "").trim().toLowerCase();
    const people = new Map();
    for (const c of state.contacts || []) {
      const id = Number(c.serverUserId || 0);
      if (!id || !c.displayName) continue;
      if (c.displayName.trim().toLowerCase() === selfLow) continue;
      people.set(id, { id, name: c.displayName, avatarUrl: c.avatarUrl || "", role: editRoom.roleById.get(id) || "" });
    }
    for (const [id, role] of editRoom.roleById) {
      if (!people.has(id)) people.set(id, { id, name: `User ${id}`, avatarUrl: "", role });
    }
    const avail = [...people.values()].filter((p) => !editRoom.selected.has(p.id) && (!availQ || p.name.toLowerCase().includes(availQ)));
    const sel = [...editRoom.selected].map((id) => people.get(id)).filter((p) => p && (!selQ || p.name.toLowerCase().includes(selQ)));
    avail.sort((a, b) => a.name.localeCompare(b.name));
    sel.sort((a, b) => a.name.localeCompare(b.name));
    if ($("editRoomAvailCount")) $("editRoomAvailCount").textContent = String(avail.length);
    if ($("editRoomSelCount")) $("editRoomSelCount").textContent = String(editRoom.selected.size);
    if ($("editRoomAvailList")) {
      $("editRoomAvailList").innerHTML = avail.length ? avail.map((p) => editRoomPersonRow(p, false)).join("") : `<div class="empty-inline">No users</div>`;
    }
    if ($("editRoomSelList")) {
      $("editRoomSelList").innerHTML = sel.length ? sel.map((p) => editRoomPersonRow(p, p.role === "O")).join("") : `<div class="empty-inline">No users selected</div>`;
    }
  }

  async function submitEditRoom() {
    if (!editRoom) return;
    const name = ($("editRoomNameInput")?.value || "").trim();
    if (!name) {
      showToast("Group name is required", "error", 2200);
      return;
    }
    const btn = $("confirmEditRoomBtn");
    if (btn) btn.disabled = true;
    try {
      const res = await api().UpdateRoomSettings({
        chatKey: editRoom.chatKey,
        name,
        memberIds: [...editRoom.selected],
        adminOnly: Boolean($("editRoomAdminOnly")?.checked),
        allowLeave: Boolean($("editRoomAllowLeave")?.checked),
        removePhoto: editRoom.removePhoto,
        photoPath: editRoom.photoPath || "",
      });
      if (res && res.ok === false) throw new Error(res.detail || "Save failed");
      closeEditRoomModal();
      showToast("Group updated", "success", 1800);
      renderHeader();
      renderSidebar();
      renderInspector();
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3200);
    } finally {
      if (btn) btn.disabled = false;
    }
  }

  let mentionState = { open: false, items: [], activeIdx: 0, startPos: -1 };

  function closeMentionPopover() {
    mentionState.open = false;
    mentionState.items = [];
    mentionState.activeIdx = 0;
    mentionState.startPos = -1;
    $("mentionPopover")?.classList.add("hidden");
  }

  function getMentionCandidates(query) {
    const cur = getActiveConversationObj();
    if (!cur || !cur.isRoom) return [];
    const q = (query || "").toLowerCase();
    const myBare = (state.auth?.myJid || "").toLowerCase().split("/")[0];
    const selfName = (state.status.selfName || state.auth.displayName || "").trim().toLowerCase();
    const byName = new Map();
    for (const c of state.contacts || []) {
      if (c.displayName) byName.set(c.displayName.toLowerCase(), c);
    }
    const list = [];
    if (!q || "all".includes(q) || "everyone".includes(q)) {
      list.push({ name: "All", sub: "Notify everyone in this group", isAll: true, avatarUrl: "", status: "" });
    }
    const source = (cur.members && cur.members.length)
      ? cur.members.map((m) => {
          const c = byName.get((m.displayName || "").toLowerCase()) ||
            (state.contacts || []).find((x) => x.serverUserId && x.serverUserId === m.serverUserId);
          return {
            name: m.displayName || (c && c.displayName) || "",
            sub: (c && c.groupName) || (m.role === "O" ? "Owner" : "Member"),
            avatarUrl: (c && c.avatarUrl) || "",
            status: (c && c.status) || "",
            userKey: (c && c.userKey) || "",
          };
        })
      : (state.contacts || []).filter((c) => !c.isHidden && c.displayName).map((c) => ({
          name: c.displayName,
          sub: c.groupName || normalizeStatusLabel(c.status) || "",
          avatarUrl: c.avatarUrl || "",
          status: c.status || "",
          userKey: c.userKey || "",
        }));
    const seen = new Set();
    for (const it of source) {
      if (!it.name) continue;
      const low = it.name.toLowerCase();
      if (seen.has(low) || (selfName && low === selfName)) continue;
      if (myBare && it.userKey && it.userKey.toLowerCase().split("/")[0] === myBare) continue;
      seen.add(low);
      if (!q || low.includes(q)) list.push(it);
    }
    return list.slice(0, 10);
  }

  function renderMentionPopover() {
    const pop = $("mentionPopover");
    if (!pop) return;
    if (!mentionState.open || !mentionState.items.length) {
      pop.classList.add("hidden");
      return;
    }
    pop.innerHTML = mentionState.items.map((it, idx) => {
      const [fg, bg] = hashColor(it.name);
      const stCls = it.isAll ? "" : statusClass(it.status);
      return `
        <button type="button" class="mention-item ${idx === mentionState.activeIdx ? "active" : ""}" data-mention-idx="${idx}">
          <div class="avatar-wrap small">
            <div class="avatar" style="color:${fg};background:${bg};">${it.isAll ? "@" : avatarInner(it.name, false, it.avatarUrl)}</div>
            ${stCls ? `<span class="avatar-presence ${stCls}"></span>` : ""}
          </div>
          <div class="mention-item-info">
            <span class="mention-item-name">@${esc(it.name)}</span>
            ${it.sub ? `<span class="mention-item-sub">${esc(it.sub)}</span>` : ""}
          </div>
        </button>`;
    }).join("");
    pop.classList.remove("hidden");
  }

  function updateMentionFromComposer() {
    const inp = $("composerInput");
    const cur = getActiveConversationObj();
    if (!inp || !cur || !cur.isRoom) {
      closeMentionPopover();
      return;
    }
    const pos = inp.selectionStart ?? inp.value.length;
    const before = inp.value.slice(0, pos);
    const match = before.match(/(?:^|\s)@([^\s@]{0,28})$/);
    if (!match) {
      closeMentionPopover();
      return;
    }
    const query = match[1];
    const items = getMentionCandidates(query);
    if (!items.length) {
      closeMentionPopover();
      return;
    }
    mentionState.open = true;
    mentionState.items = items;
    mentionState.activeIdx = Math.min(mentionState.activeIdx, items.length - 1);
    mentionState.startPos = pos - query.length - 1;
    renderMentionPopover();
  }

  function applyMentionSelection(idx) {
    const inp = $("composerInput");
    const it = mentionState.items[idx];
    if (!inp || !it || mentionState.startPos < 0) {
      closeMentionPopover();
      return;
    }
    const pos = inp.selectionStart ?? inp.value.length;
    const before = inp.value.slice(0, mentionState.startPos);
    const after = inp.value.slice(pos);
    const insert = /\s/.test(it.name) ? `@"${it.name}" ` : `@${it.name} `;
    inp.value = before + insert + after;
    const newPos = before.length + insert.length;
    inp.setSelectionRange(newPos, newPos);
    resizeComposerInput(inp);
    closeMentionPopover();
    inp.focus();
  }

  function openForwardModal(m) {
    if (!m || isDeletedMessage(m)) return;
    forwardState = { msg: m, selected: new Set(), query: "", sending: false };
    const sender = m.isOutgoing ? (state.status.selfName || state.auth.displayName || "You") : (m.from || m.peerName || "Sender");
    const body = cleanBody(m);
    const previewText = (m.isFile || m.filePath)
      ? `📎 ${m.fileName || "Attachment"}${m.fileDescription ? ` — ${m.fileDescription.replace(/&lt;/g, "<").replace(/&gt;/g, ">")}` : ""}`
      : (body || "Message");
    $("forwardPreview").innerHTML = `<strong>${esc(sender)}</strong><span>${esc(previewText.slice(0, 220))}</span>`;
    $("forwardSearchInput").value = "";
    $("forwardNoteInput").value = "";
    renderForwardList();
    $("forwardBackdrop").classList.remove("hidden");
    $("forwardSearchInput").focus();
  }

  function closeForwardModal() {
    $("forwardBackdrop").classList.add("hidden");
    forwardState.msg = null;
    forwardState.selected.clear();
  }

  async function executeForward() {
    const m = forwardState.msg;
    if (!m || forwardState.sending || forwardState.selected.size === 0) return;
    const candidates = new Map(buildForwardCandidates().map((c) => [c.id, c]));
    const targets = [...forwardState.selected].map((id) => candidates.get(id)).filter(Boolean);
    if (!targets.length) return;

    const note = ($("forwardNoteInput")?.value || "").trim();
    const isFile = Boolean(m.isFile || m.filePath);
    const origID = m.messageId || m.id || "";

    forwardState.sending = true;
    renderForwardList();
    let okCount = 0;
    let lastErr = "";
    for (const t of targets) {
      try {
        if (isFile) {
          await api().SendMessage({
            targetName: t.title,
            targetKey: t.chatKey,
            targetType: t.isRoom ? "room" : "dm",
            message: note,
            mode: "forward",
            replyToID: origID,
            filePath: m.filePath || m.fileName || "",
          });
        } else {
          await api().SendMessage({
            targetName: t.title,
            targetKey: t.chatKey,
            targetType: t.isRoom ? "room" : "dm",
            message: note,
            mode: "forward",
            replyToID: origID,
          });
        }
        okCount++;
      } catch (err) {
        lastErr = String(err).replace(/^Error:\s*/i, "");
      }
    }
    forwardState.sending = false;
    if (okCount > 0) {
      closeForwardModal();
      showToast(okCount === 1 ? `Forwarded to ${targets[0].title}` : `Forwarded to ${okCount} chats`, "success", 2000);
    } else {
      renderForwardList();
      showToast(lastErr || "Forward failed", "error", 3200);
    }
  }

  function setNeedAck(on) {
    state.needAck = Boolean(on);
    const btn = $("ackToggleBtn");
    if (btn) btn.classList.toggle("active", state.needAck);
    const inp = $("composerInput");
    if (inp) {
      const cur = getActiveConversationObj();
      inp.placeholder = state.needAck
        ? "Write a message requiring acknowledgement…"
        : cur
          ? `Message ${cur.isRoom ? "#" : ""}${cur.title}…`
          : "Write a message…";
    }
  }

  async function executeSend(mode = "chat", overrideText = "", filePath = "", statusText = "", opts = {}) {
    const cur = getActiveConversationObj();
    let text = mode === "file" ? String(overrideText || "") : (overrideText || $("composerInput").value.trim());

    if (mode !== "status" && !cur) {
      showToast("Select a conversation first.", "error");
      return false;
    }
    if (mode === "chat" && !text) return false;

    const allowReply = opts.allowReply !== undefined ? Boolean(opts.allowReply) : mode === "chat";
    const replyToId = allowReply && state.replyTo ? (state.replyTo.messageId || "") : "";
    const keepLock = Boolean(opts.keepLock);

    if (!keepLock) {
      state.sending = true;
      $("sendBtn").disabled = true;
    }

    try {
      const res = await api().SendMessage({
        targetName: cur ? cur.title : "",
        targetKey: cur ? (cur.chatKey || (cur.isRoom ? String(cur.key || "").replace(/^room:/, "") : "")) : "",
        targetType: cur && cur.isRoom ? "room" : "dm",
        message: text,
        replyToId,
        mode,
        filePath,
        statusText,
        needAck: (mode === "chat" || mode === "file") && Boolean(state.needAck),
      });
      if (cur && !cur.isRoom && (mode === "chat" || mode === "file" || mode === "buzz") && isConvoArchived(cur.key)) {
        setConvoArchived(cur.key, false, true);
      }
      if (mode === "chat") {
        $("composerInput").value = "";
        $("composerInput").style.height = "auto";
        setReplyTarget(null);
        setNeedAck(false);
        state.drafts.delete(state.activeConvo);
        persistDrafts();
        if (state.unreadDividerMsgKey) {
          state.unreadDividerMsgKey = "";
          $("timeline")?.querySelector(".unread-divider")?.remove();
        }
        sendTypingState(false);
      } else {
        if (replyToId) setReplyTarget(null);
        if (mode === "file" && state.unreadDividerMsgKey) {
          state.unreadDividerMsgKey = "";
          $("timeline")?.querySelector(".unread-divider")?.remove();
        }
        showToast(res.detail || "Sent", "success", 2000);
      }
      return true;
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 5000);
      return false;
    } finally {
      if (!keepLock) {
        state.sending = false;
        $("sendBtn").disabled = false;
      }
    }
  }

  function closeReactPicker() {
    state.reactPickerMsgKey = "";
    $("reactPicker").classList.add("hidden");
  }

  function closeEmojiPanel() {
    state.emojiPanelMode = "";
    state.emojiPanelMsgKey = "";
    state.emojiCustomizing = false;
    state.emojiCustomSlot = 0;
    $("emojiPanel").classList.add("hidden");
  }

  function renderYourReactionsBar() {
    const bar = $("emojiCustomBar");
    if (!bar) return;
    const slots = getQuickReactEmojis(7);
    const editing = state.emojiCustomizing;
    $("emojiCustomLabel").textContent = editing ? "Pick an emoji to replace slot" : "Your reactions";
    $("emojiCustomToggleBtn").textContent = editing ? "Done" : "Customize";
    $("emojiCustomToggleBtn").classList.toggle("active", editing);
    $("emojiCustomResetBtn").classList.toggle("hidden", !editing);
    $("emojiCustomSlots").innerHTML = slots
      .map(
        (em, idx) =>
          `<button type="button" class="emoji-slot ${editing && state.emojiCustomSlot === idx ? "editing" : ""}" data-react-slot="${idx}" title="${editing ? "Click to select slot" : "React " + esc(em)}">${em}</button>`
      )
      .join("");
  }

  let _filteredEmojiCatalog = null;
  let _emojiFilterInProgress = false;

  function startSupportedEmojiCatalogBuild(raw) {
    if (_filteredEmojiCatalog || _emojiFilterInProgress) return;
    _emojiFilterInProgress = true;
    try {
      const canvas = document.createElement("canvas");
      canvas.width = 24;
      canvas.height = 18;
      const ctx = canvas.getContext("2d", { willReadFrequently: true });
      if (!ctx) {
        _filteredEmojiCatalog = raw;
        _emojiFilterInProgress = false;
        return;
      }
      ctx.textBaseline = "top";
      ctx.font = '14px "Segoe UI Emoji", "Apple Color Emoji", "Noto Color Emoji", sans-serif';

      const singleWidth = ctx.measureText("😀").width || 16;
      const renderSig = (ch) => {
        ctx.clearRect(0, 0, 24, 18);
        ctx.fillText(ch, 1, 2);
        const data = ctx.getImageData(0, 0, 24, 18).data;
        let nonEmpty = 0;
        let hash = 2166136261;
        for (let i = 3; i < data.length; i += 4) {
          const a = data[i];
          if (a > 24) {
            nonEmpty++;
            hash ^= (i & 255) ^ (a >> 4);
            hash = Math.imul(hash, 16777619);
          }
        }
        return { nonEmpty, hash };
      };

      const tofuA = renderSig("\u{1FFFF}");
      const tofuB = renderSig("\u{1F900}");
      const entries = Object.entries(raw);
      const out = {};
      let catIdx = 0;
      let itemIdx = 0;
      let kept = [];
      const schedule = typeof requestIdleCallback === "function"
        ? (fn) => requestIdleCallback(fn, { timeout: 120 })
        : (fn) => setTimeout(() => fn({ timeRemaining: () => 8 }), 0);

      const step = (deadline) => {
        const CHUNK = 60;
        let processed = 0;
        while (catIdx < entries.length && processed < CHUNK) {
          const [cat, list] = entries[catIdx];
          if (itemIdx < list.length) {
            const entry = list[itemIdx++];
            processed++;
            const em = entry[0];
            const w = ctx.measureText(em).width;
            if (w <= singleWidth * 1.32) {
              const sig = renderSig(em);
              if (
                sig.nonEmpty > 0 &&
                !(sig.nonEmpty === tofuA.nonEmpty && sig.hash === tofuA.hash) &&
                !(sig.nonEmpty === tofuB.nonEmpty && sig.hash === tofuB.hash)
              ) {
                kept.push(entry);
              }
            }
          } else {
            if (kept.length) out[cat] = kept;
            kept = [];
            catIdx++;
            itemIdx = 0;
          }
          if (processed % 15 === 0 && deadline && typeof deadline.timeRemaining === "function" && deadline.timeRemaining() < 2) {
            break;
          }
        }
        if (catIdx < entries.length) {
          schedule(step);
        } else {
          _filteredEmojiCatalog = Object.keys(out).length ? out : raw;
          _emojiFilterInProgress = false;
          const panel = $("emojiPanel");
          if (panel && !panel.classList.contains("hidden")) {
            renderEmojiPanel();
          }
        }
      };
      schedule(step);
    } catch (_) {
      _filteredEmojiCatalog = raw;
      _emojiFilterInProgress = false;
    }
  }

  function getEmojiCatalog() {
    if (_filteredEmojiCatalog) return _filteredEmojiCatalog;
    const raw = (window.OUTPOST_EMOJIS && Object.keys(window.OUTPOST_EMOJIS).length) ? window.OUTPOST_EMOJIS : EMOJI_CATALOG;
    startSupportedEmojiCatalogBuild(raw);
    return raw;
  }

  function clampEmojiPanel() {
    const panel = $("emojiPanel");
    if (!panel || panel.classList.contains("hidden")) return;
    const vp = uiViewport();
    const pw = panel.offsetWidth || 344;
    const ph = panel.offsetHeight || 380;
    const curLeft = parseFloat(panel.style.left) || 12;
    const curTop = parseFloat(panel.style.top) || 12;
    const left = Math.max(12, Math.min(vp.w - pw - 12, curLeft));
    const top = Math.max(12, Math.min(vp.h - ph - 12, curTop));
    panel.style.left = `${left}px`;
    panel.style.top = `${top}px`;
  }

  function renderEmojiPanel() {
    renderYourReactionsBar();
    const catalog = getEmojiCatalog();
    const q = ($("emojiSearchInput").value || "").trim().toLowerCase();
    const cats = ["Recent", ...Object.keys(catalog)];
    if (!cats.includes(state.emojiCategory)) state.emojiCategory = "Smileys";
    $("emojiCats").innerHTML = cats
      .map(
        (c) => `<button class="emoji-cat-btn ${state.emojiCategory === c && !q ? "active" : ""}" data-ecat="${esc(c)}">${esc(c)}</button>`
      )
      .join("");

    let emojis = [];
    if (q) {
      const seen = new Set();
      for (const list of Object.values(catalog)) {
        for (const [em, tags] of list) {
          if (!seen.has(em) && (tags.toLowerCase().includes(q) || em.includes(q))) {
            seen.add(em);
            emojis.push(em);
          }
        }
      }
    } else if (state.emojiCategory === "Recent") {
      emojis = state.recentEmojis.length ? state.recentEmojis : DEFAULT_QUICK_EMOJIS;
    } else {
      emojis = (catalog[state.emojiCategory] || []).map(([em]) => em);
    }

    $("emojiGrid").innerHTML = emojis.length
      ? emojis.map((em) => `<button class="emoji-btn" data-emoji-pick="${esc(em)}">${em}</button>`).join("")
      : `<div class="sidebar-empty" style="grid-column:1/-1;padding:18px 0;">No emotes match "${esc(q)}"</div>`;
    clampEmojiPanel();
  }

  function openEmojiPanel(mode, anchorEl, msgKey = "") {
    // Measure anchor BEFORE closing reactPicker/contextMenu (hidden elements return 0,0!)
    const vp = uiViewport();
    const rect = anchorEl && anchorEl.getBoundingClientRect
      ? uiRect(anchorEl)
      : { left: vp.w / 2 - 172, top: vp.h / 2 - 190, bottom: vp.h / 2, width: 0, height: 0 };
    const anchorValid = rect.width > 0 || rect.height > 0 || rect.left > 0 || rect.top > 0;
    const baseLeft = anchorValid ? rect.left : (vp.w / 2 - 172);
    const baseTop = anchorValid ? rect.top : (vp.h / 2 - 190);
    const baseBottom = anchorValid ? rect.bottom : (baseTop + 28);

    closeReactPicker();
    closeGifPanel();
    state.emojiPanelMode = mode;
    state.emojiPanelMsgKey = msgKey;
    $("emojiSearchInput").value = "";
    const panel = $("emojiPanel");
    panel.classList.remove("hidden");
    renderEmojiPanel();

    const pw = panel.offsetWidth || 344;
    const ph = panel.offsetHeight || 380;
    const left = Math.max(12, Math.min(vp.w - pw - 12, baseLeft));
    const maxTop = Math.max(12, vp.h - ph - 12);
    let top = baseTop > ph + 16 ? baseTop - ph - 10 : baseBottom + 8;
    top = Math.max(12, Math.min(maxTop, top));
    panel.style.left = `${left}px`;
    panel.style.top = `${top}px`;
    setTimeout(() => $("emojiSearchInput").focus(), 20);
  }

  const gifPickerState = {
    query: "",
    page: 1,
    hasNext: false,
    loading: false,
    reqSeq: 0,
    debounceTimer: null,
    items: [],
  };

  function closeGifPanel() {
    const panel = $("gifPanel");
    if (!panel || panel.classList.contains("hidden")) return;
    panel.classList.add("hidden");
    if (gifPickerState.debounceTimer) {
      clearTimeout(gifPickerState.debounceTimer);
      gifPickerState.debounceTimer = null;
    }
  }

  function renderGifGrid(append = false) {
    const grid = $("gifGrid");
    const status = $("gifStatus");
    const moreWrap = $("gifMoreWrap");
    if (!grid) return;

    if (!append) grid.innerHTML = "";
    const html = gifPickerState.items
      .slice(append ? grid.children.length : 0)
      .map((it, offset) => {
        const idx = append ? grid.children.length + offset : offset;
        const bgStyle = it.blurPreview ? ` style="background-image:url('${esc(it.blurPreview)}')"` : "";
        return `<button type="button" class="gif-tile" data-gif-idx="${idx}" title="${esc(it.title || "Send GIF")}"${bgStyle}><img src="${esc(it.previewUrl)}" alt="${esc(it.title || "GIF")}" loading="lazy" decoding="async" /></button>`;
      })
      .join("");
    if (html) grid.insertAdjacentHTML("beforeend", html);

    if (status) {
      if (!gifPickerState.items.length && !gifPickerState.loading) {
        status.textContent = gifPickerState.query ? "No GIFs found" : "No trending GIFs available";
        status.classList.remove("hidden", "error");
      } else {
        status.classList.add("hidden");
      }
    }
    if (moreWrap) {
      moreWrap.classList.toggle("hidden", !gifPickerState.hasNext || gifPickerState.loading);
    }
  }

  async function fetchGifPage(query, page, append = false) {
    const seq = ++gifPickerState.reqSeq;
    gifPickerState.query = query;
    gifPickerState.page = page;
    gifPickerState.loading = true;

    const status = $("gifStatus");
    const moreWrap = $("gifMoreWrap");
    const hint = $("gifHint");
    if (hint) hint.textContent = query ? `Results for "${query}"` : "Trending";
    if (!append) {
      gifPickerState.items = [];
      if ($("gifGrid")) $("gifGrid").innerHTML = "";
      if (status) {
        status.textContent = query ? "Searching KLIPY…" : "Loading trending GIFs…";
        status.classList.remove("hidden", "error");
      }
    }
    if (moreWrap) moreWrap.classList.add("hidden");

    try {
      const res = await api()?.SearchGifs?.(query, page);
      if (seq !== gifPickerState.reqSeq) return;
      gifPickerState.loading = false;
      const incoming = Array.isArray(res?.items) ? res.items : [];
      gifPickerState.items = append ? gifPickerState.items.concat(incoming) : incoming;
      gifPickerState.hasNext = Boolean(res?.hasNext);
      renderGifGrid(append);
    } catch (err) {
      if (seq !== gifPickerState.reqSeq) return;
      gifPickerState.loading = false;
      if (status) {
        status.textContent = String(err).replace(/^Error:\s*/i, "") || "Failed to load GIFs";
        status.classList.remove("hidden");
        status.classList.add("error");
      }
    }
  }

  function openGifPanel(anchorEl) {
    const panel = $("gifPanel");
    if (!panel) return;
    const vp = uiViewport();
    const rect = anchorEl && anchorEl.getBoundingClientRect
      ? uiRect(anchorEl)
      : { left: vp.w / 2 - 188, top: vp.h / 2 - 210, bottom: vp.h / 2, width: 0, height: 0 };
    const anchorValid = rect.width > 0 || rect.height > 0 || rect.left > 0 || rect.top > 0;
    const baseLeft = anchorValid ? rect.left : (vp.w / 2 - 188);
    const baseTop = anchorValid ? rect.top : (vp.h / 2 - 210);
    const baseBottom = anchorValid ? rect.bottom : (baseTop + 28);

    closeReactPicker();
    closeEmojiPanel();
    panel.classList.remove("hidden");

    const pw = panel.offsetWidth || 376;
    const ph = panel.offsetHeight || 420;
    const left = Math.max(12, Math.min(vp.w - pw - 12, baseLeft));
    const maxTop = Math.max(12, vp.h - ph - 12);
    let top = baseTop > ph + 16 ? baseTop - ph - 10 : baseBottom + 8;
    top = Math.max(12, Math.min(maxTop, top));
    panel.style.left = `${left}px`;
    panel.style.top = `${top}px`;

    const input = $("gifSearchInput");
    if (input) {
      setTimeout(() => input.focus(), 20);
    }
    // Load trending lazily on first open (cached 10 min in Go so reopening costs 0 API calls).
    if (!gifPickerState.items.length && !gifPickerState.loading) {
      fetchGifPage((input?.value || "").trim(), 1, false);
    }
  }

  async function sendSelectedGif(item) {
    if (!item || !item.sendUrl || !state.activeConvo) return;
    closeGifPanel();
    const cur = getActiveConvo();
    if (!cur) return;
    try {
      const res = await api()?.SendMessage?.({
        targetName: cur.title,
        targetKey: cur.chatKey,
        targetType: cur.isRoom ? "room" : "dm",
        message: item.sendUrl,
        replyToId: state.replyTo ? state.replyTo.messageId : "",
        mode: "chat",
        needAck: Boolean(state.needAck),
      });
      if (res && !res.ok) {
        showToast(res.detail || "Failed to send GIF", "error", 2800);
        return;
      }
      if (state.replyTo) clearReplyTarget();
      if (state.needAck) setNeedAck(false);
    } catch (err) {
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 2800);
    }
  }

  function parseEmojiList(raw) {
    const str = String(raw || "").trim();
    if (!str) return [];
    const tokens = [];
    if (typeof Intl !== "undefined" && Intl.Segmenter) {
      const seg = new Intl.Segmenter("en", { granularity: "grapheme" });
      for (const { segment } of seg.segment(str)) {
        const s = segment.trim();
        if (s && s !== "," && !tokens.includes(s)) tokens.push(s);
      }
    } else {
      for (const s of str.split(/[\s,]+/).filter(Boolean)) {
        if (!tokens.includes(s)) tokens.push(s);
      }
    }
    return tokens.slice(0, 10);
  }

  function getQuickReactEmojis(limit = 7) {
    const custom = Array.isArray(state.config.quickEmojis) && state.config.quickEmojis.length
      ? state.config.quickEmojis
      : DEFAULT_QUICK_EMOJIS;
    return custom.slice(0, limit);
  }

  function openReactPicker(msgKey, anchorEl) {
    closeEmojiPanel();
    const msg = state.messages.find((m) => `${m.table}:${m.logId}` === msgKey);
    if (!msg || !msg.messageId) return;
    state.reactPickerMsgKey = msgKey;
    const hasMyReact = parseReactions(msg.reactedUsers).some((r) => r.mine);
    const quick = getQuickReactEmojis(7);
    const picker = $("reactPicker");
    picker.innerHTML =
      quick.map((em) => `<button data-pick-emoji="${esc(em)}" title="React ${esc(em)}">${em}</button>`).join("") +
      `<button data-open-full-emoji="1" title="More emotes…">+</button>` +
      (hasMyReact ? `<button class="react-clear-btn" data-pick-emoji="" title="Remove your reaction">✕</button>` : "");
    picker.classList.remove("hidden");

    const vp = uiViewport();
    const rect = uiRect(anchorEl);
    const pw = picker.offsetWidth || 290;
    const ph = picker.offsetHeight || 40;
    const left = Math.max(12, Math.min(vp.w - pw - 12, rect.left - pw / 2 + rect.width / 2));
    const top = rect.top > ph + 16 ? rect.top - ph - 8 : rect.bottom + 8;
    picker.style.left = `${left}px`;
    picker.style.top = `${top}px`;
  }

  let activeReactionChip = null;

  function hideReactionPopover() {
    activeReactionChip = null;
    const pop = $("reactionPopover");
    if (pop) pop.classList.add("hidden");
  }

  function showReactionPopover(chip) {
    const pop = $("reactionPopover");
    if (!pop || !chip) return;
    const msgKey = chip.dataset.reactKey;
    const emoji = chip.dataset.reactGroupEmoji || chip.dataset.reactEmoji || "";
    const msg = state.messages.find((m) => `${m.table}:${m.logId}` === msgKey);
    if (!msg) return hideReactionPopover();
    const group = parseReactions(msg.reactedUsers).find((r) => r.emoji === emoji);
    if (!group || !group.entries.length) return hideReactionPopover();

    activeReactionChip = chip;
    const maxVisible = 8;
    const shown = group.entries.slice(0, maxVisible);
    const extra = group.entries.length - shown.length;
    const rowsHtml = shown
      .map((item) => {
        const name = item.user || "Someone";
        const timeStr = formatReactionTime(item.ts);
        return `<div class="rx-pop-row"><span class="rx-pop-name">${esc(name)}${item.mine ? '<span class="rx-pop-you">You</span>' : ""}</span>${timeStr ? `<span class="rx-pop-time">${esc(timeStr)}</span>` : ""}</div>`;
      })
      .join("");
    const moreHtml = extra > 0 ? `<div class="rx-pop-more">+${extra} more</div>` : "";
    const countLabel = group.count === 1 ? "1 reaction" : `${group.count} reactions`;
    const footLabel = group.mine ? "Click to remove your reaction" : "Click to add reaction";

    pop.innerHTML =
      `<div class="rx-pop-head"><span class="rx-pop-emoji">${esc(group.emoji)}</span><span class="rx-pop-title">${esc(countLabel)}</span></div>` +
      `<div class="rx-pop-list">${rowsHtml}${moreHtml}</div>` +
      `<div class="rx-pop-foot">${esc(footLabel)}</div>`;
    pop.classList.remove("hidden");

    const vp = uiViewport();
    const rect = uiRect(chip);
    const popW = pop.offsetWidth || 220;
    const popH = pop.offsetHeight || 96;
    const left = Math.max(10, Math.min(vp.w - popW - 10, rect.left + rect.width / 2 - popW / 2));
    const top = rect.top - popH - 8 > 44 ? rect.top - popH - 8 : rect.bottom + 8;
    pop.style.left = `${left}px`;
    pop.style.top = `${top}px`;
  }

  function applyLocalReaction(msg, emoji) {
    const selfName = (state.status.selfName || state.auth.displayName || "You").trim();
    const selfLower = selfName.toLowerCase();
    const targetEmoji = String(emoji || "").trim();
    const rawEntries = String(msg.reactedUsers || "")
      .split(";")
      .map((s) => s.trim())
      .filter(Boolean);

    if (!targetEmoji) {
      const filtered = rawEntries.filter((entry) => {
        const u = (entry.split("||")[0] || "").trim().toLowerCase();
        return !selfLower || u !== selfLower;
      });
      msg.reactedUsers = filtered.join(";");
      return true;
    }

    let existed = false;
    const kept = [];
    for (const entry of rawEntries) {
      const parts = entry.split("||");
      const u = (parts[0] || "").trim().toLowerCase();
      const em = (parts[1] || "").trim();
      if (selfLower && u === selfLower && em === targetEmoji) {
        existed = true;
        continue;
      }
      kept.push(entry);
    }
    if (!existed) {
      kept.push(`${selfName}||${targetEmoji}||${formatLocalTimestamp(new Date())}`);
    }
    msg.reactedUsers = kept.join(";");
    return existed;
  }

  const pendingSelfReactions = new Map();

  async function sendReaction(msgKey, emoji) {
    const msg = state.messages.find((m) => `${m.table}:${m.logId}` === msgKey);
    if (!msg || !msg.messageId) return;
    const cur = getActiveConversationObj();
    const chatKey = msg.chatKey || (cur ? cur.chatKey : "");
    if (!chatKey) {
      showToast("Cannot resolve chat key for this message.", "error", 3500);
      return;
    }

    const prevRaw = msg.reactedUsers || "";
    const removed = applyLocalReaction(msg, emoji);
    if (emoji && !removed) rememberEmoji(emoji);
    patchMessageReactionsInDOM(msg);

    const dedupeKey = `${msg.messageId}|${String(emoji || "").trim()}`;
    const prevPending = pendingSelfReactions.get(dedupeKey);
    pendingSelfReactions.set(dedupeKey, {
      count: (prevPending ? prevPending.count : 0) + 1,
      ts: Date.now(),
    });

    try {
      const res = await api().ReactToMessage({
        chatKey,
        messageId: msg.messageId,
        emoji,
        remove: removed,
        date: normalizeDateStr(msg.date),
        table: msg.table || "",
        isRoom: Boolean(msg.isChatroom || msg.isGroupchat),
      });
      showToast(res.detail || (removed ? "Removed reaction" : `Reacted ${emoji}`), "success", 1800);
    } catch (err) {
      const curPending = pendingSelfReactions.get(dedupeKey);
      if (curPending) {
        if (curPending.count <= 1) pendingSelfReactions.delete(dedupeKey);
        else curPending.count--;
      }
      msg.reactedUsers = prevRaw;
      patchMessageReactionsInDOM(msg);
      showToast(String(err).replace(/^Error:\s*/i, ""), "error", 4500);
    }
  }

  // ================= COMMAND PALETTE =================
  let paletteSearchTimer = null;
  let paletteSearchSeq = 0;
  let paletteServerState = { query: "", loading: false, results: [] };

  function resetPaletteServerSearch() {
    if (paletteSearchTimer) {
      clearTimeout(paletteSearchTimer);
      paletteSearchTimer = null;
    }
    paletteSearchSeq++;
    paletteServerState = { query: "", loading: false, results: [] };
  }

  function openPalette() {
    resetPaletteServerSearch();
    $("paletteBackdrop").classList.remove("hidden");
    $("paletteInput").value = "";
    state.paletteIndex = 0;
    renderPaletteResults("");
    setTimeout(() => $("paletteInput").focus(), 20);
  }

  function closePalette() {
    resetPaletteServerSearch();
    $("paletteBackdrop").classList.add("hidden");
  }

  function parsePaletteQuery(raw) {
    const out = {
      from: "",
      inConvo: "",
      hasFile: false,
      hasLink: false,
      before: "",
      after: "",
      text: "",
      hasFilters: false,
    };
    const rem = [];
    const re = /\b(from|in|has|before|after):(?:"([^"]+)"|(\S+))/gi;
    let last = 0;
    let match;
    while ((match = re.exec(raw)) !== null) {
      if (match.index > last) rem.push(raw.slice(last, match.index));
      last = re.lastIndex;
      const key = match[1].toLowerCase();
      const val = (match[2] !== undefined ? match[2] : match[3] || "").trim().toLowerCase();
      if (!val) continue;
      if (key === "from") {
        out.from = val;
        out.hasFilters = true;
      } else if (key === "in") {
        out.inConvo = val;
        out.hasFilters = true;
      } else if (key === "has") {
        if (val === "file") { out.hasFile = true; out.hasFilters = true; }
        else if (val === "link") { out.hasLink = true; out.hasFilters = true; }
      } else if (key === "before" && /^\d{4}-\d{2}-\d{2}$/.test(val)) {
        out.before = val;
        out.hasFilters = true;
      } else if (key === "after" && /^\d{4}-\d{2}-\d{2}$/.test(val)) {
        out.after = val;
        out.hasFilters = true;
      }
    }
    if (last < raw.length) rem.push(raw.slice(last));
    out.text = rem.join(" ").replace(/\s+/g, " ").trim().toLowerCase();
    return out;
  }

  function resolveServerHitConvo(h) {
    if (h.room) {
      const roomRaw = String(h.room).trim();
      const roomLower = roomRaw.toLowerCase();
      const cr = state.chatrooms.find(
        (r) =>
          String(r.key || "").toLowerCase() === roomLower ||
          String(r.name || "").toLowerCase() === roomLower
      );
      return {
        key: "room:" + (cr ? cr.key : roomRaw),
        label: `#${cr ? cr.name : roomRaw}`,
      };
    }
    const selfNames = new Set(
      [state.status.selfName, state.auth.displayName, state.auth.username, state.auth.myJid]
        .map((v) => String(v || "").trim().toLowerCase())
        .filter(Boolean)
    );
    const fromStr = String(h.from || "").trim();
    const toStr = String(h.to || "").trim();
    const peer = selfNames.has(fromStr.toLowerCase()) ? (toStr || fromStr) : (fromStr || toStr);
    const cleanPeer = peer.replace(/@[^@]+$/, "").trim();
    let contact = null;
    if (Number(h.userId) > 0) {
      contact = state.contacts.find((c) => Number(c.serverUserId) === Number(h.userId)) || null;
    }
    if (!contact && /^\d+$/.test(cleanPeer)) {
      contact = state.contacts.find((c) => Number(c.serverUserId) === Number(cleanPeer)) || null;
    }
    if (!contact) {
      contact = state.contacts.find(
        (c) =>
          String(c.displayName || "").toLowerCase() === cleanPeer.toLowerCase() ||
          String(c.jid || "").toLowerCase() === peer.toLowerCase() ||
          String(c.userKey || "").toLowerCase().split("/")[0] === peer.toLowerCase().split("/")[0]
      ) || null;
    }
    const label = (contact && contact.displayName) || cleanPeer || "Direct message";
    const key = contact
      ? dmConvoKeyForContact(contact)
      : (Number(h.userId) > 0 ? "dm:uid:" + Number(h.userId) : "dm:" + label.toLowerCase());
    return {
      key,
      label,
    };
  }

  async function jumpToServerSearchHit(it) {
    if (!it) return;
    if (it.msgId) {
      const existing = state.messages.find((m) => m.messageId === it.msgId);
      if (existing) {
        selectConversation(messageConvoKey(existing), existing.messageId, `${existing.table}:${existing.logId}`);
        return;
      }
    }
    selectConversation(it.key);
    const isoDate = normalizeDateStr(it.date);
    if (!isoDate || !/^\d{4}-\d{2}-\d{2}$/.test(isoDate)) return;
    const targetTable = "M" + isoDate.slice(0, 4) + isoDate.slice(5, 7);
    const hasMonthOnDisk = state.availableMonths.includes(targetTable);
    let guard = 0;
    while (
      state.loadedMonths.length < state.availableMonths.length &&
      guard < 24 &&
      ((hasMonthOnDisk && !state.loadedMonths.includes(targetTable)) ||
        (!hasMonthOnDisk && state.loadedMonths.length > 0 && state.loadedMonths[0] > targetTable))
    ) {
      guard++;
      try {
        const data = await api().LoadOlderMonth();
        if (data) hydrate(data, false);
        else break;
      } catch (_) {
        break;
      }
    }
    if (it.msgId) {
      const loaded = state.messages.find((m) => m.messageId === it.msgId);
      if (loaded) {
        setTimeout(() => jumpToMessage(loaded.messageId, `${loaded.table}:${loaded.logId}`), 40);
        return;
      }
    }
    await jumpToDate(isoDate);
  }

  function renderPaletteResults(query) {
    const rawQuery = String(query || "");
    const parsed = parsePaletteQuery(rawQuery);
    const q = parsed.text;
    const shouldSearchServer = parsed.hasFilters || q.length >= 2;

    if (rawQuery !== paletteServerState.query) {
      if (paletteSearchTimer) {
        clearTimeout(paletteSearchTimer);
        paletteSearchTimer = null;
      }
      const seq = ++paletteSearchSeq;
      if (shouldSearchServer && typeof api()?.SearchServerMessages === "function") {
        paletteServerState = { query: rawQuery, loading: true, results: [] };
        paletteSearchTimer = setTimeout(async () => {
          paletteSearchTimer = null;
          try {
            const hits = await api().SearchServerMessages({
              query: parsed.text,
              from: parsed.from,
              convo: parsed.inConvo,
              hasFile: parsed.hasFile,
              hasLink: parsed.hasLink,
              before: parsed.before,
              after: parsed.after,
              limit: 20,
            });
            if (seq !== paletteSearchSeq) return;
            paletteServerState = {
              query: rawQuery,
              loading: false,
              results: Array.isArray(hits) ? hits : [],
            };
            if (!$("paletteBackdrop").classList.contains("hidden")) {
              renderPaletteResults(rawQuery);
            }
          } catch (_) {
            if (seq !== paletteSearchSeq) return;
            paletteServerState = { query: rawQuery, loading: false, results: [] };
            if (!$("paletteBackdrop").classList.contains("hidden")) {
              renderPaletteResults(rawQuery);
            }
          }
        }, 350);
      } else {
        paletteServerState = { query: rawQuery, loading: false, results: [] };
      }
    }

    const items = [];
    const convos = buildConversations();
    const localMsgIds = new Set();

    if (!parsed.hasFilters) {
      const matchedConvos = convos
        .filter((c) => !q || c.title.toLowerCase().includes(q) || c.group.toLowerCase().includes(q))
        .slice(0, 8);

      if (matchedConvos.length) {
        items.push({ type: "group", label: "Conversations" });
        for (const c of matchedConvos) {
          items.push({
            type: "convo",
            key: c.key,
            title: c.isRoom ? `# ${c.title}` : c.title,
            sub: c.group || (c.isRoom ? "Chat room" : "Direct message"),
          });
        }
      }

      if (q.length >= 2) {
        const seenKeys = new Set(matchedConvos.map((c) => c.key));
        const matchedPeople = state.contacts
          .filter((c) => !c.isHidden && (c.displayName || "").toLowerCase().includes(q))
          .filter((c) => !seenKeys.has(dmConvoKeyForContact(c)))
          .slice(0, 5);
        if (matchedPeople.length) {
          items.push({ type: "group", label: "People" });
          for (const p of matchedPeople) {
            items.push({
              type: "convo",
              key: dmConvoKeyForContact(p),
              title: p.displayName,
              sub: p.groupName || p.email || "Contact",
            });
          }
        }
      }
    }

    if (shouldSearchServer) {
      const limit = parsed.hasFilters ? 20 : 10;
      const matchedMsgs = [];
      for (let i = state.messages.length - 1; i >= 0 && matchedMsgs.length < limit; i--) {
        const m = state.messages[i];
        if (isDeletedMessage(m)) continue;
        if (parsed.from && !(m.from || "").toLowerCase().includes(parsed.from)) continue;
        if (parsed.inConvo) {
          const ct = messageConvoTitle(m).toLowerCase();
          const ck = messageConvoKey(m).toLowerCase();
          if (!ct.includes(parsed.inConvo) && !ck.includes(parsed.inConvo)) continue;
        }
        if (parsed.hasFile && !(m.isFile || m.filePath || m.fileName)) continue;
        if (parsed.before || parsed.after) {
          const iso = normalizeDateStr(m.date);
          if (!iso) continue;
          if (parsed.before && !(iso < parsed.before)) continue;
          if (parsed.after && !(iso > parsed.after)) continue;
        }
        const body = cleanBody(m);
        if (parsed.hasLink && !/https?:\/\/[^\s<]+/i.test(body)) continue;
        if (q) {
          const inBody = body.toLowerCase().includes(q);
          const inFile = (m.fileName || "").toLowerCase().includes(q);
          if (!inBody && !inFile) continue;
        }
        if (m.messageId) localMsgIds.add(String(m.messageId).trim().toLowerCase());
        const preview = body.slice(0, 110) || (m.fileName ? `📎 ${m.fileName}` : "Attachment");
        matchedMsgs.push({
          type: "msg",
          key: messageConvoKey(m),
          msgId: m.messageId || "",
          msgKey: `${m.table}:${m.logId}`,
          title: `${m.from} in ${messageConvoTitle(m)}${m.date ? ` · ${normalizeDateStr(m.date)}` : ""}`,
          sub: preview,
        });
      }
      if (matchedMsgs.length) {
        items.push({ type: "group", label: "Messages" });
        items.push(...matchedMsgs);
      }

      if (paletteServerState.query === rawQuery) {
        if (paletteServerState.loading) {
          items.push({ type: "group", label: "Server history" });
          items.push({ type: "status", label: "Searching server history…" });
        } else if (paletteServerState.results.length) {
          const serverItems = [];
          for (const h of paletteServerState.results) {
            const mid = String(h.messageId || "").trim();
            if (mid && localMsgIds.has(mid.toLowerCase())) continue;
            const resolved = resolveServerHitConvo(h);
            const dateStr = normalizeDateStr(h.date || h.dateTime || "");
            const sender = String(h.from || "Unknown").replace(/@[^@]+$/, "").trim();
            const snippet =
              String(h.body || "").replace(/\s+/g, " ").trim().slice(0, 110) ||
              (h.fileName ? `📎 ${h.fileName}` : h.isFile ? "Attachment" : "");
            serverItems.push({
              type: "server-msg",
              key: resolved.key,
              msgId: mid,
              date: dateStr,
              title: `${sender} in ${resolved.label}${dateStr ? ` · ${dateStr}` : ""}`,
              sub: snippet,
            });
          }
          if (serverItems.length) {
            items.push({ type: "group", label: "Server history" });
            items.push(...serverItems);
          }
        }
      }
    }

    const selectable = items.filter((it) => it.type !== "group" && it.type !== "status");
    state.paletteItems = selectable;
    if (state.paletteIndex >= selectable.length) state.paletteIndex = 0;

    if (!selectable.length && !paletteServerState.loading) {
      $("paletteResults").innerHTML = `<div class="sidebar-empty">No matches for "${esc(query)}"</div>`;
      return;
    }

    let selIdx = -1;
    $("paletteResults").innerHTML = items
      .map((it) => {
        if (it.type === "group") {
          return `<div class="palette-group-label">${esc(it.label)}</div>`;
        }
        if (it.type === "status") {
          return `<div class="palette-server-status">${esc(it.label)}</div>`;
        }
        selIdx++;
        const active = selIdx === state.paletteIndex ? "selected" : "";
        return `
          <button class="palette-item ${active}" data-palette-idx="${selIdx}">
            <div class="palette-item-main">
              <span class="palette-item-title">${esc(it.title)}</span>
              <span class="palette-item-sub">${esc(it.sub)}</span>
            </div>
          </button>`;
      })
      .join("");
    $("paletteResults").querySelector(".palette-item.selected")?.scrollIntoView({ block: "nearest" });
  }

  function activatePaletteItem(idx) {
    const it = state.paletteItems[idx];
    if (!it) return;
    closePalette();
    if (it.type === "msg") {
      selectConversation(it.key, it.msgId, it.msgKey);
    } else if (it.type === "server-msg") {
      jumpToServerSearchHit(it);
    } else {
      selectConversation(it.key);
    }
  }

  // ================= UNIFIED CONTEXT MENU =================
  let ctxReturnFocusEl = null;

  function closeContextMenu(restoreFocus = false) {
    const menu = $("contextMenu");
    menu.classList.add("hidden");
    if (restoreFocus && ctxReturnFocusEl && typeof ctxReturnFocusEl.focus === "function") {
      try { ctxReturnFocusEl.focus(); } catch (_) {}
    }
    ctxReturnFocusEl = null;
  }

  function showContextMenu(x, y, items, reactStripMsgKey = "", triggerEl = null) {
    closeReactPicker();
    closeEmojiPanel();
    ctxReturnFocusEl = triggerEl || document.activeElement;
    const menu = $("contextMenu");
    let html = "";
    if (reactStripMsgKey) {
      const quick = getQuickReactEmojis(6);
      html += `<div class="ctx-react-strip">${quick
        .map((em) => `<button data-ctx-react="${esc(em)}" data-ctx-msg="${esc(reactStripMsgKey)}" title="React ${esc(em)}">${em}</button>`)
        .join("")}</div>`;
    }
    html += items
      .map((it, idx) => {
        if (it.sep) return `<div class="ctx-sep"></div>`;
        if (Array.isArray(it.submenu)) {
          const subHtml = it.submenu
            .map((sub, sIdx) => {
              if (sub.sep) return `<div class="ctx-sep"></div>`;
              return `<button class="ctx-item ${sub.danger ? "danger" : ""}" role="menuitem" data-ctx-sub="${idx}:${sIdx}"><span class="ctx-item-label"><span class="ctx-check">${sub.checked ? "✓" : ""}</span><span>${esc(sub.label)}</span></span></button>`;
            })
            .join("");
          return `<div class="ctx-submenu-wrap" data-ctx-wrap="${idx}">
            <button class="ctx-item ctx-has-sub" role="menuitem" aria-haspopup="menu" aria-expanded="false" data-ctx-parent="${idx}">
              <span>${esc(it.label)}</span>
              ${it.meta ? `<span class="ctx-item-meta">${esc(it.meta)}</span>` : ""}
              <span class="ctx-arrow">›</span>
            </button>
            <div class="ctx-submenu hidden" role="menu">${subHtml}</div>
          </div>`;
        }
        const checkPrefix = it.checked !== undefined ? `<span class="ctx-check">${it.checked ? "✓" : ""}</span>` : "";
        return `<button class="ctx-item ${it.danger ? "danger" : ""}" role="menuitem" data-ctx-idx="${idx}"><span class="ctx-item-label">${checkPrefix}<span>${esc(it.label)}</span></span></button>`;
      })
      .join("");
    menu.innerHTML = html;
    menu._ctxItems = items;
    menu.setAttribute("role", "menu");
    menu.classList.remove("hidden");

    const pt = uiPoint(x, y);
    const vp = uiViewport();
    const mw = menu.offsetWidth || 215;
    const mh = menu.offsetHeight || 200;
    const left = Math.max(8, Math.min(vp.w - mw - 8, pt.x));
    const top = Math.max(8, Math.min(vp.h - mh - 8, pt.y));
    menu.style.left = `${left}px`;
    menu.style.top = `${top}px`;

    const openSubmenuWrap = (wrap) => {
      menu.querySelectorAll(".ctx-submenu").forEach((s) => s.classList.add("hidden"));
      menu.querySelectorAll(".ctx-has-sub").forEach((b) => b.setAttribute("aria-expanded", "false"));
      if (!wrap) return;
      const sub = wrap.querySelector(".ctx-submenu");
      const btn = wrap.querySelector(".ctx-has-sub");
      if (!sub) return;
      sub.classList.remove("flip-left", "hidden");
      if (btn) btn.setAttribute("aria-expanded", "true");
      const subRect = uiRect(sub);
      if (subRect.right > vp.w - 8) sub.classList.add("flip-left");
    };
    menu._openSubmenuWrap = openSubmenuWrap;
    menu.querySelectorAll(".ctx-submenu-wrap").forEach((wrap) => {
      wrap.onmouseenter = () => openSubmenuWrap(wrap);
    });
    menu.querySelectorAll(":scope > .ctx-item").forEach((btn) => {
      btn.onmouseenter = () => openSubmenuWrap(null);
    });

    const firstItem = menu.querySelector(".ctx-item");
    if (firstItem) firstItem.focus();
  }

  function openMessageContextMenu(msgEl, x, y, includeDevItems = false, triggerEl = null) {
    if (!msgEl) return;
    const key = msgEl.dataset.msgKey;
    const msgId = msgEl.dataset.msgId || "";
    const m = (msgId ? state.messages.find((x) => x.messageId === msgId) : null) ||
      state.messages.find((x) => `${x.table}:${x.logId}` === key);
    if (!m) return;
    if (isDeletedMessage(m)) {
      const items = [
        { label: "Copy Timestamp", action: () => { navigator.clipboard?.writeText(`${m.date} ${m.time}`); showToast("Timestamp copied", "success", 1200); } },
        ...(includeDevItems && m.messageId ? [{ label: "Copy Message ID", action: () => { navigator.clipboard?.writeText(m.messageId); showToast("Message ID copied", "success", 1200); } }] : []),
      ];
      showContextMenu(x, y, items, "", triggerEl);
      return;
    }
    const text = cleanBody(m);
    const curConvo = getActiveConversationObj();
    const activePin = curConvo ? parsePinMessage(curConvo.pinMessage) : null;
    const isCurrentlyPinned = Boolean(activePin && m.messageId && activePin.msgId === m.messageId);
    const items = [
      ...(m.messageId ? [{ label: "Add Custom Emote…", action: () => openEmojiPanel("react", msgEl, key) }] : []),
      ...(!m.isOutgoing && !m.isAcknowledged && m.messageId ? [{ label: "Acknowledge Message", action: () => acknowledgeMessageByKey(key) }] : []),
      ...(m.isOutgoing && !m.isAcknowledged && !m.isAcknowledgement && !m.isFile && m.messageId ? [{ label: "Request Confirmation", action: () => acknowledgeMessageByKey(key) }] : []),
      { label: "Quote Reply", action: () => setReplyTarget(m) },
      { label: "Forward Message…", action: () => openForwardModal(m) },
      ...(m.messageId
        ? [{ label: isCurrentlyPinned ? "Unpin Message" : "Pin Message", action: () => pinOrUnpinMessage(m, isCurrentlyPinned) }]
        : []),
      { label: "Copy Text", action: () => { navigator.clipboard?.writeText(text || m.fileName || ""); showToast("Copied", "success", 1200); } },
      { label: m.isStarred ? "Unstar Message" : "Star Message", action: async () => {
        const keys = await api().ToggleStar(m.table, m.logId);
        state.config.starredKeys = keys;
        m.isStarred = new Set(keys).has(key);
        renderSidebar(); renderTimeline(false);
      }},
    ];
    if (m.filePath) {
      items.push({ sep: true });
      items.push({ label: "Copy File", action: () => api()?.CopyFileToClipboard(m.filePath).then(() => showToast("File copied to clipboard", "success", 1500)).catch((err) => showToast(String(err), "error", 2800)) });
      items.push({ label: "Open File", action: () => api()?.OpenFile(m.filePath).catch((err) => showToast(String(err), "error")) });
      items.push({ label: "Show in Folder", action: () => api()?.OpenFileLocation(m.filePath).catch((err) => showToast(String(err), "error")) });
    }
    items.push({ sep: true });
    items.push({ label: "Copy Timestamp", action: () => { navigator.clipboard?.writeText(`${m.date} ${m.time}`); showToast("Timestamp copied", "success", 1200); } });
    if (includeDevItems && m.messageId) {
      items.push({ label: "Copy Message ID", action: () => { navigator.clipboard?.writeText(m.messageId); showToast("Message ID copied", "success", 1200); } });
    }
    if (m.isOutgoing && m.messageId) {
      items.push({ sep: true });
      if (!m.isFile && !m.filePath && !m.isBuzz && !m.isVoiceCall) {
        items.push({ label: "Edit Message", action: () => setEditTarget(m) });
      }
      items.push({ label: "Delete Message", danger: true, action: () => deleteMessageByKey(key) });
    }
    showContextMenu(x, y, items, m.messageId ? key : "", triggerEl);
  }

  // ================= SETTINGS & UPDATES =================
  function syncSettingsUI(cfg) {
    document.querySelectorAll(".theme-grid .theme-card").forEach((b) =>
      b.classList.toggle("active", b.dataset.themeVal === cfg.theme)
    );
    document.querySelectorAll("#stylePicker button").forEach((b) =>
      b.classList.toggle("active", b.dataset.styleVal === cfg.chatStyle)
    );
    document.querySelectorAll("#densityPicker button").forEach((b) =>
      b.classList.toggle("active", b.dataset.densityVal === cfg.density)
    );
    document.querySelectorAll("#patternPicker button").forEach((b) =>
      b.classList.toggle("active", b.dataset.patternVal === (cfg.chatPattern || "none"))
    );
    document.querySelectorAll("#fontPicker button").forEach((b) =>
      b.classList.toggle("active", b.dataset.fontVal === (cfg.fontFamily || "system"))
    );
    document.querySelectorAll("#soundPresetPicker button").forEach((b) =>
      b.classList.toggle("active", b.dataset.soundVal === normalizeSoundPreset(cfg.soundPreset))
    );
    document.querySelectorAll("#buzzSoundPicker button").forEach((b) =>
      b.classList.toggle("active", b.dataset.buzzSound === normalizeBuzzSound(cfg.buzzSound))
    );
    document.querySelectorAll("#buzzAnimPicker button").forEach((b) =>
      b.classList.toggle("active", b.dataset.buzzAnim === normalizeBuzzAnim(cfg.buzzAnimStyle))
    );
    if ($("buzzAnimToggle")) $("buzzAnimToggle").checked = cfg.buzzAnimEnabled !== false;
    if ($("buzzBringToFrontToggle")) $("buzzBringToFrontToggle").checked = cfg.buzzBringToFront !== false;
    if ($("buzzAnimStyleRow")) {
      $("buzzAnimStyleRow").style.opacity = cfg.buzzAnimEnabled === false ? "0.45" : "1";
    }
    if ($("autoThemeWallpaperToggle")) {
      $("autoThemeWallpaperToggle").checked = Boolean(cfg.autoThemeFromWallpaper);
    }
    const hasWp = Boolean((cfg.chatWallpaper || "").trim());
    const wpMatchRow = $("wallpaperMatchRow");
    if (wpMatchRow) wpMatchRow.style.opacity = hasWp ? "1" : "0.45";
    const wpMatchSatRow = $("wallpaperMatchSatRow");
    if (wpMatchSatRow) wpMatchSatRow.style.opacity = hasWp ? "1" : "0.45";
    const wpMatchBrightRow = $("wallpaperMatchBrightRow");
    if (wpMatchBrightRow) wpMatchBrightRow.style.opacity = hasWp ? "1" : "0.45";
    const wpSat = cfg.wallpaperMatchSaturation ?? 35;
    if ($("wallpaperMatchSatRange")) {
      $("wallpaperMatchSatRange").value = String(wpSat);
      $("wallpaperMatchSatRange").disabled = !hasWp;
    }
    if ($("wallpaperMatchSatVal")) $("wallpaperMatchSatVal").textContent = wpSat + "%";
    const wpBright = cfg.wallpaperMatchBrightness ?? 12;
    if ($("wallpaperMatchBrightRange")) {
      $("wallpaperMatchBrightRange").value = String(wpBright);
      $("wallpaperMatchBrightRange").disabled = !hasWp;
    }
    if ($("wallpaperMatchBrightVal")) $("wallpaperMatchBrightVal").textContent = wpBright + "%";
    const activeWpMode = ["porcelain", "light", "latte", "solarized", "sakura"].includes(String(cfg.theme || "").toLowerCase()) ? "light" : "dark";
    document.querySelectorAll("#wallpaperMatchModePicker button").forEach((b) => {
      b.disabled = !hasWp;
      b.classList.toggle("active", hasWp && b.dataset.wpMatch === activeWpMode);
    });
    document.querySelectorAll("#accentSwatches button").forEach((b) =>
      b.classList.toggle("active", b.dataset.color.toLowerCase() === (cfg.accent || "").toLowerCase())
    );
    const acc = cfg.accent || "#e06738";
    $("accentInput").value = acc;
    if ($("accentHexLabel")) $("accentHexLabel").textContent = acc.toLowerCase();
    const bgCol = (cfg.bgColor || "").trim().toLowerCase();
    document.querySelectorAll("#bgSwatches button").forEach((b) =>
      b.classList.toggle("active", (b.dataset.bg || "").toLowerCase() === bgCol)
    );
    const computedBg = getComputedStyle(document.documentElement).getPropertyValue("--bg-app").trim();
    const fallbackBg = /^#[0-9a-f]{6}$/i.test(computedBg) ? computedBg : "#0f1117";
    if ($("bgColorInput")) $("bgColorInput").value = /^#[0-9a-f]{6}$/i.test(bgCol) ? bgCol : fallbackBg;
    if ($("bgHexLabel")) $("bgHexLabel").textContent = bgCol || "Auto";
    $("outgoingColorInput").value = cfg.outgoingColor || acc;
    $("fontSizeRange").value = String(cfg.fontSize || 14);
    $("fontSizeVal").textContent = (cfg.fontSize || 14) + "px";
    const uiScale = Number(cfg.uiScale || 100);
    if ($("uiScaleRange")) $("uiScaleRange").value = String(uiScale);
    if ($("uiScaleVal")) $("uiScaleVal").textContent = uiScale + "%";
    $("bubbleRadiusRange").value = String(cfg.bubbleRadius || 15);
    $("bubbleRadiusVal").textContent = (cfg.bubbleRadius || 15) + "px";
    $("sidebarWidthRange").value = String(cfg.sidebarWidth || 292);
    $("sidebarWidthVal").textContent = (cfg.sidebarWidth || 292) + "px";
    $("msgWidthRange").value = String(cfg.messageMaxWidth || 86);
    $("msgWidthVal").textContent = (cfg.messageMaxWidth || 86) + "%";
    $("soundVolumeRange").value = String(cfg.soundVolume || 75);
    $("soundVolumeVal").textContent = (cfg.soundVolume || 75) + "%";
    const wp = (cfg.chatWallpaper || "").trim();
    if ($("wallpaperDesc")) {
      $("wallpaperDesc").textContent = wp ? wp.split(/[\\/]/).pop() : "Use any local image or MP4/WebM video as your chat background";
    }
    if ($("wallpaperDimRange")) {
      const dim = cfg.wallpaperDim ?? 55;
      $("wallpaperDimRange").value = String(dim);
      $("wallpaperDimVal").textContent = dim + "%";
    }
    $("showAvatarsToggle").checked = cfg.showAvatars !== false;
    $("use24HourToggle").checked = Boolean(cfg.use24Hour);
    $("enterToSendToggle").checked = cfg.enterToSend !== false;
    $("sendReadReceiptsToggle").checked = cfg.sendReadReceipts !== false;
    $("sendTypingToggle").checked = cfg.sendTyping !== false;
    $("renderMarkdownToggle").checked = cfg.renderMarkdown !== false;
    $("customCssInput").value = cfg.customCss || "";
    if ($("klipyApiKeyInput")) $("klipyApiKeyInput").value = cfg.klipyApiKey || "";
    $("dndToggle").checked = Boolean(cfg.doNotDisturb);
    const nowSec = Math.floor(Date.now() / 1000);
    const dndUntil = Number(cfg.dndUntil || 0);
    let activeDndPreset = "";
    const dndTimedActive = dndUntil > nowSec;
    if ($("dndTimedDesc")) {
      if (dndTimedActive) {
        const dt = new Date(dndUntil * 1000);
        const hm = dt.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: !cfg.use24Hour });
        $("dndTimedDesc").textContent = `Paused until ${hm}`;
      } else {
        $("dndTimedDesc").textContent = "Pause notifications temporarily";
      }
    }
    if (!dndTimedActive) state._dndPresetUI = "";
    activeDndPreset = state._dndPresetUI || "";
    document.querySelectorAll("#dndTimedPicker button").forEach((b) => {
      const preset = b.dataset.dndPreset;
      const isOff = preset === "off" && !dndTimedActive;
      const isPresetMatch = dndTimedActive && preset === activeDndPreset;
      b.classList.toggle("active", isOff || isPresetMatch);
    });
    if ($("dndScheduleToggle")) {
      $("dndScheduleToggle").checked = Boolean(cfg.dndScheduleEnabled);
    }
    if ($("dndStartInput")) {
      $("dndStartInput").value = cfg.dndStart || "22:00";
    }
    if ($("dndEndInput")) {
      $("dndEndInput").value = cfg.dndEnd || "08:00";
    }
    if ($("dndScheduleTimesRow")) {
      $("dndScheduleTimesRow").classList.toggle("hidden", !Boolean(cfg.dndScheduleEnabled));
    }
    $("desktopNotifToggle").checked = cfg.desktopNotifications !== false;
    $("notifPreviewToggle").checked = cfg.notificationPreview !== false;
    $("flashTaskbarToggle").checked = cfg.flashTaskbar !== false;
    $("closeToTrayToggle").checked = cfg.closeToTray !== false;
    $("autoStartToggle").checked = Boolean(cfg.autoStart);
    $("inlineImagesToggle").checked = cfg.showInlineImages !== false;
    $("alwaysOnTopToggle").checked = Boolean(cfg.alwaysOnTop);
    $("soundSettingToggle").checked = cfg.soundEnabled !== false;
    $("autoUpdateToggle").checked = cfg.autoCheckUpdates !== false;
    if ($("prereleaseToggle")) $("prereleaseToggle").checked = Boolean(cfg.includePrereleases);

    // Any draft change that reaches the UI must refresh the save bar, including
    // ones that resolve async (native file dialog, wallpaper colour sampling).
    updateSettingsDirtyUI();
  }

  function closeProfileCard() {
    const pop = $("profileCardPopover");
    if (pop) pop.classList.add("hidden");
  }

  function renderProfileCardHtml(p, loading = false) {
    const name = p.displayName || "User";
    const avHtml = p.avatarUrl ? `<img src="${esc(p.avatarUrl)}" alt="" />` : esc(initials(name));
    const stCls = statusClass(p.status || "");
    const stLabel = normalizeStatusLabel(p.status || "") || "Offline";
    const rows = [];
    if (p.title) {
      rows.push(`<div class="pc-row"><span class="pc-row-label">Title</span><span class="pc-row-val">${esc(p.title)}</span></div>`);
    }
    if (p.email) {
      rows.push(`<div class="pc-row"><span class="pc-row-label">Email</span><span class="pc-row-val copyable" data-pc-copy="${esc(p.email)}" title="Click to copy">${esc(p.email)}</span></div>`);
    }
    if (p.phone) {
      rows.push(`<div class="pc-row"><span class="pc-row-label">Phone</span><span class="pc-row-val copyable" data-pc-copy="${esc(p.phone)}" title="Click to copy">${esc(p.phone)}</span></div>`);
    }
    const rowsHtml = rows.length
      ? `<div class="pc-rows">${rows.join("")}</div>`
      : (loading ? `<div class="pc-rows"><span class="pc-row-label">Loading profile…</span></div>` : "");
    const footHtml = p.isSelf
      ? `<div class="pc-foot"><button type="button" class="btn-ghost" id="pcEditSelfBtn">Edit Profile</button></div>`
      : "";
    return `
      <div class="pc-head">
        <div class="pc-avatar-wrap">
          <div class="pc-avatar">${avHtml}</div>
          <span class="avatar-presence ${stCls}"></span>
        </div>
        <div class="pc-ident">
          <div class="pc-name">${esc(name)}</div>
          <div class="pc-sub">
            <span>${esc(stLabel)}</span>
            ${p.groupName ? `<span class="pc-dept">${esc(p.groupName)}</span>` : ""}
          </div>
        </div>
      </div>
      ${p.personalMessage ? `<div class="pc-pm">${esc(p.personalMessage)}</div>` : ""}
      ${rowsHtml}
      ${footHtml}
    `;
  }

  async function openProfileCard(anchorEl, chatKey, displayName) {
    const pop = $("profileCardPopover");
    if (!pop || !anchorEl) return;
    const rect = uiRect(anchorEl);
    const cached = (state.contacts || []).find((c) =>
      (chatKey && (c.userKey || "").toLowerCase().split("/")[0] === String(chatKey).toLowerCase().split("/")[0]) ||
      (displayName && (c.displayName || "").toLowerCase() === String(displayName).toLowerCase())
    );
    const selfName = state.status.selfName || state.auth.displayName || "";
    const isSelf = Boolean(selfName && displayName && displayName.toLowerCase() === selfName.toLowerCase());
    const initial = {
      displayName: (cached && cached.displayName) || displayName || "User",
      groupName: (cached && cached.groupName) || "",
      title: (cached && cached.title) || "",
      email: (cached && cached.email) || "",
      phone: (cached && cached.phone) || "",
      personalMessage: (cached && cached.personalMessage) || (isSelf ? state.status.personalMessage : ""),
      status: (cached && cached.status) || (isSelf ? state.status.myStatus : ""),
      avatarUrl: (cached && cached.avatarUrl) || "",
      isSelf,
    };
    pop.innerHTML = renderProfileCardHtml(initial, true);
    pop.classList.remove("hidden");
    const vp = uiViewport();
    const left = Math.max(12, Math.min(rect.left, vp.w - 304));
    const top = Math.max(12, Math.min(rect.bottom + 8, vp.h - pop.offsetHeight - 16));
    pop.style.left = `${left}px`;
    pop.style.top = `${top}px`;

    try {
      const fresh = await api()?.GetUserProfile?.(chatKey || "", displayName || "");
      if (fresh && !pop.classList.contains("hidden")) {
        pop.innerHTML = renderProfileCardHtml(fresh, false);
      }
    } catch (_) {
      if (!pop.classList.contains("hidden")) {
        pop.innerHTML = renderProfileCardHtml(initial, false);
      }
    }
  }

  let profileDraft = { photoPath: "", removePhoto: false, dirty: false };

  async function loadMyProfileForm() {
    profileDraft = { photoPath: "", removePhoto: false, dirty: false };
    const meName = state.status.selfName || state.auth.displayName || state.auth.username || "Not signed in";
    const myBare = (state.auth?.myJid || "").toLowerCase().split("/")[0];
    const cachedSelf = (state.contacts || []).find((c) => {
      const ck = (c.userKey || "").toLowerCase().split("/")[0];
      return (myBare && ck === myBare) || (meName && (c.displayName || "").toLowerCase() === meName.toLowerCase());
    });
    // Populate immediately from local state so the Account tab renders in 0ms without waiting on vCard IQ
    if ($("profileNameLabel")) $("profileNameLabel").textContent = (cachedSelf && cachedSelf.displayName) || meName;
    if ($("profileTitleInput")) $("profileTitleInput").value = (cachedSelf && cachedSelf.title) || "";
    if ($("profileEmailInput")) $("profileEmailInput").value = (cachedSelf && cachedSelf.email) || "";
    if ($("profilePhoneInput")) $("profilePhoneInput").value = (cachedSelf && cachedSelf.phone) || "";
    if ($("profileAvatarPreview")) {
      const cachedAv = cachedSelf && cachedSelf.avatarUrl;
      $("profileAvatarPreview").innerHTML = cachedAv
        ? `<img src="${esc(cachedAv)}" alt="" />`
        : esc(initials((cachedSelf && cachedSelf.displayName) || meName));
    }
    if ($("profilePhotoStatus")) $("profilePhotoStatus").textContent = "Changes apply when you click Save Changes below.";
    try {
      const p = await api()?.GetMyProfile?.();
      if (!p || profileDraft.dirty) return;
      if ($("profileNameLabel")) $("profileNameLabel").textContent = p.displayName || meName;
      if ($("profileTitleInput")) $("profileTitleInput").value = p.title || "";
      if ($("profileEmailInput")) $("profileEmailInput").value = p.email || "";
      if ($("profilePhoneInput")) $("profilePhoneInput").value = p.phone || "";
      if ($("profileAvatarPreview") && !profileDraft.photoPath && !profileDraft.removePhoto) {
        $("profileAvatarPreview").innerHTML = p.avatarUrl
          ? `<img src="${esc(p.avatarUrl)}" alt="" />`
          : esc(initials(p.displayName || meName));
      }
    } catch (_) {}
  }

  function collectEffectiveSettingsDraft() {
    if (!state.draftConfig) return null;
    return {
      ...state.draftConfig,
      showAvatars: $("showAvatarsToggle") ? $("showAvatarsToggle").checked : state.draftConfig.showAvatars,
      use24Hour: $("use24HourToggle") ? $("use24HourToggle").checked : state.draftConfig.use24Hour,
      enterToSend: $("enterToSendToggle") ? $("enterToSendToggle").checked : state.draftConfig.enterToSend,
      sendReadReceipts: $("sendReadReceiptsToggle") ? $("sendReadReceiptsToggle").checked : state.draftConfig.sendReadReceipts,
      sendTyping: $("sendTypingToggle") ? $("sendTypingToggle").checked : state.draftConfig.sendTyping,
      renderMarkdown: $("renderMarkdownToggle") ? $("renderMarkdownToggle").checked : state.draftConfig.renderMarkdown,
      customCss: $("customCssInput") ? $("customCssInput").value : state.draftConfig.customCss,
      klipyApiKey: $("klipyApiKeyInput") ? $("klipyApiKeyInput").value.trim() : (state.draftConfig.klipyApiKey || ""),
      doNotDisturb: $("dndToggle") ? $("dndToggle").checked : state.draftConfig.doNotDisturb,
      dndUntil: Number(state.draftConfig.dndUntil || 0),
      dndScheduleEnabled: $("dndScheduleToggle") ? $("dndScheduleToggle").checked : Boolean(state.draftConfig.dndScheduleEnabled),
      dndStart: $("dndStartInput") ? ($("dndStartInput").value || "22:00") : (state.draftConfig.dndStart || "22:00"),
      dndEnd: $("dndEndInput") ? ($("dndEndInput").value || "08:00") : (state.draftConfig.dndEnd || "08:00"),
      desktopNotifications: $("desktopNotifToggle") ? $("desktopNotifToggle").checked : state.draftConfig.desktopNotifications,
      notificationPreview: $("notifPreviewToggle") ? $("notifPreviewToggle").checked : state.draftConfig.notificationPreview,
      flashTaskbar: $("flashTaskbarToggle") ? $("flashTaskbarToggle").checked : state.draftConfig.flashTaskbar,
      closeToTray: $("closeToTrayToggle") ? $("closeToTrayToggle").checked : state.draftConfig.closeToTray,
      autoStart: $("autoStartToggle") ? $("autoStartToggle").checked : state.draftConfig.autoStart,
      alwaysOnTop: $("alwaysOnTopToggle") ? $("alwaysOnTopToggle").checked : state.draftConfig.alwaysOnTop,
      showInlineImages: $("inlineImagesToggle") ? $("inlineImagesToggle").checked : state.draftConfig.showInlineImages,
      soundEnabled: $("soundSettingToggle") ? $("soundSettingToggle").checked : state.draftConfig.soundEnabled,
      soundVolume: $("soundVolumeRange") ? Number($("soundVolumeRange").value || 75) : state.draftConfig.soundVolume,
      autoCheckUpdates: $("autoUpdateToggle") ? $("autoUpdateToggle").checked : state.draftConfig.autoCheckUpdates,
      includePrereleases: $("prereleaseToggle") ? $("prereleaseToggle").checked : Boolean(state.draftConfig.includePrereleases),
    };
  }

  function hasUnsavedSettings() {
    if (!state.draftConfig) return false;
    if (profileDraft.dirty || profileDraft.photoPath || profileDraft.removePhoto) return true;
    const eff = collectEffectiveSettingsDraft();
    const base = state.settingsBaseline || state.config || {};
    const keys = new Set([...Object.keys(base), ...Object.keys(eff)]);
    for (const k of keys) {
      const a = base[k];
      const b = eff[k];
      if (a === b) continue;
      if (JSON.stringify(a ?? null) !== JSON.stringify(b ?? null)) return true;
    }
    return false;
  }

  function updateSettingsDirtyUI() {
    const dirty = hasUnsavedSettings();
    const badge = $("settingsDirtyBadge");
    const foot = $("settingsModalFoot");
    const cancelBtn = $("cancelSettingsBtn");
    const saveBtn = $("saveSettingsBtn");
    if (badge) badge.classList.toggle("hidden", !dirty);
    if (foot) foot.classList.toggle("is-dirty", dirty);
    if (cancelBtn) cancelBtn.textContent = dirty ? "Discard" : "Close";
    if (saveBtn) saveBtn.disabled = !dirty;
  }

  function setSecurityPassMsg(text, kind = "") {
    const el = $("secPassMsg");
    if (!el) return;
    if (!text) {
      el.textContent = "";
      el.className = "sec-inline-msg hidden";
      return;
    }
    el.textContent = text;
    el.className = `sec-inline-msg ${kind}`.trim();
  }

  let sessionsLoading = false;
  async function loadActiveSessions() {
    const listEl = $("secSessionsList");
    if (!listEl || sessionsLoading) return;
    if (typeof api()?.ListMySessions !== "function") {
      listEl.innerHTML = `<div class="sessions-empty">Session management is unavailable on this server.</div>`;
      return;
    }
    sessionsLoading = true;
    const refreshBtn = $("secRefreshSessionsBtn");
    if (refreshBtn) refreshBtn.disabled = true;
    if (!listEl.querySelector(".session-row")) {
      listEl.innerHTML = `<div class="sessions-empty">Loading active sessions…</div>`;
    }
    try {
      const sessions = await api().ListMySessions();
      const rows = Array.isArray(sessions) ? sessions : [];
      if (!rows.length) {
        listEl.innerHTML = `<div class="sessions-empty">No active sessions found.</div>`;
      } else {
        listEl.innerHTML = rows
          .map((s) => {
            const resource = String(s.resource || "Outpost Client").trim();
            const metaParts = [s.remote, s.connectedAt].filter(Boolean);
            return `
              <div class="session-row">
                <div class="session-info">
                  <div class="session-title-row">
                    <span class="session-resource" title="${esc(resource)}">${esc(resource)}</span>
                    ${s.current ? `<span class="session-current-pill">This device</span>` : ""}
                  </div>
                  <div class="session-meta">${esc(metaParts.join(" · ") || "Active session")}</div>
                </div>
                ${s.current ? "" : `<button type="button" class="btn-ghost session-revoke-btn" data-revoke-session="${esc(s.id)}">Sign out</button>`}
              </div>`;
          })
          .join("");
      }
    } catch (err) {
      const msg = String(err).replace(/^Error:\s*/i, "") || "Failed to load active sessions";
      listEl.innerHTML = `<div class="sessions-empty">${esc(msg)}</div>`;
    } finally {
      sessionsLoading = false;
      if (refreshBtn) refreshBtn.disabled = false;
    }
  }

  function openSettings(initialTab = "") {
    state.draftConfig = { ...state.config };
    syncSettingsUI(state.draftConfig);
    state.settingsBaseline = collectEffectiveSettingsDraft();
    const tab = typeof initialTab === "string" && initialTab ? initialTab : "";
    if (tab) {
      document.querySelectorAll("#settingsNav .settings-nav-btn").forEach((b) =>
        b.classList.toggle("active", b.dataset.stab === tab)
      );
      document.querySelectorAll(".settings-pane").forEach((p) =>
        p.classList.toggle("active", p.dataset.spane === tab)
      );
    }
    loadMyProfileForm();
    setSecurityPassMsg("");
    $("settingsBackdrop").classList.remove("hidden");
    updateSettingsDirtyUI();
    const activeTab = document.querySelector("#settingsNav .settings-nav-btn.active")?.dataset.stab;
    if (activeTab === "security") loadActiveSessions();
  }

  function closeSettings(revert = true) {
    if (revert) applyAppearance(state.config);
    state.draftConfig = null;
    state.settingsBaseline = null;
    $("settingsBackdrop").classList.add("hidden");
  }

  let settingsCloseConfirming = false;
  async function requestCloseSettings(forceDiscard = false) {
    if (!forceDiscard && hasUnsavedSettings()) {
      if (settingsCloseConfirming) return;
      settingsCloseConfirming = true;
      const ok = await showConfirmDialog({
        title: "Discard unsaved changes?",
        message: "You have unsaved changes in Settings. Closing now will revert them.",
        confirmLabel: "Discard",
        danger: true,
      });
      settingsCloseConfirming = false;
      if (!ok) return;
    }
    closeSettings(true);
  }

  async function showUpdateModal(forceCheck = false) {
    $("updateBackdrop").classList.remove("hidden");
    if (state.updateDownloading) {
      $("updateProgressWrap").classList.remove("hidden");
      $("installUpdateBtn").classList.remove("hidden");
      $("installUpdateBtn").disabled = true;
      $("installUpdateBtn").textContent = "Downloading…";
      return;
    }
    $("updateError").classList.add("hidden");
    $("updateProgressWrap").classList.add("hidden");
    $("installUpdateBtn").classList.add("hidden");
    $("installUpdateBtn").disabled = false;
    $("installUpdateBtn").textContent = "Download & Restart";
    $("updateTitle").textContent = "Checking for Updates…";
    $("updateMeta").textContent = `Installed v${(state.status.version || "0.2.0").replace(/^v/, "")}`;
    $("updateNotes").textContent = "Contacting GitHub Releases…";

    let info = state.update;
    if (forceCheck || !info) {
      try {
        info = await api().CheckForUpdates();
        state.update = info;
        renderUpdateIndicators();
      } catch (err) {
        info = { error: String(err).replace(/^Error:\s*/i, "") || "Update check failed" };
      }
    }

    if (!info || info.error) {
      $("updateTitle").textContent = "Update Check Failed";
      $("updateNotes").textContent = (info && info.error) || "Could not check for updates.";
      return;
    }

    const channelLabel = state.config?.includePrereleases ? "Pre-release channel" : "Stable channel";
    if (info.hasUpdate) {
      const preTag = info.isPrerelease ? " (Pre-release)" : "";
      $("updateTitle").textContent = `Outpost Phoenix v${info.latestVersion}${preTag}`;
      $("updateMeta").textContent = `Current v${info.currentVersion} → New v${info.latestVersion} · ${channelLabel}`;
      $("updateNotes").innerHTML = renderMarkdown(info.releaseNotes || "New release ready to install.");
      if (info.downloadUrl) $("installUpdateBtn").classList.remove("hidden");
    } else {
      $("updateTitle").textContent = "You're Up to Date";
      $("updateMeta").textContent = `v${info.currentVersion} is the latest release · ${channelLabel}`;
      $("updateNotes").innerHTML = renderMarkdown(info.releaseNotes || "No newer GitHub Release found.");
    }
  }

  function setActiveRailTab(tab) {
    const nextTab = tab || "all";
    state.tab = nextTab;
    document.querySelectorAll("#railNav .rail-btn[data-tab]").forEach((b) => {
      const isAct = b.dataset.tab === nextTab;
      b.classList.toggle("active", isAct);
      if (isAct) b.setAttribute("aria-current", "page");
      else b.removeAttribute("aria-current");
    });
  }

  function wireUI() {
    $("minBtn").onclick = () => api()?.MinimizeWindow();
    $("maxBtn").onclick = () => api()?.ToggleMaximizeWindow();
    $("closeBtn").onclick = () => api()?.CloseApp();
    $("loginMinBtn").onclick = () => api()?.MinimizeWindow();
    $("loginMaxBtn").onclick = () => api()?.ToggleMaximizeWindow();
    $("loginCloseBtn").onclick = () => api()?.CloseApp();

    $("togglePassBtn").onclick = () => {
      const inp = $("loginPass");
      const show = inp.type === "password";
      inp.type = show ? "text" : "password";
      $("togglePassBtn").textContent = show ? "Hide" : "Show";
    };

    $("loginForm").onsubmit = async (e) => {
      e.preventDefault();
      let host = $("loginHost").value.trim() || "127.0.0.1";
      let port = 15121;
      const hostColon = host.lastIndexOf(":");
      if (hostColon > 0 && /^\d+$/.test(host.slice(hostColon + 1))) {
        port = Number(host.slice(hostColon + 1)) || 15121;
        host = host.slice(0, hostColon).trim();
      }
      const user = $("loginUser").value.trim();
      const pass = $("loginPass").value;
      const remember = $("loginRemember").checked;

      $("loginError").classList.add("hidden");
      $("loginSubmitBtn").disabled = true;
      $("loginSubmitBtn").classList.add("loading");
      $("loginSpinner")?.classList.remove("hidden");
      if ($("loginSubmitLabel")) $("loginSubmitLabel").textContent = "Signing in…";

      try {
        const data = await api().Login(host, port, user, pass, remember);
        $("loginPass").value = "";
        hydrate(data, true);
      } catch (err) {
        showLoginBanner(formatLoginError(err), false);
      } finally {
        $("loginSubmitBtn").disabled = false;
        $("loginSubmitBtn").classList.remove("loading");
        $("loginSpinner")?.classList.add("hidden");
        if ($("loginSubmitLabel")) $("loginSubmitLabel").textContent = "Sign In";
      }
    };

    const doLogout = async () => {
      closeSettings(true);
      $("statusPopover")?.classList.add("hidden");
      $("presetPopover")?.classList.add("hidden");
      closeContextMenu(false);
      closeReactPicker();
      closeEmojiPanel();
      closeMentionPopover();
      closeProfileCard();
      closeForwardModal();
      closeGroupChatModal();
      closeEditRoomModal();
      closeJumpDateModal();
      closePalette();
      hideSeenReadersPopover();
      hideReactionPopover();
      $("mdPreviewBackdrop")?.classList.add("hidden");
      $("updateBackdrop")?.classList.add("hidden");
      if (window.OutpostPhotoViewer) window.OutpostPhotoViewer.close();
      else $("lightboxBackdrop")?.classList.add("hidden");

      state.activeConvo = "";
      setActiveRailTab("all");
      state.search = "";
      if ($("searchInput")) $("searchInput").value = "";
      state.unreadOnly = false;
      state.chatSearch = "";
      state.chatSearchMatches = [];
      state.chatSearchIdx = 0;
      $("chatSearchBar")?.classList.add("hidden");
      if ($("chatSearchInput")) $("chatSearchInput").value = "";
      state.drafts.clear();
      state.draftStorageKey = "";
      state.unreadDividerMsgKey = "";
      state.unreadByConvo.clear();
      syncTaskbarUnreadBadge();
      state.readSentIds.clear();
      state.freshIds.clear();
      state.imageCache.clear();
      state.mdCache.clear();
      clearPendingAttachments();
      setReplyTarget(null);
      setEditTarget(null);
      setNeedAck(false);
      if ($("composerInput")) {
        $("composerInput").value = "";
        $("composerInput").style.height = "auto";
      }
      clearTimeout(state.typingSentTimer);
      state.typingSentActive = false;
      clearTypingForConvo();
      state.inspectorOpen = false;
      state.inspectorConvoKey = "";
      state.inspectorHeroSig = "";
      state.inspectorSearch = "";
      for (const url of avatarBlobCache.values()) {
        if (typeof url === "string" && url.startsWith("blob:")) {
          try { URL.revokeObjectURL(url); } catch (_) {}
        }
      }
      avatarBlobCache.clear();
      contactAvatarMap.clear();
      roomAvatarMap.clear();
      missingImagePaths.clear();
      recentTabLastUsed.clear();
      invalidateConvoCache();

      try {
        const data = await api().Logout();
        hydrate(data, false);
      } catch (err) {
        showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3200);
      }
    };
    $("popoverLogoutBtn").onclick = doLogout;
    $("settingsLogoutBtn").onclick = doLogout;

    if ($("popoverEditProfileBtn")) {
      $("popoverEditProfileBtn").onclick = (e) => {
        e.stopPropagation();
        $("statusPopover").classList.add("hidden");
        openSettings("account");
      };
    }

    if ($("pickProfilePhotoBtn")) {
      $("pickProfilePhotoBtn").onclick = async () => {
        try {
          const picked = await api()?.PickProfilePhoto?.();
          if (!picked) return;
          profileDraft.photoPath = picked;
          profileDraft.removePhoto = false;
          profileDraft.dirty = true;
          updateSettingsDirtyUI();
          if ($("profilePhotoStatus")) $("profilePhotoStatus").textContent = `Selected: ${picked.split(/[\\/]/).pop()}`;
          const dataUrl = await api()?.GetImageDataURL?.(picked);
          if (dataUrl && $("profileAvatarPreview")) {
            $("profileAvatarPreview").innerHTML = `<img src="${esc(dataUrl)}" alt="" />`;
          }
        } catch (err) {
          showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3000);
        }
      };
    }

    if ($("removeProfilePhotoBtn")) {
      $("removeProfilePhotoBtn").onclick = () => {
        profileDraft.photoPath = "";
        profileDraft.removePhoto = true;
        profileDraft.dirty = true;
        updateSettingsDirtyUI();
        const meName = state.status.selfName || state.auth.displayName || "ME";
        if ($("profileAvatarPreview")) $("profileAvatarPreview").innerHTML = esc(initials(meName));
        if ($("profilePhotoStatus")) $("profilePhotoStatus").textContent = "Photo will be removed on save";
      };
    }

    ["profileTitleInput", "profileEmailInput", "profilePhoneInput"].forEach((id) => {
      if ($(id)) $(id).addEventListener("input", () => { profileDraft.dirty = true; });
    });

    $("myStatusBtn").onclick = (e) => {
      e.stopPropagation();
      $("presetPopover").classList.add("hidden");
      const pop = $("statusPopover");
      const opening = pop.classList.contains("hidden");
      pop.classList.toggle("hidden");
      if (opening && $("personalMsgInput")) {
        const meName = state.status.selfName || state.auth.displayName || state.auth.username || "";
        const selfContact = (state.contacts || []).find((c) => {
          const ck = (c.userKey || "").toLowerCase().split("/")[0];
          const myJ = (state.auth?.myJid || "").toLowerCase().split("/")[0];
          return (myJ && ck === myJ) || (meName && (c.displayName || "").toLowerCase() === meName.toLowerCase());
        });
        $("personalMsgInput").value = (state.status.personalMessage || (selfContact && selfContact.personalMessage) || "").trim();
        if ($("personalMsgClearSelect")) {
          const saved = loadPersonalMsgExpiry();
          $("personalMsgClearSelect").value = (saved && saved.expiresAt > Date.now() && saved.choice) ? saved.choice : "never";
        }
      }
    };

    const savePersonalMessage = async () => {
      const inp = $("personalMsgInput");
      if (!inp) return;
      const val = inp.value.trim();
      const clearChoice = $("personalMsgClearSelect") ? $("personalMsgClearSelect").value : "never";
      try {
        const res = await api().SetPersonalMessage(val);
        savePersonalMsgExpiry(val ? clearChoice : "never");
        showToast(res?.detail || (val ? "Personal message updated" : "Personal message cleared"), "success", 1800);
        $("statusPopover").classList.add("hidden");
      } catch (err) {
        showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3000);
      }
    };
    if ($("personalMsgSaveBtn")) {
      $("personalMsgSaveBtn").onclick = (e) => {
        e.stopPropagation();
        savePersonalMessage();
      };
    }
    if ($("personalMsgInput")) {
      $("personalMsgInput").onkeydown = (e) => {
        if (e.key === "Enter") {
          e.preventDefault();
          savePersonalMessage();
        }
      };
    }

    if ($("chatHeaderInfo")) {
      const openHeaderInfo = (e) => {
        if (e) e.stopPropagation();
        const cur = getActiveConversationObj();
        if (!cur) return;
        if (cur.isRoom) {
          state.inspectorTab = "members";
          state.inspectorOpen = true;
          renderInspector();
          return;
        }
        openProfileCard($("chatHeaderInfo"), cur.chatKey || "", cur.title || "");
      };
      $("chatHeaderInfo").onclick = openHeaderInfo;
      $("chatHeaderInfo").onkeydown = (e) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          openHeaderInfo(e);
        }
      };
    }

    if ($("profileCardPopover")) {
      $("profileCardPopover").onclick = (e) => {
        e.stopPropagation();
        const cp = e.target.closest("[data-pc-copy]");
        if (cp) {
          navigator.clipboard?.writeText(cp.dataset.pcCopy);
          showToast("Copied", "success", 1200);
          return;
        }
        if (e.target.closest("#pcEditSelfBtn")) {
          closeProfileCard();
          openSettings("account");
        }
      };
    }

    $("inspectorToggleBtn").onclick = () => {
      state.inspectorOpen = !state.inspectorOpen;
      renderInspector();
    };
    $("closeInspectorBtn").onclick = () => {
      state.inspectorOpen = false;
      renderInspector();
    };

    // Interactive drag-to-resize handles for Sidebar (210-420px) and Shared & Info (240-460px)
    (() => {
      const SIDEBAR_MIN = 210, SIDEBAR_MAX = 420, SIDEBAR_DEF = 292;
      const INSP_MIN = 240, INSP_MAX = 460, INSP_DEF = 296;
      const MIN_CHAT_STAGE = 360;
      const RAIL_W = 60;

      const getCurrentInspectorW = () => {
        const raw = parseInt(getComputedStyle(document.documentElement).getPropertyValue("--inspector-width"), 10);
        return Number.isFinite(raw) ? raw : INSP_DEF;
      };
      const getCurrentSidebarW = () => {
        const raw = parseInt(getComputedStyle(document.documentElement).getPropertyValue("--sidebar-width"), 10);
        return Number.isFinite(raw) ? raw : (state.config.sidebarWidth || SIDEBAR_DEF);
      };
      const clampSidebarW = (w) => {
        const inspW = state.inspectorOpen ? getCurrentInspectorW() : 0;
        const maxAllowed = Math.max(SIDEBAR_MIN, Math.min(SIDEBAR_MAX, uiViewport().w - RAIL_W - inspW - MIN_CHAT_STAGE));
        return Math.round(Math.max(SIDEBAR_MIN, Math.min(maxAllowed, w)));
      };
      const clampInspectorW = (w) => {
        const sbW = getCurrentSidebarW();
        const maxAllowed = Math.max(INSP_MIN, Math.min(INSP_MAX, uiViewport().w - RAIL_W - sbW - MIN_CHAT_STAGE));
        return Math.round(Math.max(INSP_MIN, Math.min(maxAllowed, w)));
      };

      const savedInsp = parseInt(localStorage.getItem("outpost_inspector_width") || "", 10);
      if (Number.isFinite(savedInsp)) {
        document.documentElement.style.setProperty("--inspector-width", `${clampInspectorW(savedInsp)}px`);
      }

      const sbHandle = $("sidebarResizer");
      if (sbHandle) {
        sbHandle.addEventListener("mousedown", (e) => {
          if (e.button !== 0) return;
          e.preventDefault();
          const startX = e.clientX;
          const startW = getCurrentSidebarW();
          sbHandle.classList.add("dragging");
          document.body.classList.add("resizing-panels");
          let latestW = startW;

          const onMove = (ev) => {
            latestW = clampSidebarW(startW + (ev.clientX - startX) / getUiScale());
            document.documentElement.style.setProperty("--sidebar-width", `${latestW}px`);
          };
          const onUp = () => {
            window.removeEventListener("mousemove", onMove);
            window.removeEventListener("mouseup", onUp);
            sbHandle.classList.remove("dragging");
            document.body.classList.remove("resizing-panels");
            if (latestW !== startW) {
              state.config.sidebarWidth = latestW;
              if (state.draftConfig) state.draftConfig.sidebarWidth = latestW;
              if ($("sidebarWidthRange")) $("sidebarWidthRange").value = String(latestW);
              if ($("sidebarWidthVal")) $("sidebarWidthVal").textContent = `${latestW}px`;
              api()?.SaveConfig?.(state.config).catch?.(() => {});
            }
          };
          window.addEventListener("mousemove", onMove);
          window.addEventListener("mouseup", onUp);
        });
        sbHandle.addEventListener("dblclick", () => {
          const resetW = clampSidebarW(SIDEBAR_DEF);
          document.documentElement.style.setProperty("--sidebar-width", `${resetW}px`);
          state.config.sidebarWidth = resetW;
          if (state.draftConfig) state.draftConfig.sidebarWidth = resetW;
          if ($("sidebarWidthRange")) $("sidebarWidthRange").value = String(resetW);
          if ($("sidebarWidthVal")) $("sidebarWidthVal").textContent = `${resetW}px`;
          api()?.SaveConfig?.(state.config).catch?.(() => {});
        });
      }

      const inspHandle = $("inspectorResizer");
      if (inspHandle) {
        inspHandle.addEventListener("mousedown", (e) => {
          if (e.button !== 0) return;
          e.preventDefault();
          const startX = e.clientX;
          const startW = getCurrentInspectorW();
          inspHandle.classList.add("dragging");
          document.body.classList.add("resizing-panels");
          let latestW = startW;

          const onMove = (ev) => {
            latestW = clampInspectorW(startW + (startX - ev.clientX) / getUiScale());
            document.documentElement.style.setProperty("--inspector-width", `${latestW}px`);
          };
          const onUp = () => {
            window.removeEventListener("mousemove", onMove);
            window.removeEventListener("mouseup", onUp);
            inspHandle.classList.remove("dragging");
            document.body.classList.remove("resizing-panels");
            try { localStorage.setItem("outpost_inspector_width", String(latestW)); } catch (_) {}
          };
          window.addEventListener("mousemove", onMove);
          window.addEventListener("mouseup", onUp);
        });
        inspHandle.addEventListener("dblclick", () => {
          const resetW = clampInspectorW(INSP_DEF);
          document.documentElement.style.setProperty("--inspector-width", `${resetW}px`);
          try { localStorage.setItem("outpost_inspector_width", String(resetW)); } catch (_) {}
        });
      }

      window.addEventListener("resize", () => {
        const curSb = getCurrentSidebarW();
        const clampedSb = clampSidebarW(curSb);
        if (clampedSb !== curSb) {
          document.documentElement.style.setProperty("--sidebar-width", `${clampedSb}px`);
        }
        if (state.inspectorOpen) {
          const curInsp = getCurrentInspectorW();
          const clampedInsp = clampInspectorW(curInsp);
          if (clampedInsp !== curInsp) {
            document.documentElement.style.setProperty("--inspector-width", `${clampedInsp}px`);
          }
        }
      });
    })();
    $("inspectorBody").onclick = async (e) => {
      if (e.target.closest("#inspSearchClearBtn")) {
        state.inspectorSearch = "";
        state.inspectorLimit = 48;
        const inp = $("inspSearchInput");
        if (inp) {
          inp.value = "";
          inp.focus();
        }
        const clearBtn = $("inspSearchClearBtn");
        if (clearBtn) clearBtn.classList.add("hidden");
        const cur = getActiveConversationObj();
        if (cur) renderInspectorPanel(cur, buildInspectorData(cur));
        return;
      }
      const sortBtn = e.target.closest("#inspSortBtn");
      if (sortBtn) {
        e.stopPropagation();
        const rect = sortBtn.getBoundingClientRect();
        const z = getUiScale();
        const opts = getInspectorSortOptions(state.inspectorTab);
        showContextMenu(
          rect.right - 180 * z,
          rect.bottom + 4 * z,
          opts.map((opt) => ({
            label: `${state.inspectorSort === opt.id ? "✓ " : "   "}${opt.label}`,
            action: () => {
              state.inspectorSort = opt.id;
              state.inspectorLimit = 48;
              const panel = $("inspPanel");
              if (panel) panel.scrollTop = 0;
              const cur = getActiveConversationObj();
              if (cur) renderInspectorPanel(cur, buildInspectorData(cur));
            },
          }))
        );
        return;
      }
      const tabBtn = e.target.closest("[data-insp-tab]");
      if (tabBtn) {
        state.inspectorTab = tabBtn.dataset.inspTab;
        state.inspectorLimit = 48;
        renderInspector();
        const panel = $("inspPanel");
        if (panel) panel.scrollTop = 0;
        return;
      }
      const actBtn = e.target.closest("[data-insp-act]");
      if (actBtn) {
        const cur = getActiveConversationObj();
        if (!cur) return;
        const act = actBtn.dataset.inspAct;
        if (act === "pin") {
          togglePinConvo(cur.key).then(() => renderInspector());
        } else if (act === "mute") {
          e.stopPropagation();
          const rect = actBtn.getBoundingClientRect();
          showContextMenu(rect.left, rect.bottom + 4, buildNotifySubmenuItems(cur.key), "", actBtn);
        } else if (act === "search") {
          $("chatSearchBar").classList.remove("hidden");
          $("chatSearchInput").focus();
        } else if (act === "buzz") {
          executeSend("buzz");
        } else if (act === "edit-room" && cur.isRoom) {
          openEditRoomModal(cur);
        } else if (act === "add-member" && cur.isRoom) {
          const roomKey = cur.chatKey || String(cur.key || "").replace(/^room:/, "");
          const existingIds = (cur.members || []).map((m) => Number(m.serverUserId || m.userId || 0)).filter((x) => x > 0);
          openGroupChatModal("invite", roomKey, [], existingIds);
        } else if (act === "leave-room" && cur.isRoom) {
          leaveActiveGroupChat(cur);
        } else if (act === "delete-room" && cur.isRoom) {
          deleteActiveGroupChat(cur);
        } else if (act === "export-md") {
          exportConversation(cur.key, cur.title, "markdown");
        } else if (act === "export-json") {
          exportConversation(cur.key, cur.title, "json");
        }
        return;
      }
      const kickBtn = e.target.closest("[data-kick-uid]");
      if (kickBtn) {
        const cur = getActiveConversationObj();
        if (!cur || !cur.isRoom) return;
        const uid = Number(kickBtn.dataset.kickUid || 0);
        const name = kickBtn.dataset.kickName || "";
        const roomKey = cur.chatKey || String(cur.key || "").replace(/^room:/, "");
        showConfirmDialog({
          title: "Remove Member?",
          message: `Remove ${name || "this user"} from "${cur.title}"?`,
          confirmLabel: "Remove",
          danger: true,
        }).then(async (ok) => {
          if (!ok) return;
          try {
            const res = await api().RemoveGroupChatMember(roomKey, uid, name);
            showToast(res.detail || "Member removed", "success", 1800);
            renderInspector();
          } catch (err) {
            showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3200);
          }
        });
        return;
      }
      const imgTile = e.target.closest("[data-insp-img]");
      if (imgTile) {
        openLightbox(imgTile.dataset.inspImg, imgTile.dataset.inspImgName || "Image");
        return;
      }
      const revF = e.target.closest("[data-insp-reveal]");
      if (revF) {
        e.stopPropagation();
        api()?.OpenFileLocation(revF.dataset.inspReveal).catch((err) => showToast(String(err), "error", 3500));
        return;
      }
      const jmp = e.target.closest("[data-insp-jump]");
      if (jmp) {
        e.stopPropagation();
        jumpToMessage("", jmp.dataset.inspJump);
        return;
      }
      const openF = e.target.closest("[data-insp-open]");
      if (openF) {
        api()?.OpenFile(openF.dataset.inspOpen).catch((err) => showToast(String(err), "error", 3500));
        return;
      }
      const urlEl = e.target.closest("[data-insp-url]");
      if (urlEl) {
        e.preventDefault();
        api()?.OpenExternalURL(urlEl.dataset.inspUrl);
        return;
      }
    };

    $("closeBuzzBannerBtn").onclick = () => $("buzzBanner").classList.add("hidden");

    // Rail navigation
    $("railNav").onclick = (e) => {
      const btn = e.target.closest(".rail-btn[data-tab]");
      if (!btn) return;
      const nextTab = btn.dataset.tab;
      if (state.tab === nextTab) return;
      setActiveRailTab(nextTab);
      renderSidebar();
    };

    $("unreadOnlyBtn").onclick = () => {
      state.unreadOnly = !state.unreadOnly;
      renderSidebar();
    };

    if ($("newGroupBtn")) {
      $("newGroupBtn").onclick = () => openGroupChatModal("create");
    }
    if ($("closeGroupModalBtn")) $("closeGroupModalBtn").onclick = closeGroupChatModal;
    if ($("cancelGroupModalBtn")) $("cancelGroupModalBtn").onclick = closeGroupChatModal;
    if ($("groupChatBackdrop")) {
      $("groupChatBackdrop").onclick = (e) => {
        if (e.target === $("groupChatBackdrop")) closeGroupChatModal();
      };
    }
    if ($("groupSearchInput")) {
      $("groupSearchInput").oninput = (e) => {
        groupModalState.query = e.target.value;
        renderGroupMemberList();
      };
    }
    if ($("groupMemberList")) {
      $("groupMemberList").onclick = (e) => {
        const row = e.target.closest("[data-grp-uid]");
        if (!row || groupModalState.submitting) return;
        const uid = Number(row.dataset.grpUid);
        if (groupModalState.selected.has(uid)) groupModalState.selected.delete(uid);
        else groupModalState.selected.add(uid);
        renderGroupMemberList();
      };
    }
    if ($("confirmGroupModalBtn")) $("confirmGroupModalBtn").onclick = submitGroupChatModal;
    if ($("closeEditRoomBtn")) $("closeEditRoomBtn").onclick = closeEditRoomModal;
    if ($("cancelEditRoomBtn")) $("cancelEditRoomBtn").onclick = closeEditRoomModal;
    if ($("editRoomBackdrop")) {
      $("editRoomBackdrop").onclick = (e) => {
        if (e.target === $("editRoomBackdrop")) closeEditRoomModal();
      };
    }
    if ($("confirmEditRoomBtn")) $("confirmEditRoomBtn").onclick = submitEditRoom;
    if ($("editRoomPhotoBtn")) {
      $("editRoomPhotoBtn").onclick = async () => {
        if (!editRoom) return;
        const picked = await api()?.PickProfilePhoto?.();
        if (picked) {
          editRoom.photoPath = picked;
          editRoom.removePhoto = false;
          editRoom.previewUrl = (await api()?.PreviewImageDataURL?.(picked)) || "";
          updateEditRoomPhotoPreview();
        }
      };
    }
    if ($("editRoomRemovePhotoBtn")) {
      $("editRoomRemovePhotoBtn").onclick = () => {
        if (!editRoom) return;
        editRoom.photoPath = "";
        editRoom.previewUrl = "";
        editRoom.removePhoto = true;
        updateEditRoomPhotoPreview();
      };
    }
    if ($("editRoomAvailSearch")) $("editRoomAvailSearch").oninput = renderEditRoomLists;
    if ($("editRoomSelSearch")) $("editRoomSelSearch").oninput = renderEditRoomLists;
    for (const listId of ["editRoomAvailList", "editRoomSelList"]) {
      const el = $(listId);
      if (el) {
        el.onclick = (e) => {
          if (!editRoom) return;
          const row = e.target.closest("[data-edit-uid]");
          if (!row || row.classList.contains("locked")) return;
          const uid = Number(row.dataset.editUid);
          if (!uid) return;
          if (editRoom.selected.has(uid)) editRoom.selected.delete(uid);
          else editRoom.selected.add(uid);
          renderEditRoomLists();
        };
      }
    }
    if ($("editRoomNameInput")) {
      $("editRoomNameInput").onkeydown = (e) => {
        if (e.key === "Enter") {
          e.preventDefault();
          submitEditRoom();
        }
      };
    }
    if ($("mentionPopover")) {
      $("mentionPopover").onmousedown = (e) => {
        const item = e.target.closest("[data-mention-idx]");
        if (!item) return;
        e.preventDefault();
        applyMentionSelection(Number(item.dataset.mentionIdx));
      };
    }
    document.addEventListener("click", (e) => {
      const el = e.target.closest?.(".mention-user");
      if (!el) return;
      const nm = decodeURIComponent(el.dataset.mention || "").trim().toLowerCase();
      if (!nm) return;
      const c = (state.contacts || []).find((x) => (x.displayName || "").trim().toLowerCase() === nm);
      if (!c) return;
      setActiveRailTab("all");
      renderSidebar();
      selectConversation(dmConvoKeyForContact(c));
    });

    $("onlineOnlyBtn").onclick = () => {
      state.onlineOnly = !state.onlineOnly;
      state.config.peopleOnlineOnly = state.onlineOnly;
      renderSidebar();
      api()?.SaveConfig(state.config).catch(() => {});
    };

    $("quitAppBtn").onclick = () => {
      api()?.QuitApp();
    };

    window.addEventListener("focus", () => {
      api()?.DismissNotification?.();
      if (state.activeConvo) {
        sendReadReceiptsForConvo(state.activeConvo);
      }
    });

    $("soundToggleBtn").onclick = async () => {
      state.config.soundEnabled = !state.config.soundEnabled;
      applyAppearance(state.config);
      await api().SaveConfig(state.config);
    };

    $("pinBtn").onclick = async () => {
      state.config.alwaysOnTop = !state.config.alwaysOnTop;
      applyAppearance(state.config);
      await api().SaveConfig(state.config);
    };

    // Lightbox
    const photo = window.OutpostPhotoViewer;
    if (photo) photo.init();
    const lbClose = () => (photo ? photo.close() : $("lightboxBackdrop").classList.add("hidden"));
    $("closeLightboxBtn").onclick = lbClose;
    $("lightboxBackdrop").onclick = (e) => {
      if (e.target === $("lightboxBackdrop")) lbClose();
    };
    if ($("lightboxCopyBtn")) {
      $("lightboxCopyBtn").onclick = () => {
        if (!state.lightboxPath) return;
        api()?.CopyFileToClipboard(state.lightboxPath)
          .then(() => showToast("Image copied to clipboard", "success", 1600))
          .catch((err) => showToast(String(err), "error", 2800));
      };
    }
    $("lightboxOpenBtn").onclick = () => {
      if (state.lightboxPath) api()?.OpenFile(state.lightboxPath).catch(() => {});
    };
    $("lightboxRevealBtn").onclick = () => {
      if (state.lightboxPath) api()?.OpenFileLocation(state.lightboxPath).catch(() => {});
    };

    // Command Palette
    $("openPaletteBtn").onclick = openPalette;
    $("paletteBackdrop").onclick = (e) => {
      if (e.target === $("paletteBackdrop")) closePalette();
    };
    $("paletteInput").oninput = (e) => {
      state.paletteIndex = 0;
      renderPaletteResults(e.target.value);
    };
    $("paletteInput").onkeydown = (e) => {
      if (e.key === "ArrowDown") {
        e.preventDefault();
        if (state.paletteItems.length) {
          state.paletteIndex = (state.paletteIndex + 1) % state.paletteItems.length;
          renderPaletteResults($("paletteInput").value);
        }
      } else if (e.key === "ArrowUp") {
        e.preventDefault();
        if (state.paletteItems.length) {
          state.paletteIndex =
            (state.paletteIndex - 1 + state.paletteItems.length) % state.paletteItems.length;
          renderPaletteResults($("paletteInput").value);
        }
      } else if (e.key === "Enter") {
        e.preventDefault();
        activatePaletteItem(state.paletteIndex);
      }
    };
    $("paletteResults").onclick = (e) => {
      const btn = e.target.closest("[data-palette-idx]");
      if (btn) activatePaletteItem(Number(btn.dataset.paletteIdx));
    };

    // Settings & Updates
    $("settingsBtn").onclick = openSettings;
    const openBugReport = () => {
      const base = (state.status && state.status.repoUrl) || "https://github.com/angelolandingin-dev/outpost-phoenix";
      api()?.OpenExternalURL(`${base.replace(/\/+$/, "")}/issues/new`);
    };
    if ($("reportBugBtn")) $("reportBugBtn").onclick = openBugReport;
    if ($("settingsReportBugBtn")) $("settingsReportBugBtn").onclick = openBugReport;
    $("closeSettingsBtn").onclick = () => requestCloseSettings(false);
    $("cancelSettingsBtn").onclick = () => closeSettings(true);
    $("settingsBackdrop").onclick = (e) => {
      if (e.target === $("settingsBackdrop")) requestCloseSettings(false);
    };

    $("versionBtn").onclick = () => showUpdateModal(true);
    $("railUpdateBtn").onclick = () => showUpdateModal(true);
    $("topUpdateBtn").onclick = () => showUpdateModal(false);
    $("closeUpdateBtn").onclick = () => $("updateBackdrop").classList.add("hidden");
    $("updateBackdrop").onclick = (e) => {
      if (e.target === $("updateBackdrop")) $("updateBackdrop").classList.add("hidden");
    };

    $("closeForwardBtn").onclick = closeForwardModal;
    $("cancelForwardBtn").onclick = closeForwardModal;
    $("forwardBackdrop").onclick = (e) => {
      if (e.target === $("forwardBackdrop")) closeForwardModal();
    };
    $("forwardSearchInput").oninput = (e) => {
      forwardState.query = e.target.value;
      renderForwardList();
    };
    $("forwardList").onclick = (e) => {
      const row = e.target.closest("[data-fwd-id]");
      if (!row || forwardState.sending) return;
      const id = row.dataset.fwdId;
      if (forwardState.selected.has(id)) forwardState.selected.delete(id);
      else forwardState.selected.add(id);
      renderForwardList();
    };
    $("forwardNoteInput").onkeydown = (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        executeForward();
      }
    };
    $("confirmForwardBtn").onclick = executeForward;

    $("closeConfirmBtn").onclick = () => resolveConfirmDialog(false);
    $("confirmCancelBtn").onclick = () => resolveConfirmDialog(false);
    $("confirmOkBtn").onclick = () => resolveConfirmDialog(true);
    $("confirmBackdrop").onclick = (e) => {
      if (e.target === $("confirmBackdrop")) resolveConfirmDialog(false);
    };

    // Pinned banner click (jump to message) & Unpin button
    $("pinBanner").onclick = (e) => {
      if (e.target.closest("#unpinBannerBtn")) return;
      if ($("pinBanner")._pinData) jumpToPinnedMessage($("pinBanner")._pinData);
    };
    $("pinBanner").onkeydown = (e) => {
      if (e.target.closest("#unpinBannerBtn")) return;
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        if ($("pinBanner")._pinData) jumpToPinnedMessage($("pinBanner")._pinData);
      }
    };
    $("unpinBannerBtn").onclick = (e) => {
      e.stopPropagation();
      pinOrUnpinMessage(null, true);
    };

    // Jump to Date modal wiring (Ctrl+G or clicking any day divider)
    $("closeJumpDateBtn").onclick = closeJumpDateModal;
    $("cancelJumpDateBtn").onclick = closeJumpDateModal;
    $("jumpDateBackdrop").onclick = (e) => {
      if (e.target === $("jumpDateBackdrop")) closeJumpDateModal();
    };
    $("confirmJumpDateBtn").onclick = () => jumpToDate($("jumpDateInput").value);
    $("jumpDateInput").onkeydown = (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        jumpToDate($("jumpDateInput").value);
      }
    };
    $("jumpDatePresets").onclick = (e) => {
      const btn = e.target.closest("[data-jump-offset]");
      if (!btn) return;
      const days = Number(btn.dataset.jumpOffset || 0);
      const d = new Date();
      d.setDate(d.getDate() - days);
      const pad = (n) => String(n).padStart(2, "0");
      const iso = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
      $("jumpDateInput").value = iso;
      jumpToDate(iso);
    };
    $("timeline").addEventListener("click", (e) => {
      const divider = e.target.closest(".day-divider span");
      if (divider && state.activeConvo) openJumpDateModal();
    });

    $("openReleaseBtn").onclick = () => {
      const url = (state.update && state.update.releaseUrl) || state.status.repoUrl;
      api()?.OpenExternalURL(url);
    };

    $("updateNotes").onclick = (e) => {
      const link = e.target.closest("a[data-ext-url]");
      if (link) {
        e.preventDefault();
        api()?.OpenExternalURL(link.dataset.extUrl);
      }
    };

    $("installUpdateBtn").onclick = async () => {
      if (state.updateDownloading || !state.update || !state.update.downloadUrl) return;
      state.updateDownloading = true;
      $("installUpdateBtn").disabled = true;
      $("installUpdateBtn").textContent = "Downloading…";
      $("updateError").classList.add("hidden");
      $("updateProgressWrap").classList.remove("hidden");
      $("updateProgressFill").style.width = "6%";
      $("updateProgressLabel").textContent = "Starting download…";
      try {
        await api().InstallUpdate(state.update.downloadUrl);
        $("updateProgressFill").style.width = "100%";
        $("updateProgressLabel").textContent = "Restarting with new version…";
        $("installUpdateBtn").textContent = "Restarting…";
      } catch (err) {
        state.updateDownloading = false;
        $("updateError").textContent = String(err);
        $("updateError").classList.remove("hidden");
        $("installUpdateBtn").disabled = false;
        $("installUpdateBtn").textContent = "Download & Restart";
      }
    };

    $("convoList").onclick = (e) => {
      const archBtn = e.target.closest("[data-toggle-archived]");
      if (archBtn) {
        state.archivedExpanded = !state.archivedExpanded;
        renderSidebar();
        return;
      }
      const row = e.target.closest(".convo-row");
      if (!row) return;
      selectConversation(row.dataset.convo, row.dataset.jumpId || "", row.dataset.jumpKey || "");
    };

    if ($("recentTabsList")) {
      const rList = $("recentTabsList");
      let tabDrag = null;
      let suppressTabClickUntil = 0;

      const commitRecentTabOrder = () => {
        const domKeys = Array.from(rList.querySelectorAll(".recent-tab[data-rtab]"))
          .map((el) => el.dataset.rtab)
          .filter(Boolean);
        if (!domKeys.length) return;
        const prev = Array.isArray(state.config.recentConvos) ? state.config.recentConvos : [];
        const domSet = new Set(domKeys);
        const hiddenKeys = prev.filter((k) => !domSet.has(k));
        const next = [...domKeys, ...hiddenKeys];
        const changed = next.length !== prev.length || next.some((k, i) => k !== prev[i]);
        if (changed) {
          state.config.recentConvos = next;
          scheduleSaveRecentConfig();
        }
      };

      const finishTabDrag = (commit) => {
        if (!tabDrag) return;
        const { tab, pointerId, dragging, moved } = tabDrag;
        tabDrag = null;
        if (dragging) {
          tab.classList.remove("dragging");
          tab.style.transform = "";
          rList.classList.remove("dragging-tabs");
          try {
            if (rList.hasPointerCapture(pointerId)) rList.releasePointerCapture(pointerId);
          } catch (_) {}
          suppressTabClickUntil = Date.now() + 250;
          if (commit && moved) commitRecentTabOrder();
        }
      };

      rList.addEventListener("pointerdown", (e) => {
        if (e.button !== 0) return;
        if (e.target.closest("[data-rtab-close]")) return;
        const tab = e.target.closest(".recent-tab[data-rtab]");
        if (!tab || rList.children.length < 2) return;
        const px = uiPoint(e.clientX, 0).x;
        tabDrag = {
          tab,
          key: tab.dataset.rtab,
          pointerId: e.pointerId,
          startX: px,
          anchorX: px,
          dx: 0,
          dragging: false,
          moved: false,
        };
      });

      rList.addEventListener("pointermove", (e) => {
        if (!tabDrag || e.pointerId !== tabDrag.pointerId) return;
        const px = uiPoint(e.clientX, 0).x;
        if (!tabDrag.dragging) {
          if (Math.abs(px - tabDrag.startX) < 5) return;
          tabDrag.dragging = true;
          tabDrag.tab.classList.add("dragging");
          rList.classList.add("dragging-tabs");
          try {
            rList.setPointerCapture(e.pointerId);
          } catch (_) {}
        }

        const tab = tabDrag.tab;
        const listRect = uiRect(rList);
        const curRect = uiRect(tab);
        const baseLeft = curRect.left - tabDrag.dx;
        const baseRight = curRect.right - tabDrag.dx;
        let dx = px - tabDrag.anchorX;
        const minDx = listRect.left - baseLeft;
        const maxDx = listRect.right - baseRight;
        dx = Math.max(minDx, Math.min(maxDx, dx));
        tabDrag.dx = dx;
        tab.style.transform = `translate3d(${dx}px, 0, 0)`;

        const midX = baseLeft + dx + curRect.width / 2;
        const prev = tab.previousElementSibling;
        if (prev && prev.matches(".recent-tab[data-rtab]")) {
          const prevRect = uiRect(prev);
          if (midX < prevRect.left + prevRect.width / 2) {
            const beforeLeft = uiRect(tab).left;
            const prevBeforeLeft = prevRect.left;
            rList.insertBefore(tab, prev);
            const afterLeft = uiRect(tab).left;
            const shift = afterLeft - beforeLeft;
            tabDrag.anchorX += shift;
            tabDrag.dx = px - tabDrag.anchorX;
            tab.style.transform = `translate3d(${tabDrag.dx}px, 0, 0)`;
            const prevShift = prevBeforeLeft - uiRect(prev).left;
            if (prevShift && typeof prev.animate === "function") {
              prev.animate(
                [{ transform: `translate3d(${prevShift}px, 0, 0)` }, { transform: "translate3d(0, 0, 0)" }],
                { duration: 140, easing: "cubic-bezier(0.2, 0, 0, 1)" }
              );
            }
            tabDrag.moved = true;
            return;
          }
        }
        const next = tab.nextElementSibling;
        if (next && next.matches(".recent-tab[data-rtab]")) {
          const nextRect = uiRect(next);
          if (midX > nextRect.left + nextRect.width / 2) {
            const beforeLeft = uiRect(tab).left;
            const nextBeforeLeft = nextRect.left;
            rList.insertBefore(next, tab);
            const afterLeft = uiRect(tab).left;
            const shift = afterLeft - beforeLeft;
            tabDrag.anchorX += shift;
            tabDrag.dx = px - tabDrag.anchorX;
            tab.style.transform = `translate3d(${tabDrag.dx}px, 0, 0)`;
            const nextShift = nextBeforeLeft - uiRect(next).left;
            if (nextShift && typeof next.animate === "function") {
              next.animate(
                [{ transform: `translate3d(${nextShift}px, 0, 0)` }, { transform: "translate3d(0, 0, 0)" }],
                { duration: 140, easing: "cubic-bezier(0.2, 0, 0, 1)" }
              );
            }
            tabDrag.moved = true;
          }
        }
      });

      rList.addEventListener("pointerup", (e) => {
        if (tabDrag && e.pointerId === tabDrag.pointerId) finishTabDrag(true);
      });
      rList.addEventListener("pointercancel", (e) => {
        if (tabDrag && e.pointerId === tabDrag.pointerId) finishTabDrag(false);
      });
      rList.addEventListener("lostpointercapture", () => finishTabDrag(true));

      rList.addEventListener("keydown", (e) => {
        const closeBtn = e.target.closest("[data-rtab-close]");
        if (closeBtn && (e.key === "Enter" || e.key === " ")) {
          e.preventDefault();
          e.stopPropagation();
          closeRecentTab(closeBtn.dataset.rtabClose);
          return;
        }
        const tab = e.target.closest(".recent-tab[data-rtab]");
        if (!tab) return;
        if (e.altKey && (e.key === "ArrowLeft" || e.key === "ArrowRight")) {
          e.preventDefault();
          if (e.key === "ArrowLeft" && tab.previousElementSibling) {
            rList.insertBefore(tab, tab.previousElementSibling);
            tab.focus();
            commitRecentTabOrder();
          } else if (e.key === "ArrowRight" && tab.nextElementSibling) {
            rList.insertBefore(tab.nextElementSibling, tab);
            tab.focus();
            commitRecentTabOrder();
          }
          return;
        }
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          selectConversation(tab.dataset.rtab);
        } else if (e.key === "ArrowLeft" || e.key === "ArrowRight" || e.key === "Home" || e.key === "End") {
          const tabs = Array.from(rList.querySelectorAll(".recent-tab[data-rtab]"));
          if (!tabs.length) return;
          e.preventDefault();
          const idx = tabs.indexOf(tab);
          let nextIdx = idx;
          if (e.key === "ArrowLeft") nextIdx = (idx - 1 + tabs.length) % tabs.length;
          else if (e.key === "ArrowRight") nextIdx = (idx + 1) % tabs.length;
          else if (e.key === "Home") nextIdx = 0;
          else if (e.key === "End") nextIdx = tabs.length - 1;
          tabs[nextIdx]?.focus();
        }
      });

      rList.onclick = (e) => {
        if (Date.now() < suppressTabClickUntil) {
          e.preventDefault();
          e.stopPropagation();
          return;
        }
        const closeBtn = e.target.closest("[data-rtab-close]");
        if (closeBtn) {
          e.stopPropagation();
          closeRecentTab(closeBtn.dataset.rtabClose);
          return;
        }
        const tab = e.target.closest("[data-rtab]");
        if (tab) selectConversation(tab.dataset.rtab);
      };
      rList.addEventListener("auxclick", (e) => {
        if (e.button === 1) {
          const tab = e.target.closest("[data-rtab]");
          if (tab) {
            e.preventDefault();
            closeRecentTab(tab.dataset.rtab);
          }
        }
      });
      rList.addEventListener("wheel", (e) => {
        if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) {
          rList.scrollLeft += e.deltaY;
          e.preventDefault();
        }
      }, { passive: false });
    }
    if ($("clearRecentTabsBtn")) {
      $("clearRecentTabsBtn").onclick = () => {
        state.config.recentConvos = [];
        api()?.SaveConfig?.(state.config).catch(() => {});
        renderRecentTabs();
      };
    }

    $("searchInput").oninput = (e) => {
      state.search = e.target.value;
      renderSidebar();
    };

    let timelineExpandLock = false;
    $("timeline").addEventListener("scroll", () => {
      const el = $("timeline");
      const near = isNearBottom();
      state.pinBottom = near;
      if (near) {
        state.pendingNewInView = 0;
        $("jumpBottomBtn").classList.add("hidden");
      } else if (el.scrollHeight - el.scrollTop - el.clientHeight > 220) {
        $("jumpLabel").textContent =
          state.pendingNewInView > 0
            ? `${state.pendingNewInView} new message${state.pendingNewInView > 1 ? "s" : ""}`
            : "Jump to latest";
        $("jumpBottomBtn").classList.remove("hidden");
      }
      if (!programmaticScroll && !state.pinBottom && !timelineExpandLock && el.scrollHeight > el.clientHeight + 200 && el.scrollTop > 0 && el.scrollTop < 120 && el.querySelector("#inlineShowEarlierBtn")) {
        timelineExpandLock = true;
        requestAnimationFrame(() => {
          expandTimelineWindow();
          timelineExpandLock = false;
        });
      }
    }, { passive: true });

    $("jumpBottomBtn").onclick = () => scrollToBottom(true);

    $("timeline").onclick = async (e) => {
      if (e.target.closest("#inlineShowEarlierBtn")) {
        expandTimelineWindow();
        return;
      }
      if (e.target.closest("#inlineLoadOlderBtn")) {
        const btn = e.target.closest("#inlineLoadOlderBtn");
        const tl = $("timeline");
        const prevHeight = tl.scrollHeight;
        const prevTop = tl.scrollTop;
        btn.disabled = true;
        btn.textContent = "Loading…";
        try {
          const data = await api().LoadOlderMonth();
          hydrate(data, false);
          requestAnimationFrame(() => {
            const delta = tl.scrollHeight - prevHeight;
            if (delta > 0) tl.scrollTop = prevTop + delta;
          });
        } catch (err) {
          showToast(String(err).replace(/^Error:\s*/i, ""), "error");
        }
        return;
      }
      const reactOpen = e.target.closest("[data-react-open]");
      if (reactOpen) {
        e.stopPropagation();
        openReactPicker(reactOpen.dataset.reactOpen, reactOpen);
        return;
      }

      const reactChip = e.target.closest("[data-react-key]");
      if (reactChip) {
        hideReactionPopover();
        sendReaction(reactChip.dataset.reactKey, reactChip.dataset.reactEmoji || "");
        return;
      }

      const lpCard = e.target.closest("[data-link-preview-url]");
      if (lpCard) {
        const url = lpCard.dataset.linkPreviewUrl;
        if (url) api()?.OpenExternalURL?.(url);
        return;
      }

      const jumpReply = e.target.closest("[data-jump-msg]");
      if (jumpReply) {
        jumpToMessage(jumpReply.dataset.jumpMsg, "");
        return;
      }

      const replyBtn = e.target.closest("[data-reply-key]");
      if (replyBtn) {
        const key = replyBtn.dataset.replyKey;
        const target = state.messages.find((m) => `${m.table}:${m.logId}` === key);
        if (target) setReplyTarget(target);
        return;
      }

      const starBtn = e.target.closest("[data-star-id]");
      if (starBtn) {
        const tbl = starBtn.dataset.starTbl;
        const id = Number(starBtn.dataset.starId);
        const keys = await api().ToggleStar(tbl, id);
        state.config.starredKeys = keys;
        const keyStr = `${tbl}:${id}`;
        const set = new Set(keys);
        for (const m of state.messages) {
          if (`${m.table}:${m.logId}` === keyStr) {
            m.isStarred = set.has(keyStr);
          }
        }
        renderSidebar();
        renderTimeline(false);
        return;
      }

      const copyFileBtn = e.target.closest("[data-copy-file]");
      if (copyFileBtn) {
        const fp = copyFileBtn.dataset.copyFile || "";
        const fb = copyFileBtn.dataset.copyFallback || "";
        api()?.CopyFileToClipboard(fp).then(() => {
          copyFileBtn.innerHTML = ICONS.check;
          showToast("File copied to clipboard", "success", 1500);
          setTimeout(() => (copyFileBtn.innerHTML = ICONS.copy), 1100);
        }).catch(() => {
          if (fb) navigator.clipboard?.writeText(fb).catch(() => {});
          showToast("File not found on disk — copied filename", "error", 2400);
        });
        return;
      }

      const copyBtn = e.target.closest("[data-copy]");
      if (copyBtn) {
        navigator.clipboard?.writeText(copyBtn.dataset.copy || "").catch(() => {});
        copyBtn.innerHTML = ICONS.check;
        setTimeout(() => (copyBtn.innerHTML = ICONS.copy), 1100);
        return;
      }

      const moreBtn = e.target.closest("[data-more-key]");
      if (moreBtn) {
        e.stopPropagation();
        const msgEl = moreBtn.closest(".msg-group[data-msg-key]");
        if (msgEl) {
          const rect = moreBtn.getBoundingClientRect();
          openMessageContextMenu(msgEl, rect.left, rect.bottom + 4, Boolean(e.shiftKey), moreBtn);
        }
        return;
      }

      const ackBtn = e.target.closest("[data-ack-key]");
      if (ackBtn) {
        ackBtn.disabled = true;
        acknowledgeMessageByKey(ackBtn.dataset.ackKey);
        return;
      }

      const fetchBtn = e.target.closest("[data-fetch-file]");
      if (fetchBtn) {
        const mid = fetchBtn.dataset.fetchFile;
        if (mid && typeof api()?.RequestFileFetch === "function") {
          fetchBtn.disabled = true;
          fetchBtn.textContent = "Requesting…";
          api().RequestFileFetch(mid).then((st) => {
            if (st === "requested") {
              fetchBtn.textContent = "Downloading…";
            } else if (st === "sender-offline") {
              fetchBtn.disabled = false;
              fetchBtn.textContent = "Download";
              showToast("Sender is offline — will download when they come online", "", 3000);
            } else {
              fetchBtn.disabled = false;
              fetchBtn.textContent = "Download";
            }
          }).catch((err) => {
            fetchBtn.disabled = false;
            fetchBtn.textContent = "Download";
            showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3000);
          });
        }
        return;
      }

      const retryBtn = e.target.closest("[data-retry-file]");
      if (retryBtn) {
        const fp = retryBtn.dataset.retryFile;
        const cur = getActiveConversationObj();
        if (fp && cur) {
          retryBtn.disabled = true;
          retryBtn.textContent = "Retrying…";
          api()?.SendMessage({
            targetName: cur.title,
            targetKey: cur.chatKey || (cur.isRoom ? String(cur.key || "").replace(/^room:/, "") : ""),
            targetType: cur.isRoom ? "room" : "dm",
            mode: "file",
            filePath: fp,
          }).then((res) => {
            if (res && res.ok) showToast(res.detail || "File sent", "success", 2200);
            else showToast((res && res.detail) || "Retry failed", "error", 3500);
          }).catch((err) => {
            showToast(String(err), "error", 3500);
          }).finally(() => {
            retryBtn.disabled = false;
            retryBtn.textContent = "Retry";
          });
        }
        return;
      }

      const speedBtn = e.target.closest("[data-audio-speed]");
      if (speedBtn) {
        const rates = [1, 1.5, 2];
        const curRate = parseFloat(speedBtn.dataset.audioSpeed) || 1;
        const nextRate = rates[(rates.indexOf(curRate) + 1) % rates.length];
        speedBtn.dataset.audioSpeed = String(nextRate);
        speedBtn.textContent = `${nextRate}×`;
        const audio = speedBtn.closest(".chat-audio-card")?.querySelector("audio.chat-audio");
        if (audio) audio.playbackRate = nextRate;
        return;
      }

      const openFileBtn = e.target.closest("[data-open-file]");
      if (openFileBtn) {
        api()?.OpenFile(openFileBtn.dataset.openFile).catch((err) => showToast(String(err), "error", 3500));
        return;
      }

      const revealBtn = e.target.closest("[data-reveal-file]");
      if (revealBtn) {
        api()?.OpenFileLocation(revealBtn.dataset.revealFile).catch((err) => showToast(String(err), "error", 3500));
        return;
      }

      const lightboxEl = e.target.closest("[data-lightbox-path]");
      if (lightboxEl) {
        openLightbox(lightboxEl.dataset.lightboxPath, lightboxEl.dataset.lightboxName);
        return;
      }

      const copyCodeBtn = e.target.closest("[data-copy-code]");
      if (copyCodeBtn) {
        const codeText = copyCodeBtn.closest(".md-code-block")?.querySelector("code")?.textContent || "";
        navigator.clipboard?.writeText(codeText);
        const prev = copyCodeBtn.textContent;
        copyCodeBtn.textContent = "Copied";
        setTimeout(() => (copyCodeBtn.textContent = prev), 1200);
        return;
      }

      const msgExpand = e.target.closest("[data-msg-expand]");
      if (msgExpand) {
        const key = msgExpand.dataset.msgExpand;
        const m = state.messages.find((x) => `${x.table}:${x.logId}` === key);
        if (m) {
          openMdPreviewModal("", `${m.from || "Message"} · ${formatClock(m.time)}`, cleanBody(m));
        }
        return;
      }

      const mdExpand = e.target.closest("[data-md-expand]");
      if (mdExpand) {
        const p = mdExpand.dataset.mdExpand;
        const name = mdExpand.dataset.mdName || "Markdown";
        let raw = state.mdCache.get(p);
        if (raw === undefined) {
          try {
            raw = await api().GetTextFileContent(p);
            mdFileCacheSet(p, raw);
          } catch (err) {
            showToast(String(err).replace(/^Error:\s*/i, ""), "error");
            return;
          }
        }
        openMdPreviewModal(p, name, raw || "");
        return;
      }

      const link = e.target.closest("a[data-ext-url]");
      if (link) {
        e.preventDefault();
        api()?.OpenExternalURL(link.dataset.extUrl);
      }
    };

    const timelineEl = $("timeline");
    let imgPinRaf = 0;
    timelineEl.addEventListener("load", (e) => {
      if (e.target && e.target.classList?.contains("img-preview") && state.pinBottom) {
        if (!imgPinRaf) {
          imgPinRaf = requestAnimationFrame(() => {
            imgPinRaf = 0;
            if (state.pinBottom) scrollToBottom(false);
          });
        }
      }
    }, true);
    timelineEl.addEventListener("error", (e) => {
      const img = e.target;
      if (img && img.classList?.contains("img-preview")) {
        const p = img.dataset.imgPath;
        if (p) missingImagePaths.add(p);
        img.closest(".img-preview-wrap")?.remove();
      }
    }, true);
    if ($("inspectorBody")) {
      $("inspectorBody").addEventListener("error", (e) => {
        const img = e.target;
        if (img && img.classList?.contains("insp-media-thumb")) {
          const p = img.dataset.imgPath;
          if (p) missingImagePaths.add(p);
          img.closest(".insp-media-tile")?.remove();
        }
      }, true);
    }
    const mountHoveredMsgActions = (group) => {
      if (group === hoveredMsgGroup) return;
      clearHoveredMsgActions();
      if (!group || group.querySelector(".bubble.is-deleted")) return;
      const freshKey = group.dataset.msgKey;
      const m = getMessageByKey(freshKey);
      const row = group.querySelector(".bubble-row");
      if (!m || !row || isDeletedMessage(m)) return;
      row.insertAdjacentHTML("beforeend", buildMsgActionsHTML(m, freshKey, group.classList.contains("tight")));
      const actionsEl = row.querySelector(".msg-actions");
      if (actionsEl) {
        const tlRect = timelineEl.getBoundingClientRect();
        const rowRect = row.getBoundingClientRect();
        const actW = actionsEl.offsetWidth;
        const isThread = document.documentElement.getAttribute("data-style") === "thread";
        const isOutgoingRight = group.classList.contains("outgoing") && !isThread;
        const fitsBeside = isOutgoingRight
          ? (rowRect.left - actW - 14 >= tlRect.left)
          : (rowRect.right + actW + 14 <= tlRect.right);
        if (!fitsBeside) {
          actionsEl.classList.add("corner-float");
        }
      }
      hoveredMsgGroup = group;
    };
    timelineEl.addEventListener("mouseover", (e) => {
      const group = e.target.closest(".msg-group[data-msg-key]");
      if (group) mountHoveredMsgActions(group);
      const chip = e.target.closest(".reaction-chip");
      if (chip) {
        if (chip !== activeReactionChip) showReactionPopover(chip);
      } else if (activeReactionChip) {
        hideReactionPopover();
      }
    });
    timelineEl.addEventListener("mouseleave", () => {
      clearHoveredMsgActions();
      hideReactionPopover();
    });
    timelineEl.addEventListener("focusin", (e) => {
      const group = e.target.closest(".msg-group[data-msg-key]");
      if (group) mountHoveredMsgActions(group);
      const chip = e.target.closest(".reaction-chip");
      if (chip) showReactionPopover(chip);
    });
    timelineEl.addEventListener("focusout", (e) => {
      if (e.target.closest(".reaction-chip")) hideReactionPopover();
    });
    timelineEl.addEventListener("scroll", hideReactionPopover, { passive: true });
    timelineEl.addEventListener("keydown", (e) => {
      if (e.key !== "Enter" && e.key !== " ") return;
      const jumpReply = e.target.closest(".reply-quote[data-jump-msg]");
      if (jumpReply) {
        e.preventDefault();
        jumpToMessage(jumpReply.dataset.jumpMsg, "");
      }
    });

    // Markdown modal wiring
    const closeMdModal = () => $("mdPreviewBackdrop").classList.add("hidden");
    $("closeMdPreviewBtn").onclick = closeMdModal;
    $("mdDoneBtn").onclick = closeMdModal;
    $("mdPreviewBackdrop").onclick = (e) => {
      if (e.target === $("mdPreviewBackdrop")) closeMdModal();
    };
    $("mdCopyRawBtn").onclick = () => {
      navigator.clipboard?.writeText(state.mdModalRaw || "");
      showToast("Raw Markdown copied", "success", 1600);
    };
    $("mdOpenFileBtn").onclick = () => {
      if (state.mdModalPath) api()?.OpenFile(state.mdModalPath);
    };

    // In-conversation search (Ctrl+F)
    const openChatSearch = () => {
      if (!state.activeConvo) return;
      $("chatSearchBar").classList.remove("hidden");
      $("chatSearchInput").focus();
      $("chatSearchInput").select();
    };

    const closeChatSearch = () => {
      state.chatSearch = "";
      state.chatSearchMatches = [];
      state.chatSearchIdx = 0;
      $("chatSearchInput").value = "";
      $("chatSearchCount").textContent = "";
      $("chatSearchBar").classList.add("hidden");
      document.querySelectorAll(".msg-group.search-hit").forEach((el) => el.classList.remove("search-hit"));
    };

    $("chatSearchInput").oninput = (e) => {
      state.chatSearch = e.target.value;
      runChatSearch(true, true);
    };
    $("chatSearchInput").onkeydown = (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        if (!state.chatSearchMatches.length) return;
        state.chatSearchIdx = e.shiftKey
          ? (state.chatSearchIdx - 1 + state.chatSearchMatches.length) % state.chatSearchMatches.length
          : (state.chatSearchIdx + 1) % state.chatSearchMatches.length;
        runChatSearch(true);
      } else if (e.key === "Escape") {
        closeChatSearch();
      }
    };
    $("chatSearchPrevBtn").onclick = () => {
      if (!state.chatSearchMatches.length) return;
      state.chatSearchIdx = (state.chatSearchIdx - 1 + state.chatSearchMatches.length) % state.chatSearchMatches.length;
      runChatSearch(true);
    };
    $("chatSearchNextBtn").onclick = () => {
      if (!state.chatSearchMatches.length) return;
      state.chatSearchIdx = (state.chatSearchIdx + 1) % state.chatSearchMatches.length;
      runChatSearch(true);
    };
    $("chatSearchCloseBtn").onclick = closeChatSearch;

    // Composer wiring
    const handleSendAction = async () => {
      if (state.sending) return;
      const text = $("composerInput").value.trim();
      if (state.editTarget) {
        if (!text) return;
        const m = state.editTarget;
        const cur = getActiveConversationObj();
        const chatKey = m.chatKey || (cur && cur.chatKey) || "";
        state.sending = true;
        $("sendBtn").disabled = true;
        try {
          await api().EditMessage({
            chatKey,
            messageId: m.messageId,
            newBody: text,
            table: m.table || "",
            isRoom: Boolean(m.isChatroom),
          });
          setEditTarget(null);
          showToast("Message edited", "success", 1400);
        } catch (err) {
          showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3200);
        } finally {
          state.sending = false;
          $("sendBtn").disabled = false;
        }
        return;
      }
      if (state.pendingAttaches.length > 0) {
        const queue = [...state.pendingAttaches];
        const total = queue.length;
        let captionSent = false;
        let replyAllowed = Boolean(state.replyTo);
        state.sending = true;
        $("sendBtn").disabled = true;
        try {
          for (let i = 0; i < queue.length; i++) {
            const att = queue[i];
            if (att.savePromise) {
              try { await att.savePromise; } catch (_) {}
            }
            if (!att.path) continue;
            att.uploading = true;
            renderAttachQueue();
            if (total > 1) {
              showToast(`Sending ${i + 1}/${total}: ${att.name}…`, "", 2000);
            }
            const caption = i === queue.length - 1 ? text : "";
            const ok = await executeSend("file", caption, att.path, "", {
              keepLock: true,
              allowReply: replyAllowed,
            });
            att.uploading = false;
            if (ok) {
              replyAllowed = false;
              if (caption) captionSent = true;
              revokeAttachmentThumb(att);
              state.pendingAttaches = state.pendingAttaches.filter((x) => x !== att && x.path !== att.path);
              renderAttachQueue();
            } else {
              renderAttachQueue();
            }
          }
          if (captionSent) {
            $("composerInput").value = "";
            $("composerInput").style.height = "auto";
            state.drafts.delete(state.activeConvo);
            persistDrafts();
            sendTypingState(false);
          } else if (text) {
            await executeSend("chat", text, "", "", {
              keepLock: true,
              allowReply: replyAllowed,
            });
          }
          setNeedAck(false);
        } finally {
          state.sending = false;
          $("sendBtn").disabled = false;
        }
        return;
      }
      await executeSend("chat");
    };

    $("sendBtn").onclick = handleSendAction;
    $("cancelReplyBtn").onclick = () => {
      if (state.editTarget) setEditTarget(null);
      else setReplyTarget(null);
    };
    $("clearAttachBtn").onclick = () => clearPendingAttachments();
    $("attachQueue").onclick = async (e) => {
      const edit = e.target.closest("[data-att-edit]");
      if (edit) {
        e.preventDefault();
        const idx = Number(edit.dataset.attEdit);
        if (!isNaN(idx)) await editAttachment(idx);
        return;
      }
      const rm = e.target.closest("[data-att-rm]");
      if (!rm) return;
      const idx = Number(rm.dataset.attRm);
      if (!isNaN(idx)) {
        revokeAttachmentThumb(state.pendingAttaches[idx]);
        state.pendingAttaches.splice(idx, 1);
        renderAttachQueue();
      }
    };
    $("sendAsMdBtn").onclick = async () => {
      if (state.sending || state.pendingAttaches.length !== 1) return;
      const att = state.pendingAttaches[0];
      state.sending = true;
      $("sendBtn").disabled = true;
      try {
        if (att.savePromise) {
          try { await att.savePromise; } catch (_) {}
        }
        if (!att.path) {
          showToast("Attachment is still preparing or failed to save", "error", 2500);
          return;
        }
        const ok = await executeSend("file", "__SEND_MD_CONTENT__", att.path, "", { keepLock: true });
        if (ok) clearPendingAttachments();
      } finally {
        state.sending = false;
        $("sendBtn").disabled = false;
      }
    };

    $("attachBtn").onclick = async () => {
      try {
        const paths = await api().PickFilesToSend();
        if (!paths || !paths.length) return;
        for (const path of paths) {
          const name = path.split(/[\\/]/).pop() || path;
          let thumbUrl = "";
          if (isImagePath(path)) {
            try { thumbUrl = setImageCache(path, await api().GetImageDataURL(path)); } catch (_) {}
          }
          addPendingAttachment({ path, name, thumbUrl, sub: "File" });
        }
      } catch (err) {
        showToast(String(err).replace(/^Error:\s*/i, ""), "error");
      }
    };

    // Clipboard paste support for multiple images & files (Ctrl+V).
    // Queue immediately with a lightweight blob: preview URL so pasting feels instant,
    // then persist to disk asynchronously without putting multi-MB base64 into the DOM.
    const handleClipboardFile = (file) => {
      if (!file) return;
      const fname = file.name || `clipboard_${Date.now()}.${(file.type.split("/")[1] || "png").replace("jpeg", "jpg")}`;
      const isImg = Boolean(file.type && file.type.startsWith("image/"));
      const kb = Math.max(1, Math.round((file.size || 0) / 1024));
      const thumbUrl = isImg ? URL.createObjectURL(file) : "";
      const att = {
        _tempId: `tmp_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`,
        path: "",
        name: fname,
        thumbUrl,
        _revokeThumb: Boolean(thumbUrl),
        sub: `${kb} KB · Saving…`,
        savePromise: null,
      };
      addPendingAttachment(att);
      att.savePromise = (async () => {
        try {
          const b64 = await blobToBase64(file);
          const savedPath = await api().SavePastedFile(fname, b64);
          att.path = savedPath;
          att.sub = `${kb} KB`;
          att.savePromise = null;
          renderAttachQueue();
        } catch (err) {
          att.savePromise = null;
          revokeAttachmentThumb(att);
          state.pendingAttaches = state.pendingAttaches.filter((x) => x !== att);
          renderAttachQueue();
          showToast("Paste failed: " + String(err).replace(/^Error:\s*/i, ""), "error");
        }
      })();
    };

    // Clipboard paste anywhere while a chat is open (Ctrl+V images & files)
    window.addEventListener("paste", (e) => {
      if (!state.auth.authenticated || !state.activeConvo) return;
      const items = e.clipboardData?.items;
      if (!items) return;
      const files = [];
      for (const item of items) {
        if (item.kind === "file") {
          const f = item.getAsFile();
          if (f) files.push(f);
        }
      }
      if (files.length) {
        e.preventDefault();
        for (const f of files) handleClipboardFile(f);
      }
    });

    // Drag & drop multiple files/images anywhere on the chat pane (body + composer)
    const chatPane = document.querySelector(".chat-pane");
    const dropOverlay = $("chatDropOverlay");
    const composerBox = $("composerBox");
    let dragDepth = 0;
    const hasDraggedFiles = (e) => {
      const dt = e.dataTransfer;
      return dt && (dt.files?.length > 0 || Array.from(dt.types || []).includes("Files"));
    };
    const clearDropUI = () => {
      dragDepth = 0;
      dropOverlay?.classList.add("hidden");
      composerBox?.classList.remove("drag-over");
    };
    if (chatPane) {
      chatPane.addEventListener("dragenter", (e) => {
        if (!state.activeConvo || !hasDraggedFiles(e)) return;
        e.preventDefault();
        dragDepth++;
        dropOverlay?.classList.remove("hidden");
        composerBox?.classList.add("drag-over");
      });
      chatPane.addEventListener("dragover", (e) => {
        if (!state.activeConvo || !hasDraggedFiles(e)) return;
        e.preventDefault();
        if (e.dataTransfer) e.dataTransfer.dropEffect = "copy";
      });
      chatPane.addEventListener("dragleave", (e) => {
        if (dragDepth <= 0) return;
        dragDepth--;
        if (dragDepth === 0) clearDropUI();
      });
      chatPane.addEventListener("drop", (e) => {
        if (!hasDraggedFiles(e)) return;
        e.preventDefault();
        clearDropUI();
        if (!state.activeConvo) {
          showToast("Select a conversation before dropping files.", "error");
          return;
        }
        const files = Array.from(e.dataTransfer?.files || []);
        for (const f of files) handleClipboardFile(f);
      });
    }

    let draftSaveTimer = 0;
    const scheduleDraftSave = () => {
      if (!state.activeConvo || state.editTarget) return;
      clearTimeout(draftSaveTimer);
      draftSaveTimer = setTimeout(() => {
        if (state.activeConvo && !state.editTarget) saveDraftForConvo(state.activeConvo);
      }, 250);
    };

    const applyComposerFormat = (kind) => {
      const el = $("composerInput");
      if (!el) return;
      const start = el.selectionStart ?? el.value.length;
      const end = el.selectionEnd ?? el.value.length;
      const val = el.value;
      const sel = val.slice(start, end);
      let nextVal = val;
      let nextStart = start;
      let nextEnd = end;
      const wrap = (before, after = before) => {
        nextVal = val.slice(0, start) + before + sel + after + val.slice(end);
        if (sel) {
          nextStart = start + before.length;
          nextEnd = nextStart + sel.length;
        } else {
          nextStart = start + before.length;
          nextEnd = nextStart;
        }
      };
      if (kind === "bold") wrap("**");
      else if (kind === "italic") wrap("*");
      else if (kind === "code") wrap("`");
      else if (kind === "strike") wrap("~~");
      else if (kind === "codeblock") {
        const prefix = start > 0 && val[start - 1] !== "\n" ? "\n```\n" : "```\n";
        const suffix = end < val.length && val[end] !== "\n" ? "\n```\n" : "\n```";
        wrap(prefix, suffix);
      } else if (kind === "quote") {
        const quoted = (sel || "").split("\n").map((ln) => `> ${ln}`).join("\n");
        nextVal = val.slice(0, start) + quoted + val.slice(end);
        nextStart = start + (sel ? 0 : 2);
        nextEnd = start + quoted.length;
      } else {
        return;
      }
      el.value = nextVal;
      el.focus();
      el.setSelectionRange(nextStart, nextEnd);
      resizeComposerInput(el);
      scheduleDraftSave();
    };

    if ($("formatToggleBtn") && $("formatBar")) {
      $("formatToggleBtn").onclick = () => {
        const bar = $("formatBar");
        const isOpen = bar.classList.toggle("hidden") === false;
        $("formatToggleBtn").classList.toggle("active", isOpen);
        $("formatToggleBtn").setAttribute("aria-pressed", isOpen ? "true" : "false");
        $("composerInput")?.focus();
      };
      $("formatBar").onclick = (e) => {
        const btn = e.target.closest("[data-fmt]");
        if (btn) applyComposerFormat(btn.dataset.fmt);
      };
    }

    window.addEventListener("beforeunload", () => {
      if (state.activeConvo && !state.editTarget) saveDraftForConvo(state.activeConvo);
    });

    $("composerInput").addEventListener("input", () => {
      const el = $("composerInput");
      resizeComposerInput(el);
      updateMentionFromComposer();
      scheduleDraftSave();
      if (el.value.trim()) {
        sendTypingState(true);
        clearTimeout(state.typingSentTimer);
        state.typingSentTimer = setTimeout(() => sendTypingState(false), 3000);
      } else {
        clearTimeout(state.typingSentTimer);
        sendTypingState(false);
      }
    });
    $("composerInput").addEventListener("blur", () => {
      clearTimeout(state.typingSentTimer);
      sendTypingState(false);
    });

    $("composerInput").addEventListener("keydown", (e) => {
      if ((e.ctrlKey || e.metaKey) && !e.altKey) {
        const k = e.key.toLowerCase();
        if (!e.shiftKey && k === "b") { e.preventDefault(); applyComposerFormat("bold"); return; }
        if (!e.shiftKey && k === "i") { e.preventDefault(); applyComposerFormat("italic"); return; }
        if (!e.shiftKey && k === "e") { e.preventDefault(); applyComposerFormat("code"); return; }
        if (e.shiftKey && k === "x") { e.preventDefault(); applyComposerFormat("strike"); return; }
        if (e.shiftKey && k === "c") { e.preventDefault(); applyComposerFormat("codeblock"); return; }
      }
      if (mentionState.open && mentionState.items.length) {
        if (e.key === "ArrowDown") {
          e.preventDefault();
          mentionState.activeIdx = (mentionState.activeIdx + 1) % mentionState.items.length;
          renderMentionPopover();
          return;
        }
        if (e.key === "ArrowUp") {
          e.preventDefault();
          mentionState.activeIdx = (mentionState.activeIdx - 1 + mentionState.items.length) % mentionState.items.length;
          renderMentionPopover();
          return;
        }
        if (e.key === "Enter" || e.key === "Tab") {
          e.preventDefault();
          applyMentionSelection(mentionState.activeIdx);
          return;
        }
        if (e.key === "Escape") {
          e.preventDefault();
          closeMentionPopover();
          return;
        }
      }
      const enterSends = state.config.enterToSend !== false;
      if (e.key === "ArrowUp" && !$("composerInput").value && !state.editTarget && state.activeConvo) {
        const lastMine = [...state.messages].reverse().find((m) =>
          messageConvoKey(m) === state.activeConvo &&
          m.isOutgoing && m.messageId && !isDeletedMessage(m) && !m.isFile && !m.filePath && !m.isBuzz && !m.isVoiceCall
        );
        if (lastMine) {
          e.preventDefault();
          setEditTarget(lastMine);
          return;
        }
      }
      if (e.key === "Escape" && state.editTarget) {
        e.preventDefault();
        setEditTarget(null);
        return;
      }
      if (enterSends && e.key === "Enter" && !e.shiftKey) {
        e.preventDefault();
        if (!state.sending) handleSendAction();
      } else if (!enterSends && e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
        e.preventDefault();
        if (!state.sending) handleSendAction();
      }
    });

    $("emojiComposerBtn").onclick = (e) => {
      e.stopPropagation();
      if (!$("emojiPanel").classList.contains("hidden") && state.emojiPanelMode === "compose") {
        closeEmojiPanel();
      } else {
        openEmojiPanel("compose", $("emojiComposerBtn"));
      }
    };

    if ($("gifComposerBtn")) {
      $("gifComposerBtn").onclick = (e) => {
        e.stopPropagation();
        if (!$("gifPanel").classList.contains("hidden")) {
          closeGifPanel();
        } else {
          openGifPanel($("gifComposerBtn"));
        }
      };
    }

    if ($("gifSearchInput")) {
      $("gifSearchInput").addEventListener("input", (e) => {
        const q = String(e.target.value || "").trim();
        if ($("gifClearBtn")) $("gifClearBtn").classList.toggle("hidden", !q);
        if (gifPickerState.debounceTimer) clearTimeout(gifPickerState.debounceTimer);
        // Require >=2 chars for search (or empty to return to cached trending) with 450ms debounce.
        if (q.length === 1) return;
        gifPickerState.debounceTimer = setTimeout(() => {
          fetchGifPage(q, 1, false);
        }, 450);
      });
      $("gifSearchInput").addEventListener("keydown", (e) => {
        if (e.key === "Enter") {
          e.preventDefault();
          const q = String(e.target.value || "").trim();
          if (gifPickerState.debounceTimer) clearTimeout(gifPickerState.debounceTimer);
          fetchGifPage(q, 1, false);
        }
      });
    }

    if ($("gifClearBtn")) {
      $("gifClearBtn").onclick = () => {
        if ($("gifSearchInput")) $("gifSearchInput").value = "";
        $("gifClearBtn").classList.add("hidden");
        if (gifPickerState.debounceTimer) clearTimeout(gifPickerState.debounceTimer);
        fetchGifPage("", 1, false);
        $("gifSearchInput")?.focus();
      };
    }

    if ($("gifLoadMoreBtn")) {
      $("gifLoadMoreBtn").onclick = () => {
        if (gifPickerState.loading || !gifPickerState.hasNext) return;
        fetchGifPage(gifPickerState.query, gifPickerState.page + 1, true);
      };
    }

    if ($("gifGrid")) {
      $("gifGrid").addEventListener("click", (e) => {
        const tile = e.target.closest("[data-gif-idx]");
        if (!tile) return;
        const idx = Number(tile.dataset.gifIdx);
        const item = gifPickerState.items[idx];
        if (item) sendSelectedGif(item);
      });
    }

    // Click-to-pause/resume inline GIF videos in the timeline
    $("timeline").addEventListener("click", (e) => {
      const card = e.target.closest("[data-gif-toggle]");
      if (!card) return;
      const v = card.querySelector("video.gif-embed-video");
      if (!v) return;
      if (v.paused) {
        v.dataset.userPaused = "0";
        v.play().catch(() => {});
      } else {
        v.dataset.userPaused = "1";
        v.pause();
      }
    });

    $("buzzBtn").onclick = () => executeSend("buzz");
    if ($("ackToggleBtn")) {
      $("ackToggleBtn").onclick = () => {
        setNeedAck(!state.needAck);
        $("composerInput")?.focus();
      };
    }

    $("presetBtn").onclick = () => {
      const pop = $("presetPopover");
      $("statusPopover").classList.add("hidden");
      if (!pop.classList.contains("hidden")) {
        pop.classList.add("hidden");
        return;
      }
      const list = state.presets.length
        ? state.presets
        : [
            { text: "On it, checking now.", instantSend: false },
            { text: "Noted, thank you!", instantSend: false },
            { text: "Give me a few minutes.", instantSend: false },
          ];
      pop.innerHTML =
        `<div class="popover-title">Preset Messages</div>` +
        list
          .map(
            (p, idx) =>
              `<button data-preset-idx="${idx}">${esc(p.text)}${p.shortcut ? ` (${esc(p.shortcut)})` : ""}</button>`
          )
          .join("");
      pop.classList.remove("hidden");
    };

    $("presetPopover").onclick = (e) => {
      const btn = e.target.closest("[data-preset-idx]");
      if (!btn) return;
      const list = state.presets.length
        ? state.presets
        : [
            { text: "On it, checking now.", instantSend: false },
            { text: "Noted, thank you!", instantSend: false },
            { text: "Give me a few minutes.", instantSend: false },
          ];
      const item = list[Number(btn.dataset.presetIdx)];
      $("presetPopover").classList.add("hidden");
      if (!item) return;
      if (item.instantSend) {
        executeSend("chat", item.text);
      } else {
        $("composerInput").value = item.text;
        $("composerInput").focus();
      }
    };

    $("statusPopover").onclick = (e) => {
      const btn = e.target.closest("[data-status-val]");
      if (!btn) return;
      $("statusPopover").classList.add("hidden");
      executeSend("status", "", "", btn.dataset.statusVal);
    };

    $("reactPicker").onclick = (e) => {
      const moreBtn = e.target.closest("[data-open-full-emoji]");
      if (moreBtn && state.reactPickerMsgKey) {
        e.stopPropagation();
        const key = state.reactPickerMsgKey;
        openEmojiPanel("react", moreBtn, key);
        return;
      }
      const btn = e.target.closest("[data-pick-emoji]");
      if (!btn || !state.reactPickerMsgKey) return;
      const key = state.reactPickerMsgKey;
      const emoji = btn.dataset.pickEmoji;
      closeReactPicker();
      sendReaction(key, emoji);
    };

    $("emojiPanel").onclick = (e) => e.stopPropagation();
    $("emojiCustomToggleBtn").onclick = (e) => {
      e.stopPropagation();
      state.emojiCustomizing = !state.emojiCustomizing;
      state.emojiCustomSlot = 0;
      renderYourReactionsBar();
    };
    $("emojiCustomResetBtn").onclick = async (e) => {
      e.stopPropagation();
      state.config.quickEmojis = DEFAULT_QUICK_EMOJIS.slice(0, 7);
      state.emojiCustomSlot = 0;
      renderYourReactionsBar();
      api()?.SaveConfig(state.config).catch(() => {});
      showToast("Reactions reset to defaults", "success", 1600);
    };
    $("emojiCustomSlots").onclick = (e) => {
      e.stopPropagation();
      const btn = e.target.closest("[data-react-slot]");
      if (!btn) return;
      const idx = Number(btn.dataset.reactSlot);
      if (state.emojiCustomizing) {
        state.emojiCustomSlot = idx;
        renderYourReactionsBar();
        return;
      }
      const em = getQuickReactEmojis(7)[idx];
      if (!em) return;
      rememberEmoji(em);
      if (state.emojiPanelMode === "react" && state.emojiPanelMsgKey) {
        const key = state.emojiPanelMsgKey;
        closeEmojiPanel();
        sendReaction(key, em);
      } else {
        const inp = $("composerInput");
        const start = inp.selectionStart ?? inp.value.length;
        const end = inp.selectionEnd ?? inp.value.length;
        inp.value = inp.value.slice(0, start) + em + inp.value.slice(end);
        inp.focus();
        inp.setSelectionRange(start + em.length, start + em.length);
        closeEmojiPanel();
      }
    };
    $("emojiSearchInput").oninput = () => renderEmojiPanel();
    $("emojiCats").onclick = (e) => {
      e.stopPropagation();
      const b = e.target.closest("[data-ecat]");
      if (!b) return;
      state.emojiCategory = b.dataset.ecat;
      $("emojiSearchInput").value = "";
      renderEmojiPanel();
    };
    $("emojiCats").addEventListener("wheel", (e) => {
      if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) {
        $("emojiCats").scrollLeft += e.deltaY;
        e.preventDefault();
      }
    }, { passive: false });
    $("emojiGrid").onclick = (e) => {
      e.stopPropagation();
      const b = e.target.closest("[data-emoji-pick]");
      if (!b) return;
      const em = b.dataset.emojiPick;
      if (state.emojiCustomizing) {
        const list = [...getQuickReactEmojis(7)];
        while (list.length < 7) list.push(DEFAULT_QUICK_EMOJIS[list.length] || "👍");
        const slot = Math.max(0, Math.min(list.length - 1, state.emojiCustomSlot));
        list[slot] = em;
        state.config.quickEmojis = list;
        state.emojiCustomSlot = (slot + 1) % list.length;
        renderYourReactionsBar();
        api()?.SaveConfig(state.config).catch(() => {});
        return;
      }
      rememberEmoji(em);
      if (state.emojiPanelMode === "react" && state.emojiPanelMsgKey) {
        const key = state.emojiPanelMsgKey;
        closeEmojiPanel();
        sendReaction(key, em);
      } else {
        const inp = $("composerInput");
        const start = inp.selectionStart ?? inp.value.length;
        const end = inp.selectionEnd ?? inp.value.length;
        inp.value = inp.value.slice(0, start) + em + inp.value.slice(end);
        inp.focus();
        inp.setSelectionRange(start + em.length, start + em.length);
        closeEmojiPanel();
      }
    };

    $("contextMenu").onkeydown = (e) => {
      const menu = $("contextMenu");
      if (menu.classList.contains("hidden")) return;
      const focusables = Array.from(menu.querySelectorAll("button.ctx-item, .ctx-react-strip button"));
      if (!focusables.length) return;
      const curIdx = focusables.indexOf(document.activeElement);
      if (e.key === "ArrowDown") {
        e.preventDefault();
        focusables[(curIdx + 1) % focusables.length].focus();
      } else if (e.key === "ArrowUp") {
        e.preventDefault();
        focusables[(curIdx - 1 + focusables.length) % focusables.length].focus();
      } else if (e.key === "Home") {
        e.preventDefault();
        focusables[0].focus();
      } else if (e.key === "End") {
        e.preventDefault();
        focusables[focusables.length - 1].focus();
      } else if (e.key === "ArrowRight") {
        const parentBtn = document.activeElement?.closest?.("[data-ctx-parent]");
        if (parentBtn) {
          e.preventDefault();
          const wrap = parentBtn.closest(".ctx-submenu-wrap");
          if (wrap && typeof menu._openSubmenuWrap === "function") {
            menu._openSubmenuWrap(wrap);
            const firstSub = wrap.querySelector(".ctx-submenu .ctx-item");
            if (firstSub) firstSub.focus();
          }
        }
      } else if (e.key === "ArrowLeft") {
        const inSub = document.activeElement?.closest?.(".ctx-submenu");
        if (inSub) {
          e.preventDefault();
          const wrap = inSub.closest(".ctx-submenu-wrap");
          if (typeof menu._openSubmenuWrap === "function") menu._openSubmenuWrap(null);
          wrap?.querySelector(".ctx-has-sub")?.focus();
        }
      } else if (e.key === "Escape") {
        e.preventDefault();
        e.stopPropagation();
        closeContextMenu(true);
      }
    };

    $("contextMenu").onclick = (e) => {
      e.stopPropagation();
      const rx = e.target.closest("[data-ctx-react]");
      if (rx) {
        const em = rx.dataset.ctxReact;
        const mKey = rx.dataset.ctxMsg;
        closeContextMenu();
        sendReaction(mKey, em);
        return;
      }
      const subBtn = e.target.closest("[data-ctx-sub]");
      if (subBtn) {
        const [pIdx, sIdx] = String(subBtn.dataset.ctxSub || "").split(":").map(Number);
        const items = $("contextMenu")._ctxItems || [];
        const subItem = items[pIdx]?.submenu?.[sIdx];
        closeContextMenu();
        if (subItem && typeof subItem.action === "function") subItem.action();
        return;
      }
      const parentBtn = e.target.closest("[data-ctx-parent]");
      if (parentBtn) {
        const wrap = parentBtn.closest(".ctx-submenu-wrap");
        if (wrap && typeof $("contextMenu")._openSubmenuWrap === "function") {
          $("contextMenu")._openSubmenuWrap(wrap);
        }
        return;
      }
      const btn = e.target.closest("[data-ctx-idx]");
      if (!btn) return;
      const items = $("contextMenu")._ctxItems || [];
      const item = items[Number(btn.dataset.ctxIdx)];
      closeContextMenu();
      if (item && typeof item.action === "function") item.action();
    };

    // Universal right-click context menus across all surfaces
    document.addEventListener("contextmenu", (e) => {
      if (!$("loginScreen").classList.contains("hidden")) return;

      // 0. Image preview modal (lightbox) & media grid right-click
      if (e.target.closest("#lightboxImg, .lightbox-stage") && state.lightboxPath) {
        e.preventDefault();
        const fp = state.lightboxPath;
        showContextMenu(e.clientX, e.clientY, [
          { label: "Copy Image", action: () => api()?.CopyFileToClipboard(fp).then(() => showToast("Image copied to clipboard", "success", 1500)).catch((err) => showToast(String(err), "error", 2800)) },
          { label: "Open Externally", action: () => api()?.OpenFile(fp).catch((err) => showToast(String(err), "error", 2800)) },
          { label: "Show in Folder", action: () => api()?.OpenFileLocation(fp).catch((err) => showToast(String(err), "error", 2800)) },
        ]);
        return;
      }
      const mediaTile = e.target.closest("[data-insp-img]");
      if (mediaTile) {
        e.preventDefault();
        const fp = mediaTile.dataset.inspImg || "";
        const fname = mediaTile.dataset.inspImgName || "Image";
        if (!fp) return;
        showContextMenu(e.clientX, e.clientY, [
          { label: "Preview Image", action: () => openLightbox(fp, fname) },
          { label: "Copy Image", action: () => api()?.CopyFileToClipboard(fp).then(() => showToast("Image copied to clipboard", "success", 1500)).catch((err) => showToast(String(err), "error", 2800)) },
          { label: "Open Externally", action: () => api()?.OpenFile(fp).catch((err) => showToast(String(err), "error", 2800)) },
          { label: "Show in Folder", action: () => api()?.OpenFileLocation(fp).catch((err) => showToast(String(err), "error", 2800)) },
        ]);
        return;
      }

      // 1. Message bubble right-click
      const msgEl = e.target.closest(".msg-group[data-msg-key]");
      if (msgEl) {
        e.preventDefault();
        openMessageContextMenu(msgEl, e.clientX, e.clientY, Boolean(e.shiftKey), null);
        return;
      }

      // 1b. Shared & Info file/link row right-click
      const inspFileRow = e.target.closest(".inspector-file-row");
      if (inspFileRow) {
        e.preventDefault();
        const fp = inspFileRow.dataset.inspOpen || "";
        const fname = inspFileRow.dataset.inspFileName || "File";
        const msgKey = inspFileRow.dataset.inspMsgKey || "";
        const items = [];
        if (fp) {
          items.push({ label: "Open File", action: () => api()?.OpenFile(fp).catch((err) => showToast(String(err), "error", 3500)) });
          items.push({ label: "Copy File", action: () => api()?.CopyFileToClipboard(fp).then(() => showToast("File copied to clipboard", "success", 1500)).catch((err) => showToast(String(err), "error", 2800)) });
          items.push({ label: "Show in Folder", action: () => api()?.OpenFileLocation(fp).catch((err) => showToast(String(err), "error", 3500)) });
        }
        if (msgKey) {
          if (items.length) items.push({ sep: true });
          items.push({ label: "Jump to Message", action: () => jumpToMessage("", msgKey) });
        }
        items.push({ label: "Copy Filename", action: () => { navigator.clipboard?.writeText(fname); showToast("Filename copied", "success", 1200); } });
        showContextMenu(e.clientX, e.clientY, items);
        return;
      }
      const inspLinkRow = e.target.closest(".insp-link-row[data-insp-url]");
      if (inspLinkRow) {
        e.preventDefault();
        const url = inspLinkRow.dataset.inspUrl;
        const msgKey = inspLinkRow.dataset.inspMsgKey || "";
        const items = [
          { label: "Open Link", action: () => api()?.OpenExternalURL(url) },
          { label: "Copy URL", action: () => { navigator.clipboard?.writeText(url); showToast("URL copied", "success", 1200); } },
          ...(msgKey ? [{ sep: true }, { label: "Jump to Message", action: () => jumpToMessage("", msgKey) }] : []),
        ];
        showContextMenu(e.clientX, e.clientY, items);
        return;
      }

      // 2. Sidebar conversation row right-click
      const convoRow = e.target.closest(".convo-row[data-convo]");
      if (convoRow) {
        e.preventDefault();
        const key = convoRow.dataset.convo;
        const convos = buildConversations();
        const c = convos.find((x) => x.key === key);
        const title = c ? c.title : key.replace(/^(dm|room):/, "");
        const isRoom = key.startsWith("room:");
        const unread = state.unreadByConvo.get(key) || 0;
        const items = [
          { label: "Open Conversation", action: () => selectConversation(key) },
          { label: unread > 0 ? "Mark as Read" : "Mark as Unread", action: () => {
            if (unread > 0) {
              state.unreadByConvo.delete(key);
              sendReadReceiptsForConvo(key);
            } else {
              state.unreadByConvo.set(key, 1);
            }
            renderSidebar();
            syncTaskbarUnreadBadge();
          }},
          { label: isConvoPinned(key) ? "Unpin Conversation" : "Pin to Top", action: () => togglePinConvo(key) },
          { label: "Notifications", meta: getNotifyMenuMeta(key), submenu: buildNotifySubmenuItems(key) },
          ...(!isRoom ? [{ label: isConvoArchived(key) ? "Unarchive chat" : "Archive chat", action: () => setConvoArchived(key, !isConvoArchived(key)) }] : []),
          { sep: true },
          ...(!isRoom ? [{ label: "Send Buzz ⚡", action: () => { selectConversation(key); executeSend("buzz"); } }] : []),
          { label: "Inspect Details", action: () => { selectConversation(key); state.inspectorOpen = true; renderInspector(); } },
          ...(isRoom && c ? [{ label: "Edit Group…", action: () => { selectConversation(key); openEditRoomModal(c); } }] : []),
          { label: "Export chat (Markdown)", action: () => exportConversation(key, title, "markdown") },
          { label: "Export chat (JSON)", action: () => exportConversation(key, title, "json") },
          { label: "Copy Name", action: () => { navigator.clipboard?.writeText(title); showToast("Copied name", "success", 1200); } },
        ];
        showContextMenu(e.clientX, e.clientY, items);
        return;
      }

      // 3. Chat header right-click
      if (e.target.closest(".chat-header")) {
        e.preventDefault();
        const cur = getActiveConversationObj();
        const items = [
          { label: state.inspectorOpen ? "Hide Details Inspector" : "Show Details Inspector", action: () => { state.inspectorOpen = !state.inspectorOpen; renderInspector(); } },
          ...(cur ? [
            { label: isConvoPinned(cur.key) ? "Unpin Conversation" : "Pin to Top", action: () => togglePinConvo(cur.key) },
            { label: "Notifications", meta: getNotifyMenuMeta(cur.key), submenu: buildNotifySubmenuItems(cur.key) },
            ...(!cur.isRoom ? [{ label: isConvoArchived(cur.key) ? "Unarchive chat" : "Archive chat", action: () => setConvoArchived(cur.key, !isConvoArchived(cur.key)) }] : []),
            { label: "Copy Conversation Name", action: () => { navigator.clipboard?.writeText(cur.title); showToast("Copied", "success", 1200); } },
            { label: "Export chat (Markdown)", action: () => exportConversation(cur.key, cur.title, "markdown") },
            { label: "Export chat (JSON)", action: () => exportConversation(cur.key, cur.title, "json") },
            ...(cur.isRoom ? [{ label: "Edit Group…", action: () => openEditRoomModal(cur) }] : []),
          ] : []),
          { sep: true },
          { label: "Settings & Themes…", action: openSettings },
        ];
        showContextMenu(e.clientX, e.clientY, items);
        return;
      }

      // 4. Composer textarea right-click
      if (e.target.closest("#composerInput")) {
        e.preventDefault();
        const inp = $("composerInput");
        const sel = inp.value.slice(inp.selectionStart, inp.selectionEnd);
        const items = [
          ...(sel ? [
            { label: "Cut", action: () => { navigator.clipboard?.writeText(sel); inp.setRangeText("", inp.selectionStart, inp.selectionEnd, "end"); } },
            { label: "Copy", action: () => navigator.clipboard?.writeText(sel) },
          ] : []),
          { label: "Paste", action: async () => {
            try {
              const clip = await navigator.clipboard.readText();
              inp.setRangeText(clip, inp.selectionStart, inp.selectionEnd, "end");
              inp.focus();
            } catch (_) {}
          }},
          { sep: true },
          { label: "Insert Emote…", action: () => openEmojiPanel("compose", $("emojiComposerBtn")) },
          ...(inp.value ? [{ label: "Clear Draft", danger: true, action: () => { inp.value = ""; inp.style.height = "auto"; } }] : []),
        ];
        showContextMenu(e.clientX, e.clientY, items);
        return;
      }

      // 5. Empty timeline canvas right-click
      if (e.target.closest("#timeline")) {
        e.preventDefault();
        const items = [
          { label: "Scroll to Latest", action: () => scrollToBottom(true) },
          { label: state.config.chatStyle === "bubbles" ? "Switch to Thread View" : "Switch to Bubbles View", action: async () => {
            state.config.chatStyle = state.config.chatStyle === "bubbles" ? "thread" : "bubbles";
            applyAppearance(state.config);
            await api()?.SaveConfig(state.config);
          }},
          { sep: true },
          { label: "Customize Appearance…", action: openSettings },
        ];
        showContextMenu(e.clientX, e.clientY, items);
      }
    });

    document.addEventListener("click", (e) => {
      if (!e.target.closest("#contextMenu")) closeContextMenu();
      if (!e.target.closest("#reactPicker") && !e.target.closest("[data-react-open]")) {
        closeReactPicker();
      }
      if (!e.target.closest("#emojiPanel") && !e.target.closest("#emojiComposerBtn") && !e.target.closest("[data-open-full-emoji]")) {
        closeEmojiPanel();
      }
      if (!e.target.closest("#gifPanel") && !e.target.closest("#gifComposerBtn")) {
        closeGifPanel();
      }
      if (!e.target.closest("#statusPopover") && !e.target.closest("#myStatusBtn")) {
        $("statusPopover").classList.add("hidden");
      }
      if (!e.target.closest("#presetPopover") && !e.target.closest("#presetBtn")) {
        $("presetPopover").classList.add("hidden");
      }
      if (!e.target.closest("#profileCardPopover") && !e.target.closest("#chatHeaderInfo")) {
        closeProfileCard();
      }
    });

    // Global keyboard shortcuts
    window.addEventListener("keydown", (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        if (!state.auth.authenticated) return;
        e.preventDefault();
        if ($("paletteBackdrop").classList.contains("hidden")) openPalette();
        else closePalette();
      } else if ((e.ctrlKey || e.metaKey) && e.key === "0") {
        if (!state.auth.authenticated) return;
        e.preventDefault();
        state.config.uiScale = 100;
        if (state.draftConfig) state.draftConfig.uiScale = 100;
        applyAppearance(state.config);
        api()?.SaveConfig?.(state.config).catch(() => {});
        showToast("UI scale reset to 100%", "success", 1500);
      } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "f") {
        if (state.auth.authenticated && state.activeConvo) {
          e.preventDefault();
          openChatSearch();
        }
      } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "g") {
        if (state.auth.authenticated && state.activeConvo) {
          e.preventDefault();
          if ($("jumpDateBackdrop").classList.contains("hidden")) openJumpDateModal();
          else closeJumpDateModal();
        }
      } else if (e.ctrlKey && !e.altKey && e.key === "Tab") {
        if (!state.auth.authenticated) return;
        e.preventDefault();
        const recentKeys = Array.isArray(state.config.recentConvos) ? state.config.recentConvos.filter(Boolean) : [];
        if (!recentKeys.length) return;
        const idx = recentKeys.indexOf(state.activeConvo);
        let nextIdx = 0;
        if (idx === -1) {
          nextIdx = e.shiftKey ? recentKeys.length - 1 : 0;
        } else {
          nextIdx = e.shiftKey
            ? (idx - 1 + recentKeys.length) % recentKeys.length
            : (idx + 1) % recentKeys.length;
        }
        selectConversation(recentKeys[nextIdx]);
      } else if (e.altKey && !e.ctrlKey && !e.metaKey && e.key.toLowerCase() === "u") {
        if (!state.auth.authenticated) return;
        e.preventDefault();
        const unreadConvos = buildConversations().filter((c) => (state.unreadByConvo.get(c.key) || 0) > 0);
        if (!unreadConvos.length) {
          showToast("No unread conversations", "", 1500);
          return;
        }
        const curIdx = unreadConvos.findIndex((c) => c.key === state.activeConvo);
        selectConversation(unreadConvos[(curIdx + 1) % unreadConvos.length].key);
      } else if (e.altKey && (e.key === "ArrowUp" || e.key === "ArrowDown")) {
        if (!state.auth.authenticated) return;
        const convos = buildConversations();
        if (!convos.length) return;
        e.preventDefault();
        const idx = convos.findIndex((c) => c.key === state.activeConvo);
        const nextIdx = e.key === "ArrowDown"
          ? (idx + 1) % convos.length
          : (idx - 1 + convos.length) % convos.length;
        selectConversation(convos[nextIdx].key);
      } else if (e.key === "Escape") {
        // Close only the top-most open layer (LIFO) instead of dismissing every surface at once.
        if (!$("confirmBackdrop").classList.contains("hidden")) { resolveConfirmDialog(false); return; }
        if (!$("contextMenu").classList.contains("hidden")) { closeContextMenu(true); return; }
        if (!$("reactPicker").classList.contains("hidden")) { closeReactPicker(); return; }
        if (!$("emojiPanel").classList.contains("hidden")) { closeEmojiPanel(); return; }
        if ($("gifPanel") && !$("gifPanel").classList.contains("hidden")) { closeGifPanel(); return; }
        if (!$("mentionPopover").classList.contains("hidden")) { closeMentionPopover(); return; }
        if (!$("presetPopover").classList.contains("hidden")) { $("presetPopover").classList.add("hidden"); return; }
        if (!$("profileCardPopover").classList.contains("hidden")) { closeProfileCard(); return; }
        if (!$("statusPopover").classList.contains("hidden")) { $("statusPopover").classList.add("hidden"); return; }
        if (!$("lightboxBackdrop").classList.contains("hidden")) {
          if (window.OutpostPhotoViewer) window.OutpostPhotoViewer.close();
          else $("lightboxBackdrop").classList.add("hidden");
          return;
        }
        if (!$("mdPreviewBackdrop").classList.contains("hidden")) { $("mdPreviewBackdrop").classList.add("hidden"); return; }
        if (!$("updateBackdrop").classList.contains("hidden")) { $("updateBackdrop").classList.add("hidden"); return; }
        if (!$("forwardBackdrop").classList.contains("hidden")) { closeForwardModal(); return; }
        if (!$("groupChatBackdrop").classList.contains("hidden")) { closeGroupChatModal(); return; }
        if ($("editRoomBackdrop") && !$("editRoomBackdrop").classList.contains("hidden")) { closeEditRoomModal(); return; }
        if (!$("jumpDateBackdrop").classList.contains("hidden")) { closeJumpDateModal(); return; }
        if (!$("settingsBackdrop").classList.contains("hidden")) { requestCloseSettings(false); return; }
        if (!$("paletteBackdrop").classList.contains("hidden")) { closePalette(); return; }
        if (!$("chatSearchBar").classList.contains("hidden")) { closeChatSearch(); return; }
      }
    });

    // Settings controls
    $("settingsNav").onclick = (e) => {
      const btn = e.target.closest("[data-stab]");
      if (!btn) return;
      const tab = btn.dataset.stab;
      document.querySelectorAll("#settingsNav .settings-nav-btn").forEach((b) =>
        b.classList.toggle("active", b.dataset.stab === tab)
      );
      document.querySelectorAll(".settings-pane").forEach((p) =>
        p.classList.toggle("active", p.dataset.spane === tab)
      );
      if (tab === "security") loadActiveSessions();
    };

    const submitPasswordChange = async () => {
      const curEl = $("secCurPass");
      const newEl = $("secNewPass");
      const confEl = $("secConfirmPass");
      const btn = $("secUpdatePassBtn");
      if (!curEl || !newEl || !confEl || !btn) return;
      const cur = curEl.value;
      const next = newEl.value;
      const conf = confEl.value;

      if (!cur) {
        setSecurityPassMsg("Enter your current password.", "error");
        curEl.focus();
        return;
      }
      if (next.length < 8) {
        setSecurityPassMsg("New password must be at least 8 characters.", "error");
        newEl.focus();
        return;
      }
      if (next !== conf) {
        setSecurityPassMsg("New passwords do not match.", "error");
        confEl.focus();
        return;
      }
      if (typeof api()?.ChangeMyPassword !== "function") {
        setSecurityPassMsg("Password change is unavailable.", "error");
        return;
      }

      btn.disabled = true;
      const origLabel = btn.textContent;
      btn.textContent = "Updating…";
      setSecurityPassMsg("");
      try {
        const res = await api().ChangeMyPassword(cur, next);
        if (res && res.ok) {
          curEl.value = "";
          newEl.value = "";
          confEl.value = "";
          const msg = res.detail || "Password updated";
          setSecurityPassMsg(msg, "success");
          showToast(msg, "success", 2800);
        } else {
          const msg = (res && res.detail) || "Failed to update password";
          setSecurityPassMsg(msg, "error");
          showToast(msg, "error", 3600);
        }
      } catch (err) {
        const msg = String(err).replace(/^Error:\s*/i, "") || "Failed to update password";
        setSecurityPassMsg(msg, "error");
        showToast(msg, "error", 3600);
      } finally {
        btn.disabled = false;
        btn.textContent = origLabel;
      }
    };

    if ($("secUpdatePassBtn")) $("secUpdatePassBtn").onclick = submitPasswordChange;
    if ($("secConfirmPass")) {
      $("secConfirmPass").addEventListener("keydown", (e) => {
        if (e.key === "Enter") {
          e.preventDefault();
          submitPasswordChange();
        }
      });
    }
    if ($("secRefreshSessionsBtn")) $("secRefreshSessionsBtn").onclick = () => loadActiveSessions();
    if ($("secSessionsList")) {
      $("secSessionsList").onclick = async (e) => {
        const btn = e.target.closest("[data-revoke-session]");
        if (!btn) return;
        const sid = btn.dataset.revokeSession;
        if (!sid || typeof api()?.RevokeMySession !== "function") return;
        btn.disabled = true;
        btn.textContent = "Signing out…";
        try {
          const res = await api().RevokeMySession(sid);
          if (res && res.ok) {
            showToast(res.detail || "Session signed out", "success", 2200);
            await loadActiveSessions();
          } else {
            showToast((res && res.detail) || "Failed to revoke session", "error", 3400);
            btn.disabled = false;
            btn.textContent = "Sign out";
          }
        } catch (err) {
          showToast(String(err).replace(/^Error:\s*/i, "") || "Failed to revoke session", "error", 3400);
          btn.disabled = false;
          btn.textContent = "Sign out";
        }
      };
    }

    $("timeline").addEventListener("keydown", (e) => {
      if (e.key !== "Enter" && e.key !== " ") return;
      const lpCard = e.target.closest("[data-link-preview-url]");
      if (!lpCard) return;
      e.preventDefault();
      const url = lpCard.dataset.linkPreviewUrl;
      if (url) api()?.OpenExternalURL?.(url);
    });

    $("timeline").addEventListener("error", (e) => {
      const img = e.target;
      if (img && img.tagName === "IMG" && img.parentElement?.classList.contains("link-preview-thumb")) {
        img.parentElement.remove();
      }
    }, true);

    const THEME_DEFAULT_ACCENTS = {
      ember: "#e06738",
      porcelain: "#b9461a",
      obsidian: "#638cff",
      midnight: "#38bdf8",
      warm: "#d97757",
      nord: "#88c0d0",
      rosepine: "#ebbcba",
      catppuccin: "#cba6f7",
      tokyonight: "#7aa2f7",
      dracula: "#bd93f9",
      gruvbox: "#fabd2f",
      forest: "#a7c080",
      light: "#638cff",
      latte: "#7287fd",
      solarized: "#268bd2",
      sakura: "#ec4899",
    };

    const onThemePick = (e) => {
      const btn = e.target.closest(".theme-card");
      if (!btn || !state.draftConfig) return;
      const theme = btn.dataset.themeVal;
      state.draftConfig.theme = theme;
      state.draftConfig.bgColor = "";
      if (THEME_DEFAULT_ACCENTS[theme]) {
        state.draftConfig.accent = THEME_DEFAULT_ACCENTS[theme];
      }
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };
    $("themePicker").onclick = onThemePick;
    if ($("themePickerLight")) $("themePickerLight").onclick = onThemePick;

    if ($("pickWallpaperBtn")) {
      $("pickWallpaperBtn").onclick = async () => {
        if (!state.draftConfig) return;
        try {
          const p = await api().PickWallpaper();
          if (!p) return;
          state.draftConfig.chatWallpaper = p;
          syncSettingsUI(state.draftConfig);
          applyAppearance(state.draftConfig);
          if (state.draftConfig.autoThemeFromWallpaper) {
            await applyAutoThemeFromWallpaper(p, false);
          }
        } catch (err) {
          showToast(String(err).replace(/^Error:\s*/i, ""), "error");
        }
      };
    }

    if ($("wallpaperMatchModePicker")) {
      $("wallpaperMatchModePicker").onclick = async (e) => {
        const btn = e.target.closest("button[data-wp-match]");
        if (!btn || btn.disabled || !state.draftConfig || !state.draftConfig.chatWallpaper) return;
        await applyAutoThemeFromWallpaper(state.draftConfig.chatWallpaper, false, btn.dataset.wpMatch);
      };
    }

    let wpMatchRaf = 0;
    const onWallpaperMatchSlider = (field, valElId, val) => {
      if (!state.draftConfig) return;
      const num = Math.max(0, Math.min(100, Number(val)));
      state.draftConfig[field] = num;
      if ($(valElId)) $(valElId).textContent = num + "%";
      const wp = (state.draftConfig.chatWallpaper || "").trim();
      if (!wp) return;
      if (wpMatchRaf) cancelAnimationFrame(wpMatchRaf);
      wpMatchRaf = requestAnimationFrame(async () => {
        wpMatchRaf = 0;
        const cached = wallpaperPaletteCache.get(wp);
        if (cached) {
          applyComputedWallpaperColors(
            cached,
            state.draftConfig.wallpaperMatchSaturation ?? 35,
            state.draftConfig.wallpaperMatchBrightness ?? 12,
            true,
            true
          );
        } else {
          const palette = await getWallpaperPalette(wp).catch(() => null);
          if (palette && state.draftConfig) {
            applyComputedWallpaperColors(
              palette,
              state.draftConfig.wallpaperMatchSaturation ?? 35,
              state.draftConfig.wallpaperMatchBrightness ?? 12,
              true,
              true
            );
          }
        }
      });
    };

    const onWallpaperMatchCommit = () => {
      if (!state.draftConfig) return;
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    if ($("wallpaperMatchSatRange")) {
      $("wallpaperMatchSatRange").oninput = (e) => {
        onWallpaperMatchSlider("wallpaperMatchSaturation", "wallpaperMatchSatVal", e.target.value);
      };
      $("wallpaperMatchSatRange").onchange = onWallpaperMatchCommit;
    }

    if ($("wallpaperMatchBrightRange")) {
      $("wallpaperMatchBrightRange").oninput = (e) => {
        onWallpaperMatchSlider("wallpaperMatchBrightness", "wallpaperMatchBrightVal", e.target.value);
      };
      $("wallpaperMatchBrightRange").onchange = onWallpaperMatchCommit;
    }

    if ($("autoThemeWallpaperToggle")) {
      $("autoThemeWallpaperToggle").onchange = async (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.autoThemeFromWallpaper = e.target.checked;
        if (e.target.checked && state.draftConfig.chatWallpaper) {
          await applyAutoThemeFromWallpaper(state.draftConfig.chatWallpaper, false);
        }
      };
    }

    if ($("buzzSoundPicker")) {
      $("buzzSoundPicker").onclick = (e) => {
        const btn = e.target.closest("button");
        if (!btn || !state.draftConfig) return;
        state.draftConfig.buzzSound = btn.dataset.buzzSound;
        syncSettingsUI(state.draftConfig);
        playBuzzSound(true);
      };
    }

    if ($("buzzAnimToggle")) {
      $("buzzAnimToggle").onchange = (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.buzzAnimEnabled = e.target.checked;
        syncSettingsUI(state.draftConfig);
      };
    }

    if ($("buzzBringToFrontToggle")) {
      $("buzzBringToFrontToggle").onchange = (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.buzzBringToFront = e.target.checked;
        syncSettingsUI(state.draftConfig);
      };
    }

    if ($("buzzAnimPicker")) {
      $("buzzAnimPicker").onclick = (e) => {
        const btn = e.target.closest("button");
        if (!btn || !state.draftConfig) return;
        state.draftConfig.buzzAnimStyle = btn.dataset.buzzAnim;
        syncSettingsUI(state.draftConfig);
        triggerBuzzAlert("Preview", true, true);
      };
    }

    if ($("clearWallpaperBtn")) {
      $("clearWallpaperBtn").onclick = () => {
        if (!state.draftConfig) return;
        state.draftConfig.chatWallpaper = "";
        syncSettingsUI(state.draftConfig);
        applyAppearance(state.draftConfig);
      };
    }

    if ($("wallpaperDimRange")) {
      let wpDimRaf = 0;
      $("wallpaperDimRange").oninput = (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.wallpaperDim = Number(e.target.value);
        $("wallpaperDimVal").textContent = e.target.value + "%";
        if (wpDimRaf) cancelAnimationFrame(wpDimRaf);
        wpDimRaf = requestAnimationFrame(() => {
          wpDimRaf = 0;
          const tl = $("timeline");
          const stage = tl ? tl.closest(".chat-stage") : null;
          if (stage && stage.classList.contains("has-wallpaper")) {
            stage.style.setProperty("--wp-tint", computeWallpaperTint(state.draftConfig));
          }
        });
      };
      $("wallpaperDimRange").onchange = () => updateSettingsDirtyUI();
    }

    if ($("dndTimedPicker")) {
      $("dndTimedPicker").onclick = (e) => {
        const btn = e.target.closest("button[data-dnd-preset]");
        if (!btn || !state.draftConfig) return;
        const preset = btn.dataset.dndPreset;
        const nowSec = Math.floor(Date.now() / 1000);
        if (preset === "off") {
          state.draftConfig.dndUntil = 0;
          state._dndPresetUI = "";
        } else if (preset === "1h") {
          state.draftConfig.dndUntil = nowSec + 3600;
          state._dndPresetUI = "1h";
        } else if (preset === "4h") {
          state.draftConfig.dndUntil = nowSec + 4 * 3600;
          state._dndPresetUI = "4h";
        } else if (preset === "9am") {
          const target = new Date();
          target.setHours(9, 0, 0, 0);
          if (target.getTime() <= Date.now()) {
            target.setDate(target.getDate() + 1);
          }
          state.draftConfig.dndUntil = Math.floor(target.getTime() / 1000);
          state._dndPresetUI = "9am";
        }
        syncSettingsUI(state.draftConfig);
      };
    }

    if ($("dndScheduleToggle")) {
      $("dndScheduleToggle").onchange = () => {
        if (!state.draftConfig) return;
        state.draftConfig.dndScheduleEnabled = $("dndScheduleToggle").checked;
        if ($("dndScheduleTimesRow")) {
          $("dndScheduleTimesRow").classList.toggle("hidden", !state.draftConfig.dndScheduleEnabled);
        }
        updateSettingsDirtyUI();
      };
    }

    if ($("dndStartInput")) {
      $("dndStartInput").onchange = () => {
        if (!state.draftConfig) return;
        state.draftConfig.dndStart = $("dndStartInput").value || "22:00";
        updateSettingsDirtyUI();
      };
    }

    if ($("dndEndInput")) {
      $("dndEndInput").onchange = () => {
        if (!state.draftConfig) return;
        state.draftConfig.dndEnd = $("dndEndInput").value || "08:00";
        updateSettingsDirtyUI();
      };
    }

    if ($("soundPresetPicker")) {
      $("soundPresetPicker").onclick = (e) => {
        const btn = e.target.closest("button");
        if (!btn || !state.draftConfig) return;
        state.draftConfig.soundPreset = btn.dataset.soundVal;
        syncSettingsUI(state.draftConfig);
        playMessageSound(true);
      };
    }

    if ($("soundVolumeRange")) {
      $("soundVolumeRange").oninput = (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.soundVolume = Number(e.target.value);
        $("soundVolumeVal").textContent = e.target.value + "%";
      };
    }

    $("stylePicker").onclick = (e) => {
      const btn = e.target.closest("button");
      if (!btn || !state.draftConfig) return;
      state.draftConfig.chatStyle = btn.dataset.styleVal;
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    $("densityPicker").onclick = (e) => {
      const btn = e.target.closest("button");
      if (!btn || !state.draftConfig) return;
      state.draftConfig.density = btn.dataset.densityVal;
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    $("accentSwatches").onclick = (e) => {
      const btn = e.target.closest("button");
      if (!btn || !state.draftConfig) return;
      state.draftConfig.accent = btn.dataset.color;
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    $("accentInput").oninput = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.accent = e.target.value;
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    if ($("bgSwatches")) {
      $("bgSwatches").onclick = (e) => {
        const btn = e.target.closest("button");
        if (!btn || !state.draftConfig) return;
        state.draftConfig.bgColor = btn.dataset.bg || "";
        syncSettingsUI(state.draftConfig);
        applyAppearance(state.draftConfig);
      };
    }

    if ($("bgColorInput")) {
      $("bgColorInput").oninput = (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.bgColor = e.target.value;
        syncSettingsUI(state.draftConfig);
        applyAppearance(state.draftConfig);
      };
    }

    $("outgoingColorInput").oninput = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.outgoingColor = e.target.value;
      applyAppearance(state.draftConfig);
    };

    $("clearOutgoingColorBtn").onclick = () => {
      if (!state.draftConfig) return;
      state.draftConfig.outgoingColor = "";
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    $("patternPicker").onclick = (e) => {
      const btn = e.target.closest("button");
      if (!btn || !state.draftConfig) return;
      state.draftConfig.chatPattern = btn.dataset.patternVal;
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    $("fontPicker").onclick = (e) => {
      const btn = e.target.closest("button");
      if (!btn || !state.draftConfig) return;
      state.draftConfig.fontFamily = btn.dataset.fontVal;
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
    };

    $("fontSizeRange").oninput = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.fontSize = Number(e.target.value);
      $("fontSizeVal").textContent = state.draftConfig.fontSize + "px";
      applyAppearance(state.draftConfig);
    };

    if ($("uiScaleRange")) {
      $("uiScaleRange").oninput = (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.uiScale = Number(e.target.value);
        $("uiScaleVal").textContent = state.draftConfig.uiScale + "%";
        applyAppearance(state.draftConfig);
      };
    }

    $("bubbleRadiusRange").oninput = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.bubbleRadius = Number(e.target.value);
      $("bubbleRadiusVal").textContent = state.draftConfig.bubbleRadius + "px";
      applyAppearance(state.draftConfig);
    };

    $("sidebarWidthRange").oninput = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.sidebarWidth = Number(e.target.value);
      $("sidebarWidthVal").textContent = state.draftConfig.sidebarWidth + "px";
      applyAppearance(state.draftConfig);
    };

    $("msgWidthRange").oninput = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.messageMaxWidth = Number(e.target.value);
      $("msgWidthVal").textContent = state.draftConfig.messageMaxWidth + "%";
      applyAppearance(state.draftConfig);
    };

    $("showAvatarsToggle").onchange = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.showAvatars = e.target.checked;
      applyAppearance(state.draftConfig);
    };

    $("use24HourToggle").onchange = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.use24Hour = e.target.checked;
    };

    $("customCssInput").oninput = (e) => {
      if (!state.draftConfig) return;
      state.draftConfig.customCss = e.target.value;
      applyAppearance(state.draftConfig);
    };

    if ($("klipyApiKeyInput")) {
      $("klipyApiKeyInput").oninput = (e) => {
        if (!state.draftConfig) return;
        state.draftConfig.klipyApiKey = e.target.value.trim();
        updateSettingsDirtyUI();
      };
    }

    if ($("insertCssTemplateBtn")) {
      $("insertCssTemplateBtn").onclick = () => {
        if (!state.draftConfig) return;
        const tpl = [
          "/* Outpost Phoenix Custom CSS Starter — uncomment any line to customize */",
          ":root {",
          "  /* --bg-canvas: #12141a; */",
          "  /* --bg-sidebar: #0e1015; */",
          "  /* --bg-rail: #090a0d; */",
          "  /* --bubble-in: #1a1d26; */",
          "  /* --bubble-out: rgba(99, 140, 255, 0.22); */",
          "  /* --text-1: #eef1f7; */",
          "  /* --accent: #638cff; */",
          "}",
          "",
          "/* Example: Chat wallpaper */",
          "/* .timeline { background-image: url('https://...'); background-size: cover; } */",
          "",
          "/* Example: Solid accent outgoing bubbles */",
          "/* .msg-group.outgoing .bubble { background: var(--accent); color: #fff; } */",
        ].join("\n");
        const cur = ($("customCssInput").value || "").trim();
        const next = cur ? cur + "\n\n" + tpl : tpl;
        $("customCssInput").value = next;
        state.draftConfig.customCss = next;
        applyAppearance(state.draftConfig);
        showToast("Inserted CSS starter template", "success", 2000);
      };
    }

    if ($("openCssGuideBtn")) {
      $("openCssGuideBtn").onclick = () => {
        const base = (state.status && state.status.repoUrl) || "https://github.com/angelolandingin-dev/outpost-phoenix";
        api()?.OpenExternalURL(`${base.replace(/\/+$/, "")}/blob/main/THEMING.md`);
      };
    }

    $("exportThemeBtn").onclick = () => {
      if (!state.draftConfig) return;
      const { theme, accent, bgColor, outgoingColor, chatPattern, chatWallpaper, wallpaperDim, wallpaperMatchSaturation, wallpaperMatchBrightness, fontFamily, chatStyle, density, fontSize, uiScale, bubbleRadius, sidebarWidth, messageMaxWidth, showAvatars, use24Hour, customCss } = state.draftConfig;
      const json = JSON.stringify({ theme, accent, bgColor, outgoingColor, chatPattern, chatWallpaper, wallpaperDim, wallpaperMatchSaturation, wallpaperMatchBrightness, fontFamily, chatStyle, density, fontSize, uiScale: uiScale || 100, bubbleRadius, sidebarWidth, messageMaxWidth, showAvatars, use24Hour, customCss }, null, 2);
      navigator.clipboard?.writeText(json).then(() => showToast("Theme JSON copied to clipboard", "success", 2200));
    };

    $("importThemeBtn").onclick = async () => {
      if (!state.draftConfig) return;
      try {
        const text = await navigator.clipboard.readText();
        const imported = JSON.parse(text);
        const allowedKeys = [
          "theme", "accent", "bgColor", "outgoingColor", "chatPattern", "chatWallpaper", "wallpaperDim",
          "wallpaperMatchSaturation", "wallpaperMatchBrightness",
          "fontFamily", "chatStyle", "density", "fontSize", "uiScale", "bubbleRadius", "sidebarWidth",
          "messageMaxWidth", "showAvatars", "use24Hour", "customCss"
        ];
        for (const k of allowedKeys) {
          if (Object.prototype.hasOwnProperty.call(imported, k)) {
            if (k === "uiScale") {
              const n = Number(imported[k]);
              if (Number.isFinite(n)) state.draftConfig.uiScale = Math.max(85, Math.min(120, Math.round(n)));
            } else {
              state.draftConfig[k] = imported[k];
            }
          }
        }
        syncSettingsUI(state.draftConfig);
        applyAppearance(state.draftConfig);
        updateSettingsDirtyUI();
        showToast("Imported theme from clipboard", "success", 2200);
      } catch (_) {
        showToast("Clipboard does not contain valid theme JSON", "error", 3000);
      }
    };

    $("resetThemeBtn").onclick = () => {
      if (!state.draftConfig) return;
      Object.assign(state.draftConfig, {
        theme: "ember",
        accent: "#e06738",
        bgColor: "",
        outgoingColor: "",
        chatPattern: "none",
        chatWallpaper: "",
        wallpaperDim: 55,
        wallpaperMatchSaturation: 35,
        wallpaperMatchBrightness: 12,
        fontFamily: "system",
        chatStyle: "bubbles",
        density: "comfortable",
        fontSize: 14,
        uiScale: 100,
        bubbleRadius: 15,
        sidebarWidth: 292,
        messageMaxWidth: 86,
        showAvatars: true,
        use24Hour: false,
        customCss: "",
      });
      syncSettingsUI(state.draftConfig);
      applyAppearance(state.draftConfig);
      updateSettingsDirtyUI();
      showToast("Appearance reset to defaults", "success", 1800);
    };

    $("testSoundBtn").onclick = () => playMessageSound(true);
    $("testBuzzBtn").onclick = () => triggerBuzzAlert("Test Buzz", true, true);

    $("settingsBackdrop").addEventListener("input", () => updateSettingsDirtyUI());
    $("settingsBackdrop").addEventListener("change", () => updateSettingsDirtyUI());
    $("settingsBackdrop").addEventListener("click", () => setTimeout(updateSettingsDirtyUI, 0));

    let settingsSaving = false;
    $("saveSettingsBtn").onclick = async () => {
      if (!state.draftConfig || settingsSaving) return;
      settingsSaving = true;
      const saveBtn = $("saveSettingsBtn");
      if (saveBtn) saveBtn.disabled = true;
      try {
        state.draftConfig.showAvatars = $("showAvatarsToggle").checked;
        state.draftConfig.use24Hour = $("use24HourToggle").checked;
        state.draftConfig.enterToSend = $("enterToSendToggle").checked;
        state.draftConfig.sendReadReceipts = $("sendReadReceiptsToggle").checked;
        state.draftConfig.sendTyping = $("sendTypingToggle").checked;
        state.draftConfig.renderMarkdown = $("renderMarkdownToggle").checked;
        state.draftConfig.customCss = $("customCssInput").value;
        state.draftConfig.doNotDisturb = $("dndToggle").checked;
        state.draftConfig.dndUntil = Number(state.draftConfig.dndUntil || 0);
        state.draftConfig.dndScheduleEnabled = Boolean($("dndScheduleToggle")?.checked);
        state.draftConfig.dndStart = $("dndStartInput")?.value || "22:00";
        state.draftConfig.dndEnd = $("dndEndInput")?.value || "08:00";
        state._dndPresetUI = "";
        state.draftConfig.desktopNotifications = $("desktopNotifToggle").checked;
        state.draftConfig.notificationPreview = $("notifPreviewToggle").checked;
        state.draftConfig.flashTaskbar = $("flashTaskbarToggle").checked;
        state.draftConfig.closeToTray = $("closeToTrayToggle").checked;
        state.draftConfig.autoStart = $("autoStartToggle").checked;
        state.draftConfig.alwaysOnTop = $("alwaysOnTopToggle").checked;
        state.draftConfig.showInlineImages = $("inlineImagesToggle").checked;
        state.draftConfig.soundEnabled = $("soundSettingToggle").checked;
        state.draftConfig.soundVolume = Number($("soundVolumeRange").value || 75);
        state.draftConfig.autoCheckUpdates = $("autoUpdateToggle").checked;
        const prereleaseChanged = Boolean(state.config?.includePrereleases) !== Boolean($("prereleaseToggle")?.checked);
        state.draftConfig.includePrereleases = Boolean($("prereleaseToggle")?.checked);

        state.config = await api().SaveConfig(state.draftConfig);
        if (prereleaseChanged) {
          state.update = null;
          renderUpdateIndicators();
        }
        let profileSaved = false;
        let profileErr = null;
        if (profileDraft.dirty || profileDraft.photoPath || profileDraft.removePhoto) {
          try {
            await api().SaveMyProfile({
              title: ($("profileTitleInput")?.value || "").trim(),
              email: ($("profileEmailInput")?.value || "").trim(),
              phone: ($("profilePhoneInput")?.value || "").trim(),
              photoPath: profileDraft.photoPath,
              removePhoto: profileDraft.removePhoto,
            });
            profileDraft = { photoPath: "", removePhoto: false, dirty: false };
            profileSaved = true;
          } catch (err) {
            profileErr = err;
            showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3500);
          }
        }
        closeSettings(false);
        applyAppearance(state.config);
        if (profileSaved) {
          const data = await api().GetBootstrap();
          hydrate(data, false);
        } else {
          renderStatus();
          renderSidebar();
          renderHeader();
          if (state.activeConvo) renderTimeline(false, true);
          if (state.inspectorOpen) renderInspector();
        }
        if (!profileErr) {
          showToast("Settings saved", "success", 1800);
        }
      } catch (err) {
        showToast(String(err).replace(/^Error:\s*/i, ""), "error", 3500);
      } finally {
        settingsSaving = false;
        if (saveBtn) updateSettingsDirtyUI();
      }
    };

    // Seen-by readers popover: hover previews; click/Enter pins an interactive scrollable list.
    document.addEventListener("mouseover", (e) => {
      if (seenReadersPinned) return;
      const pill = e.target.closest?.(".seen-pill");
      if (!pill) return;
      if (e.relatedTarget && pill.contains(e.relatedTarget)) return;
      showSeenReadersPopover(pill, false);
    });
    document.addEventListener("click", (e) => {
      if (e.target.closest?.("[data-close-seen-pop]")) {
        e.stopPropagation();
        hideSeenReadersPopover();
        return;
      }
      const pill = e.target.closest?.(".seen-pill");
      if (pill) {
        e.stopPropagation();
        const pop = $("seenReadersPopover");
        const isOpen = pop && !pop.classList.contains("hidden");
        if (isOpen && seenReadersPinned && seenReadersAnchor === pill) {
          hideSeenReadersPopover();
        } else {
          showSeenReadersPopover(pill, true);
        }
        return;
      }
      if (seenReadersPinned && !e.target.closest?.("#seenReadersPopover")) {
        hideSeenReadersPopover();
      }
    });
    document.addEventListener("mouseout", (e) => {
      if (seenReadersPinned) return;
      const pill = e.target.closest?.(".seen-pill");
      if (pill && !pill.contains(e.relatedTarget)) hideSeenReadersPopover();
    });
    document.addEventListener("focusin", (e) => {
      if (seenReadersPinned) return;
      const pill = e.target.closest?.(".seen-pill");
      if (pill) showSeenReadersPopover(pill, false);
    });
    document.addEventListener("focusout", (e) => {
      if (seenReadersPinned) return;
      if (e.target.closest?.(".seen-pill")) hideSeenReadersPopover();
    });
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        hideSeenReadersPopover();
        return;
      }
      if (e.key === "Enter" || e.key === " ") {
        const pill = e.target.closest?.(".seen-pill");
        if (pill) {
          e.preventDefault();
          const pop = $("seenReadersPopover");
          const isOpen = pop && !pop.classList.contains("hidden");
          if (isOpen && seenReadersPinned && seenReadersAnchor === pill) hideSeenReadersPopover();
          else showSeenReadersPopover(pill, true);
        }
      }
    });
    document.addEventListener("scroll", (e) => {
      if (seenReadersPopover && (e.target === seenReadersPopover || seenReadersPopover.contains(e.target))) {
        return;
      }
      hideSeenReadersPopover();
    }, true);
  }

  function hydrate(data, forceScrollBottom = true) {
    if (!data) return;
    if (data.auth) state.auth = data.auth;
    state.status = data.status || state.status;
    state.config = { ...state.config, ...(data.config || {}) };
    state.onlineOnly = state.config.peopleOnlineOnly !== false;
    state.messages = (data.messages || []).slice().sort((a, b) => {
      const ka = `${a.date || ""} ${a.time || ""}`;
      const kb = `${b.date || ""} ${b.time || ""}`;
      return ka < kb ? -1 : ka > kb ? 1 : 0;
    });
    state.contacts = data.contacts || [];
    state.chatrooms = data.chatrooms || [];
    normalizeAvatarBlobUrls(state.contacts, state.chatrooms);

    // One-time seamless migration of legacy dm:<displayName> keys to dm:uid:<serverUserId>
    const legacyKeyToUidKey = new Map();
    for (const c of state.contacts) {
      if (!c) continue;
      const uid = Number(c.serverUserId || 0);
      const lowName = String(c.displayName || "").trim().toLowerCase();
      if (uid > 0 && lowName) {
        const legacy = "dm:" + lowName;
        if (!legacyKeyToUidKey.has(legacy)) {
          legacyKeyToUidKey.set(legacy, "dm:uid:" + uid);
        }
      }
    }
    if (legacyKeyToUidKey.size > 0) {
      let configChanged = false;
      const remapList = (arr) => {
        if (!Array.isArray(arr) || !arr.length) return arr;
        let changed = false;
        const seen = new Set();
        const out = [];
        for (const k of arr) {
          const mapped = legacyKeyToUidKey.get(k) || k;
          if (mapped !== k) changed = true;
          if (!seen.has(mapped)) {
            seen.add(mapped);
            out.push(mapped);
          } else {
            changed = true;
          }
        }
        if (changed) configChanged = true;
        return changed ? out : arr;
      };
      const remapRecord = (obj) => {
        if (!obj || typeof obj !== "object") return obj;
        let changed = false;
        const next = {};
        for (const [k, v] of Object.entries(obj)) {
          const mapped = legacyKeyToUidKey.get(k) || k;
          if (mapped !== k) changed = true;
          if (!(mapped in next) || mapped === k) {
            next[mapped] = v;
          }
        }
        if (changed) configChanged = true;
        return changed ? next : obj;
      };
      state.config.pinnedConvos = remapList(state.config.pinnedConvos);
      state.config.mutedConvos = remapList(state.config.mutedConvos);
      state.config.archivedConvos = remapList(state.config.archivedConvos);
      state.config.recentConvos = remapList(state.config.recentConvos);
      state.config.convoNotifyModes = remapRecord(state.config.convoNotifyModes);
      state.config.convoMuteUntil = remapRecord(state.config.convoMuteUntil);
      if (state.activeConvo && legacyKeyToUidKey.has(state.activeConvo)) {
        state.activeConvo = legacyKeyToUidKey.get(state.activeConvo);
      }
      if (configChanged) {
        api()?.SaveConfig?.(state.config)?.catch?.(() => {});
      }
    }

    invalidateConvoCache();
    state.presets = data.presets || [];
    state.availableMonths = data.availableMonths || [];
    state.loadedMonths = data.loadedMonths || [];
    if (data.update) state.update = data.update;

    // Auto-select most recent conversation on initial load (no Live Stream)
    if (!state.activeConvo) {
      const convos = buildConversations();
      if (convos.length > 0) {
        const preferred = convos.find((c) => !isConvoArchived(c.key)) || convos[0];
        state.activeConvo = preferred.key;
      }
    }

    const draftsReloaded = loadPersistedDrafts();
    if (legacyKeyToUidKey.size > 0 && state.drafts.size > 0) {
      let draftsChanged = false;
      for (const [k, val] of Array.from(state.drafts.entries())) {
        const mapped = legacyKeyToUidKey.get(k);
        if (mapped && mapped !== k) {
          if (!state.drafts.has(mapped)) {
            state.drafts.set(mapped, val);
          }
          state.drafts.delete(k);
          draftsChanged = true;
        }
      }
      if (draftsChanged) persistDrafts();
    }
    if (draftsReloaded && state.activeConvo) {
      restoreDraftForConvo(state.activeConvo);
    }

    applyAppearance(state.config);
    renderAuthView();
    renderAll(forceScrollBottom);
    syncTaskbarUnreadBadge();
    checkPersonalMsgExpiry();
  }

  function wireEvents() {
    if (!window.runtime || !window.runtime.EventsOn) return;

    window.runtime.EventsOn("om:files-dropped", (items) => {
      if (!state.auth.authenticated || !state.activeConvo || !Array.isArray(items) || !items.length) return;
      for (const it of items) {
        if (!it || !it.path) continue;
        const name = it.name || String(it.path).split(/[\\/]/).pop() || "file";
        const sizeBytes = Number(it.size || 0);
        const sub = sizeBytes >= 1024 * 1024
          ? `${(sizeBytes / (1024 * 1024)).toFixed(1)} MB`
          : `${Math.max(1, Math.round(sizeBytes / 1024))} KB`;
        const thumbUrl = isImagePath(name) ? localMediaUrl(it.path, 160) : "";
        addPendingAttachment({ path: it.path, name, thumbUrl, sub });
      }
      renderAttachQueue();
      $("composerInput")?.focus();
    });

    window.runtime.EventsOn("om:message", (msg) => {
      if (!msg) return;
      const incomingId = String(msg.messageId || "").trim().toLowerCase();
      let existingIdx = -1;
      if (incomingId) {
        existingIdx = state.messages.findIndex((m) => String(m.messageId || "").trim().toLowerCase() === incomingId);
      }
      if (existingIdx === -1 && msg.table && msg.logId) {
        existingIdx = state.messages.findIndex((m) => m.table === msg.table && m.logId === msg.logId);
      }
      if (existingIdx === -1 && msg.isFile && String(msg.fileName || "").trim()) {
        const key = messageConvoKey(msg);
        const fname = String(msg.fileName).trim().toLowerCase();
        const side = msg.isOutgoing || msg.type === "S" ? "S" : "R";
        for (let i = state.messages.length - 1; i >= 0; i--) {
          const m = state.messages[i];
          if (!m.isFile || String(m.fileName || "").trim().toLowerCase() !== fname) continue;
          if (messageConvoKey(m) !== key || m.date !== msg.date) continue;
          const mSide = m.isOutgoing || m.type === "S" ? "S" : "R";
          if (mSide !== side) continue;
          const curPending = ["pending", "file receiving"].includes(String(m.fileMode || "").toLowerCase());
          const incPending = ["pending", "file receiving"].includes(String(msg.fileMode || "").toLowerCase());
          if (!m.filePath || !msg.filePath || !m.fileSize || !msg.fileSize || curPending || incPending || !m.messageId || !msg.messageId) {
            existingIdx = i;
            break;
          }
        }
      }
      if (existingIdx !== -1) {
        const cur = state.messages[existingIdx];
        let changed = false;
        const curPending = ["pending", "file receiving"].includes(String(cur.fileMode || "").toLowerCase());
        for (const f of ["messageId", "isFile", "fileName", "filePath", "fileSize", "fileMode", "fileDescription", "imgWidth", "imgHeight", "isAcknowledgement", "isDelivered", "isServerDelivered"]) {
          const upgradePending = (f === "filePath" || f === "fileSize" || f === "fileMode") && curPending;
          if (msg[f] && (!cur[f] || upgradePending)) {
            cur[f] = msg[f];
            changed = true;
          }
        }
        if (changed) {
          if (cur.filePath) {
            state.imageCache.delete(cur.filePath);
            missingImagePaths.delete(cur.filePath);
          }
          if (cur.fileName) {
            state.imageCache.delete(cur.fileName);
            missingImagePaths.delete(cur.fileName);
          }
          invalidateConvoCache();
          renderSidebar();
          if (state.activeConvo === messageConvoKey(cur)) renderTimeline(false);
        }
        return;
      }
      const orderKey = (m) => `${m.date || ""} ${m.time || ""}`;
      let insertAt = state.messages.length;
      while (insertAt > 0 && orderKey(state.messages[insertAt - 1]) > orderKey(msg)) {
        insertAt--;
      }
      const appendedAtEnd = insertAt === state.messages.length;
      state.messages.splice(insertAt, 0, msg);

      const key = messageConvoKey(msg);
      const freshKey = `${msg.table}:${msg.logId}`;
      state.freshIds.add(freshKey);
      setTimeout(() => state.freshIds.delete(freshKey), 2500);

      if (!state.activeConvo) {
        state.activeConvo = key;
      } else if (state.activeConvo === key && !msg.isOutgoing) {
        const curObj = getActiveConversationObj();
        const typingKey = curObj ? String(curObj.chatKey || curObj.title || "").toLowerCase() : "";
        clearTypingForConvo(typingKey);
      }

      const isHistorical = (() => {
        if (!msg.date || !msg.time) return false;
        const parsed = new Date(`${msg.date}T${msg.time}`);
        return !isNaN(parsed.getTime()) && (Date.now() - parsed.getTime() > 90000);
      })();

      if (!isHistorical) {
        touchRecentConvo(key, true, false);
        if (!msg.isOutgoing && isConvoArchived(key)) {
          setConvoArchived(key, false, true);
        }
      }

      if (state.activeConvo !== key && !msg.isOutgoing && (msg.isUnread || !isHistorical)) {
        state.unreadByConvo.set(key, (state.unreadByConvo.get(key) || 0) + 1);
        syncTaskbarUnreadBadge();
      }

      if (!msg.isOutgoing && !isHistorical && shouldNotifyForMessage(msg, key)) {
        const bodyPreview = cleanBody(msg) || (msg.fileName ? `📎 ${msg.fileName}` : "New message");
        const notifSender = (msg.isChatroom && msg.room && !looksLikeRawGroupKey(msg.room))
          ? `${msg.from} · ${msg.room}`
          : msg.from;
        if (msg.isBuzz || bodyPreview.toUpperCase() === "BUZZ!") {
          triggerBuzzAlert(msg.from, false, false, key);
          pushPersistentNotif({ convoKey: key, sender: notifSender, text: "Sent you an urgent Buzz!", urgent: true });
        } else {
          playMessageSound();
          pushPersistentNotif({ convoKey: key, sender: notifSender, text: bodyPreview, urgent: false });
        }
      }

      if (state.activeConvo === key && !msg.isOutgoing && document.hasFocus()) {
        sendReadReceiptsForConvo(key);
      }

      const atBottom = isNearBottom();
      renderSidebar();

      if (state.activeConvo === key) {
        if (!appendedAtEnd) {
          state.pinBottom = isNearBottom();
          renderTimeline(false);
        } else {
          const shouldScroll = atBottom || msg.isOutgoing;
          state.pinBottom = shouldScroll;
          appendMessageToTimeline(msg);
          if (shouldScroll) {
            scrollToBottom(false);
          } else {
            state.pendingNewInView++;
            $("jumpLabel").textContent = `${state.pendingNewInView} new message${state.pendingNewInView > 1 ? "s" : ""}`;
            $("jumpBottomBtn").classList.remove("hidden");
          }
        }
      }
    });

    window.runtime.EventsOn("om:ack", (ev) => {
      if (!ev || !ev.messageId) return;
      const msg = state.messages.find((m) => m.messageId === ev.messageId);
      if (!msg) return;
      if (ev.acknowledgement) {
        msg.isAcknowledgement = true;
      } else {
        msg.isAcknowledged = true;
      }
      if (ev.acknowledgedUsers) msg.acknowledgedUsers = ev.acknowledgedUsers;
      if (state.activeConvo && messageConvoKey(msg) === state.activeConvo) {
        renderTimeline(false);
      }
    });

    window.runtime.EventsOn("om:replace", (ev) => {
      if (!ev || !ev.messageId) return;
      const msg = state.messages.find((m) => (m.messageId || "").toLowerCase() === String(ev.messageId).toLowerCase());
      if (!msg) return;
      msg.isEdit = true;
      if (ev.isDelete) {
        msg.message = "";
        msg.isFile = false;
        msg.fileName = "";
        msg.filePath = "";
        msg.fileSize = "";
        msg.fileMode = "";
        msg.fileDescription = "";
        msg.isBuzz = false;
        msg.isStarred = false;
      } else {
        msg.message = ev.newBody || "";
      }
      renderSidebar();
      if (state.activeConvo && messageConvoKey(msg) === state.activeConvo) {
        renderTimeline(false);
      }
    });

    window.runtime.EventsOn("om:open-convo", (convoKey) => {
      if (convoKey) selectConversation(String(convoKey));
    });

    window.runtime.EventsOn("om:sync", () => {
      api()?.GetBootstrap?.().then((d) => hydrate(d, false)).catch(() => {});
    });

    window.runtime.EventsOn("om:directory", (dir) => {
      if (!dir) return;
      if (dir.contacts) state.contacts = dir.contacts;
      if (dir.chatrooms) state.chatrooms = dir.chatrooms;
      normalizeAvatarBlobUrls(state.contacts, state.chatrooms);
      invalidateConvoCache();
      renderStatus();
      renderSidebar();
      renderHeader();
    });

    window.runtime.EventsOn("om:auth", (auth) => {
      if (!auth) return;
      const wasAuthed = Boolean(state.auth && state.auth.authenticated);
      state.auth = auth;
      renderAuthView();
      if (!wasAuthed && auth.authenticated) {
        api()?.GetBootstrap?.().then((d) => hydrate(d, true)).catch(() => {});
      }
    });

    window.runtime.EventsOn("om:reaction", (ev) => {
      if (!ev || !ev.messageId) return;
      const msg = state.messages.find((m) => m.messageId === ev.messageId);
      if (!msg) return;
      if (typeof ev.reactedUsers === "string") {
        msg.reactedUsers = ev.reactedUsers;
        patchMessageReactionsInDOM(msg);
        return;
      }
      const reactor = (ev.reactor || "").trim();
      const reactorLower = reactor.toLowerCase();
      const emoji = String(ev.emoji || "").trim();
      const selfLower = (state.status.selfName || state.auth.displayName || state.auth.username || "").trim().toLowerCase();
      const dedupeKey = `${ev.messageId}|${emoji}`;
      const pending = pendingSelfReactions.get(dedupeKey);
      if (pending && selfLower && reactorLower === selfLower && Date.now() - pending.ts < 3000) {
        if (pending.count <= 1) pendingSelfReactions.delete(dedupeKey);
        else pending.count--;
        return;
      }
      const rawEntries = String(msg.reactedUsers || "")
        .split(";")
        .map((s) => s.trim())
        .filter(Boolean);

      let nextEntries;
      if (!emoji) {
        nextEntries = rawEntries.filter((e) => (e.split("||")[0] || "").trim().toLowerCase() !== reactorLower);
      } else {
        let existed = false;
        nextEntries = [];
        for (const e of rawEntries) {
          const parts = e.split("||");
          if ((parts[0] || "").trim().toLowerCase() === reactorLower && (parts[1] || "").trim() === emoji) {
            existed = true;
            continue;
          }
          nextEntries.push(e);
        }
        if (!existed) {
          nextEntries.push(`${reactor}||${emoji}||${formatLocalTimestamp(new Date())}`);
        }
      }
      msg.reactedUsers = nextEntries.join(";");
      patchMessageReactionsInDOM(msg);
    });

    window.runtime.EventsOn("om:receipt", (ev) => {
      if (!ev || !ev.messageId) return;
      const targetId = String(ev.messageId).trim().toLowerCase();
      const msg = state.messages.find((m) => String(m.messageId || "").trim().toLowerCase() === targetId);
      if (!msg) return;
      const nowSeen = new Date().toTimeString().slice(0, 5);
      if (ev.delivered) msg.isDelivered = true;
      if (ev.serverDelivered) msg.isServerDelivered = true;
      if (ev.readUsers) msg.readUsers = ev.readUsers;
      if (ev.displayed) {
        msg.seenDate = nowSeen;
        // Mark any earlier un-seen outgoing messages in the same DM conversation as Seen too
        if (!msg.isChatroom && msg.isOutgoing) {
          const convoKey = messageConvoKey(msg);
          for (const older of state.messages) {
            if (older === msg) break;
            if (older.isOutgoing && !older.isChatroom && messageConvoKey(older) === convoKey && !normalizeSeenDate(older.seenDate) && !normalizeSeenDate(older.messageReadDate)) {
              older.seenDate = nowSeen;
            }
          }
        }
      }

      // Patch receipt and Messenger-style latest-seen indicators in place
      if (state.activeConvo && messageConvoKey(msg) === state.activeConvo) {
        syncTimelineSeenIndicators();
      }
    });

    function renderTypingBar(key, typers) {
      const bar = $("typingBar");
      const label = $("typingText");
      if (!bar || !label) return;
      const active = getActiveConversationObj();
      const activeKey = active ? String(active.chatKey || active.title || "").toLowerCase() : "";
      const names = Array.from(typers.values()).map((v) => (v && v.name) || "").filter(Boolean);
      if (!names.length || key !== activeKey) {
        bar.classList.add("hidden");
        return;
      }
      let text;
      if (names.length === 1) text = `${names[0]} is typing…`;
      else if (names.length === 2) text = `${names[0]} and ${names[1]} are typing…`;
      else text = `${names[0]}, ${names[1]} and ${names.length - 2} more are typing…`;
      label.textContent = text;
      bar.classList.remove("hidden");
    }

    window.runtime.EventsOn("om:typing", (ev) => {
      if (!ev) return;
      const cur = getActiveConversationObj();
      if (!cur) return;
      const fromRaw = String(ev.fromJid || "").trim().toLowerCase();
      const fromLocal = fromRaw.split("@")[0];
      const curKey = String(cur.chatKey || "").trim().toLowerCase();
      const curLocal = curKey.split("@")[0];
      let matches = Boolean(curKey && (curKey === fromRaw || (fromLocal && curLocal === fromLocal)));
      if (!matches && !cur.isRoom && fromLocal) {
        const hit = (state.contacts || []).find((c) => {
          const ck = String(c.userKey || "").toLowerCase();
          return ck === fromRaw || ck.split("@")[0] === fromLocal || String(c.serverUserId || "") === fromLocal;
        });
        if (hit && hit.displayName && hit.displayName.toLowerCase() === String(cur.title || "").toLowerCase()) {
          matches = true;
        }
      }
      if (!matches) return;
      const typingKey = String(cur.chatKey || cur.title || "").toLowerCase();
      state.typers = state.typers || {};
      const typers = state.typers[typingKey] || new Map();
      const who = cur.isRoom ? (String(ev.senderName || "").trim() || "Someone") : cur.title;
      const tid = String(ev.typerId || "").trim() || who;
      const now = Date.now();
      // Prune stale entries on every event so a typer who stopped cannot linger
      // while others keep typing (send cadence is 3s, expiry 4.5s).
      typers.forEach((v, id) => { if (!v || now - v.ts > 4500) typers.delete(id); });
      if (ev.typing) typers.set(tid, { name: who, ts: now });
      else typers.delete(tid);
      state.typers[typingKey] = typers;
      renderTypingBar(typingKey, typers);
      state.typingTimers = state.typingTimers || {};
      clearTimeout(state.typingTimers[typingKey]);
      state.typingTimers[typingKey] = setTimeout(() => {
        const live = state.typers[typingKey] || new Map();
        const cut = Date.now() - 4500;
        live.forEach((v, id) => { if (!v || v.ts <= cut) live.delete(id); });
        state.typers[typingKey] = live;
        renderTypingBar(typingKey, live);
      }, 4700);
    });

    window.runtime.EventsOn("om:status", (status) => {
      state.status = status;
      renderStatus();
      renderHeader();
    });

    window.runtime.EventsOn("update:available", (info) => {
      state.update = info;
      renderUpdateIndicators();
    });

    window.runtime.EventsOn("update:progress", (p) => {
      if (!p) return;
      const pct = Math.max(0, Math.min(100, Number(p.percent || 0)));
      $("updateProgressFill").style.width = pct + "%";
      $("updateProgressLabel").textContent = `Downloading update… ${pct}%`;
    });
  }

  function getPersonalMsgExpiryKey() {
    const host = (state.config?.serverHost || state.auth?.host || "").toLowerCase();
    const user = (state.auth?.username || state.config?.username || "").toLowerCase();
    return `outpost_phoenix_pm_expiry::${host}::${user}`;
  }

  function computePersonalMsgExpiryMs(choice) {
    if (choice === "1h") return Date.now() + 3600 * 1000;
    if (choice === "4h") return Date.now() + 4 * 3600 * 1000;
    if (choice === "today") {
      const end = new Date();
      end.setHours(23, 59, 59, 999);
      return end.getTime();
    }
    return 0;
  }

  function loadPersonalMsgExpiry() {
    const storageKey = getPersonalMsgExpiryKey();
    if (!storageKey || storageKey === "outpost_phoenix_pm_expiry::::") return null;
    try {
      const raw = localStorage.getItem(storageKey);
      if (!raw) return null;
      const parsed = JSON.parse(raw);
      if (!parsed || typeof parsed.expiresAt !== "number") return null;
      return parsed;
    } catch (_) {
      return null;
    }
  }

  function savePersonalMsgExpiry(choice) {
    const storageKey = getPersonalMsgExpiryKey();
    if (!storageKey || storageKey === "outpost_phoenix_pm_expiry::::") return;
    try {
      const expiresAt = computePersonalMsgExpiryMs(choice);
      if (expiresAt > 0) {
        localStorage.setItem(storageKey, JSON.stringify({ expiresAt, choice }));
      } else {
        localStorage.removeItem(storageKey);
      }
    } catch (_) {}
  }

  let pmExpiryClearing = false;

  async function checkPersonalMsgExpiry() {
    if (pmExpiryClearing) return;
    const saved = loadPersonalMsgExpiry();
    if (!saved || !saved.expiresAt || Date.now() < saved.expiresAt) return;
    const storageKey = getPersonalMsgExpiryKey();
    try { localStorage.removeItem(storageKey); } catch (_) {}
    if (!api()?.SetPersonalMessage) return;
    pmExpiryClearing = true;
    try {
      await api().SetPersonalMessage("");
    } catch (_) {
    } finally {
      pmExpiryClearing = false;
    }
  }

  let pmExpiryTimer = null;

  async function init() {
    wireUI();
    if (!pmExpiryTimer) {
      pmExpiryTimer = setInterval(checkPersonalMsgExpiry, 30000);
    }
    const rawEmoji = (window.OUTPOST_EMOJIS && Object.keys(window.OUTPOST_EMOJIS).length) ? window.OUTPOST_EMOJIS : EMOJI_CATALOG;
    setTimeout(() => startSupportedEmojiCatalogBuild(rawEmoji), 1500);
    try {
      const backend = await waitForWails();
      wireEvents();
      const data = await backend.GetBootstrap();
      hydrate(data, true);
    } catch (err) {
      $("errorBanner").textContent = String(err);
      $("errorBanner").classList.remove("hidden");
    }
  }

  window.OutpostUI = {
    confirm: showConfirmDialog,
    toast: showToast,
  };

  window.addEventListener("DOMContentLoaded", init);
})();
