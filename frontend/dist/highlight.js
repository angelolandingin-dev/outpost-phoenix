/* Code block highlighter: vendored highlight.js + Discord-style ANSI SGR blocks.
 *
 * Plain IIFE, zero runtime network calls. Delegates programming/markup/diff/ini
 * languages to window.hljs (same engine Discord uses), handles ```ansi SGR color
 * escapes directly, and covers Discord's ```fix and ```log shorthands.
 *
 * window.OutpostHighlight.highlight(code, lang) -> HTML string
 */
(function () {
  const MAX_HIGHLIGHT_LEN = 50000;

  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function span(cls, text) {
    return `<span class="${cls}">${esc(text)}</span>`;
  }

  // Supports raw ESC (\x1b[...m) and typed escape notations (\u001b[, \x1b[, \033[, \e[)
  // so ANSI coloring works both when pasted with real ESC bytes and when typed over XML.
  const ANSI_RE = /(?:\x1b|\\u001[bB]|\\x1[bB]|\\033|\\e)\[([0-9;]*)m/g;

  function highlightAnsi(code) {
    let out = "";
    let lastIdx = 0;
    let bold = false;
    let underline = false;
    let fg = 0;
    let bg = 0;

    function emit(chunk) {
      if (!chunk) return;
      const classes = [];
      if (bold) classes.push("ansi-bold");
      if (underline) classes.push("ansi-underline");
      if (fg) classes.push(`ansi-fg-${fg}`);
      if (bg) classes.push(`ansi-bg-${bg}`);
      out += classes.length ? `<span class="${classes.join(" ")}">${esc(chunk)}</span>` : esc(chunk);
    }

    ANSI_RE.lastIndex = 0;
    let m;
    while ((m = ANSI_RE.exec(code)) !== null) {
      if (m.index > lastIdx) emit(code.slice(lastIdx, m.index));
      const params = m[1] === "" ? [0] : m[1].split(";").map((n) => parseInt(n, 10) || 0);
      for (const p of params) {
        if (p === 0) {
          bold = false;
          underline = false;
          fg = 0;
          bg = 0;
        } else if (p === 1) {
          bold = true;
        } else if (p === 4) {
          underline = true;
        } else if (p === 22) {
          bold = false;
        } else if (p === 24) {
          underline = false;
        } else if ((p >= 30 && p <= 37) || (p >= 90 && p <= 97)) {
          fg = p;
        } else if (p === 39) {
          fg = 0;
        } else if ((p >= 40 && p <= 47) || (p >= 100 && p <= 107)) {
          bg = p;
        } else if (p === 49) {
          bg = 0;
        }
      }
      lastIdx = ANSI_RE.lastIndex;
    }
    if (lastIdx < code.length) emit(code.slice(lastIdx));
    return out;
  }

  function highlightFix(code) {
    return code
      .split("\n")
      .map((line) => {
        const eq = line.indexOf("=");
        if (eq > 0) {
          return span("hljs-attr", line.slice(0, eq)) + "=" + span("hljs-string", line.slice(eq + 1));
        }
        return span("hljs-attr", line);
      })
      .join("\n");
  }

  const LOG_RE = /(\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?\b|\b\d{2}:\d{2}:\d{2}(?:\.\d+)?\b)|(\b(?:FATAL|CRIT(?:ICAL)?|ERROR|ERR|FAIL(?:ED)?)\b)|(\b(?:WARN(?:ING)?)\b)|(\b(?:INFO|OK|SUCCESS|PASS(?:ED)?)\b)|(\b(?:DEBUG|TRACE|VERBOSE)\b)|(\b(?:GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\b)|("(?:\\.|[^"\\])*")/g;

  function highlightLog(code) {
    let out = "";
    let last = 0;
    LOG_RE.lastIndex = 0;
    let m;
    while ((m = LOG_RE.exec(code)) !== null) {
      if (m.index > last) out += esc(code.slice(last, m.index));
      if (m[1]) out += span("hljs-comment", m[1]);
      else if (m[2]) out += span("hljs-deletion", m[2]);
      else if (m[3]) out += span("hljs-number", m[3]);
      else if (m[4]) out += span("hljs-addition", m[4]);
      else if (m[5]) out += span("hljs-meta", m[5]);
      else if (m[6]) out += span("hljs-keyword", m[6]);
      else if (m[7]) out += span("hljs-string", m[7]);
      last = LOG_RE.lastIndex;
    }
    if (last < code.length) out += esc(code.slice(last));
    return out;
  }

  const EXTRA_ALIASES = {
    "c#": "csharp",
    "c++": "cpp",
    jsonc: "json",
    ps1: "bash",
    powershell: "bash",
    pwsh: "bash",
    bat: "bash",
    cmd: "bash",
    dockerfile: "bash",
    docker: "bash",
    env: "ini",
    conf: "ini",
    cfg: "ini",
    xaml: "xml",
  };

  function highlight(code, rawLang) {
    const str = String(code == null ? "" : code);
    if (!str || str.length > MAX_HIGHLIGHT_LEN) return esc(str);

    const lang = String(rawLang || "").trim().toLowerCase();
    if (!lang) return esc(str);
    if (lang === "ansi") return highlightAnsi(str);
    if (lang === "fix") return highlightFix(str);
    if (lang === "log" || lang === "http") return highlightLog(str);

    const hljs = typeof window !== "undefined" ? window.hljs : null;
    if (!hljs) return esc(str);

    const resolved = hljs.getLanguage(lang) ? lang : EXTRA_ALIASES[lang];
    if (!resolved || !hljs.getLanguage(resolved)) return esc(str);

    try {
      return hljs.highlight(str, { language: resolved, ignoreIllegals: true }).value;
    } catch {
      return esc(str);
    }
  }

  if (typeof window !== "undefined") {
    window.OutpostHighlight = { highlight };
  }
  if (typeof module !== "undefined" && module.exports) {
    module.exports = { highlight };
  }
})();
