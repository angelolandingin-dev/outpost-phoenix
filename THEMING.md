# Outpost Phoenix Theming & Custom CSS Guide

Outpost Phoenix lets you customize the entire interface using **Custom CSS** or shareable **Theme JSON** presets under **Settings → Account & Advanced**.

---

## 1. CSS Variables (`:root`)

Override any of these variables inside `:root { ... }` in **Settings → Account & Advanced → Custom CSS**:

| Variable | Description | Example |
| :--- | :--- | :--- |
| `--accent` | Primary accent color (buttons, links, active tabs, logo) | `#638cff` |
| `--bg-rail` | Far-left icon rail background | `#090a0d` |
| `--bg-sidebar` | Conversation list & Shared/Info drawer background | `#0e1015` |
| `--bg-canvas` | Main chat timeline canvas background | `#12141a` |
| `--bg-surface` | Cards, inputs, composer, and secondary surfaces | `#181b23` |
| `--bg-elevated` | Modals, popovers, and floating menus | `#1f232e` |
| `--bubble-in` | Incoming message bubble background | `#1a1d26` |
| `--bubble-in-border` | Incoming bubble border color | `rgba(255, 255, 255, 0.06)` |
| `--bubble-out` | Outgoing message bubble background | `rgba(99, 140, 255, 0.20)` |
| `--bubble-out-border` | Outgoing bubble border color | `rgba(99, 140, 255, 0.34)` |
| `--border` | Subtle divider lines | `rgba(255, 255, 255, 0.075)` |
| `--border-strong` | Stronger card & modal borders | `rgba(255, 255, 255, 0.14)` |
| `--text-1` | Primary text color | `#eef1f7` |
| `--text-2` | Secondary text / subtitles | `#9ba3b5` |
| `--text-3` | Muted timestamps & hints | `#666e80` |
| `--font-size` | Message & UI base font size | `14px` |
| `--font-family` | Interface & chat font stack | `"Inter", sans-serif` |
| `--bubble-radius` | Message bubble corner roundness | `15px` |
| `--sidebar-width` | Conversation sidebar width | `292px` |
| `--msg-max-width` | Max width percentage of message columns | `86%` |
| `--msg-gap` | Vertical spacing between message groups | `10px` |
| `--msg-tight` | Vertical spacing between consecutive messages from the same sender | `5px` |

---

## 2. Common UI Selectors

| Selector | Targets |
| :--- | :--- |
| `.rail` | Left icon rail |
| `.sidebar` | Conversation list panel |
| `.chat-header` | Top conversation header bar |
| `.timeline` | Scrollable chat background area |
| `.msg-group` | Single message row |
| `.msg-group.outgoing .bubble` | Your sent message bubbles |
| `.msg-group:not(.outgoing) .bubble` | Received message bubbles |
| `.md-body` | Rendered Markdown text inside bubbles & reader |
| `.reaction-chip` | Emoji reaction pills under messages |
| `.composer-box` | Bottom message input bar |
| `.inspector` | Right-hand Shared & Info drawer |

---

## 3. Copy-Paste Custom CSS Recipes

### Wallpaper Background Behind Chat
> **Tip:** You can also pick any local image directly under **Settings → Appearance → Chat wallpaper** with a built-in dim slider — no CSS required.

If you prefer Custom CSS, both `https://` URLs and local Windows paths (`C:\...`) are supported (`v0.8.5+` automatically resolves local paths):
```css
.timeline {
  background-image: linear-gradient(rgba(12, 14, 20, 0.65), rgba(12, 14, 20, 0.65)),
    url("C:\Users\you\Pictures\wallpaper.jpg");
  background-size: cover;
  background-position: center;
}
```

### Glassmorphic Bubbles & Composer
```css
.bubble, .composer-box {
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
}
```

### Compact High-Contrast Outgoing Bubbles
```css
.msg-group.outgoing .bubble {
  background: var(--accent);
  color: #ffffff;
  border-color: transparent;
}
```

---

## 4. Shareable Theme JSON Schema

Click **Copy Theme JSON** in **Settings → Account & Advanced** to export your current setup, or copy a JSON object like the one below and click **Import Theme JSON**:

```json
{
  "theme": "catppuccin",
  "accent": "#cba6f7",
  "outgoingColor": "",
  "chatPattern": "dots",
  "chatWallpaper": "",
  "wallpaperDim": 55,
  "fontFamily": "sans",
  "chatStyle": "bubbles",
  "density": "comfortable",
  "fontSize": 14,
  "bubbleRadius": 16,
  "sidebarWidth": 292,
  "messageMaxWidth": 86,
  "showAvatars": true,
  "use24Hour": false,
  "customCss": ""
}
```

### Valid Option Values
- **`theme`**: `"obsidian"`, `"midnight"`, `"warm"`, `"nord"`, `"rosepine"`, `"catppuccin"`, `"tokyonight"`, `"dracula"`, `"gruvbox"`, `"forest"`, `"light"`, `"latte"`, `"solarized"`, `"sakura"`
- **`chatPattern`**: `"none"`, `"dots"`, `"grid"`, `"diagonal"`, `"gradient"`
- **`fontFamily`**: `"system"`, `"sans"`, `"mono"`, `"serif"`
- **`chatStyle`**: `"bubbles"`, `"thread"`
- **`density`**: `"compact"`, `"comfortable"`, `"cozy"`
- **`fontSize`**: `12`–`18`
- **`bubbleRadius`**: `6`–`22`
- **`sidebarWidth`**: `240`–`360`
- **`messageMaxWidth`**: `55`–`100`
- **`chatWallpaper`**: local image path (e.g. `"C:\\Users\\you\\Pictures\\wallpaper.jpg"`) or `""`
- **`wallpaperDim`**: `0`–`90` (dim overlay percentage)
