(() => {
  'use strict';

  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));

  // Unified 16px stroke-1.5 SVG icon library (zero emoji)
  const SVG_PATHS = {
    users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
    shield: '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="m9 12 2 2 4-4"/>',
    alert: '<path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>',
    activity: '<polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>',
    sliders: '<line x1="4" y1="21" x2="4" y2="14"/><line x1="4" y1="10" x2="4" y2="3"/><line x1="12" y1="21" x2="12" y2="12"/><line x1="12" y1="8" x2="12" y2="3"/><line x1="20" y1="21" x2="20" y2="16"/><line x1="20" y1="12" x2="20" y2="3"/><line x1="2" y1="14" x2="6" y2="14"/><line x1="10" y1="8" x2="14" y2="8"/><line x1="18" y1="16" x2="22" y2="16"/>',
    smartphone: '<rect width="14" height="20" x="5" y="2" rx="2" ry="2"/><path d="M12 18h.01"/>',
    palette: '<circle cx="13.5" cy="6.5" r=".5" fill="currentColor"/><circle cx="17.5" cy="10.5" r=".5" fill="currentColor"/><circle cx="8.5" cy="7.5" r=".5" fill="currentColor"/><circle cx="6.5" cy="12.5" r=".5" fill="currentColor"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.926 0 1.648-.746 1.648-1.688 0-.437-.18-.835-.437-1.125-.29-.289-.438-.652-.438-1.125a1.64 1.64 0 0 1 1.668-1.668h1.996c3.051 0 5.555-2.503 5.555-5.554C21.965 6.012 17.461 2 12 2z"/>',
    database: '<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/>',
    lock: '<rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>',
    power: '<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>',
    'chevrons-up-down': '<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>',
    moon: '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
    monitor: '<rect width="20" height="14" x="2" y="3" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/>',
    upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/>',
    'check-circle': '<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>',
    'alert-triangle': '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    'x-circle': '<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>',
    'qr-code': '<rect width="5" height="5" x="3" y="3" rx="1"/><rect width="5" height="5" x="16" y="3" rx="1"/><rect width="5" height="5" x="3" y="16" rx="1"/><path d="M21 16h-3a2 2 0 0 0-2 2v3"/><path d="M21 21v.01"/><path d="M12 7v3a2 2 0 0 1-2 2H7"/><path d="M3 12h.01"/><path d="M12 3h.01"/><path d="M12 16v.01"/><path d="M16 12h1"/><path d="M21 12v.01"/><path d="M12 21v-1"/>',
    terminal: '<polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/>',
    plug: '<path d="M12 22v-5"/><path d="M9 8V2"/><path d="M15 8V2"/><path d="M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8Z"/>',
    layers: '<polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 17 12 22 22 17"/><polyline points="2 12 12 17 22 12"/>',
    'refresh-cw': '<polyline points="23 4 23 10 17 10"/><polyline points="1 20 1 14 7 14"/><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/>',
    cloud: '<path d="M17.5 19H9a7 7 0 1 1 6.71-9h1.79a4.5 4.5 0 1 1 0 9Z"/>',
    laptop: '<rect width="18" height="12" x="3" y="4" rx="2"/><line x1="2" y1="20" x2="22" y2="20"/>',
    compass: '<circle cx="12" cy="12" r="10"/><polygon points="16.24 7.76 14.12 14.12 7.76 16.24 9.88 9.88 16.24 7.76"/>',
    sparkles: '<path d="m12 3-1.9 5.8a2 2 0 0 1-1.3 1.3L3 12l5.8 1.9a2 2 0 0 1 1.3 1.3L12 21l1.9-5.8a2 2 0 0 1 1.3-1.3L21 12l-5.8-1.9a2 2 0 0 1-1.3-1.3Z"/>',
  };

  function hydrateIcons(root = document) {
    root.querySelectorAll('.nav-ico[data-icon]').forEach((el) => {
      const p = SVG_PATHS[el.dataset.icon];
      if (!p) return;
      el.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${p}</svg>`;
    });
  }

  let statusData = null;
  let accountsData = null;
  let remoteData = null;
  let currentTab = 'accounts';
  let currentNetSub = 'proxy';
  let currentIntSub = 'products';
  let currentDetailName = null;
  let lastDetailView = null;
  let pacEnabled = false;
  let pendingConfirm = {};
  let gatewayRestarting = false;
  let prevGateOpen = null;
  let editingSide = 'dark';
  let editingSidePinned = false;
  let pairCountdownTimer = null;

  // PeaceClaude Bold Color Palettes (6 Light + 6 Dark) + Backward-compatible Alias Maps
  const LIGHT_PRESETS = {
    paper: { name: '极简陶土白', desc: '暖白纸张画布配高辨识陶土朱红强调', accent: '#d94826', bg: '#faf6f1', text: '#1c1612' },
    linen: { name: '日光琥珀金', desc: '明亮金杏暖调纸底配浓郁鎏金焦糖焦点', accent: '#c25e00', bg: '#fbf3df', text: '#241908' },
    frost: { name: '冰川电钴蓝', desc: '澄净冰川蓝底配鲜明电光深钴蓝焦点', accent: '#1d4ed8', bg: '#eaf3ff', text: '#0f1b33' },
    stone: { name: '薄荷翡翠绿', desc: '清爽松荷冷白表面配明快翡翠绿强调', accent: '#047857', bg: '#e8f7f2', text: '#0d241e' },
    chalk: { name: '樱花洋红白', desc: '轻樱粉白底色配大胆洋红莓果色读数', accent: '#be185d', bg: '#fdf0f6', text: '#29101e' },
    porcelain: { name: '熏衣草雾紫', desc: '柔雾紫丁香浅底配醒目皇家鸢尾紫点缀', accent: '#6d28d9', bg: '#f2eeff', text: '#1d1433' },
  };
  const DARK_PRESETS = {
    obsidian: { name: '熔岩黑曜石', desc: '深邃火山石墨工作台配炽热熔岩橙红按钮', accent: '#ff6b3d', bg: '#141112', text: '#f5efea' },
    midnight: { name: '深海赛博青', desc: '深邃远洋海渊蓝底配高能霓虹电光青', accent: '#00d2ff', bg: '#061523', text: '#e6f4ff' },
    slate: { name: '电光蓝宝石', desc: '夜空蓝灰晶岩表面配极光靛蓝高对比信号', accent: '#6366f1', bg: '#0e1226', text: '#eef2ff' },
    amber: { name: '黑金琥珀夜', desc: '复古黑金爵士夜台配耀眼流金琥珀指针', accent: '#f59e0b', bg: '#1a140b', text: '#fbf0d9' },
    moss: { name: '森野极光绿', desc: '静谧黑森林幽绿暗底配高纯度极光翠绿', accent: '#10b981', bg: '#081c15', text: '#e6faf2' },
    plum: { name: '霓虹紫魅夜', desc: '赛博紫水晶暗曜背景配炫目霓虹紫红焦点', accent: '#e879f9', bg: '#170b24', text: '#f5ecff' },
  };
  const SURFACE_TEXTURES = [
    { id: 'none', name: '纯净素面', desc: '无纹理叠加，极致干净清晰' },
    { id: 'glass', name: '炫彩毛玻璃', desc: '半透明模糊面板配极光渐变底' },
    { id: 'droplets', name: '微晶水珠', desc: '晶莹微露水珠点缀不挡读数' },
    { id: 'wood', name: '温润木质', desc: '柔和自然横向原木年轮纹理' },
    { id: 'marble', name: '天然大理石', desc: '淡雅石材脉络矿物光泽底纹' },
    { id: 'linen-weave', name: '亚麻经纬', desc: '细腻暖织布经纬暗纹质感' },
  ];
  const ANIMAL_AVATARS = [
    { id: 'tiger', label: '眼镜虎' },
    { id: 'lion', label: '金狮' },
    { id: 'eagle', label: '苍鹰' },
    { id: 'fox', label: '赤狐' },
    { id: 'panda', label: '熊猫' },
    { id: 'shiba', label: '柴犬' },
    { id: 'owl', label: '枭鹫' },
    { id: 'koala', label: '考拉' },
    { id: 'wolf', label: '银狼' },
  ];
  const ANIMAL_AVATAR_MAP = Object.fromEntries(ANIMAL_AVATARS.map((x) => [x.id, x]));
  function resolveAvatarID(a) {
    if (a && a.avatar_id && ANIMAL_AVATAR_MAP[a.avatar_id]) return a.avatar_id;
    const key = String((a && a.name) || 'default');
    if (key === 'default') return 'tiger';
    let h = 0;
    for (let i = 0; i < key.length; i += 1) h = (h * 31 + key.charCodeAt(i)) >>> 0;
    return ANIMAL_AVATARS[h % ANIMAL_AVATARS.length].id;
  }
  function avatarMediaHTML(a) {
    const id = resolveAvatarID(a);
    const label = ANIMAL_AVATAR_MAP[id]?.label || '头像';
    return `<img class="avatar-img" src="/avatars/${esc(id)}.png" alt="${esc(label)}" />`;
  }
  const LEGACY_LIGHT_MAP = {
    codex: 'paper', graphite: 'paper', warm: 'linen', solarized: 'linen', 'vscode-modern': 'frost', evergreen: 'stone',
  };
  const LEGACY_DARK_MAP = {
    graphite: 'obsidian', ayu: 'amber', codex: 'slate', ink: 'midnight', solarized: 'amber', 'vscode-modern': 'slate',
  };

  let appearanceState = {
    theme_mode: 'dark',
    preset_light: 'paper',
    preset_dark: 'obsidian',
    surface_texture: 'none',
    custom_light: null,
    custom_dark: null,
    saved_themes: [],
    active_saved_theme: '',
    ui_font: '',
    code_font: '',
    ui_font_size: 14,
    code_font_size: 12,
  };

  function toast(msg, kind = 'ok', onClick = null) {
    const el = $('toast');
    el.textContent = msg;
    el.className = `toast ${kind || 'ok'}${onClick ? ' clickable' : ''}`;
    el.onclick = onClick ? () => { el.classList.add('hidden'); onClick(); } : null;
    clearTimeout(toast._t);
    toast._t = setTimeout(() => el.classList.add('hidden'), 4500);
  }

  // 切换当前使用账号后：若已接入的 Orca / T3 Code 正在运行，提示到「工作台接入」同步
  function notifySyncResults(r, okMsg) {
    const need = (r && Array.isArray(r.sync_results) ? r.sync_results : []).filter((x) => x && x.needs_restart);
    if (!need.length) { if (okMsg) toast(okMsg, 'ok'); return; }
    const names = need.map((x) => INT_CLIENT_NAMES[x.client] || x.client).join('/');
    toast(`已切换账号，${names} 正在运行，请到「工作台接入」同步当前档案`, 'warn', () => switchTab('integrations', 'workbench'));
  }

  async function withBtnBusy(btn, busyText, fn) {
    if (!btn || btn.disabled) return;
    const orig = btn.textContent;
    btn.disabled = true;
    if (busyText) btn.textContent = busyText;
    try {
      return await fn();
    } catch (e) {
      toast(e?.message || '操作失败', 'err');
      if (busyText) btn.textContent = orig;
    } finally {
      btn.disabled = false;
      // Preserve updated state label (e.g. from renderStatus / renderPACStatus) if fn changed it.
      if (busyText && btn.textContent === busyText) {
        btn.textContent = orig;
      }
    }
  }

  async function api(url, opts = {}) {
    const res = await fetch(url, {
      headers: { 'Content-Type': 'application/json' },
      ...opts,
    });
    const text = await res.text();
    let data = {};
    try { data = text ? JSON.parse(text) : {}; } catch { data = { raw: text }; }
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
    return data;
  }

  const fmtTime = (iso) => {
    if (!iso) return '—';
    const d = new Date(iso);
    return Number.isNaN(d.getTime()) ? String(iso) : d.toLocaleTimeString('zh-CN', { hour12: false });
  };
  const fmtDate = (iso) => {
    if (!iso) return '—';
    const d = new Date(iso);
    return Number.isNaN(d.getTime()) ? String(iso) : d.toISOString().slice(0, 10);
  };
  const fmtBytes = (n) => {
    if (!n) return '0 B';
    if (n < 1024) return n + ' B';
    if (n < 1024 * 1024) return (n / 1024).toFixed(1) + ' KB';
    if (n < 1024 * 1024 * 1024) return (n / (1024 * 1024)).toFixed(1) + ' MB';
    return (n / (1024 * 1024 * 1024)).toFixed(2) + ' GB';
  };

  // --- Color Math Helpers ---
  function hexToRgb(hex) {
    const m = /^#([0-9a-f]{6})$/i.exec((hex || '').trim());
    if (!m) return null;
    const n = parseInt(m[1], 16);
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
  }
  function mixHex(h1, h2, ratio) {
    const a = hexToRgb(h1), b = hexToRgb(h2);
    if (!a || !b) return h1;
    const c = a.map((v, i) => Math.round(v * (1 - ratio) + b[i] * ratio));
    return '#' + c.map((v) => v.toString(16).padStart(2, '0')).join('');
  }
  function luminance(hex) {
    const rgb = hexToRgb(hex);
    if (!rgb) return 0;
    const [r, g, b] = rgb.map((v) => {
      const s = v / 255;
      return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  }
  function rgbaStr(hex, alpha) {
    const rgb = hexToRgb(hex);
    return rgb ? `rgba(${rgb[0]}, ${rgb[1]}, ${rgb[2]}, ${alpha})` : `rgba(255,255,255,${alpha})`;
  }

  function normalizePresetKey(side, key) {
    if (side === 'light') {
      const mapped = LEGACY_LIGHT_MAP[key] || key;
      return LIGHT_PRESETS[mapped] ? mapped : 'paper';
    }
    const mapped = LEGACY_DARK_MAP[key] || key;
    return DARK_PRESETS[mapped] ? mapped : 'obsidian';
  }

  function resolveEffectiveThemeColors(side) {
    const isLight = side === 'light';
    const presets = isLight ? LIGHT_PRESETS : DARK_PRESETS;
    const presetKey = normalizePresetKey(side, isLight ? appearanceState.preset_light : appearanceState.preset_dark);
    const base = presets[presetKey] || (isLight ? LIGHT_PRESETS.paper : DARK_PRESETS.obsidian);
    const ov = isLight ? appearanceState.custom_light : appearanceState.custom_dark;
    return {
      presetKey,
      name: base.name,
      desc: base.desc,
      accent: (ov && ov.accent) || base.accent,
      bg: (ov && ov.bg) || base.bg,
      text: (ov && ov.text) || base.text,
      isCustom: !!(ov && (ov.accent || ov.bg || ov.text)),
    };
  }

  function resolvedMode() {
    if (appearanceState.theme_mode === 'system') {
      return window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
    }
    return appearanceState.theme_mode === 'light' ? 'light' : 'dark';
  }

  function applyAppearance(app) {
    if (app) appearanceState = { ...appearanceState, ...app };
    if (!SURFACE_TEXTURES.some((t) => t.id === appearanceState.surface_texture)) {
      appearanceState.surface_texture = 'none';
    }
    const mode = resolvedMode();
    if (!editingSidePinned) editingSide = mode;
    const isLight = mode === 'light';
    document.documentElement.dataset.theme = mode;
    document.documentElement.dataset.texture = appearanceState.surface_texture || 'none';

    const c = resolveEffectiveThemeColors(mode);
    const root = document.documentElement.style;
    root.setProperty('--bg', c.bg);
    root.setProperty('--text', c.text);
    root.setProperty('--accent', c.accent);
    root.setProperty('--accent-soft', rgbaStr(c.accent, isLight ? 0.14 : 0.17));
    root.setProperty('--accent-ink', luminance(c.accent) > 0.45 ? '#111111' : '#ffffff');
    root.setProperty('--theme-glow-1', rgbaStr(c.accent, isLight ? 0.16 : 0.24));
    root.setProperty('--theme-glow-2', rgbaStr(c.accent, isLight ? 0.08 : 0.13));

    if (isLight) {
      const card = mixHex(c.bg, '#ffffff', 0.72);
      const deep = mixHex(c.bg, c.accent, 0.06);
      const subtle = mixHex(c.bg, c.accent, 0.08);
      root.setProperty('--surface-deep', deep);
      root.setProperty('--bg-elev', deep);
      root.setProperty('--bg-card', card);
      root.setProperty('--bg-subtle', subtle);
      root.setProperty('--glass-surface', 'rgba(255, 255, 255, 0.68)');
      root.setProperty('--glass-border', rgbaStr(c.accent, 0.22));
      root.setProperty('--text-sec', mixHex(c.text, c.bg, 0.28));
      root.setProperty('--muted', mixHex(c.text, c.bg, 0.44));
      root.setProperty('--border', rgbaStr(c.text, 0.10));
      root.setProperty('--border-strong', rgbaStr(c.text, 0.18));
    } else {
      const deep = mixHex(c.bg, '#000000', 0.30);
      const card = mixHex(c.bg, '#ffffff', 0.05);
      const subtle = mixHex(c.bg, c.accent, 0.09);
      root.setProperty('--surface-deep', deep);
      root.setProperty('--bg-elev', mixHex(c.bg, c.accent, 0.04));
      root.setProperty('--bg-card', card);
      root.setProperty('--bg-subtle', subtle);
      root.setProperty('--glass-surface', rgbaStr(mixHex(c.bg, '#ffffff', 0.12), 0.56));
      root.setProperty('--glass-border', rgbaStr(c.accent, 0.25));
      root.setProperty('--text-sec', mixHex(c.text, c.bg, 0.28));
      root.setProperty('--muted', mixHex(c.text, c.bg, 0.45));
      root.setProperty('--border', rgbaStr(c.text, 0.10));
      root.setProperty('--border-strong', rgbaStr(c.text, 0.19));
    }

    root.setProperty('--ui-font', appearanceState.ui_font || '-apple-system, BlinkMacSystemFont, "SF Pro Text", "PingFang SC", "Helvetica Neue", sans-serif');
    root.setProperty('--code-font', appearanceState.code_font || 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace');
    root.setProperty('--ui-size', (appearanceState.ui_font_size || 14) + 'px');
    root.setProperty('--code-size', (appearanceState.code_font_size || 12) + 'px');

    try { localStorage.setItem('peaceclaude_appearance', JSON.stringify(appearanceState)); } catch {}
    renderAppearanceUI();
  }

  let saveAppTimer = null;
  function saveAppearanceDebounced() {
    applyAppearance();
    clearTimeout(saveAppTimer);
    saveAppTimer = setTimeout(async () => {
      try {
        await api('/api/appearance/update', { method: 'POST', body: JSON.stringify(appearanceState) });
      } catch {}
    }, 220);
  }

  function renderAppearanceUI() {
    $('app-theme-mode-seg')?.querySelectorAll('button[data-mode]').forEach((b) => {
      b.classList.toggle('active', b.dataset.mode === appearanceState.theme_mode);
    });
    $('quick-theme-seg')?.querySelectorAll('button[data-qmode]').forEach((b) => {
      b.classList.toggle('active', b.dataset.qmode === appearanceState.theme_mode);
    });
    $('edit-side-seg')?.querySelectorAll('button[data-eside]').forEach((b) => {
      b.classList.toggle('active', b.dataset.eside === editingSide);
    });

    const curSide = resolvedMode();
    const isEditingActive = editingSide === curSide;
    if ($('stage-active-hint')) {
      $('stage-active-hint').textContent = isEditingActive ? '当前正激活此配色' : '编辑非当前激活方案中';
    }
    if ($('inspector-side-desc')) {
      $('inspector-side-desc').textContent = editingSide === 'light'
        ? '点击色板立即写入浅色方案'
        : '点击色板立即写入深色方案';
    }

    const c = resolveEffectiveThemeColors(editingSide);
    const isLight = editingSide === 'light';
    const tex = appearanceState.surface_texture || 'none';
    const sideBg = tex === 'glass'
      ? (isLight ? 'rgba(255, 255, 255, 0.56)' : rgbaStr(mixHex(c.bg, '#ffffff', 0.08), 0.56))
      : (isLight ? mixHex(c.bg, c.accent, 0.06) : mixHex(c.bg, '#000000', 0.30));
    const cardBg = tex === 'glass'
      ? (isLight ? 'rgba(255, 255, 255, 0.72)' : rgbaStr(mixHex(c.bg, '#ffffff', 0.14), 0.52))
      : (isLight ? mixHex(c.bg, '#ffffff', 0.74) : mixHex(c.bg, '#ffffff', 0.055));
    const trackBg = isLight ? mixHex(c.bg, '#000000', 0.08) : mixHex(c.bg, '#ffffff', 0.09);
    const lineCol = rgbaStr(c.text, tex === 'glass' ? 0.16 : 0.11);

    // Paint Live Miniature PeaceClaude Instrument Canvas
    const stage = $('live-theme-stage');
    if (stage) {
      stage.dataset.texture = tex;
      stage.style.backgroundColor = c.bg;
      stage.style.backgroundImage = `radial-gradient(ellipse 360px 180px at 82% -10%, ${rgbaStr(c.accent, isLight ? 0.2 : 0.28)}, transparent 70%)`;
      stage.style.color = c.text;
      stage.style.fontFamily = appearanceState.ui_font || 'var(--ui-font)';
      stage.style.fontSize = (appearanceState.ui_font_size || 14) + 'px';
      $('stage-mini-sidebar').style.background = sideBg;
      $('stage-mini-sidebar').style.borderRightColor = lineCol;
      $('stage-brand-dot').style.background = c.accent;
      $('stage-nav-active').style.background = cardBg;
      $('stage-mini-rail').style.borderBottomColor = lineCol;
      $('stage-mini-btn').style.background = c.accent;
      $('stage-mini-btn').style.color = luminance(c.accent) > 0.45 ? '#111111' : '#ffffff';
      $('stage-mini-card').style.background = cardBg;
      $('stage-mini-card').style.borderColor = lineCol;
      $('stage-mini-track').style.background = trackBg;
      $('stage-mini-fill').style.background = c.accent;

      const sem = $('stage-semantic-strip');
      if (sem) {
        sem.style.background = cardBg;
        sem.style.borderColor = lineCol;
        const spans = sem.querySelectorAll(':scope > span');
        if (spans[0]) spans[0].style.color = isLight ? '#16a34a' : '#4cc38a';
        if (spans[1]) spans[1].style.color = isLight ? '#b45309' : '#f5b849';
        if (spans[2]) spans[2].style.color = isLight ? '#dc2626' : '#f87171';
      }
      const codeEl = $('stage-code-sample');
      if (codeEl) {
        codeEl.style.background = sideBg;
        codeEl.style.borderColor = lineCol;
        codeEl.style.color = mixHex(c.text, c.bg, 0.25);
        codeEl.style.fontFamily = appearanceState.code_font || 'var(--code-font)';
        codeEl.style.fontSize = (appearanceState.code_font_size || 12) + 'px';
      }
    }

    // Swatch Grid for Active Editing Side
    const grid = $('preset-swatch-grid');
    if (grid) {
      const presets = isLight ? LIGHT_PRESETS : DARK_PRESETS;
      grid.innerHTML = Object.entries(presets).map(([key, p]) => `
        <button type="button" class="swatch-card ${!c.isCustom && c.presetKey === key ? 'active' : ''}" data-preset-key="${esc(key)}">
          <div class="swatch-bar">
            <span style="background:${p.bg}"></span>
            <span style="background:${p.text}"></span>
            <span style="background:${p.accent}"></span>
          </div>
          <div class="swatch-top">
            <span class="swatch-name">${esc(p.name)}</span>
            <span class="swatch-dots">
              <span class="swatch-dot" style="background:${p.bg}"></span>
              <span class="swatch-dot" style="background:${p.text}"></span>
              <span class="swatch-dot" style="background:${p.accent}"></span>
            </span>
          </div>
          <span class="swatch-desc">${esc(p.desc)}</span>
        </button>`).join('');
    }

    // Surface Texture Picker Grid
    const texGrid = $('texture-picker-grid');
    if (texGrid) {
      texGrid.innerHTML = SURFACE_TEXTURES.map((t) => `
        <button type="button" class="texture-card ${tex === t.id ? 'active' : ''}" data-texture-key="${esc(t.id)}">
          <div class="texture-preview tex-${esc(t.id)}"></div>
          <span class="texture-card-name">${esc(t.name)}</span>
          <span class="texture-card-desc">${esc(t.desc)}</span>
        </button>`).join('');
    }

    // Color Inspector Inputs
    if ($('pick-side-accent')) $('pick-side-accent').value = c.accent;
    if ($('hex-side-accent') && document.activeElement !== $('hex-side-accent')) $('hex-side-accent').value = c.accent;
    if ($('pick-side-bg')) $('pick-side-bg').value = c.bg;
    if ($('hex-side-bg') && document.activeElement !== $('hex-side-bg')) $('hex-side-bg').value = c.bg;
    if ($('pick-side-text')) $('pick-side-text').value = c.text;
    if ($('hex-side-text') && document.activeElement !== $('hex-side-text')) $('hex-side-text').value = c.text;
    if ($('side-custom-label')) {
      $('side-custom-label').textContent = c.isCustom ? `已微调自定义色值 · ${c.name}` : `预设 · ${c.name}`;
    }

    if ($('select-ui-font')) $('select-ui-font').value = appearanceState.ui_font || '';
    if ($('select-code-font')) $('select-code-font').value = appearanceState.code_font || '';
    if ($('select-ui-size')) $('select-ui-size').value = String(appearanceState.ui_font_size || 14);
    if ($('select-code-size')) $('select-code-size').value = String(appearanceState.code_font_size || 12);
  }

  // --- Navigation & Subtabs ---
  function switchNetSub(sub) {
    currentNetSub = sub === 'policy' ? 'policy' : 'proxy';
    $('net-subtabs')?.querySelectorAll('button[data-net-sub]').forEach((b) => {
      b.classList.toggle('active', b.dataset.netSub === currentNetSub);
    });
    $('sub-net-proxy')?.classList.toggle('hidden', currentNetSub !== 'proxy');
    $('sub-net-policy')?.classList.toggle('hidden', currentNetSub !== 'policy');
  }

  function switchIntSub(sub, updateHash = true) {
    const validSubs = ['products', 'workbench', 'cli'];
    currentIntSub = validSubs.includes(sub) ? sub : 'products';
    $('int-subtabs')?.querySelectorAll('button[data-int-sub]').forEach((b) => {
      const active = b.dataset.intSub === currentIntSub;
      b.classList.toggle('active', active);
      b.setAttribute('aria-selected', active ? 'true' : 'false');
    });
    validSubs.forEach((s) => {
      $(`sub-int-${s}`)?.classList.toggle('hidden', s !== currentIntSub);
    });
    document.querySelectorAll('#int-subnav-bar [data-int-actions]').forEach((box) => {
      box.classList.toggle('hidden', box.dataset.intActions !== currentIntSub);
    });
    if (updateHash && currentTab === 'integrations') {
      history.replaceState(null, '', '#integrations/' + currentIntSub);
    }
  }

  function switchTab(tab, sub) {
    if (typeof tab === 'string' && tab.includes('/')) {
      const parts = tab.split('/', 2);
      tab = parts[0];
      if (!sub && parts[1]) sub = parts[1];
    }
    if (tab === 'overview' || tab === 'profiles') tab = 'accounts';
    if (tab === 'providers') {
      tab = 'integrations';
      sub = sub || 'products';
    }
    if (tab === 'general') {
      tab = 'network';
      switchNetSub('policy');
    } else if (tab === 'settings') {
      tab = 'network';
      switchNetSub('proxy');
    }
    const valid = ['guide', 'accounts', 'integrations', 'security', 'leaks', 'capture', 'cloud', 'remote', 'appearance', 'network', 'storage', 'cli'];
    if (!valid.includes(tab)) tab = 'accounts';
    currentTab = tab;

    document.querySelectorAll('.nav-item[data-tab]').forEach((btn) => {
      btn.classList.toggle('active', btn.dataset.tab === tab);
    });
    document.querySelectorAll('.tab-panel').forEach((p) => {
      p.classList.toggle('active', p.id === `tab-${tab}`);
    });
    if (tab === 'integrations') {
      switchIntSub(sub || currentIntSub, false);
    }
    const hashTarget = tab === 'integrations' ? `${tab}/${currentIntSub}` : tab;
    history.replaceState(null, '', '#' + hashTarget);

    if (tab === 'guide') { loadGuideOverview(); }
    if (tab === 'accounts') { loadAccounts(false); loadProductsOverview(true); }
    if (tab === 'integrations') loadIntegrationsPage(false);
    if (tab === 'security') { loadDoctor(); checkBrowserFingerprint(); loadPrivacyExposure(false); }
    if (tab === 'leaks') loadLeaks();
    if (tab === 'capture') loadCaptures();
    if (tab === 'cloud') {
      if (!cloudData && statusData && statusData.cloud_sync && statusData.cloud_sync.logged_in) {
        $('cloud-login-panel')?.classList.add('hidden');
        $('cloud-profile-panel')?.classList.remove('hidden');
        $('cloud-auto-pill')?.classList.remove('hidden');
        $('btn-cloud-sync-now')?.classList.remove('hidden');
        $('cloud-adv-menu-wrap')?.classList.remove('hidden');
        if ($('cloud-summary-line')) $('cloud-summary-line').textContent = `正在读取 @${statusData.cloud_sync.login || ''} 的多机同步状态…`;
      }
      loadCloud();
    }
    if (tab === 'remote') loadRemote();
    if (tab === 'network') { loadNativeBrowsers(); loadBrowserRouter(); }
    if (tab === 'appearance') renderAppearanceUI();
    if (tab === 'storage') loadProductsOverview(false);
    if (typeof renderGlobalActionBar === 'function') renderGlobalActionBar();
  }

  // --- Status, Bottom-Left Dock Tray & Lock Overlay ---
  function renderStatus(s) {
    statusData = s;
    const g = s.gate || {};
    const onb = s.onboarding || null;
    latestOnboarding = onb;
    const isNeedsSetup = !!(onb && onb.needs_setup && !g.open);
    const banner = $('gate-banner');
    banner.dataset.state = g.open ? 'open' : (isNeedsSetup ? 'setup' : 'locked');
    $('gate-dot').className = 'status-dot ' + (g.open ? 'ok' : (isNeedsSetup ? 'warn' : 'bad'));
    $('gate-pill-text').textContent = g.open ? '静态出口放行' : (isNeedsSetup ? '待配置静态出口' : '门禁已锁定');

    const ip = (g.last_good && g.last_good.egress_ip) || (g.last_probe && g.last_probe.egress_ip) || '—';
    const geo = g.last_good && g.last_good.country ? `${g.last_good.country} · ${g.last_good.city || ''}` : '—';
    const expected = s.config?.egress?.expected_ip;
    const ipDisplay = expected && ip !== expected ? `${ip} (!=${expected})` : ip;
    const tzOnly = g.effective_timezone || '—';
    const langOnly = g.effective_language || 'en-US';
    const tzFull = `${tzOnly} · ${langOnly}`;
    $('hero-ip').textContent = ipDisplay;
    if ($('hero-ip-wrap')) $('hero-ip-wrap').title = `当前静态出口 IP：${ipDisplay}`;
    $('hero-geo').textContent = geo;
    if ($('hero-geo-wrap')) $('hero-geo-wrap').title = `出口节点：${geo}`;
    $('hero-tz').textContent = tzOnly;
    if ($('hero-tz-wrap')) $('hero-tz-wrap').title = `隔离时区与语言：${tzFull}`;
    $('hero-streams').textContent = String(g.active_streams ?? 0);
    if ($('hero-streams-wrap')) $('hero-streams-wrap').title = `当前活跃受护流 / SSE 连接数：${g.active_streams ?? 0}`;
    if ($('hero-probe-meta')) {
      const lp = g.last_probe || {};
      if (lp.checked_at) {
        const ms = Number(lp.latency_ms || 0);
        const latShort = ms > 0 ? (ms >= 1000 ? ` · ${(ms / 1000).toFixed(1)}s` : ` · ${ms}ms`) : '';
        const tFull = fmtTime(lp.checked_at);
        const tShort = String(tFull).slice(0, 5);
        $('hero-probe-meta').textContent = `${tShort}${latShort}`;
        $('hero-probe-meta').title = `最近出口校验：${tFull}${ms > 0 ? ` · 延迟 ${ms}ms` : ''}`;
      } else {
        $('hero-probe-meta').textContent = '待校验';
        $('hero-probe-meta').title = '等待首次静态出口校验';
      }
    }

    if (s.cloud_sync && $('nav-cloud-badge')) {
      const cs = s.cloud_sync;
      if (!cs.logged_in) {
        $('nav-cloud-badge').textContent = '未连';
      } else if ((cs.devices_count || 0) === 0) {
        $('nav-cloud-badge').textContent = '待同步';
      } else if (cs.conflicts > 0) {
        $('nav-cloud-badge').textContent = `${cs.devices_count}机·${cs.conflicts}!`;
      } else {
        $('nav-cloud-badge').textContent = `${cs.devices_count}机`;
      }
    }
    const alertEl = $('gate-alert');
    const diag = onb?.diagnosis || null;
    renderOnboardingBanner(onb, g.open);
    if (!g.open && diag && diag.code !== 'ok') {
      renderGateAlertStructured(alertEl, diag);
    } else if (!g.open && g.lock_reason) {
      alertEl.dataset.severity = 'error';
      alertEl.innerHTML = `<div class="gate-alert-main"><div class="gate-alert-title">已阻断受护 AI 请求</div><div class="gate-alert-desc">${esc(g.lock_reason)}</div></div>`;
      alertEl.classList.remove('hidden');
    } else if ((s.direct_leaks_count || 0) > 0) {
      alertEl.dataset.severity = 'warn';
      alertEl.innerHTML = `<div class="gate-alert-main"><div class="gate-alert-title">检测到 ${esc(String(s.direct_leaks_count))} 个宿主机直连 Anthropic Socket</div><div class="gate-alert-desc">请在「安全检测」或「泄漏审计」核对发起进程，避免暴露真实本机 IP。</div></div><div class="gate-alert-actions"><button type="button" class="btn btn-secondary btn-sm" data-gate-act="open_security">查看安全检测</button></div>`;
      alertEl.classList.remove('hidden');
    } else {
      alertEl.classList.add('hidden');
      alertEl.innerHTML = '';
    }

    const lockBtn = $('btn-lock-toggle');
    lockBtn.textContent = g.manual_lock ? '已熔断 · 点击恢复' : '紧急熔断';
    lockBtn.className = g.manual_lock ? 'btn btn-danger btn-sm' : 'btn btn-ghost btn-sm';

    let lastKnownVer = '';
    if (s.version) {
      lastKnownVer = s.version;
      try { localStorage.setItem('peaceclaude_last_version', s.version); } catch {}
    } else {
      try { lastKnownVer = localStorage.getItem('peaceclaude_last_version') || ''; } catch {}
    }
    $('version-badge').textContent = lastKnownVer ? `${lastKnownVer} · PID ${s.pid}` : `PID ${s.pid}`;
    renderSelfUpdateSummary(s.self_update || null, lastKnownVer);
    $('sb-status-dot').className = 'status-dot ' + (g.open ? 'ok' : (isNeedsSetup ? 'warn' : 'bad'));
    $('sb-gateway-status').textContent = g.open ? `已放行 · ${ip}` : (isNeedsSetup ? '待配置静态出口' : '门禁已锁定');
    const httpPort = s.config?.listen?.http_port || 18897;
    $('sb-gateway-ports').textContent = `:${httpPort}`;
    if ($('cli-http-proxy-addr')) $('cli-http-proxy-addr').textContent = `127.0.0.1:${httpPort}`;

    const hostUser = s.host_user || 'local';
    const activeAcct = (accountsData?.accounts || []).find((a) => a.active || a.name === s.active_profile);
    const activeAvatar = s.active_avatar_id || activeAcct?.avatar_id || '';
    const activeDisplay = s.active_display_name || activeAcct?.display_name || hostUser;
    $('sb-host-avatar').innerHTML = avatarMediaHTML({ name: s.active_profile || 'default', avatar_id: activeAvatar });
    $('sb-host-name').textContent = activeDisplay;
    $('sb-active-summary').textContent = `本地隔离 · @${s.active_profile || 'default'}`;

    if ($('nav-account-count')) $('nav-account-count').textContent = String(s.profiles_count || 1);
    latestRouterSummary = s.browser_router || null;
    latestPrivacySummary = s.privacy_summary || null;
    renderTempAuthGuard(s.temp_auth_guard || null);
    renderGuideHeroFromStatus(s);
    maybeAutoShowWelcomeTour(isNeedsSetup);

    const stats = s.stats || {};
    const fc = Number(stats.blocked_failclosed || 0);
    const tel = Number(stats.blocked_telemetry || 0);
    const dl = Number(s.direct_leaks_count || 0);
    $('kpi-proxied').textContent = String(stats.proxied_requests || 0);
    $('kpi-blocked-fc').textContent = String(fc);
    $('kpi-blocked-fc').className = 'kpi-value' + (fc > 0 ? ' accent-red' : '');
    $('kpi-blocked-tel').textContent = String(tel);
    $('kpi-blocked-tel').className = 'kpi-value' + (tel > 0 ? ' accent-amber' : '');
    $('kpi-direct-leaks').textContent = String(dl);
    $('kpi-direct-leaks').className = 'kpi-value' + (dl > 0 ? ' accent-red' : '');
    $('nav-leak-count').textContent = String(stats.leak_count || 0);
    $('nav-cap-count').textContent = String(stats.capture_count || 0);
    $('toggle-capture').checked = !!stats.capture_enabled;
    if ($('capture-toggle-text')) $('capture-toggle-text').textContent = stats.capture_enabled ? '抓包已开启' : '抓包已关闭';
    $('capture-toggle-pill')?.classList.toggle('is-on', !!stats.capture_enabled);

    renderVMProxy(s.vm_proxy);
    renderRules(s.rules);
    renderPACStatus(s.browser_pac);
    renderClashFallbackHint(s.clash, s.config);
    renderServiceAutostart(s.service);
    renderUpstreamRoute(s.upstream_route);
    renderStorageInfo(s.storage);
    renderCLIUpdateIndicators(s.cli_updates);
    if (typeof renderAutoHealStatus === 'function') renderAutoHealStatus(s.auto_heal, s.doctor_summary);
    populateSettings(s.config);

    const locked = !!s.ui_locked;
    $('workbench-lock-overlay').classList.toggle('hidden', !locked);
    if (locked) {
      $('lock-overlay-status').textContent = `HTTP :${s.config?.listen?.http_port || 18897} · 静态出口 ${ip} 持续守护`;
    }

    const nowOpen = !!g.open;
    if (prevGateOpen === false && nowOpen) {
      if (currentTab === 'accounts') loadAccounts(false);
      else if (currentTab === 'security') loadDoctor();
    }
    prevGateOpen = nowOpen;
    if (s.cloud_sync && s.cloud_sync.logged_in && !cloudData) {
      loadCloud();
    }
    if (typeof renderGlobalActionBar === 'function') renderGlobalActionBar();

    // 老用户启动直达核心工作台「多账号中心」（未配置静态出口的新设备仍停在总览与引导）
    if (!autoRoutedFromGuide && !userManuallyPickedTab && !rawInitialHash && explicitGuidePref !== '0' && currentTab === 'guide') {
      if (g.open && !(onb && onb.needs_setup)) {
        autoRoutedFromGuide = true;
        switchTab('accounts');
      }
    }
  }

  let autoRoutedFromGuide = false;
  let userManuallyPickedTab = false;
  let guideChecklistForceExpand = false;
  let globalActionDismissedKey = '';
  let globalActionCurrent = null;
  let explicitGuidePref = '';
  try { explicitGuidePref = localStorage.getItem('peaceclaude_skip_guide') || ''; } catch {}
  const rawInitialHash = (location.hash || '').replace(/^#/, '');

  function renderGlobalActionBar() {
    const bar = $('global-action-bar');
    const txtEl = $('global-action-text');
    const goBtn = $('btn-global-action-go');
    if (!bar || !txtEl || !goBtn) return;
    const rawCloudErr = (statusData?.cloud_sync && statusData.cloud_sync.last_error) || cloudData?.last_error || '';
    const cloudAuthExpired = !!rawCloudErr && /401|Bad credentials|token|Unauthorized/i.test(rawCloudErr);
    const cliUpdCount = Number(statusData?.cli_updates?.available_count || 0);

    let next = null;
    if (cloudAuthExpired && currentTab !== 'cloud') {
      next = {
        key: 'cloud-401',
        severity: 'warn',
        text: '账号与多机同步的 GitHub 授权已失效（401），同步已暂停。一键重新授权即可恢复，仓库与加密配置不会丢失。',
        btnText: '一键重新授权',
        action: async () => {
          switchTab('cloud');
          await loadCloud();
          await startGitHubDeviceFlow('');
        },
      };
    } else if (statusData?.cloud_sync?.egress_mismatch) {
      next = {
        key: 'cloud-egress-mismatch',
        severity: 'warn',
        text: '检测到多台 Mac 静态出口 IP 不一致，建议立即拉取云端上游配置以保持同一出口 IP。',
        btnText: '立即同步配置',
        action: async () => {
          try {
            const resp = await api('/api/cloud/sync', { method: 'POST', body: JSON.stringify({ direction: 'pull' }) });
            if (resp.status) renderCloud(resp.status);
            await refreshAll();
            toast('已拉取云端上游配置并重新检查静态出口', 'ok');
          } catch (e) {
            toast('同步配置失败: ' + e.message, 'err');
          }
        },
      };
    } else if (cliUpdCount > 0 && currentTab !== 'integrations') {
      next = {
        key: `cli-upd-${cliUpdCount}`,
        severity: 'info',
        text: `检测到 ${cliUpdCount} 个本机 AI 客户端 / CLI 有可用更新。`,
        btnText: '前往升级',
        action: async () => {
          switchTab('integrations', 'cli');
        },
      };
    }

    if (!next || globalActionDismissedKey === next.key) {
      globalActionCurrent = null;
      bar.classList.add('hidden');
      return;
    }
    globalActionCurrent = next;
    bar.dataset.severity = next.severity;
    txtEl.textContent = next.text;
    goBtn.textContent = next.btnText;
    bar.classList.remove('hidden');
  }

  $('btn-global-action-go')?.addEventListener('click', () => {
    const act = globalActionCurrent?.action;
    if (act) act();
  });
  $('btn-global-action-dismiss')?.addEventListener('click', () => {
    if (globalActionCurrent?.key) {
      globalActionDismissedKey = globalActionCurrent.key;
    }
    renderGlobalActionBar();
  });

  let latestRouterSummary = null;
  let latestPrivacySummary = null;
  let latestExposureData = null;
  let latestOnboarding = null;
  let currentWizardTab = 'direct';
  let wizardLastDetectedCountry = '';
  let welcomeAutoShown = false;
  let latestTempGuard = null;
  let tempGuardTimer = null;
  let routerStatusData = null;
  let browserRouterPollTimer = null;
  let browserRouterFocusHandler = null;
  let desktopRouterPrecheckCtx = null;

  function fmtMMSS(sec) {
    const s = Math.max(0, Math.floor(sec || 0));
    const m = Math.floor(s / 60);
    const r = s % 60;
    return `${String(m).padStart(2, '0')}:${String(r).padStart(2, '0')}`;
  }

  function renderTempAuthGuard(guard) {
    latestTempGuard = guard && guard.active ? guard : null;
    const banner = $('temp-auth-guard-banner');
    const txt = $('temp-auth-guard-text');
    if (tempGuardTimer) {
      clearInterval(tempGuardTimer);
      tempGuardTimer = null;
    }
    if (!banner || !txt || !latestTempGuard) {
      banner?.classList.add('hidden');
      return;
    }
    banner.classList.remove('hidden');
    const expiresMs = latestTempGuard.expires_at ? new Date(latestTempGuard.expires_at).getTime() : (Date.now() + (latestTempGuard.remaining_sec || 0) * 1000);
    const updateText = () => {
      const rem = Math.max(0, Math.round((expiresMs - Date.now()) / 1000));
      const prof = latestTempGuard?.profile || 'default';
      const pacNote = latestTempGuard?.previous_pac_enable ? '（系统 PAC 原先已开启）' : '，完成重登或倒计时归零后自动关闭 PAC';
      txt.textContent = `正在临时护航 ${prof} 的 Desktop 重登（剩余 ${fmtMMSS(rem)}）${pacNote}。`;
      if (rem <= 0 && tempGuardTimer) {
        clearInterval(tempGuardTimer);
        tempGuardTimer = null;
        setTimeout(() => { refreshAll(); loadAccounts(false); }, 1200);
      }
    };
    updateText();
    tempGuardTimer = setInterval(updateText, 1000);
  }

  function renderAuthTriStripHTML(acc, compact) {
    const h = acc?.auth_health || {};
    const deskState = h.desktop_state || (acc?.has_desktop_auth ? 'ok' : 'signed_out');
    const cliState = h.cli_state || (acc?.has_cli_creds ? 'ok' : 'signed_out');
    const webState = h.browser_state || 'empty';

    let deskCls = 'muted', deskLbl = compact ? 'Desktop 未登' : 'Desktop · 未登录';
    if (deskState === 'stale_relogin' || h.desktop_stale_latch) {
      deskCls = 'warn';
      deskLbl = compact ? 'Desktop 需重登' : 'Desktop · Code 需重登';
    } else if (deskState === 'ok') {
      deskCls = 'ok';
      deskLbl = compact ? 'Desktop 正常' : 'Desktop · 正常';
    }

    let cliCls = 'muted', cliLbl = compact ? 'CLI 未登' : 'CLI · 未登录';
    const cliTitle = h.cli_expire_in_text ? `CLI 凭据剩余有效期：${h.cli_expire_in_text}` : '';
    if (cliState === 'ok') {
      cliCls = 'ok';
      cliLbl = compact ? 'CLI 有效' : `CLI · 有效${h.cli_expire_in_text ? ' (' + h.cli_expire_in_text + ')' : ''}`;
    } else if (cliState === 'expired') {
      cliCls = 'bad';
      cliLbl = compact ? 'CLI 过期' : 'CLI · 已过期';
    }

    const webCls = webState === 'present' ? 'ok' : 'muted';
    const webLbl = webState === 'present'
      ? (compact ? 'Web 有会话' : '隔离 Web · 有会话')
      : (compact ? 'Web 空' : '隔离 Web · 空');

    return `<div class="auth-tri-strip ${compact ? 'compact' : ''}">
      <span class="auth-pill ${deskCls}" title="${esc(h.desktop_detail || '')}"><span class="dot"></span>${esc(deskLbl)}</span>
      <span class="auth-pill ${cliCls}" title="${esc(cliTitle)}"><span class="dot"></span>${esc(cliLbl)}</span>
      <span class="auth-pill ${webCls}" title="隔离 Chrome 会话 Cookie 与 Desktop/CLI 相互独立"><span class="dot"></span>${esc(webLbl)}</span>
    </div>`;
  }

  let pacExternalDismissed = false;
  function renderPACStatus(pac) {
    if (!pac) return;
    pacEnabled = !!pac.matches_peaceclaude;
    const tag = $('pac-status-tag');
    const btn = $('btn-toggle-pac');
    if (pacEnabled) {
      pacExternalDismissed = false;
      tag.className = 'status-tag pass';
      tag.textContent = '已开启 PAC';
      btn.textContent = '关闭浏览器 PAC';
    } else {
      tag.className = 'status-tag warn';
      tag.textContent = pac.system_pac_enabled ? '非 PeaceClaude PAC' : '未开启';
      btn.textContent = '开启浏览器 PAC';
    }
    $('pac-status-desc').textContent = pac.note || '';
    const extDisabled = !pacEnabled && !!pac.externally_disabled;
    const extBanner = $('pac-external-banner');
    if (extBanner) {
      if (extDisabled && !pacExternalDismissed) {
        if ($('pac-external-banner-text') && pac.note) {
          $('pac-external-banner-text').textContent = pac.note;
        }
        extBanner.classList.remove('hidden');
      } else {
        extBanner.classList.add('hidden');
      }
    }
    $('account-pac-warn')?.classList.toggle('hidden', pacEnabled || (extDisabled && !pacExternalDismissed));
  }

  function renderClashFallbackHint(clash, cfg) {
    const fb = cfg && cfg.shield && cfg.shield.pac_fallback_proxy ? cfg.shield.pac_fallback_proxy.trim() : '';
    const clearBtn = $('btn-clear-pac-fallback');
    if (clearBtn) {
      clearBtn.classList.toggle('hidden', !fb);
    }
    const titleEl = $('pac-fallback-title');
    const descEl = $('pac-fallback-desc');
    if (titleEl && descEl) {
      if (fb) {
        titleEl.textContent = `未受护站点经兜底代理 (${fb}; DIRECT)`;
        descEl.textContent = `企业内网与私有 IP 严格保持 DIRECT 直连；其余未受护站点经 ${fb} 转发（请确认其规则不会将 Google 等日常站点误导至静态 IP）。`;
      } else {
        titleEl.textContent = '保持本机正常网络直连 (DIRECT)';
        descEl.textContent = 'Google 登录 (accounts.google.com) · www.google.com · Chrome 更新与安全浏览 · Apple/Cloudflare · GitHub · 国内/外日常网页与内网';
      }
    }
  }

  let autostartPolicyEnabled = true;
  function renderServiceAutostart(svc) {
    if (!svc) return;
    autostartPolicyEnabled = svc.auto_start_enabled !== false;
    const tag = $('autostart-status-tag');
    const desc = $('autostart-status-desc');
    const btn = $('btn-toggle-autostart');
    if (!tag || !desc || !btn) return;
    if (!autostartPolicyEnabled) {
      tag.className = 'status-tag';
      tag.textContent = '已关闭';
      desc.textContent = `开机自启策略已关闭（${svc.launch_agent_path || '~/Library/LaunchAgents/com.peaceclaude.daemon.plist'}），当前守护进程运行于 PID ${svc.pid || '—'}。`;
      btn.textContent = '开启开机自启';
      return;
    }
    if (svc.launch_agent_installed && svc.launch_agent_valid && svc.launch_agent_loaded) {
      tag.className = 'status-tag pass';
      tag.textContent = '已注册开机自启';
      desc.textContent = `com.peaceclaude.daemon 已注册并由 launchd 托管 (PID ${svc.pid || '—'} · ${svc.launch_agent_binary || svc.launch_agent_path || ''})。`;
    } else if (svc.launch_agent_installed && svc.launch_agent_valid) {
      tag.className = 'status-tag warn';
      tag.textContent = '待激活托管';
      desc.textContent = `已写入开机项 plist（${svc.launch_agent_path || ''}），将在下次启动桌面启动器或运行 peaceclaude service ensure-autostart 时接入 launchd。`;
    } else {
      tag.className = 'status-tag warn';
      tag.textContent = '未注册开机项';
      desc.textContent = `检测到尚未注册或失效的 LaunchAgent（${svc.launch_agent_path || ''}）；点击右侧或打开桌面启动器将自动补齐注册。`;
    }
    btn.textContent = '关闭开机自启';
  }

  function renderUpstreamRoute(ur) {
    const tag = $('upstream-route-hint');
    if (!tag || !ur) return;
    if (ur.bound_physical && ur.active_interface) {
      tag.className = 'status-tag pass';
      tag.textContent = `出站 ${ur.active_interface} (已绕开 VPN)`;
      tag.title = '直连外部静态代理已绑定物理出口网卡 (IP_BOUND_IF)，不影响公司内网与飞书走 VPN';
    } else if (ur.using_fallback) {
      tag.className = 'status-tag warn';
      tag.textContent = '已回退系统路由';
      tag.title = ur.fallback_reason || '物理网卡直连失败，已自动回退系统默认路由';
    } else {
      tag.className = 'status-tag';
      tag.textContent = ur.active_interface === 'system-default' ? '系统默认路由' : (ur.active_interface || '系统路由');
      tag.title = ur.skipped_reason || '';
    }
  }

  function renderStorageInfo(st) {
    const el = $('storage-paths-box');
    if (!el || !st) return;
    const rows = [
      ['存储引擎与权限', st.backend_type || '本地目录 + JSON (0700/0600)'],
      ['根目录 (BaseDir)', st.base_dir],
      ['Claude 多账号隔离目录', `${st.profiles_dir} (${fmtBytes(st.profiles_bytes)})`],
      ['多产品隔离根目录', `${st.product_profiles_dir || '—'} (${fmtBytes(st.product_profiles_bytes || 0)})`],
      ['全局配置文件', st.config_path],
      ['日志与 30 天保留', `${st.logs_dir} (${fmtBytes(st.logs_bytes)} · ${st.retention_days || 30} 天)`],
      ['leaks.jsonl 当前占用', fmtBytes(st.leaks_bytes)],
      ['capture.jsonl 当前占用', fmtBytes(st.captures_bytes)],
      ['共享规则目录', st.shared_rules_dir],
      ['清理归档备份目录', st.backups_dir],
    ];
    el.innerHTML = rows.map(([k, v]) => `<div class="kv-row"><span>${esc(k)}</span><code>${esc(v || '—')}</code></div>`).join('');
  }

  // --- Accounts: Hero Instrument Stage + Compact Roster ---
  function renderAvatarPicker(containerId, hiddenInputId, selectedId) {
    const box = $(containerId);
    const input = $(hiddenInputId);
    const activeId = (selectedId && ANIMAL_AVATAR_MAP[selectedId]) ? selectedId : 'tiger';
    if (input) input.value = activeId;
    if (!box) return;
    box.innerHTML = ANIMAL_AVATARS.map((item) => `
      <button type="button" class="avatar-choice ${item.id === activeId ? 'active' : ''}" data-avatar-pick="${esc(item.id)}" title="${esc(item.label)}">
        <img src="/avatars/${esc(item.id)}.png" alt="${esc(item.label)}" />
        <span>${esc(item.label)}</span>
      </button>`).join('');
  }
  function bindAvatarPicker(containerId, hiddenInputId) {
    $(containerId)?.addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-avatar-pick]');
      if (!btn) return;
      const picked = btn.dataset.avatarPick;
      const input = $(hiddenInputId);
      if (input) input.value = picked;
      $(containerId).querySelectorAll('button[data-avatar-pick]').forEach((b) => {
        b.classList.toggle('active', b.dataset.avatarPick === picked);
      });
    });
  }
  function avatarInitial(a) {
    const src = (a.account && a.account.email) || a.display_name || a.name || 'C';
    return String(src).trim().charAt(0).toUpperCase();
  }
  function billingLabel(bt) {
    if (!bt) return '';
    if (bt.includes('apple')) return 'Apple 内购';
    if (bt.includes('stripe')) return 'Stripe 订阅';
    return bt;
  }
  function formatResetRel(iso) {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '';
    const diffMin = Math.round((d.getTime() - Date.now()) / 60000);
    if (diffMin <= 0) return '即将重置';
    if (diffMin < 60) return `${diffMin}m 后重置`;
    const hrs = Math.floor(diffMin / 60);
    if (hrs < 24) return `${hrs}h ${diffMin % 60}m 后重置`;
    return `${Math.floor(hrs / 24)}d 后重置`;
  }
  function usageBarHTML(win, title) {
    if (!win) {
      return `
        <div class="usage-row">
          <div class="usage-row-top">
            <span class="usage-label">${esc(title)}</span>
            <span class="usage-meta">待同步实时用量</span>
          </div>
          <div class="progress-track"><div class="progress-fill" style="width:0%"></div></div>
        </div>`;
    }
    const pct = Math.max(0, Math.min(100, Math.round(win.utilization || 0)));
    const cls = pct >= 85 ? 'danger' : pct >= 65 ? 'warn' : '';
    const resetTxt = formatResetRel(win.resets_at);
    return `
      <div class="usage-row">
        <div class="usage-row-top">
          <span class="usage-label">${esc(title)}</span>
          <span class="usage-meta"><strong>${pct}%</strong>${resetTxt ? ' · ' + esc(resetTxt) : ''}</span>
        </div>
        <div class="progress-track"><div class="progress-fill ${cls}" style="width:${pct}%"></div></div>
      </div>`;
  }
  function isAccountActivated(a) {
    const acct = a.account || {};
    return !!(a.has_cli_creds || a.has_desktop_auth || acct.source === 'claude_json');
  }
  function planTierClass(plan) {
    const p = String(plan || '').toLowerCase();
    if (!p || p === '未识别') return 'tier-unknown';
    if (p.includes('free')) return 'tier-free';
    if (p.includes('ultra')) return 'tier-ultra';
    if (p.includes('max')) return 'tier-max';
    if (p.includes('pro')) return 'tier-pro';
    if (p.includes('team') || p.includes('enterprise')) return 'tier-team';
    return 'tier-unknown';
  }
  function isFreeAccount(a) {
    const usage = a.usage || {};
    const acct = a.account || {};
    if (usage.five_hour || usage.weekly) return false;
    if (usage.status === 'free_no_quota' || usage.source === 'free_tier') return true;
    return String(acct.plan_label || '').toLowerCase() === 'free';
  }
  function secBadgeHTML(a) {
    const sec = a.security;
    if (!sec || typeof sec.score !== 'number') return '';
    const cls = sec.grade === 'safe' ? 'safe' : (sec.grade === 'caution' ? 'caution' : 'unsafe');
    const title = sec.summary || `${sec.label || ''} · 点击查看安全检测`;
    return `<button type="button" class="sec-score-badge ${cls}" data-acc-security="${esc(a.name)}" title="${esc(title)}">安全 ${esc(sec.score)}分</button>`;
  }
  function freeUsageNoticeHTML(a) {
    const usage = a.usage || {};
    const reason = usage.hint || usage.note || '按会话动态限流，升级 Pro / Max 后自动采集实时 5h / Weekly 用量进度';
    return `
      <div class="free-usage-strip">
        <span class="free-strip-title">免费账号（Free）无 5h / Weekly 付费配额</span>
        <span class="free-strip-sep" aria-hidden="true">·</span>
        <span class="free-strip-desc">${esc(reason)}</span>
      </div>`;
  }
  function freeUsageRosterHTML() {
    return `
      <div class="roster-free-usage">
        <strong>免费账号 (Free)</strong>
        <span>无 5h / Weekly 付费配额</span>
      </div>`;
  }

  function renderAccounts(data) {
    accountsData = data;
    const items = data.accounts || [];
    const runningItems = items.filter((a) => !!a.running_desktop_pid);
    const activatedCount = items.filter(isAccountActivated).length;
    const singleActive = data.single_active_desktop !== false;

    $('nav-account-count').textContent = String(items.length);
    const rec = data.recommended_profile ? ` · 优先建议 ${data.recommended_profile}` : '';
    const isClaudeView = accountsSelectedProduct === 'claude';
    if (isClaudeView) {
      $('accounts-summary-line').textContent = `${items.length} 个隔离档案 · ${activatedCount} 个已激活 · ${runningItems.length} 个 Desktop 运行中${rec}`;
      $('account-multi-warn')?.classList.toggle('hidden', runningItems.length <= 1);
    } else {
      $('account-multi-warn')?.classList.add('hidden');
    }

    if (!items.length) {
      $('account-hero-slot').innerHTML = '<div class="card"><p class="muted">暂无账号，请点击右上角「新增账号」</p></div>';
      $('account-roster-wrap').classList.add('hidden');
      renderGuideChecklist();
      if (typeof renderAccountsProductView === 'function') renderAccountsProductView();
      return;
    }

    const hero = items.find((a) => a.active) || items[0];
    const others = items.filter((a) => a.name !== hero.name);
    const canDelete = items.length > 1;

    // Render Hero Active Account Card
    {
      const acct = hero.account || {};
      const usage = hero.usage || {};
      const plan = acct.plan_label || '未识别';
      const displayName = String(hero.display_name || '').trim() || hero.name;
      const activated = isAccountActivated(hero);
      const isFree = isFreeAccount(hero);
      const otherRunning = !hero.running_desktop_pid && runningItems.length > 0 && singleActive;
      const idShort = acct.account_uuid ? acct.account_uuid.slice(0, 8) : (acct.org_uuid ? 'org:' + acct.org_uuid.slice(0, 8) : '待绑定');
      const regText = acct.account_age_text ? `${acct.account_age_text} (${fmtDate(acct.account_created_at)})` : '注册时间未记录';
      const usageSrc = usage.source === 'oauth_api'
        ? 'OAuth 实时'
        : usage.source === 'desktop_history'
        ? '本地样本'
        : usage.source === 'free_tier'
        ? 'Free 档案'
        : '待同步';
      const subText = acct.email ? `${acct.email} · @${hero.name}` : `@${hero.name}${hero.note ? ' · ' + hero.note : ''}`;
      let deskLabel = '启动 Desktop 登录';
      if (hero.running_desktop_pid) deskLabel = '切到前台';
      else if (otherRunning && activated) deskLabel = '切换并打开 Desktop';
      else if (otherRunning) deskLabel = '切换并登录 Desktop';
      else if (activated) deskLabel = '启动 Desktop';

      $('account-hero-slot').innerHTML = `
        <article class="card hero-account-card ${hero.active ? 'is-current-account' : ''}" data-acc-card="${esc(hero.name)}">
          <div class="hero-card-header">
            <div class="account-title-wrap">
              <div class="avatar-circle lg" title="点击「详情与编辑」可切换 9 款 3D 动物头像">${avatarMediaHTML(hero)}</div>
              <div style="min-width:0; flex:1;">
                <div class="account-title-line">
                  <h3 class="account-name name-ellipsis" title="${esc(displayName)}">${esc(displayName)}</h3>
                  <span class="plan-badge ${planTierClass(plan)}">${esc(plan)}</span>
                  ${hero.active ? '<span class="active-use-badge">当前使用</span>' : '<span class="mono-tag">待选</span>'}
                  ${secBadgeHTML(hero)}
                  ${leaseBadgeHTML(hero)}
                  <span class="state-dot-label ${activated ? 'ok' : ''}">
                    <span class="status-dot ${activated ? 'ok' : ''}"></span>
                    ${activated ? '已激活' : '未登录'}
                  </span>
                </div>
                <div class="account-sub">${esc(subText)}</div>
                ${renderAuthTriStripHTML(hero, false)}
              </div>
            </div>
            <div class="hero-primary-actions">
              <button class="btn ${hero.running_desktop_pid || !otherRunning ? 'btn-primary' : 'btn-accent'} btn-sm" data-acc-desktop="${esc(hero.name)}" type="button">${esc(deskLabel)}</button>
              ${hero.running_desktop_pid ? `<button class="btn btn-ghost btn-sm" data-acc-stop="${esc(hero.name)}" type="button">停止</button>` : ''}
              <button class="btn btn-secondary btn-sm" data-acc-browser="${esc(hero.name)}" type="button">隔离 Web 浏览器</button>
            </div>
          </div>

          ${hero.auth_health?.desktop_stale_latch ? `
          <div class="stale-relogin-bar">
            <div class="stale-relogin-copy">
              <strong>Desktop 内置 Claude Code 需重登</strong>（<code>session_stale_relogin</code>）：隔离 Web 浏览器的登录态不与 Desktop 共享，请直接在 Desktop 窗口内点击 Sign in again 完成重登。
            </div>
            <div class="btn-row" style="flex-shrink:0;">
              <button class="btn btn-primary btn-sm" data-relogin-desktop="${esc(hero.name)}" type="button">${latestRouterSummary?.is_system_default ? '聚焦 Desktop 直接重登' : '临时护航重登 Desktop（5 分钟自动关 PAC）'}</button>
              <button class="btn btn-secondary btn-sm" data-clip-oauth="${esc(hero.name)}" type="button">用隔离浏览器打开剪贴板 OAuth 链接</button>
            </div>
          </div>` : ''}

          <div class="hero-quota-band">
            ${isFree ? freeUsageNoticeHTML(hero) : `<div class="usage-bars-grid">${usageBarHTML(usage.five_hour, '5-Hour Limit')}${usageBarHTML(usage.weekly, 'Weekly · All Models')}</div>`}
          </div>

          <div class="hero-card-footer">
            <div class="hero-telemetry-strip">
              <div class="hero-tele-item"><small>账号 ID / 订阅</small><span>${esc(idShort)}${acct.billing_type ? ' · ' + esc(billingLabel(acct.billing_type)) : ''}</span></div>
              <div class="hero-tele-item"><small>注册资历 / 来源</small><span>${esc(regText)} · ${esc(usageSrc)}</span></div>
              <div class="hero-tele-item"><small>Desktop 进程</small><span class="mono">${hero.running_desktop_pid ? 'PID ' + esc(hero.running_desktop_pid) : '未启动'}</span></div>
              <div class="hero-tele-item"><small>隔离设备指纹</small><span class="mono">${esc((hero.fingerprint?.device_uuid || '—').slice(0, 12))}</span></div>
            </div>
            <div class="hero-secondary-actions">
              <button class="btn btn-ghost btn-sm" data-acc-detail="${esc(hero.name)}" type="button">详情与编辑</button>
              <button class="btn btn-ghost btn-sm" data-acc-cli="${esc(hero.name)}" type="button">复制 CLI</button>
              ${canDelete ? `<button class="btn btn-danger-ghost btn-sm" data-acc-delete="${esc(hero.name)}" type="button">删除</button>` : ''}
            </div>
          </div>
        </article>`;
    }

    // Render Standby Roster Rows
    if (others.length === 0) {
      $('account-roster-wrap').classList.add('hidden');
      $('account-roster-rows').innerHTML = '';
    } else {
      $('account-roster-wrap').classList.remove('hidden');
      $('roster-count-note').textContent = `共 ${others.length} 个待命档案`;
      $('account-roster-rows').innerHTML = others.map((a) => {
        const acct = a.account || {};
        const usage = a.usage || {};
        const plan = acct.plan_label || '未识别';
        const displayName = String(a.display_name || '').trim() || a.name;
        const subText = acct.email ? `${acct.email} · @${a.name}` : `@${a.name}${a.note ? ' · ' + a.note : ''}`;
        const activated = isAccountActivated(a);
        const isFree = isFreeAccount(a);
        const fh = usage.five_hour ? Math.round(usage.five_hour.utilization || 0) : null;
        const wk = usage.weekly ? Math.round(usage.weekly.utilization || 0) : null;
        const otherRunning = !a.running_desktop_pid && runningItems.length > 0 && singleActive;
        let deskLabel = a.running_desktop_pid ? '前台' : (otherRunning ? '切换登录' : (activated ? '启动' : '登录'));
        return `
          <div class="roster-row" data-acc-card="${esc(a.name)}">
            <div class="roster-col-id">
              <div class="avatar-circle">${avatarMediaHTML(a)}</div>
              <div>
                <div class="roster-name-line">
                  <strong class="name-ellipsis" title="${esc(displayName)}">${esc(displayName)}</strong>
                  <span class="roster-badges">
                    <span class="plan-badge ${planTierClass(plan)}">${esc(plan)}</span>
                    ${a.active ? '<span class="active-use-badge">当前使用</span>' : ''}
                    ${secBadgeHTML(a)}
                  </span>
                </div>
                <div class="roster-sub" title="${esc(subText)}">${esc(subText)}</div>
                <div class="roster-status-strip">
                  ${renderAuthTriStripHTML(a, true)}
                  ${leaseBadgeHTML(a, { compact: true })}
                </div>
              </div>
            </div>

            <div class="roster-col-state">
              <span class="state-dot-label ${activated ? 'ok' : ''}">
                <span class="status-dot ${activated ? 'ok' : ''}"></span>
                ${activated ? '已激活' : '未登录'}
              </span>
              <span class="mono-tag">${a.running_desktop_pid ? 'PID ' + esc(a.running_desktop_pid) : 'Desktop 未运行'}</span>
            </div>

            <div class="roster-col-usage">
              ${isFree ? freeUsageRosterHTML() : `
              <div class="mini-bar-row">
                <span>5h</span>
                <div class="progress-track"><div class="progress-fill ${fh != null && fh >= 85 ? 'danger' : fh != null && fh >= 65 ? 'warn' : ''}" style="width:${fh ?? 0}%"></div></div>
                <span>${fh == null ? '—' : fh + '%'}</span>
              </div>
              <div class="mini-bar-row">
                <span>7d</span>
                <div class="progress-track"><div class="progress-fill ${wk != null && wk >= 85 ? 'danger' : wk != null && wk >= 65 ? 'warn' : ''}" style="width:${wk ?? 0}%"></div></div>
                <span>${wk == null ? '—' : wk + '%'}</span>
              </div>`}
            </div>

            <div class="btn-row">
              <button class="btn ${otherRunning ? 'btn-accent' : 'btn-secondary'} btn-sm" data-acc-desktop="${esc(a.name)}" type="button">${esc(deskLabel)}</button>
              ${a.running_desktop_pid ? `<button class="btn btn-ghost btn-sm" data-acc-stop="${esc(a.name)}" type="button">停止</button>` : ''}
              <button class="btn btn-secondary btn-sm" data-acc-browser="${esc(a.name)}" type="button" title="打开该账号的隔离 Web 浏览器">Web</button>
              <button class="btn btn-secondary btn-sm" data-acc-detail="${esc(a.name)}" type="button">详情</button>
              <button class="btn btn-ghost btn-sm" data-acc-use="${esc(a.name)}" type="button">设为使用</button>
              ${canDelete ? `<button class="btn btn-danger-ghost btn-sm" data-acc-delete="${esc(a.name)}" type="button">删除</button>` : ''}
            </div>
          </div>`;
      }).join('');
    }
    renderGuideChecklist();
    if (typeof renderAccountsProductView === 'function') renderAccountsProductView();
  }

  function renderAccountDetail(a) {
    currentDetailName = a.name;
    lastDetailView = a;
    const acct = a.account || {};
    const usage = a.usage || {};
    const activated = isAccountActivated(a);
    const isFree = isFreeAccount(a);
    const displayName = a.display_name || a.name;

    $('det-avatar').innerHTML = avatarMediaHTML(a);
    $('det-display-name').textContent = displayName;
    $('det-display-name').title = displayName;
    $('det-plan-badge').textContent = acct.plan_label || '未识别';
    $('det-plan-badge').className = 'plan-badge ' + planTierClass(acct.plan_label);
    $('det-activated-tag').classList.toggle('hidden', !activated);
    $('det-active-tag').classList.toggle('hidden', !a.active);
    const detSecEl = $('det-sec-badge');
    if (detSecEl) {
      const sec = a.security;
      if (sec && typeof sec.score === 'number') {
        const cls = sec.grade === 'safe' ? 'safe' : (sec.grade === 'caution' ? 'caution' : 'unsafe');
        detSecEl.className = `sec-score-badge ${cls}`;
        detSecEl.textContent = `安全 ${sec.score}分`;
        detSecEl.title = sec.summary || '点击前往安全检测';
      } else {
        detSecEl.className = 'sec-score-badge hidden';
      }
    }
    const runTag = $('det-running-tag');
    runTag.classList.toggle('hidden', !a.running_desktop_pid);
    if (a.running_desktop_pid) runTag.textContent = `Desktop PID ${a.running_desktop_pid}`;

    $('det-subtitle').textContent = `档案 ID：${a.name}` + (acct.email ? ` · ${acct.email}` : '') + (a.note ? ` · ${a.note}` : '');
    $('det-btn-desktop').textContent = a.running_desktop_pid ? '切到 Desktop 前台' : (activated ? '切换并打开 Desktop' : '启动 Desktop 登录');
    $('det-btn-stop-desktop').classList.toggle('hidden', !a.running_desktop_pid);
    $('det-btn-use').classList.toggle('hidden', !!a.active);
    const canDelete = ((accountsData && accountsData.accounts) || []).length > 1;
    $('det-btn-delete').classList.toggle('hidden', !canDelete);

    $('det-usage-source').textContent = usage.source === 'oauth_api'
      ? `OAuth 实时 API (${fmtTime(usage.fetched_at)})`
      : usage.source === 'desktop_history'
      ? `Desktop 本地样本 (${fmtTime(usage.fetched_at)})`
      : usage.source === 'free_tier'
      ? 'Free 档案（无需额度同步）'
      : '未连接实时 API';

    const bars = isFree
      ? [freeUsageNoticeHTML(a)]
      : [
          usageBarHTML(usage.five_hour, '5-Hour Limit (5小时额度)'),
          usageBarHTML(usage.weekly, 'Weekly · All Models (7天总用量)'),
        ];
    if (!isFree && usage.weekly_sonnet) bars.push(usageBarHTML(usage.weekly_sonnet, 'Weekly · Sonnet'));
    if (!isFree && usage.weekly_opus) bars.push(usageBarHTML(usage.weekly_opus, 'Weekly · Opus'));
    if (usage.extra_usage) {
      const eu = usage.extra_usage;
      bars.push(`<div class="kv-row"><span>Extra Usage</span><code>${eu.enabled ? `已开启 · ${eu.used_credits ?? 0} / ${eu.monthly_limit ?? '—'} ${eu.currency || ''}` : '未开启'}</code></div>`);
    }
    $('det-usage-bars').innerHTML = bars.join('');
    $('det-usage-note').textContent = usage.hint || usage.note || usage.error || (isFree ? '当前账号为免费版（Free），无固定 5h / Weekly 付费配额' : '如开启 OAuth API 实时额度同步，可在终端完成 peaceclaude cli 登录');

    const kvRows = [
      ['档案标识与目录', a.dir || a.name],
      ['账号激活态', activated ? '已激活（本地存在认证凭据）' : '未登录 / 待完成 OAuth 认证'],
      ['Desktop 进程', a.running_desktop_pid ? `运行中 (PID ${a.running_desktop_pid})` : '未启动'],
      ['账号邮箱', acct.email || '未登录或仅网页登录'],
      ['Account UUID', acct.account_uuid || '—'],
      ['Organization ID', acct.org_uuid || '—'],
      ['套餐 / Rate Tier', `${acct.plan_label || '未识别'}${acct.rate_limit_tier ? ' · ' + acct.rate_limit_tier : ''}`],
      ['计费方式', billingLabel(acct.billing_type) || '—'],
      ['注册日期', acct.account_created_at ? `${fmtDate(acct.account_created_at)}（${acct.account_age_text || ''}）` : '未记录'],
      ['订阅起始', acct.subscription_created_at ? `${fmtDate(acct.subscription_created_at)}（${acct.subscription_age_text || ''}）` : '—'],
      ['隔离设备 UUID', a.fingerprint?.device_uuid || '—'],
      ['最后启动', a.last_used_at ? new Date(a.last_used_at).toLocaleString('zh-CN', { hour12: false }) : '—'],
    ];
    $('det-identity-kv').innerHTML = kvRows.map(([k, v]) => `<div class="kv-row"><span>${esc(k)}</span><code>${esc(v)}</code></div>`).join('');

    $('det-edit-display').value = a.display_name || '';
    renderAvatarPicker('det-avatar-picker', 'det-edit-avatar', resolveAvatarID(a));
    $('det-edit-note').value = a.note || '';
    $('det-edit-plan').value = a.manual_plan || '';
    $('det-edit-reg').value = a.manual_registered_at || '';
    $('det-edit-tz').value = a.timezone || '';
    $('det-edit-lang').value = a.language || '';
  }

  async function openAccountDetail(name, refresh = false) {
    try {
      const det = await api(`/api/accounts/detail?name=${encodeURIComponent(name)}&refresh=${refresh ? '1' : '0'}`);
      renderAccountDetail(det);
      $('account-detail-modal').classList.remove('hidden');
    } catch (e) { toast('读取详情失败: ' + e.message); }
  }

  // --- Security / Doctor / Leaks / Captures ---
  function renderDoctor(doc) {
    const score = Number(doc.score || 0);
    const circ = 264;
    const ring = $('score-ring-fg');
    ring.style.strokeDashoffset = String(circ * (1 - score / 100));
    ring.style.stroke = doc.grade === 'safe' ? 'var(--green)' : doc.grade === 'caution' ? 'var(--amber)' : 'var(--red)';
    $('doctor-score').textContent = String(score);
    $('doctor-crit-count').textContent = `${doc.critical_passed || 0} / ${doc.critical_total || 11}`;

    const badge = $('doctor-grade');
    badge.className = 'grade-badge ' + (doc.grade === 'safe' ? '' : doc.grade);
    badge.textContent = doc.grade === 'safe' ? '安全就绪' : doc.grade === 'caution' ? '可用但有提醒' : '存在阻塞风险';
    $('doctor-summary-text').textContent = `宿主机 ${doc.host_timezone || '?'} -> 隔离环境 ${doc.peace_timezone || '?'} / ${doc.peace_language || 'en-US'}`;

    const fails = (doc.checks || []).filter((c) => c.status === 'fail');
    const warns = (doc.checks || []).filter((c) => c.status === 'warn');
    const anomalies = fails.length + warns.length;
    const secBadge = $('nav-security-badge');
    if (anomalies === 0) {
      secBadge.textContent = `${doc.critical_passed || 11}/${doc.critical_total || 11}`;
      secBadge.className = 'nav-count';
      $('doctor-anomaly-box').classList.add('hidden');
    } else {
      secBadge.textContent = `${anomalies} 异常`;
      secBadge.className = 'nav-count ' + (fails.length > 0 ? 'danger' : 'warn');
      $('doctor-anomaly-box').textContent = `发现 ${fails.length} 项高风险与 ${warns.length} 项提醒，请按建议逐项排查`;
      $('doctor-anomaly-box').classList.remove('hidden');
    }

    const fixAllBtn = $('btn-fix-all-doctor');
    const fixableCount = (doc.checks || []).filter((c) => c.status !== 'pass' && c.fixable && c.fix_action).length;
    if (fixAllBtn) {
      fixAllBtn.disabled = fixableCount === 0;
      fixAllBtn.className = fixableCount > 0 ? 'btn btn-accent btn-sm' : 'btn btn-installed-state btn-sm';
      fixAllBtn.textContent = fixableCount > 0 ? `一键修复全部 (${fixableCount})` : '✓ 全部安全项已就绪';
      fixAllBtn.title = fixableCount > 0 ? `自动修复 ${fixableCount} 项检测到的问题` : '全部可自动修复安全项已就绪';
    }

    $('doctor-checks').innerHTML = (doc.checks || []).map((c) => {
      const fixText = c.status !== 'pass' ? (c.fix_hint || c.remediation || '') : '';
      const canFix = c.status !== 'pass' && c.fixable && c.fix_action;
      return `
      <div class="check-row">
        <div class="check-row-head">
          <div class="check-row-head-left">
            <span class="status-tag ${esc(c.status)}">${c.status === 'pass' ? '通过' : c.status === 'warn' ? '提醒' : '失败'}</span>
            <div class="check-title">${esc(c.title)}</div>
          </div>
          ${canFix ? `<div class="check-row-act"><button type="button" class="btn ${c.status === 'fail' ? 'btn-primary' : 'btn-secondary'} btn-sm" data-doc-fix-id="${esc(c.id)}" data-doc-fix-act="${esc(c.fix_action)}">${esc(c.fix_label || '一键修复')}</button></div>` : ''}
        </div>
        <div class="check-row-body">
          <div class="check-detail">${esc(c.detail)}</div>
          ${fixText ? `<div class="check-fix">建议：${esc(fixText)}</div>` : ''}
        </div>
      </div>`;
    }).join('');
  }

  function renderRules(st) {
    if (!st) return;
    $('toggle-shared-rules').checked = !!st.enabled;
    const profEntries = Object.entries(st.profiles || {}).map(([name, state]) => `<div class="kv-row"><span>账号 ${esc(name)}</span><code>${esc(state)}</code></div>`).join('');
    $('rules-status-box').innerHTML = `
      <div class="kv-row"><span>共享目录</span><code>${esc(st.shared_dir || '')}</code></div>
      <div class="kv-row"><span>同步条目</span><code>${esc((st.items || []).join(', '))}</code></div>
      ${profEntries}`;
  }

  function renderVMProxy(vp) {
    if (!vp) return;
    const pfState = vp.peace_pf_anchor_exists
      ? '已安装 (/etc/pf.anchors/peaceclaude)'
      : vp.legacy_pf_anchor_exists
      ? '已有宿主 pf (/etc/pf.anchors/claude.egress)'
      : '未安装系统 pfctl';
    $('vmproxy-box').innerHTML = [
      ['pf 护盾状态', pfState],
      ['pf 语法校验', vp.syntax_valid ? '通过 (pfctl -n)' : (vp.syntax_detail || '未就绪')],
      ['Cowork VM 接入', vp.config_enabled ? `已启用 (${(vp.subnets || []).join(', ')})` : '未开启'],
      ['pf 规则路径', vp.rendered_anchor_path || '~/.peaceclaude/state/pf/peaceclaude.pf.anchor'],
    ].map(([k, v]) => `<div class="kv-row"><span>${esc(k)}</span><code>${esc(v)}</code></div>`).join('');
    if (vp.install_script_path) $('pf-install-cmd').textContent = `sudo bash "${vp.install_script_path}"`;
  }

  function populateSettings(cfg) {
    if (!cfg || populateSettings._dirty) return;
    $('cfg-upstream-mode').value = cfg.upstream.mode || 'local-proxy';
    $('cfg-upstream-addr').value = cfg.upstream.address || '';
    $('cfg-expected-ip').value = cfg.egress.expected_ip || '';
    $('cfg-allowed-countries').value = (cfg.egress.allowed_countries || []).join(',');
    $('cfg-language').value = cfg.identity.language || 'en-US';
    $('cfg-timezone').value = cfg.identity.timezone || '';
    $('cfg-single-active').checked = cfg.identity.single_active_desktop !== false;
    $('cfg-auto-peace').checked = !!cfg.identity.auto_peace_desktop;
    $('cfg-fail-closed').checked = !!cfg.egress.fail_closed;
    $('cfg-sync-tz').checked = !!cfg.identity.sync_timezone;
    $('cfg-telemetry-shield').checked = !!cfg.shield.telemetry_shield;
    $('cfg-strict-split').checked = !!cfg.egress.strict_domain_isolation;
    $('cfg-skip-sse').checked = !!cfg.egress.skip_probe_during_sse;
    $('cfg-strip-host-env').checked = !!cfg.identity.strip_host_anthropic_env;
    $('cfg-corp-direct').checked = !!cfg.shield.allow_corporate_direct;
    if ($('cfg-proxy-auth-domains')) $('cfg-proxy-auth-domains').checked = !!cfg.shield.proxy_auth_domains;
    if ($('cfg-desktop-proxy-mode')) $('cfg-desktop-proxy-mode').value = (cfg.shield.desktop_proxy_mode === 'proxy' ? 'proxy' : 'pac');
    if ($('cfg-extra-claude-domains')) $('cfg-extra-claude-domains').value = (cfg.shield.extra_claude_domains || []).join(', ');
    if ($('cfg-corporate-domains')) $('cfg-corporate-domains').value = (cfg.shield.corporate_domains || []).join(', ');
    if ($('cfg-extra-blocked-domains')) $('cfg-extra-blocked-domains').value = (cfg.shield.extra_blocked_domains || []).join(', ');
    if ($('cfg-pac-fallback-proxy')) $('cfg-pac-fallback-proxy').value = cfg.shield.pac_fallback_proxy || '';
    if ($('cfg-bypass-vpn')) $('cfg-bypass-vpn').checked = cfg.upstream.bypass_vpn !== false;
    $('cfg-vm-proxy').checked = !!cfg.listen.vm_proxy_enabled;
    $('cfg-cred-hint').textContent = cfg.upstream.has_credentials ? '上游账密已加密存盘（界面不回显）' : '当前上游无认证凭据';
  }

  // --- Remote Pairing & 120s Ticket Countdown ---
  function updateCountdownUI(ticket) {
    clearInterval(pairCountdownTimer);
    pairCountdownTimer = null;
    const tag = $('remote-countdown-tag');
    const bar = $('remote-countdown-bar');
    if (!ticket || !ticket.expires_at) {
      if (tag) { tag.textContent = '待生成'; tag.className = 'countdown-tag mono'; }
      if (bar) bar.style.width = '0%';
      return;
    }
    const expMs = new Date(ticket.expires_at).getTime();
    const tick = () => {
      const leftSec = Math.max(0, Math.round((expMs - Date.now()) / 1000));
      if (leftSec <= 0) {
        tag.textContent = '已过期';
        tag.className = 'countdown-tag mono expired';
        bar.style.width = '0%';
        clearInterval(pairCountdownTimer);
        pairCountdownTimer = null;
        return;
      }
      tag.textContent = `剩余 ${leftSec}s`;
      tag.className = 'countdown-tag mono live';
      bar.style.width = Math.max(2, Math.min(100, (leftSec / 120) * 100)).toFixed(1) + '%';
    };
    tick();
    pairCountdownTimer = setInterval(tick, 1000);
  }

  function renderRemote(r) {
    remoteData = r;
    const mode = r.relay_mode || 'lan';
    $('remote-mode-seg').querySelectorAll('button[data-rmode]').forEach((b) => {
      b.classList.toggle('active', b.dataset.rmode === mode);
    });
    $('remote-lan-panel').classList.toggle('hidden', mode !== 'lan');
    $('remote-custom-panel').classList.toggle('hidden', mode !== 'custom');
    $('remote-official-panel').classList.toggle('hidden', mode !== 'official');

    $('topo-daemon-addr').textContent = `127.0.0.1:${statusData?.config?.listen?.control_port || 18899}`;
    $('topo-channel-mode').textContent = mode === 'custom' ? '自建 HTTPS 中继' : mode === 'official' ? '架构边界说明' : '局域网 / Tailscale';
    $('topo-mobile-addr').textContent = r.listen_addr || '待开启监听';

    $('cfg-remote-enabled').checked = !!r.enabled;
    if (r.mobile_port) $('cfg-remote-port').value = String(r.mobile_port);
    if (r.custom_relay_url && document.activeElement !== $('cfg-custom-relay-url')) {
      $('cfg-custom-relay-url').value = r.custom_relay_url;
    }

    const addrs = (r.host_addresses || []).map((a) => `${a.kind === 'tailscale' ? 'Tailscale' : '局域网'} · ${a.ip} (${a.interface})`).join(' | ') || '未检测到局域网 IP';
    $('remote-lan-info').innerHTML = [
      ['移动控制监听状态', r.listen_addr ? `运行中 (${r.listen_addr})` : '未启动（生成通行证时自动开启）'],
      ['本机可达地址', addrs],
    ].map(([k, v]) => `<div class="kv-row"><span>${esc(k)}</span><code>${esc(v)}</code></div>`).join('');

    const devs = r.paired_devices || [];
    const ticket = r.active_pair;
    const qrBox = $('remote-qr-box');
    const metaEl = $('remote-pair-meta');

    if (ticket && ticket.svg) {
      qrBox.classList.add('has-svg');
      qrBox.innerHTML = ticket.svg;
      metaEl.classList.remove('hidden');
      $('remote-pair-code-text').textContent = ticket.code;
      $('remote-pair-url-text').textContent = ticket.url;
      $('btn-gen-pair-qr').innerHTML = '<span class="nav-ico" data-icon="qr-code"></span><span>刷新配对通行证</span>';
      hydrateIcons($('btn-gen-pair-qr'));
      updateCountdownUI(ticket);
    } else {
      qrBox.classList.remove('has-svg');
      qrBox.innerHTML = `
        <div class="qr-standby">
          <span class="nav-ico qr-placeholder-ico" data-icon="qr-code"></span>
          <ol class="qr-steps">
            <li>手机与 Mac 连入同一 Wi-Fi 或 Tailscale</li>
            <li>点击下方按钮生成 120 秒一次性二维码</li>
            <li>相机扫码即自动换取 Bearer Token 进入控制台</li>
          </ol>
        </div>`;
      hydrateIcons(qrBox);
      metaEl.classList.add('hidden');
      $('btn-gen-pair-qr').innerHTML = '<span class="nav-ico" data-icon="qr-code"></span><span>生成配对通行证</span>';
      hydrateIcons($('btn-gen-pair-qr'));
      updateCountdownUI(null);
    }

    const devList = $('remote-devices-list');
    $('btn-revoke-remote').classList.toggle('hidden', devs.length === 0);
    $('remote-devices-sub').textContent = devs.length > 0 ? `共授权 ${devs.length} 台手机控制台会话` : '尚未授权任何移动设备';
    if (devs.length > 0) {
      devList.innerHTML = devs.map((d) => `
        <div class="kv-row">
          <span>${esc(d.name)} (${esc(d.os)}) · 配对于 ${esc(fmtTime(d.paired_at))}</span>
          <button class="btn btn-ghost btn-sm" data-revoke-dev="${esc(d.id)}" type="button">撤销设备</button>
        </div>`).join('');
    } else {
      devList.innerHTML = '<p class="muted">生成右侧一次性配对通行证并扫码后，设备会话将列于此处，支持随时单台踢除</p>';
    }
    $('remote-card-title').textContent = devs.length > 0 ? `一次性配对通行证（已连 ${devs.length} 台）` : '一次性配对通行证';
  }

  let remoteApprovalPollTimer = null;
  function stopRemoteApprovalPoll() {
    if (remoteApprovalPollTimer) {
      clearInterval(remoteApprovalPollTimer);
      remoteApprovalPollTimer = null;
    }
  }
  function pollRemoteApproval(approvalID, onApproved) {
    if (!approvalID) return;
    stopRemoteApprovalPoll();
    let ticks = 0;
    remoteApprovalPollTimer = setInterval(async () => {
      ticks += 1;
      if (ticks > 65) {
        stopRemoteApprovalPoll();
        return;
      }
      try {
        const res = await api(`/api/remote/approvals?id=${encodeURIComponent(approvalID)}`);
        const req = res.approval;
        if (!req || req.status === 'pending') return;
        stopRemoteApprovalPoll();
        await Promise.allSettled([refreshAll(), loadRemoteGuard()]);
        if (req.status === 'approved') {
          if (typeof onApproved === 'function') await onApproved(req);
        } else if (req.status === 'denied') {
          toast(`手机端已拒绝审批：${req.summary || req.action}`, 'err');
        } else if (req.status === 'expired') {
          toast(`手机审批请求已过期：${req.summary || req.action}`, 'warn');
        }
      } catch {
        // Ignore transient network errors during poll.
      }
    }, 2000);
  }

  function renderRemoteGuard(g) {
    if (!g) return;
    if ($('remote-host-id')) $('remote-host-id').textContent = g.host_id || 'host-—';
    if ($('cfg-remote-allow-proxy-sync')) $('cfg-remote-allow-proxy-sync').checked = g.allow_mobile_proxy_sync !== false;
    if ($('cfg-remote-require-approval')) $('cfg-remote-require-approval').checked = !!g.require_mobile_approval;

    const approvals = Array.isArray(g.pending_approvals) ? g.pending_approvals : [];
    if ($('remote-approvals-count')) {
      $('remote-approvals-count').textContent = `${approvals.length} 项`;
      $('remote-approvals-count').className = `status-tag ${approvals.length > 0 ? 'warn' : 'muted-tag'}`;
    }
    const appListEl = $('remote-approvals-list');
    if (appListEl) {
      if (approvals.length > 0) {
        appListEl.innerHTML = approvals.map((a) => {
          const leftSec = Math.max(0, Math.round((new Date(a.expires_at).getTime() - Date.now()) / 1000));
          return `
            <div class="kv-row">
              <span><strong>${esc(a.summary || a.action)}</strong> · 剩余 ${leftSec}s</span>
              <span class="status-tag warn">待手机 FaceID</span>
            </div>`;
        }).join('');
      } else {
        appListEl.innerHTML = '<p class="muted">暂无待审批请求；开启二次审批后，解除熔断与关闭 PAC 将挂起等待手机确认</p>';
      }
    }

    const fenceObj = g.fences && typeof g.fences === 'object' ? Object.values(g.fences) : [];
    if ($('remote-fences-count')) {
      $('remote-fences-count').textContent = `${fenceObj.length} 个`;
      $('remote-fences-count').className = `status-tag ${fenceObj.length > 0 ? 'warn' : 'muted-tag'}`;
    }
    const fenceEl = $('remote-fences-list');
    if (fenceEl) {
      if (fenceObj.length > 0) {
        fenceEl.innerHTML = fenceObj.map((f) => `
          <div class="kv-row">
            <span><strong>${esc(f.profile)}</strong> · ${esc(f.reason || '多机隔离')}${f.fenced_by_device ? ` (${esc(f.fenced_by_device)})` : ''}</span>
            <button class="btn btn-secondary btn-sm" data-release-fence="${esc(f.profile)}" type="button">解除隔离</button>
          </div>`).join('');
      } else {
        fenceEl.innerHTML = '<p class="muted">无被隔离账号；在手机「多机中控」交接账号到其他主机时会自动隔离本机</p>';
      }
    }
  }

  async function loadRemoteGuard() {
    try { renderRemoteGuard(await api('/api/remote/approvals')); } catch {}
  }

  async function loadRemote() {
    try {
      const [rem, guard] = await Promise.all([
        api('/api/remote'),
        api('/api/remote/approvals').catch(() => null),
      ]);
      renderRemote(rem);
      if (guard) renderRemoteGuard(guard);
    } catch (e) {
      toast('读取远程配对状态失败: ' + e.message);
    }
  }

  let nativeBrowsersData = null;
  let lastGuideExtURL = '';
  let lastGuideBrowserID = '';

  function summarizeProfileList(profs) {
    if (!profs || profs.length === 0) return '';
    if (profs.length <= 3) return profs.join(', ');
    return `${profs.slice(0, 3).join(', ')} 等共 ${profs.length} 个`;
  }

  function renderNativeBrowsers(rep) {
    nativeBrowsersData = rep;
    const grid = $('nb-browser-grid');
    const meta = $('nb-meta-line');
    if (!grid || !meta || !rep) return;

    const pacBadge = rep.pac_enabled
      ? '<span class="status-tag pass">PAC 已开启</span>'
      : '<span class="status-tag warn">PAC 未开启</span>';
    const domains = (rep.protected_domains || []).join(' · ');
    meta.innerHTML = `
      ${pacBadge}
      <span>目标指纹：<code>${esc(rep.target_timezone || 'America/Denver')}</code> · <code>${esc(rep.target_locale || 'en-US')}</code></span>
      <span>护航域：<code>${esc(domains)}</code></span>
      <span>扩展目录：<code>${esc(rep.extension_dir || '')}</code></span>`;

    const installed = (rep.browsers || []).filter((b) => b.installed);
    const list = installed.length ? installed : (rep.browsers || []);
    const anySaved = list.some((b) => !!b.selected);

    grid.innerHTML = list.map((b) => {
      const checked = anySaved ? !!b.selected : (b.installed && b.supports_extension);
      let stClass = 'warn';
      let stText = '未护航';
      if (b.protection_level === 'full') {
        stClass = 'pass';
        stText = '全链路已护航';
      } else if (b.protection_level === 'partial') {
        stClass = 'warn';
        stText = `部分配置档已护航 (${(b.loaded_profiles || []).length}/${b.total_profiles || (b.loaded_profiles || []).length})`;
      } else if (b.protection_level === 'network_only') {
        stClass = b.supports_extension ? 'warn' : 'muted-tag';
        stText = b.supports_extension ? '仅网络层 · 待载入扩展' : '仅支持网络层 PAC';
      } else if (!b.installed) {
        stClass = 'muted-tag';
        stText = '未安装';
      }
      const loadedSummary = summarizeProfileList(b.loaded_profiles);
      const missingSummary = summarizeProfileList(b.missing_profiles);
      const profLines = [];
      if (loadedSummary) {
        profLines.push(`<div class="nb-card-profs" title="${esc((b.loaded_profiles || []).join('\n'))}">已生效配置档：<code>${esc(loadedSummary)}</code></div>`);
      }
      if (missingSummary && (b.protection_level === 'partial' || !b.extension_enabled)) {
        profLines.push(`<div class="nb-card-profs" title="${esc((b.missing_profiles || []).join('\n'))}">待加载配置档：<code>${esc(missingSummary)}</code></div>`);
      }
      const profs = profLines.join('');
      let arcSpacesHTML = '';
      if (b.id === 'arc' && Array.isArray(b.arc_space_groups) && b.arc_space_groups.length > 0) {
        arcSpacesHTML = `
          <div class="arc-spaces-box">
            <div class="arc-spaces-head">
              <span>选择要载入护航扩展的 Space 组（系统 PAC 对所有 Space 共享）</span>
              <div class="btn-row">
                <button type="button" class="btn btn-ghost btn-sm" data-arc-select="all">全选</button>
                <button type="button" class="btn btn-ghost btn-sm" data-arc-select="loaded">仅选已加载</button>
              </div>
            </div>
            ${b.arc_space_groups.map((g) => {
              const tags = (g.spaces || []).length
                ? g.spaces.map((sp) => `<span class="arc-space-pill">${esc(sp)}</span>`).join('')
                : '<span class="arc-space-pill">默认组</span>';
              const extState = g.extension_loaded ? (g.extension_enabled ? '扩展已加载' : '扩展已禁用') : '待加载';
              const extCls = g.extension_loaded && g.extension_enabled ? 'pass' : 'muted-tag';
              return `
                <div class="arc-space-row">
                  <label class="arc-space-check">
                    <input type="checkbox" class="arc-space-cb" value="${esc(g.profile_dir)}" data-loaded="${g.extension_loaded && g.extension_enabled ? '1' : '0'}" ${g.selected ? 'checked' : ''} />
                    <div>
                      <strong>${esc(g.profile_name || g.profile_dir)}</strong>
                      <span class="muted" style="font-size:11px;margin-left:4px;">(${esc(g.profile_dir)})</span>
                      <div class="arc-space-tags">${tags}</div>
                    </div>
                  </label>
                  <span class="status-tag ${extCls}" style="flex-shrink:0;">${extState}</span>
                </div>`;
            }).join('')}
          </div>`;
      }
      const guideBtnLabel = b.protection_level === 'full' ? '查看扩展目录' : (b.protection_level === 'partial' ? '补载所选 Space / 配置档' : '打开目录并引导载入');
      const guideBtn = b.installed && b.supports_extension
        ? `<button type="button" class="btn btn-secondary btn-sm" data-nb-guide="${esc(b.id)}">${guideBtnLabel}</button>`
        : `<span class="muted" style="font-size:11.5px;">${b.supports_extension ? '请先安装此浏览器' : '不支持 Chromium 扩展'}</span>`;

      return `
        <div class="nb-card ${checked ? 'is-selected' : ''} ${b.installed ? '' : 'is-absent'}" data-nb-card="${esc(b.id)}">
          <div class="nb-card-top">
            <label class="nb-check-label">
              <input type="checkbox" class="nb-browser-cb" value="${esc(b.id)}" ${checked ? 'checked' : ''} ${b.installed ? '' : 'disabled'} />
              <strong>${esc(b.name)}</strong>
            </label>
            <span class="status-tag ${stClass}">${esc(stText)}</span>
          </div>
          <div class="nb-card-note">${esc(b.note || '')}</div>
          ${profs}${arcSpacesHTML}
          <div class="nb-card-foot">${guideBtn}</div>
        </div>`;
    }).join('');
  }

  async function loadNativeBrowsers() {
    try { renderNativeBrowsers(await api('/api/native-browsers')); } catch (e) { toast('读取原生浏览器状态失败: ' + e.message); }
  }

  function renderBrowserRouter(st) {
    if (!st) return;
    routerStatusData = st;
    latestRouterSummary = {
      supported: st.supported,
      is_system_default: st.is_system_default,
      current_default_bundle: st.current_default_bundle,
      current_default_name: st.current_default_name,
      fallback_browser_bundle: st.fallback?.bundle_id || '',
      fallback_browser_name: st.fallback?.name || '',
      cli_auto_isolated_browser: st.cli_auto_isolated_browser,
      route_auth_domains: st.route_auth_domains,
    };
    const tag = $('router-default-tag');
    const title = $('router-default-title');
    const desc = $('router-default-desc');
    const btnSet = $('btn-router-set-default');
    const btnRestore = $('btn-router-restore-default');
    const defName = st.current_default_name || st.current_default_bundle || '未识别';
    if (tag) {
      tag.className = st.is_system_default ? 'status-tag pass' : 'status-tag';
      tag.textContent = st.is_system_default ? '已设为系统默认' : `当前默认：${defName}`;
    }
    if (title) {
      title.textContent = st.is_system_default
        ? 'PeaceClaude 正在担任系统默认智能路由浏览器'
        : `当前系统默认浏览器：${defName}`;
    }
    if (desc) {
      desc.textContent = st.is_system_default
        ? `AI/OAuth 链接将自动进隔离 Chrome；日常网页通过显式 -b 转交给 ${st.fallback?.name || '原浏览器'}。`
        : '切换为默认浏览器后，Desktop / CLI / 邮件 / 飞书点击的 AI 登录链接将自动进隔离 Chrome，其余网页无感转交原浏览器。';
    }
    btnSet?.classList.toggle('hidden', !!st.is_system_default);
    btnRestore?.classList.toggle('hidden', !st.is_system_default);

    const sel = $('cfg-router-fallback');
    if (sel) {
      const browsers = st.installed_browsers || [];
      const curVal = st.fallback?.bundle_id || '';
      sel.innerHTML = `<option value="">自动选择当前非 PeaceClaude 浏览器</option>` +
        browsers.map((b) => `<option value="${esc(b.bundle_id)}">${esc(b.name)}${b.is_current_default ? '（当前默认）' : ''} · ${esc(b.bundle_id)}</option>`).join('');
      if (curVal && Array.from(sel.options).some((o) => o.value === curVal)) {
        sel.value = curVal;
      }
    }
    if ($('cfg-router-cli-auto')) $('cfg-router-cli-auto').checked = st.cli_auto_isolated_browser !== false;
    if ($('cfg-router-auth-domains')) $('cfg-router-auth-domains').checked = st.route_auth_domains !== false;
    if ($('cfg-router-extra-domains')) $('cfg-router-extra-domains').value = (st.extra_isolated_domains || []).join(', ');

    const hist = st.recent_routes || [];
    if ($('router-history-count')) $('router-history-count').textContent = `${hist.length} 条`;
    const listEl = $('router-history-list');
    if (listEl) {
      if (!hist.length) {
        listEl.innerHTML = '<p class="muted" style="font-size:12px;">暂无路由分发记录</p>';
      } else {
        listEl.innerHTML = hist.map((r) => {
          const cls = r.target === 'isolated_browser' ? 'pass' : (r.target === 'reject' ? 'fail' : '');
          return `<div class="router-history-row">
            <span class="muted mono" style="flex-shrink:0;">${esc(fmtTime(r.timestamp))}</span>
            <span class="router-history-url" title="${esc(r.sanitized_url)}">${esc(r.sanitized_url)}</span>
            <span class="status-tag ${cls}" style="flex-shrink:0;">${esc(r.target_label || r.target)}</span>
          </div>`;
        }).join('');
      }
    }
  }

  async function loadBrowserRouter() {
    try { renderBrowserRouter(await api('/api/router/status')); } catch (e) { toast('读取智能浏览器路由状态失败: ' + e.message); }
  }

  function stopBrowserRouterPoll() {
    if (browserRouterPollTimer) {
      clearInterval(browserRouterPollTimer);
      browserRouterPollTimer = null;
    }
    if (browserRouterFocusHandler) {
      window.removeEventListener('focus', browserRouterFocusHandler);
      browserRouterFocusHandler = null;
    }
  }

  function pollBrowserRouterUntilTarget(wantDefault, { timeoutMs = 20000, onMatched, onTimeout } = {}) {
    stopBrowserRouterPoll();
    const deadline = Date.now() + timeoutMs;
    let inFlight = false;
    const checkOnce = async () => {
      if (inFlight) return;
      inFlight = true;
      try {
        const st = await api('/api/router/status');
        renderBrowserRouter(st);
        if (typeof renderGuideChecklist === 'function') renderGuideChecklist();
        if (typeof renderWizardSuccessRouterCard === 'function') renderWizardSuccessRouterCard();
        if (Boolean(st?.is_system_default) === Boolean(wantDefault)) {
          stopBrowserRouterPoll();
          await refreshAll();
          if (typeof onMatched === 'function') onMatched(st);
          return;
        }
      } catch {}
      finally {
        inFlight = false;
      }
      if (Date.now() >= deadline) {
        stopBrowserRouterPoll();
        if (typeof onTimeout === 'function') onTimeout();
      }
    };
    browserRouterFocusHandler = () => { checkOnce(); };
    window.addEventListener('focus', browserRouterFocusHandler);
    browserRouterPollTimer = setInterval(checkOnce, 1200);
  }

  async function enableSmartBrowserRouter({ fallbackBundle = '', onWaiting, onReady, onTimeout } = {}) {
    const r = await api('/api/router/default-browser', {
      method: 'POST',
      body: JSON.stringify({
        action: 'set_peaceclaude',
        fallback_browser_bundle: fallbackBundle || '',
      }),
    });
    if (r.status) renderBrowserRouter(r.status);
    if (typeof renderGuideChecklist === 'function') renderGuideChecklist();
    if (typeof renderWizardSuccessRouterCard === 'function') renderWizardSuccessRouterCard();
    if (r.already_default || r.status?.is_system_default) {
      toast(r.message || '智能浏览器路由已就绪：Claude Desktop 登录将自动进入隔离浏览器', 'ok');
      await refreshAll();
      if (typeof onReady === 'function') onReady(r.status);
      return r;
    }
    toast(r.message || '请在 macOS 确认窗点击「使用 PeaceClaude」', 'info');
    if (typeof onWaiting === 'function') onWaiting(r);
    pollBrowserRouterUntilTarget(true, {
      timeoutMs: 20000,
      onMatched: async (st) => {
        toast('已设好智能浏览器路由：登录 Claude Desktop 将自动进隔离 Chrome', 'ok');
        if (typeof onReady === 'function') onReady(st);
      },
      onTimeout: () => {
        if (typeof onTimeout === 'function') onTimeout();
      },
    });
    return r;
  }

  function renderWizardSuccessRouterCard() {
    const card = $('wiz-router-card');
    if (!card) return;
    const summary = latestRouterSummary;
    if (summary && summary.supported === false) {
      card.classList.add('hidden');
      return;
    }
    card.classList.remove('hidden');
    const isReady = !!(summary && summary.is_system_default);
    const fbName = summary?.fallback_browser_name || summary?.current_default_name || '原浏览器';
    card.classList.toggle('is-ready', isReady);
    const tag = $('wiz-router-tag');
    const title = $('wiz-router-title');
    const desc = $('wiz-router-desc');
    const enableBtn = $('btn-wiz-enable-router');
    const settingsBtn = $('btn-wiz-router-settings');
    const deskBtn = $('btn-wiz-next-desktop');
    const browBtn = $('btn-wiz-next-browser');
    if (isReady) {
      if (tag) { tag.className = 'status-tag pass'; tag.textContent = '✓ 已就绪'; }
      if (title) title.textContent = '智能浏览器路由已就绪';
      if (desc) desc.textContent = `现在启动 Claude Desktop 点击登录将自动进入隔离 Chrome；日常网页仍由 ${fbName} 打开。`;
      if (enableBtn) { enableBtn.classList.add('hidden'); enableBtn.disabled = false; enableBtn.textContent = '一键设为默认路由浏览器'; }
      settingsBtn?.classList.add('hidden');
      if (deskBtn) deskBtn.className = 'btn btn-primary btn-sm';
      if (browBtn) browBtn.className = 'btn btn-secondary btn-sm';
    } else {
      if (tag) { tag.className = 'status-tag info'; tag.textContent = '推荐设置'; }
      if (title) title.textContent = '推荐先设好浏览器：让 Claude Desktop 登录自动进隔离 Chrome';
      if (desc) desc.textContent = `自动记住你当前的 ${fbName} 用于日常上网；仅 AI/OAuth 登录自动进入隔离 Chrome（卸载自动还原）。`;
      if (enableBtn) { enableBtn.classList.remove('hidden'); enableBtn.disabled = false; enableBtn.textContent = '一键设为默认路由浏览器'; }
      if (deskBtn) deskBtn.className = 'btn btn-secondary btn-sm';
      if (browBtn) browBtn.className = 'btn btn-primary btn-sm';
    }
  }

  function isProfileActivatedForPrecheck(profileName) {
    const accts = accountsData?.accounts;
    if (!Array.isArray(accts) || !accts.length) {
      // If accounts haven't loaded yet, avoid nagging returning users falsely.
      return true;
    }
    const targetName = profileName || statusData?.active_profile || 'default';
    const found = accts.find((a) => a.name === targetName);
    if (!found) return false;
    return isAccountActivated(found);
  }

  function closeDesktopRouterPrecheckModal() {
    stopBrowserRouterPoll();
    desktopRouterPrecheckCtx = null;
    $('desktop-router-precheck-modal')?.classList.add('hidden');
    $('drp-waiting')?.classList.add('hidden');
    if ($('btn-drp-enable-launch')) {
      $('btn-drp-enable-launch').disabled = false;
      $('btn-drp-enable-launch').textContent = '一键开启并启动 Desktop（推荐）';
    }
  }

  async function performLaunchDesktop({ body = '{}', onSuccess } = {}) {
    const payload = typeof body === 'string' ? body : JSON.stringify(body || {});
    const r = await api('/api/launch/desktop', { method: 'POST', body: payload });
    if (typeof onSuccess === 'function') await onSuccess(r);
    return r;
  }

  async function launchDesktopWithRouterGuard(opts = {}) {
    if (guardLaunchNeedsSetup('隔离 Claude Desktop')) return;
    let skipOnce = false;
    try { skipOnce = sessionStorage.getItem('peaceclaude_skip_router_precheck') === '1'; } catch {}
    const routerSupported = latestRouterSummary?.supported === true;
    const routerReady = latestRouterSummary?.is_system_default === true;
    const targetProfile = opts.profileName || statusData?.active_profile || 'default';
    if (routerSupported && !routerReady && !skipOnce && !isProfileActivatedForPrecheck(targetProfile)) {
      desktopRouterPrecheckCtx = opts;
      const defName = latestRouterSummary?.current_default_name || latestRouterSummary?.current_default_bundle || '原浏览器';
      if ($('drp-fallback-hint')) {
        $('drp-fallback-hint').textContent = `自动记住你当前的日常浏览器（${defName}）：普通网页仍由它打开，仅 AI/OAuth 登录自动进隔离 Chrome。`;
      }
      if ($('drp-dont-ask')) $('drp-dont-ask').checked = false;
      $('drp-waiting')?.classList.add('hidden');
      if ($('btn-drp-enable-launch')) {
        $('btn-drp-enable-launch').disabled = false;
        $('btn-drp-enable-launch').textContent = '一键开启并启动 Desktop（推荐）';
      }
      $('desktop-router-precheck-modal')?.classList.remove('hidden');
      return;
    }
    await performLaunchDesktop(opts);
  }

  async function refreshAll() {
    if (gatewayRestarting) return;
    try { renderStatus(await api('/api/status')); } catch (e) { if (!gatewayRestarting) toast('连接守护进程失败: ' + e.message); }
  }

  async function loadAccounts(refresh = false) {
    try { renderAccounts(await api(`/api/accounts${refresh ? '?refresh=1' : ''}`)); } catch (e) { toast('加载账号列表失败: ' + e.message); }
  }

  async function loadDoctor() {
    try { renderDoctor(await api('/api/doctor')); } catch (e) { toast(e.message); }
  }

  // ===== 多 AI 产品筛选、审计与抓包大白话翻译、右侧详情抽屉 =====
  const PRODUCT_FILTER_ORDER = ['all', 'claude', 'antigravity', 'openai', 'gemini', 'cursor', 'telemetry', 'other'];
  const PRODUCT_LABELS = {
    all: '全部产品',
    claude: 'Claude',
    antigravity: 'Antigravity',
    openai: 'GPT·Codex',
    gemini: 'Gemini',
    cursor: 'Cursor',
    telemetry: '隐私遥测',
    other: '其他流量',
  };
  let currentLeaksProduct = 'all';
  let currentCaptureProduct = 'all';
  let cachedLeaksById = new Map();
  let cachedCapturesById = new Map();
  let currentDrawerJSON = '';

  const productBadgeHTML = (prod) => {
    const p = prod || 'other';
    const label = PRODUCT_LABELS[p] || p;
    return `<span class="prod-badge p-${esc(p)}">${esc(label)}</span>`;
  };

  function renderProductFilterBar(containerId, counts, activeProd, attrName) {
    const el = $(containerId);
    if (!el) return;
    const map = counts || {};
    el.innerHTML = PRODUCT_FILTER_ORDER.map((id) => {
      const cnt = Number(map[id] || 0);
      if (id !== 'all' && id !== activeProd && cnt === 0) return '';
      return `<button type="button" class="filter-pill ${activeProd === id ? 'active' : ''}" ${attrName}="${esc(id)}"><span>${esc(PRODUCT_LABELS[id] || id)}</span><span class="cnt">${cnt}</span></button>`;
    }).join('');
  }

  function humanLeakKind(kind) {
    const k = String(kind || '').toLowerCase();
    if (k.includes('telemetry')) return ['隐私遥测已拦', 'warn'];
    if (k.includes('auto_peace')) return ['自动隔离接管', 'pass'];
    if (k.includes('direct_socket') || k.includes('host_socket')) return ['发现绕过直连', 'fail'];
    if (k.includes('split')) return ['出口分裂拦截', 'fail'];
    if (k.includes('fail_closed') || k.includes('failclosed')) return ['门禁熔断拦截', 'fail'];
    if (k.includes('bypass') || k.includes('direct')) return ['直连风险拦截', 'warn'];
    return [kind || '安全审计事件', 'warn'];
  }

  function humanLeakAction(action) {
    const a = String(action || '').toLowerCase();
    if (a === 'auto-peace') return '已自动切换隔离';
    if (a.startsWith('block')) return '已强制拦下';
    if (a === 'warn' || a === 'alert') return '仅风险提示';
    if (a === 'allow') return '已放行';
    return action || '—';
  }

  function humanLeakReason(reason) {
    const r = String(reason || '').trim();
    if (!r) return '已按安全策略拦截，未暴露本机真实 IP';
    if (/initializing egress check/i.test(r)) {
      return '正在初始化校验静态出口，已按安全策略先拦下（未走本机直连）';
    }
    if (/manual lock|manual fail-closed/i.test(r)) {
      return '已开启手动紧急熔断，阻断所有受护 AI 出站连接';
    }
    if (/upstream probe failed|context deadline exceeded|i\/o timeout|\btimeout\b|connection refused|\beof\b/i.test(r)) {
      return '静态出口线路短暂波动超时，已瞬间落闸拦下（未走本机直连，账号零风险）';
    }
    if (/egress ip mismatch|\bip mismatch\b|unexpected ip/i.test(r)) {
      return '检测到出口 IP 与预期不一致，已自动拦截防止账号串 IP';
    }
    if (/blocked by telemetry shield|\btelemetry\b/i.test(r)) {
      return '已自动拦下后台遥测与行为追踪上报，保护使用隐私';
    }
    if (/strict split|\bsplit\b/i.test(r)) {
      return '检测到多出口分裂风险，已拦截以保持单账号 IP 一致';
    }
    if (/^fail-closed:\s*/i.test(r)) {
      return '静态出口暂不可用，安全门禁已自动拦下请求（未走本机直连）';
    }
    if (/https?:\/\//i.test(r) || /\b(Get|Post|dial tcp|lookup |TLS handshake|no such host)\b/i.test(r)) {
      return '已按安全策略自动拦截异常连接（详情可展开排查数据查看）';
    }
    return r;
  }

  function humanLeakStory(item) {
    const kind = String((item && item.kind) || '').toLowerCase();
    const action = String((item && item.action) || '').toLowerCase();
    const rawReason = String((item && item.reason) || '');
    if (kind.includes('auto_peace') || action === 'auto-peace') {
      return {
        tone: 'safe',
        headline: '已自动替你切换回安全隔离模式',
        body: '检测到未受护的原生桌面窗口正在运行，PeaceClaude 已主动接管并切回静态出口保护，防止真实网络特征直接暴露。',
        valueBadge: '主动防漏保护已生效',
        nextStep: '无需手动操作，后续继续通过 PeaceClaude 启动即可。',
      };
    }
    if (kind.includes('telemetry') || /telemetry/i.test(rawReason)) {
      return {
        tone: 'safe',
        headline: '已静默拦下一次后台隐私追踪上报',
        body: '目标服务尝试发送使用统计、埋点或诊断事件，PeaceClaude 已在本地网关层丢弃该请求，你的操作习惯与本机环境未被上报。',
        valueBadge: '零影响正常对话 · 隐私已护住',
        nextStep: '无需任何处理，日常对话和编码不受影响。',
      };
    }
    if (kind.includes('direct_socket') || kind.includes('host_socket') || action === 'warn') {
      return {
        tone: 'warn',
        headline: '发现一次疑似绕过保护的直连尝试',
        body: '本机有进程尝试不经过 PeaceClaude 静态出口直接访问目标 AI 服务，继续直连可能导致出口 IP 不一致。',
        valueBadge: '已及时为你发出风险提醒',
        nextStep: '请在「安全检测」或首页确认浏览器 PAC 已开启，并尽量从 PeaceClaude 启动应用。',
      };
    }
    if (kind.includes('split') || /split/i.test(rawReason)) {
      return {
        tone: 'safe',
        headline: '已拦下一次出口分裂风险',
        body: '检测到当前连接可能走到与主账号不同的出口 IP，PeaceClaude 已主动阻断以守住单账号 IP 稳定性。',
        valueBadge: '避免账号 IP 跳变风控',
        nextStep: '无需急于重试，可在顶部「重检出口」确认恢复绿色放行后再继续。',
      };
    }
    if (/upstream probe failed|context deadline exceeded|i\/o timeout|\btimeout\b|connection refused|\beof\b/i.test(rawReason)) {
      return {
        tone: 'safe',
        headline: '已替你挡下一次出口波动时的裸连风险',
        body: '静态代理线路在刚才短暂超时，PeaceClaude 没有像普通软件那样偷偷切回你家宽带或公司网络直连，而是瞬间落闸拦截，确保真实本机 IP 零暴露、账号零风险。',
        valueBadge: '真实本机 IP 零暴露 · 账号安全无损',
        nextStep: '通常几秒内会自动恢复，无需手动处理；若长时间未恢复可点顶部「重检出口」。',
      };
    }
    if (/initializing egress check/i.test(rawReason)) {
      return {
        tone: 'safe',
        headline: '启动自检尚未完成，已先帮你锁住出站门禁',
        body: '刚启动或切换线路时，PeaceClaude 在确认静态出口 100% 匹配前不会放行任何 AI 请求，宁可慢一秒也不让真实 IP 漏出。',
        valueBadge: '启动期零裸连',
        nextStep: '等待顶部状态条变绿「静态出口放行」后即可安心使用。',
      };
    }
    if (/manual lock|manual fail-closed/i.test(rawReason)) {
      return {
        tone: 'safe',
        headline: '已按你的操作锁定出站保护门禁',
        body: '当前处于手动紧急熔断状态，所有受护 AI 请求都会在本地被拦下，确保没有任何流量溜出去。',
        valueBadge: '紧急熔断已可靠生效',
        nextStep: '排查完毕后，在顶部状态栏解除锁定或点击「重检出口」恢复正常。',
      };
    }
    if (/egress ip mismatch|\bip mismatch\b|unexpected ip/i.test(rawReason)) {
      return {
        tone: 'safe',
        headline: '发现出口 IP 异常变化，已第一时间拦截',
        body: '探测到的出口 IP 与你绑定的固定静态 IP 不符，PeaceClaude 立刻拦截了连接，防止账号被误判异地或异常切换。',
        valueBadge: '防串 IP 保护已生效',
        nextStep: '请先检查代理线路是否切到了其他节点，确认恢复固定 IP 后再继续使用。',
      };
    }
    return {
      tone: 'safe',
      headline: '已按安全策略自动拦下此次风险连接',
      body: humanLeakReason(rawReason),
      valueBadge: '真实本机 IP 未暴露',
      nextStep: '无需手工处理；如需核查底层原因，可展开下方「专业排查细节」。',
    };
  }

  function formatCaptureProto(protocol, method) {
    const p = String(protocol || '').trim().toUpperCase();
    const m = String(method || '').trim().toUpperCase();
    if (!p) return m || '—';
    if (!m || m === p) return p === 'CONNECT' ? 'HTTPS 隧道' : p;
    return `${p} ${m}`;
  }

  function humanCaptureAction(action) {
    if (action === 'proxy') return ['静态出口放行', 'pass'];
    if (action === 'direct') return ['本机直连', 'warn'];
    return ['已安全拦截', 'fail'];
  }

  function humanCaptureCategory(cat) {
    const map = {
      anthropic: 'Claude 对话与接口',
      claude: 'Claude 对话与接口',
      openai: 'OpenAI / Codex 接口',
      antigravity: 'Antigravity 接口',
      gemini: 'Gemini 接口',
      cursor: 'Cursor 接口',
      telemetry: '隐私遥测与埋点',
      oauth_login: '账号登录认证',
      ip_check: '出口 IP 探测',
      corporate: '企业内网白名单',
    };
    return map[cat] || cat || '常规请求';
  }

  function closeInspectDrawer() {
    $('inspect-drawer-backdrop')?.classList.add('hidden');
    $('inspect-drawer')?.classList.add('hidden');
  }

  function openInspectDrawer(kind, item) {
    const drawer = $('inspect-drawer');
    const backdrop = $('inspect-drawer-backdrop');
    if (!drawer || !backdrop || !item) return;

    const prod = item.product || 'other';
    currentDrawerJSON = JSON.stringify(item, null, 2);

    if (kind === 'leak') {
      const [kindLabel, kindCls] = humanLeakKind(item.kind);
      const actLabel = humanLeakAction(item.action);
      const story = humanLeakStory(item);
      $('inspect-drawer-title').textContent = `${PRODUCT_LABELS[prod] || prod} · 安心防护记录`;
      $('inspect-drawer-badges').innerHTML = `
        ${productBadgeHTML(prod)}
        <span class="status-tag ${kindCls}">${esc(kindLabel)}</span>
        <span class="status-tag muted-tag">${esc(actLabel)}</span>`;
      $('inspect-drawer-body').innerHTML = `
        <div class="drawer-story-card ${story.tone === 'warn' ? 'is-warn' : 'is-safe'}">
          <div class="drawer-story-head">
            <span class="drawer-story-ico" aria-hidden="true">${story.tone === 'warn' ? '!' : '✓'}</span>
            <div>
              <strong>${esc(story.headline)}</strong>
              <span class="drawer-story-pill">${esc(story.valueBadge)}</span>
            </div>
          </div>
          <p>${esc(story.body)}</p>
          <div class="drawer-story-next"><span>怎么处理：</span>${esc(story.nextStep)}</div>
        </div>
        <div class="drawer-kv-grid">
          <div class="drawer-kv-cell is-wide"><span>目标服务</span><code>${esc(item.host || '—')}${item.port ? ':' + item.port : ''}</code></div>
          <div class="drawer-kv-cell"><span>发生时间</span><code>${esc(fmtTime(item.timestamp))}</code></div>
          <div class="drawer-kv-cell"><span>受护 AI 产品</span><code>${esc(PRODUCT_LABELS[prod] || prod)}</code></div>
          <div class="drawer-kv-cell"><span>触发来源</span><code>${esc(item.process || '本地网关自动捕获')}</code></div>
          <div class="drawer-kv-cell"><span>拦截与结果</span><code>${esc(kindLabel)} · ${esc(actLabel)}</code></div>
        </div>
        <details class="tech-details">
          <summary>查看专业排查细节（原始事件代码、底层原因与脱敏 JSON）</summary>
          <div class="tech-details-body">
            <div class="drawer-tech-kv">
              <div><span>事件代码</span><code>${esc(item.kind || '—')}</code></div>
              <div><span>原始底层原因</span><code>${esc(item.reason || '—')}</code></div>
            </div>
            <pre class="code-box">${esc(currentDrawerJSON)}</pre>
          </div>
        </details>`;
    } else {
      const [actLabel, actCls] = humanCaptureAction(item.action);
      $('inspect-drawer-title').textContent = `${PRODUCT_LABELS[prod] || prod} · 脱敏请求详情`;
      $('inspect-drawer-badges').innerHTML = `
        ${productBadgeHTML(prod)}
        <span class="status-tag ${actCls}">${esc(actLabel)}</span>
        <span class="status-tag muted-tag">${esc(humanCaptureCategory(item.category))}</span>`;
      const isDirect = item.action === 'direct';
      const capTone = isDirect ? 'is-warn' : 'is-safe';
      const capHeadline = item.action === 'proxy'
        ? `请求已安全经由静态出口转发`
        : (isDirect ? '此请求命中白名单直连发出' : '此风险请求已被本地网关拦下');
      const summaryText = item.action === 'proxy'
        ? `PeaceClaude 已通过固定出口 ${item.egress_ip || ''} 转发本次请求，Token / Cookie 等敏感信息在记录前已自动打码脱敏。`
        : (isDirect
          ? '该请求命中登录认证白名单或企业内网规则，直接从本机网络发出，不干扰日常办公与登录。'
          : `该请求未满足安全放行条件并已被拦下，不会向目标服务暴露真实本机网络环境。`);
      const headers = item.request_headers || {};
      const headerEntries = Object.entries(headers);
      const headersHTML = headerEntries.length
        ? `<table class="drawer-headers-table"><thead><tr><th>Header</th><th>脱敏后的值</th></tr></thead><tbody>${headerEntries.map(([k, v]) => `<tr><td>${esc(k)}</td><td>${esc(v)}</td></tr>`).join('')}</tbody></table>`
        : '<p class="muted" style="font-size:12px;">此为加密 HTTPS 隧道或未携带可展示的请求头。</p>';
      $('inspect-drawer-body').innerHTML = `
        <div class="drawer-story-card ${capTone}">
          <div class="drawer-story-head">
            <span class="drawer-story-ico" aria-hidden="true">${isDirect ? '↗' : '✓'}</span>
            <div>
              <strong>${esc(capHeadline)}</strong>
              <span class="drawer-story-pill">${esc(item.action === 'proxy' ? '敏感令牌已自动脱敏' : (isDirect ? '仅白名单域名直连' : '本机真实 IP 未暴露'))}</span>
            </div>
          </div>
          <p>${esc(summaryText)}</p>
        </div>
        <div class="drawer-kv-grid">
          <div class="drawer-kv-cell is-wide"><span>目标地址</span><code>${esc(formatCaptureProto(item.protocol, item.method))} ${esc(item.host || '')}${esc(item.path || '')}</code></div>
          <div class="drawer-kv-cell is-wide"><span>出口 IP · 状态 / 耗时</span><code>${esc(item.egress_ip || '—')} · ${item.status_code || '—'} · ${item.duration_ms || 0}ms</code></div>
          <div class="drawer-kv-cell"><span>请求时间</span><code>${esc(fmtTime(item.timestamp))}</code></div>
          <div class="drawer-kv-cell"><span>受护 AI 产品</span><code>${esc(PRODUCT_LABELS[prod] || prod)}</code></div>
          <div class="drawer-kv-cell"><span>请求用途分类</span><code>${esc(humanCaptureCategory(item.category))}</code></div>
          <div class="drawer-kv-cell"><span>上下行流量</span><code>${fmtBytes(item.bytes_out)} 上传 / ${fmtBytes(item.bytes_in)} 下载</code></div>
        </div>
        <div>
          <strong style="font-size:13px;display:block;margin-bottom:6px;">脱敏请求头（Authorization / Cookie / Key 已自动打码）</strong>
          ${headersHTML}
        </div>
        <details class="tech-details">
          <summary>查看完整脱敏 JSON</summary>
          <div class="tech-details-body">
            <pre class="code-box">${esc(currentDrawerJSON)}</pre>
          </div>
        </details>`;
    }

    backdrop.classList.remove('hidden');
    drawer.classList.remove('hidden');
  }

  async function loadLeaks() {
    try {
      const d = await api(`/api/leaks?limit=150&product=${encodeURIComponent(currentLeaksProduct)}`);
      renderProductFilterBar('leaks-product-filters', d.product_counts, currentLeaksProduct, 'data-leaks-prod');
      const hits = d.host_direct_sockets || d.direct_sockets || [];
      const banner = $('host-sockets-banner');
      banner.classList.remove('hidden');
      if (hits.length === 0) {
        banner.className = 'host-sockets-banner';
        banner.innerHTML = '<span>本机进程扫描正常：未发现绕过 PeaceClaude 直连 AI 服务的异常连接</span>';
      } else {
        banner.className = 'host-sockets-banner danger';
        const hitList = hits.map((h) => `${h.process || h.command || '未知进程'}(PID ${h.pid}) -> ${h.dest_ip || ''}`).join(', ');
        banner.innerHTML = `
          <span>告警：发现 ${hits.length} 个绕过直连连接（${esc(hitList)}）</span>
          <div class="btn-row">
            <button type="button" class="btn btn-secondary btn-sm" id="btn-leak-enable-pac">开启浏览器 PAC</button>
            <button type="button" class="btn btn-primary btn-sm" id="btn-leak-rescan">重新扫描</button>
          </div>`;
      }
      const events = d.events || [];
      cachedLeaksById = new Map(events.map((ev) => [ev.id, ev]));
      const valStrip = $('leaks-value-strip');
      if (valStrip) {
        const stats = (statusData && statusData.stats) || {};
        const totalProtected = Number(stats.blocked_failclosed || 0) + Number(stats.blocked_telemetry || 0) + Number(stats.blocked_strict_split || 0);
        const displayCount = Math.max(totalProtected, events.length);
        if (displayCount > 0) {
          valStrip.classList.remove('hidden');
          valStrip.innerHTML = `<span class="leaks-value-dot" aria-hidden="true"></span><span>已为你累计拦截 <strong>${esc(displayCount)}</strong> 次风险与隐私追踪 · <strong>本机真实 IP 零暴露</strong></span>`;
        } else {
          valStrip.classList.add('hidden');
        }
      }
      $('leaks-tbody').innerHTML = events.length === 0
        ? '<tr><td colspan="6" class="muted">当前筛选下暂无拦截或风险记录</td></tr>'
        : events.map((ev) => {
          const [kindLabel, kindCls] = humanLeakKind(ev.kind);
          const actLabel = humanLeakAction(ev.action);
          const reasonText = humanLeakReason(ev.reason);
          return `
            <tr class="clickable" data-leak-id="${esc(ev.id)}">
              <td class="mono">${esc(fmtTime(ev.timestamp))}</td>
              <td>${productBadgeHTML(ev.product)}</td>
              <td><span class="status-tag ${kindCls}">${esc(kindLabel)}</span></td>
              <td class="mono">${esc(ev.host)}${ev.process ? ' · ' + esc(ev.process) : ''}</td>
              <td class="nowrap">${esc(actLabel)}</td>
              <td title="${esc(ev.reason || '')}">${esc(reasonText)}</td>
            </tr>`;
        }).join('');
    } catch (e) { toast(e.message, 'err'); }
  }

  async function loadCaptures() {
    try {
      const d = await api(`/api/capture?limit=150&product=${encodeURIComponent(currentCaptureProduct)}`);
      renderProductFilterBar('capture-product-filters', d.product_counts, currentCaptureProduct, 'data-cap-prod');
      if ($('toggle-capture')) $('toggle-capture').checked = !!d.enabled;
      if ($('capture-toggle-text')) $('capture-toggle-text').textContent = d.enabled ? '抓包已开启' : '抓包已关闭';
      $('capture-toggle-pill')?.classList.toggle('is-on', !!d.enabled);
      const items = d.records || d.captures || [];
      cachedCapturesById = new Map(items.map((c) => [c.id, c]));
      $('capture-tbody').innerHTML = items.length === 0
        ? '<tr><td colspan="8" class="muted">当前筛选下暂无抓包记录，可在右上角开启脱敏抓包</td></tr>'
        : items.map((c) => {
          const [actLabel, actCls] = humanCaptureAction(c.action);
          return `
            <tr class="clickable" data-cap-id="${esc(c.id)}">
              <td class="mono">${esc(fmtTime(c.timestamp))}</td>
              <td>${productBadgeHTML(c.product)}</td>
              <td class="mono">${esc(formatCaptureProto(c.protocol, c.method))}</td>
              <td class="mono">${esc(c.host)}${c.path ? esc(c.path) : ''}</td>
              <td>${esc(humanCaptureCategory(c.category))}</td>
              <td><span class="status-tag ${actCls}">${esc(actLabel)}</span></td>
              <td class="mono">${esc(c.egress_ip || '—')} · ${c.status_code || '—'} · ${c.duration_ms || 0}ms</td>
              <td class="mono">${fmtBytes(c.bytes_out)}↑ / ${fmtBytes(c.bytes_in)}↓</td>
            </tr>`;
        }).join('');
    } catch (e) { toast(e.message, 'err'); }
  }

  function checkBrowserFingerprint() {
    const opts = Intl.DateTimeFormat().resolvedOptions();
    const tz = opts.timeZone || '未知';
    const intlLocale = opts.locale || '未知';
    const lang = navigator.language || '未知';
    const langsList = navigator.languages || [];
    const langs = langsList.join(', ') || lang;
    const hasCNLang = langsList.some((x) => String(x).toLowerCase().startsWith('zh')) || String(lang).toLowerCase().startsWith('zh');
    const isNonCNIntl = !String(intlLocale).toLowerCase().startsWith('zh');
    const dnt = navigator.doNotTrack === '1' ? 'on' : 'off';
    const gpc = navigator.globalPrivacyControl ? 'on' : 'off';
    const isUS = tz.startsWith('America/') && lang.toLowerCase().startsWith('en') && !hasCNLang && isNonCNIntl;
    const isLoopbackPanel = location.hostname === '127.0.0.1' || location.hostname === 'localhost' || location.hostname === '::1';
    const adviceText = isUS
      ? '已处于隔离低风险环境'
      : isLoopbackPanel
      ? '当前为控制面板宿主视图（管理台不走代理，显示本机时区属正常），请点右上「隔离浏览器实测」开 fuck-claude.app 验证'
      : '请点右上「隔离浏览器实测」开 fuck-claude.app 验证';
    const itemCls = (ok) => (ok ? 'ok' : (isLoopbackPanel ? 'info' : 'warn'));
    $('browser-fp-grid').innerHTML = [
      ['浏览器时区', tz, tz.startsWith('America/')],
      ['UTC 偏移 (分钟)', String(-new Date().getTimezoneOffset()), -new Date().getTimezoneOffset() !== 480],
      ['首选语言', lang, lang.toLowerCase().startsWith('en')],
      ['Accept-Languages', langs, !hasCNLang],
      ['Intl Locale', intlLocale, isNonCNIntl],
      ['DNT / GPC 隐私信号', `DNT: ${dnt}, GPC: ${gpc}`, dnt === 'on' && gpc === 'on'],
      ['当前面板来源', location.origin, true],
      ['隔离建议', adviceText, isUS],
    ].map(([k, v, ok]) => `<div class="fp-item ${itemCls(ok)}"><div class="fp-k">${esc(k)}</div><div class="fp-v">${esc(v)}</div></div>`).join('');
  }

  // --- Wire Events ---
  hydrateIcons();

  document.querySelectorAll('.nav-item[data-tab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      userManuallyPickedTab = true;
      switchTab(btn.dataset.tab);
    });
  });
  $('net-subtabs')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-net-sub]');
    if (btn) switchNetSub(btn.dataset.netSub);
  });
  $('int-subtabs')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-int-sub]');
    if (btn) switchIntSub(btn.dataset.intSub);
  });

  // Bottom-Left Command Sheet
  const closeCommandSheet = () => {
    $('sidebar-command-sheet').classList.add('hidden');
    $('account-dock-btn').setAttribute('aria-expanded', 'false');
  };
  $('account-dock-btn').addEventListener('click', (ev) => {
    ev.stopPropagation();
    const sheet = $('sidebar-command-sheet');
    const opening = sheet.classList.contains('hidden');
    sheet.classList.toggle('hidden', !opening);
    $('account-dock-btn').setAttribute('aria-expanded', opening ? 'true' : 'false');
  });
  document.addEventListener('click', (ev) => {
    if (!$('sidebar-command-sheet').contains(ev.target) && !$('account-dock-btn').contains(ev.target)) {
      closeCommandSheet();
    }
  });
  $('quick-theme-seg').addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-qmode]');
    if (!btn) return;
    appearanceState.theme_mode = btn.dataset.qmode;
    editingSidePinned = false;
    saveAppearanceDebounced();
  });
  $('pop-go-appearance').addEventListener('click', () => { closeCommandSheet(); switchTab('appearance'); });
  $('pop-go-cloud')?.addEventListener('click', () => { closeCommandSheet(); switchTab('cloud'); });
  $('pop-go-remote').addEventListener('click', () => { closeCommandSheet(); switchTab('remote'); });
  $('pop-go-settings').addEventListener('click', () => { closeCommandSheet(); switchTab('network'); });
  $('pop-go-storage').addEventListener('click', () => { closeCommandSheet(); switchTab('storage'); });

  bindAvatarPicker('id-avatar-picker', 'id-edit-avatar');
  bindAvatarPicker('det-avatar-picker', 'det-edit-avatar');
  $('pop-edit-identity')?.addEventListener('click', async () => {
    closeCommandSheet();
    const profName = statusData?.active_profile || 'default';
    let activeAcct = (accountsData?.accounts || []).find((a) => a.active || a.name === profName);
    if (!activeAcct) {
      try {
        const list = await api('/api/accounts');
        accountsData = list;
        activeAcct = (list.accounts || []).find((a) => a.active || a.name === profName);
      } catch {}
    }
    const curDisplay = activeAcct?.display_name ?? statusData?.active_display_name ?? '';
    const curAvatar = activeAcct?.avatar_id || statusData?.active_avatar_id || '';
    $('id-modal-sub').textContent = `作用于当前活跃账号档案 @${profName} 及左下角身份标识`;
    $('id-edit-display').value = curDisplay;
    renderAvatarPicker('id-avatar-picker', 'id-edit-avatar', resolveAvatarID({ name: profName, avatar_id: curAvatar }));
    $('identity-modal').classList.remove('hidden');
    $('id-edit-display').focus();
  });
  const closeIdentityModal = () => $('identity-modal')?.classList.add('hidden');
  $('id-modal-close')?.addEventListener('click', closeIdentityModal);
  $('id-btn-cancel')?.addEventListener('click', closeIdentityModal);
  $('identity-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('identity-modal')) closeIdentityModal();
  });
  $('identity-form')?.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const profName = statusData?.active_profile || 'default';
    const payload = {
      name: profName,
      display_name: $('id-edit-display').value.trim(),
      avatar_id: $('id-edit-avatar').value,
    };
    try {
      await api('/api/accounts/update', { method: 'POST', body: JSON.stringify(payload) });
      closeIdentityModal();
      await Promise.all([refreshAll(), loadAccounts(false)]);
      toast('已更新显示昵称与 3D 动物头像', 'ok');
    } catch (e) { toast('保存失败: ' + e.message, 'err'); }
  });

  const toggleWorkbenchLock = async (locked) => {
    try {
      await api('/api/workbench/lock', { method: 'POST', body: JSON.stringify({ locked }) });
      await refreshAll();
    } catch (e) { toast(e.message); }
  };
  $('pop-lock-ui').addEventListener('click', () => { closeCommandSheet(); toggleWorkbenchLock(true); });
  $('btn-unlock-ui').addEventListener('click', () => toggleWorkbenchLock(false));
  $('pop-stop-active-desktop').addEventListener('click', async () => {
    closeCommandSheet();
    try {
      const r = await api('/api/accounts/stop-desktop', { method: 'POST', body: '{}' });
      toast(r.stopped > 0 ? '已停止当前账号 Claude Desktop' : '当前账号未运行 Desktop');
      loadAccounts(false);
    } catch (e) { toast(e.message); }
  });

  const sleepMs = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

  function openRestartConfirmModal() {
    if (gatewayRestarting) return;
    closeCommandSheet();
    const svc = statusData?.service || {};
    let managed = '独立后台进程';
    if (svc.launch_agent_loaded) {
      managed = svc.platform === 'linux' ? 'systemd 用户服务' : 'LaunchAgent';
    }
    const pid = statusData?.pid || '—';
    const port = statusData?.config?.listen?.control_port || 18899;
    $('restart-modal-meta').textContent = `当前 PID ${pid} · 托管方式 ${managed} · 控制端口 :${port}`;
    $('restart-confirm-modal')?.classList.remove('hidden');
    $('restart-btn-confirm')?.focus();
  }

  function closeRestartConfirmModal() {
    $('restart-confirm-modal')?.classList.add('hidden');
  }

  async function fetchHealthDirect(timeoutMs = 1500) {
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    const timer = ctrl ? setTimeout(() => ctrl.abort(), timeoutMs) : null;
    try {
      const res = await fetch('/api/health', {
        cache: 'no-store',
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (!res.ok) return null;
      return await res.json();
    } catch {
      return null;
    } finally {
      if (timer) clearTimeout(timer);
    }
  }

  async function executeGatewayRestart() {
    if (gatewayRestarting) return;
    gatewayRestarting = true;
    closeRestartConfirmModal();

    const topBtn = $('btn-restart-gateway');
    const popBtn = $('pop-restart-gateway');
    if (topBtn) {
      topBtn.disabled = true;
      topBtn.textContent = '重启中…';
    }
    if (popBtn) popBtn.disabled = true;
    if ($('gate-banner')) $('gate-banner').dataset.state = 'loading';
    if ($('gate-dot')) $('gate-dot').className = 'status-dot';
    if ($('gate-pill-text')) $('gate-pill-text').textContent = '网关重启中…';
    if ($('sb-status-dot')) $('sb-status-dot').className = 'status-dot';
    if ($('sb-gateway-status')) $('sb-gateway-status').textContent = '正在重启网关…';
    toast('正在重启安全网关，等待新进程就绪…', 'warn');

    let oldPid = Number(statusData?.pid || 0);
    try {
      const res = await api('/api/service/restart', { method: 'POST', body: '{}' });
      if (res && res.old_pid) oldPid = Number(res.old_pid);

      await sleepMs(450);
      const deadline = Date.now() + 18000;
      let newHealth = null;
      let lastSeenPid = 0;
      while (Date.now() < deadline) {
        const h = await fetchHealthDirect(1500);
        if (h && h.ok && h.pid) {
          lastSeenPid = Number(h.pid);
          if (oldPid === 0 || lastSeenPid !== oldPid) {
            newHealth = h;
            break;
          }
        }
        await sleepMs(300);
      }

      if (!newHealth) {
        gatewayRestarting = false;
        await refreshAll();
        if (lastSeenPid && lastSeenPid === oldPid) {
          toast(`安全网关重启超时：进程仍停留在原 PID ${oldPid}，请检查日志`, 'err');
        } else {
          toast('安全网关重启后暂未响应，请执行 peaceclaude service status 检查', 'err');
        }
        return;
      }

      // Wait briefly (up to 4s) for the newly started daemon's initial egress probe to settle so UI jumps straight to steady state.
      const probeDeadline = Date.now() + 4000;
      while (Date.now() < probeDeadline) {
        try {
          const st = await api('/api/status');
          if (st?.gate?.open || st?.gate?.last_probe?.checked_at) {
            break;
          }
        } catch {}
        await sleepMs(250);
      }

      gatewayRestarting = false;
      prevGateOpen = null;
      await Promise.allSettled([
        refreshAll(),
        loadAccounts(false),
        currentTab === 'security' ? loadDoctor() : Promise.resolve(),
        currentTab === 'leaks' ? loadLeaks() : Promise.resolve(),
        currentTab === 'capture' ? loadCaptures() : Promise.resolve(),
        currentTab === 'remote' ? loadRemote() : Promise.resolve(),
        currentTab === 'network' ? Promise.all([loadNativeBrowsers(), loadBrowserRouter()]) : Promise.resolve(),
      ]);
      toast(`安全网关已重启就绪（PID ${oldPid || '—'} → ${newHealth.pid}）`, 'ok');
    } catch (e) {
      gatewayRestarting = false;
      toast('触发网关重启失败: ' + (e?.message || '未知错误'), 'err');
      refreshAll();
    } finally {
      if (topBtn) {
        topBtn.disabled = false;
        topBtn.textContent = '重启网关';
      }
      if (popBtn) popBtn.disabled = false;
    }
  }

  $('btn-restart-gateway')?.addEventListener('click', openRestartConfirmModal);
  $('pop-restart-gateway')?.addEventListener('click', openRestartConfirmModal);
  $('restart-modal-close')?.addEventListener('click', closeRestartConfirmModal);
  $('restart-btn-cancel')?.addEventListener('click', closeRestartConfirmModal);
  $('restart-confirm-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('restart-confirm-modal')) closeRestartConfirmModal();
  });
  $('restart-btn-confirm')?.addEventListener('click', executeGatewayRestart);

  // Top Telemetry Rail Actions
  $('btn-recheck').addEventListener('click', () => withBtnBusy($('btn-recheck'), '探测中…', async () => {
    const res = await api('/api/check', { method: 'POST', body: '{}' });
    await refreshAll();
    const r = res.result || {};
    if (r.ok) {
      toast(`出口校验通过：${r.egress_ip} (${r.country || '—'}) · ${r.latency_ms || 0}ms · ${r.source || 'trace'}`, 'ok');
    } else {
      toast(`出口校验失败（门禁已锁定）：${r.failure_reason || '上游不可达'}`, 'err');
    }
  }));

  $('btn-lock-toggle').addEventListener('click', () => {
    const locked = !!(statusData && statusData.gate && statusData.gate.manual_lock);
    return withBtnBusy($('btn-lock-toggle'), locked ? '恢复中…' : '熔断中…', async () => {
      const r = await api('/api/lock', { method: 'POST', body: JSON.stringify({ locked: !locked, reason: locked ? '' : '控制台手动紧急熔断' }) });
      if (r && r.approval_required) {
        toast(r.message || '已发送至手机端 PeaceClaude，请使用 FaceID 批准解除熔断', 'warn', () => switchTab('remote'));
        loadRemoteGuard();
        pollRemoteApproval(r.approval?.id, async () => {
          toast('手机端已批准解除紧急熔断，静态 IP 出口恢复检查已完成', 'ok');
        });
        return;
      }
      await refreshAll();
      if (!locked) {
        toast(`已触发紧急熔断：切断 ${r.closed_conns || 0} 条活跃连接，已阻止 Claude 直连`, 'warn');
      } else {
        const openNow = !!(r.gate && r.gate.open);
        toast(openNow ? '已解除紧急熔断，静态 IP 出口已恢复放行' : '已解除手动熔断，但出口探测未通过仍锁定', openNow ? 'ok' : 'warn');
      }
    });
  });

  $('btn-launch-desktop').addEventListener('click', () => {
    return withBtnBusy($('btn-launch-desktop'), '启动中…', async () => {
      await launchDesktopWithRouterGuard({
        profileName: statusData?.active_profile || 'default',
        body: '{}',
        onSuccess: async (r) => {
          const extra = r.stopped_others && r.stopped_others.length ? '（已关闭原实例防回调串号）' : '';
          const handoff = r.handoff_from ? ` · 已自动从 ${r.handoff_from} 接管，对方将静默让出` : '';
          toast(`已打开 ${r.profile} Desktop (PID ${r.pid})${extra}${handoff}`, 'ok');
          loadAccounts(false);
        },
      });
    });
  });

  function notifyBrowserLaunch(r, baseMsg) {
    if (r && r.shield_warning) {
      toast(`${baseMsg} — 警告: ${r.shield_warning}`, 'warn');
      return;
    }
    if (r && r.shield_healed) {
      toast(`${baseMsg}（已自动热恢复指纹护盾）`, 'ok');
      return;
    }
    toast(baseMsg, 'ok');
  }

  $('btn-launch-browser').addEventListener('click', () => {
    if (guardLaunchNeedsSetup('隔离浏览器')) return;
    return withBtnBusy($('btn-launch-browser'), '打开中…', async () => {
      const r = await api('/api/launch/browser', { method: 'POST', body: '{}' });
      const bName = (r.browser || '').split('/').pop() || 'Browser';
      const pidHint = r.pid ? ` · PID ${r.pid}` : '';
      notifyBrowserLaunch(r, `已为档案 ${r.profile || 'default'} 打开独立隔离浏览器（${bName}${pidHint}），Cookie 与时区完全隔离`);
    });
  });

  // Inline & Global External-PAC Quick Restore Banners
  async function restoreSystemPAC(failPrefix) {
    const res = await api('/api/browser-pac', { method: 'POST', body: JSON.stringify({ enabled: true }) });
    const pac = res.status || res;
    renderPACStatus(pac);
    await refreshAll();
    if (pac.matches_peaceclaude) {
      toast('已为系统浏览器恢复 PeaceClaude PAC（仅分流 Claude 及已启用的 AI 安全域包，Google 登录与日常网页仍走直连）', 'ok');
    } else {
      toast((failPrefix || 'PAC 未能绑定到系统网络：') + (pac.note || '请检查系统网络设置权限'), 'err');
    }
  }
  $('btn-enable-pac-inline')?.addEventListener('click', () => withBtnBusy($('btn-enable-pac-inline'), '开启中…', () => restoreSystemPAC('PAC 未能绑定到系统网络：')));
  $('btn-restore-external-pac')?.addEventListener('click', () => withBtnBusy($('btn-restore-external-pac'), '恢复中…', () => restoreSystemPAC('恢复系统 PAC 失败：')));
  $('btn-dismiss-external-pac')?.addEventListener('click', () => {
    pacExternalDismissed = true;
    $('pac-external-banner')?.classList.add('hidden');
    $('account-pac-warn')?.classList.toggle('hidden', pacEnabled);
  });
  $('btn-cancel-temp-guard')?.addEventListener('click', () => withBtnBusy($('btn-cancel-temp-guard'), '还原中…', async () => {
    const r = await api('/api/auth/desktop-relogin/cancel', { method: 'POST', body: '{}' });
    toast(r.message || '已结束临时护航', 'ok');
    await refreshAll();
    await loadAccounts(false);
  }));

  // Accounts Actions
  $('btn-refresh-accounts').addEventListener('click', async () => {
    if (accountsSelectedProduct !== 'claude') {
      const prodObj = (productsOverviewData?.products || []).find((x) => x.id === accountsSelectedProduct);
      const label = prodObj?.name || accountsSelectedProduct;
      toast(`正在刷新 ${label} 账号与产品状态…`);
      await loadProductsOverview(false);
      toast(`已刷新 ${label} 账号与产品状态`, 'ok');
      return;
    }
    toast('正在刷新全部账号额度…');
    await Promise.all([loadAccounts(true), loadProductsOverview(true)]);
    toast('额度已更新');
  });
  $('btn-accounts-product-detail')?.addEventListener('click', () => {
    accountsDetailOpen = !accountsDetailOpen;
    renderAccountsProductView();
  });
  $('btn-converge-desktops').addEventListener('click', async () => {
    try {
      const r = await api('/api/launch/desktop', { method: 'POST', body: JSON.stringify({ keep_others: false }) });
      toast(`已保留当前使用账号 ${r.profile} (PID ${r.pid})，其余干扰窗口已关闭`);
      await loadAccounts(false);
    } catch (e) { toast(e.message); }
  });

  function todayLocalYMD() {
    const d = new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  }
  function suggestNextAccountName() {
    const existing = new Set(((accountsData && accountsData.accounts) || []).map((a) => a.name));
    let n = Math.max(2, existing.size + 1);
    while (existing.has(`account-${n}`)) n++;
    return `account-${n}`;
  }

  $('btn-open-create-account').addEventListener('click', () => {
    if (accountsSelectedProduct !== 'claude') {
      const prodObj = (productsOverviewData?.products || []).find((x) => x.id === accountsSelectedProduct);
      if (!prodObj?.supports_multi_profile) {
        openOneStopModal([accountsSelectedProduct]);
        return;
      }
      accountsProdCreateOpen = !accountsProdCreateOpen;
      renderAccountsProductView();
      if (accountsProdCreateOpen) {
        requestAnimationFrame(() => {
          $('product-accounts-stage')?.querySelector('[data-prod-input="name"]')?.focus();
        });
      }
      return;
    }
    $('create-name').value = suggestNextAccountName();
    $('create-display').value = '';
    $('create-note').value = '';
    $('create-plan').value = 'Pro';
    $('create-reg').value = todayLocalYMD();
    $('create-use-now').checked = true;
    $('account-create-modal').classList.remove('hidden');
    $('create-display').focus();
  });
  $('create-btn-close').addEventListener('click', () => $('account-create-modal').classList.add('hidden'));
  $('create-btn-cancel').addEventListener('click', () => $('account-create-modal').classList.add('hidden'));
  $('form-create-account').addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const payload = {
      name: $('create-name').value.trim(),
      display_name: $('create-display').value.trim(),
      note: $('create-note').value.trim(),
      manual_plan: $('create-plan').value,
      manual_registered_at: $('create-reg').value.trim(),
      use_now: $('create-use-now').checked,
    };
    try {
      const created = await api('/api/profiles/create', { method: 'POST', body: JSON.stringify(payload) });
      $('form-create-account').reset();
      $('create-use-now').checked = true;
      $('account-create-modal').classList.add('hidden');
      await refreshAll();
      await loadAccounts(false);
      notifySyncResults(created, '已创建隔离账号: ' + payload.name);
    } catch (e) { toast('创建失败: ' + e.message); }
  });

  // Delegated Account Card & Roster Events
  $('tab-accounts').addEventListener('click', async (ev) => {
    const secBtn = ev.target.closest('[data-acc-security]');
    if (secBtn) {
      switchTab('security');
      return;
    }
    const deskBtn = ev.target.closest('[data-acc-desktop]');
    const stopBtn = ev.target.closest('[data-acc-stop]');
    const browBtn = ev.target.closest('[data-acc-browser]');
    const reloginBtn = ev.target.closest('[data-relogin-desktop]');
    const clipBtn = ev.target.closest('[data-clip-oauth]');
    const detBtn = ev.target.closest('[data-acc-detail]');
    const cliBtn = ev.target.closest('[data-acc-cli]');
    const useBtn = ev.target.closest('[data-acc-use]');
    const delBtn = ev.target.closest('[data-acc-delete]');
    if (!deskBtn && !stopBtn && !browBtn && !reloginBtn && !clipBtn && !detBtn && !cliBtn && !useBtn && !delBtn) return;
    try {
      if (reloginBtn) {
        const name = reloginBtn.dataset.reloginDesktop;
        const r = await api('/api/auth/desktop-relogin/start', { method: 'POST', body: JSON.stringify({ profile: name, duration_sec: 300 }) });
        toast(r.message || '已启动 Desktop 重登临时护航', 'ok');
        await refreshAll();
        await loadAccounts(false);
      } else if (clipBtn) {
        const name = clipBtn.dataset.clipOauth;
        const r = await api('/api/auth/open-clipboard-oauth', { method: 'POST', body: JSON.stringify({ profile: name }) });
        toast(`已用隔离浏览器打开：${r.sanitized_url}（档案 ${r.profile}）`, 'ok');
        if (currentTab === 'network') loadBrowserRouter();
      } else if (deskBtn) {
        const name = deskBtn.dataset.accDesktop;
        await launchDesktopWithRouterGuard({
          profileName: name,
          body: { profile: name, set_active: true },
          onSuccess: async (r) => {
            const sw = r.stopped_others && r.stopped_others.length ? '（已关闭旧实例以防回调串号）' : '';
            const handoff = r.handoff_from ? ` · 已自动从 ${r.handoff_from} 接管，对方将静默让出` : '';
            notifySyncResults(r, `已切换至 ${name} Desktop (PID ${r.pid})${sw}${handoff}`);
            await refreshAll();
            await loadAccounts(false);
          },
        });
      } else if (stopBtn) {
        const name = stopBtn.dataset.accStop;
        await api('/api/accounts/stop-desktop', { method: 'POST', body: JSON.stringify({ name }) });
        toast(`已停止 ${name} Desktop`);
        await loadAccounts(false);
      } else if (browBtn) {
        const r = await api('/api/launch/browser', { method: 'POST', body: JSON.stringify({ profile: browBtn.dataset.accBrowser, url: 'https://claude.ai/login' }) });
        const bName = (r.browser || '').split('/').pop() || 'Browser';
        notifyBrowserLaunch(r, `已打开 ${browBtn.dataset.accBrowser} 隔离浏览器（${bName}${r.pid ? ' · PID ' + r.pid : ''}）`);
      } else if (detBtn) {
        await openAccountDetail(detBtn.dataset.accDetail, false);
      } else if (cliBtn) {
        const cmd = `peaceclaude cli --profile ${cliBtn.dataset.accCli}`;
        try { await navigator.clipboard.writeText(cmd); toast('已复制: ' + cmd); } catch { toast(cmd); }
      } else if (useBtn) {
        const name = useBtn.dataset.accUse;
        const useRes = await api('/api/profiles/use', { method: 'POST', body: JSON.stringify({ name }) });
        await refreshAll();
        await loadAccounts(false);
        notifySyncResults(useRes, '已设为当前使用: ' + name);
      } else if (delBtn) {
        const name = delBtn.dataset.accDelete;
        if (pendingConfirm.listDel !== name) {
          document.querySelectorAll('[data-acc-delete].confirming').forEach((b) => {
            b.classList.remove('confirming');
            b.textContent = '删除';
          });
          pendingConfirm.listDel = name;
          delBtn.classList.add('confirming');
          delBtn.textContent = '确认删除?';
          clearTimeout(pendingConfirm.listDelTimer);
          pendingConfirm.listDelTimer = setTimeout(() => {
            if (pendingConfirm.listDel === name) pendingConfirm.listDel = null;
            document.querySelectorAll('[data-acc-delete]').forEach((b) => {
              if (b.dataset.accDelete === name) {
                b.classList.remove('confirming');
                b.textContent = '删除';
              }
            });
          }, 4000);
          return;
        }
        clearTimeout(pendingConfirm.listDelTimer);
        pendingConfirm.listDel = null;
        delBtn.disabled = true;
        await api('/api/accounts/delete', { method: 'POST', body: JSON.stringify({ name }) });
        await Promise.all([refreshAll(), loadAccounts(false)]);
        toast('已删除账号: ' + name, 'ok');
      }
    } catch (e) { toast(e.message); }
  });

  // Detail Modal Events
  $('det-btn-close').addEventListener('click', () => $('account-detail-modal').classList.add('hidden'));
  $('account-detail-modal').addEventListener('click', (ev) => { if (ev.target === $('account-detail-modal')) $('account-detail-modal').classList.add('hidden'); });
  $('account-create-modal').addEventListener('click', (ev) => { if (ev.target === $('account-create-modal')) $('account-create-modal').classList.add('hidden'); });

  window.addEventListener('keydown', (ev) => {
    if (ev.isComposing) return;
    const tag = document.activeElement?.tagName;
    const typing = tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
    if (ev.key === 'Escape') {
      closeCommandSheet();
      closeInspectDrawer();
      $('cloud-adv-menu-pop')?.classList.add('hidden');
      $('btn-cloud-adv-menu')?.setAttribute('aria-expanded', 'false');
      $('account-detail-modal')?.classList.add('hidden');
      $('account-create-modal')?.classList.add('hidden');
      $('identity-modal')?.classList.add('hidden');
      $('cloud-vault-modal')?.classList.add('hidden');
      if (typeof closeCmdK === 'function') closeCmdK();
      else $('cmdk-modal')?.classList.add('hidden');
      if (typeof closeSelfUpdateModal === 'function') closeSelfUpdateModal();
      else $('self-update-modal')?.classList.add('hidden');
      if (typeof closeOneStopModal === 'function') closeOneStopModal();
      else $('onestop-setup-modal')?.classList.add('hidden');
      closeRestartConfirmModal();
      if (accountsProdCreateOpen) {
        accountsProdCreateOpen = false;
        renderAccountsProductView();
      }
      return;
    }
    if ((ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === 'k') {
      ev.preventDefault();
      if (typeof toggleCmdK === 'function') toggleCmdK();
      return;
    }
    if (!typing && (ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === 'l') {
      ev.preventDefault();
      toggleWorkbenchLock(!(statusData && statusData.ui_locked));
    }
    if (!typing && (ev.metaKey || ev.ctrlKey) && ev.key === ',') {
      ev.preventDefault();
      switchTab('network');
    }
  }, true);

  $('det-btn-refresh-usage').addEventListener('click', async () => {
    if (!currentDetailName) return;
    await openAccountDetail(currentDetailName, true);
    loadAccounts(false);
  });
  $('det-btn-desktop').addEventListener('click', async () => {
    if (!currentDetailName) return;
    try {
      const name = currentDetailName;
      await launchDesktopWithRouterGuard({
        profileName: name,
        body: { profile: name, set_active: true },
        onSuccess: async (r) => {
          const handoff = r.handoff_from ? ` · 已自动从 ${r.handoff_from} 接管，对方将静默让出` : '';
          notifySyncResults(r, `已切换至 ${name} Desktop (PID ${r.pid})${handoff}`);
          await openAccountDetail(name, false);
          await loadAccounts(false);
          await refreshAll();
        },
      });
    } catch (e) { toast(e.message); }
  });
  $('det-btn-stop-desktop').addEventListener('click', async () => {
    if (!currentDetailName) return;
    await api('/api/accounts/stop-desktop', { method: 'POST', body: JSON.stringify({ name: currentDetailName }) });
    await openAccountDetail(currentDetailName, false);
    await loadAccounts(false);
  });
  $('det-btn-browser').addEventListener('click', () => {
    if (!currentDetailName) return;
    return withBtnBusy($('det-btn-browser'), '打开中…', async () => {
      const r = await api('/api/launch/browser', { method: 'POST', body: JSON.stringify({ profile: currentDetailName, url: 'https://claude.ai/login' }) });
      const bName = (r.browser || '').split('/').pop() || 'Browser';
      notifyBrowserLaunch(r, `已打开 ${currentDetailName} 隔离浏览器（${bName}${r.pid ? ' · PID ' + r.pid : ''}）`);
    });
  });
  $('det-btn-copy-cli').addEventListener('click', async () => {
    if (!currentDetailName) return;
    const cmd = `peaceclaude cli --profile ${currentDetailName}`;
    try { await navigator.clipboard.writeText(cmd); toast('已复制: ' + cmd); } catch { toast(cmd); }
  });
  $('det-sec-badge')?.addEventListener('click', () => {
    $('account-detail-modal').classList.add('hidden');
    switchTab('security');
  });
  $('det-btn-use').addEventListener('click', async () => {
    if (!currentDetailName) return;
    const useRes = await api('/api/profiles/use', { method: 'POST', body: JSON.stringify({ name: currentDetailName }) });
    await openAccountDetail(currentDetailName, false);
    await refreshAll();
    await loadAccounts(false);
    notifySyncResults(useRes, '已设为当前使用: ' + currentDetailName);
  });
  $('det-edit-form').addEventListener('submit', async (ev) => {
    ev.preventDefault();
    if (!currentDetailName) return;
    const payload = {
      name: currentDetailName,
      display_name: $('det-edit-display').value.trim(),
      avatar_id: $('det-edit-avatar')?.value || '',
      note: $('det-edit-note').value,
      manual_plan: $('det-edit-plan').value,
      manual_registered_at: $('det-edit-reg').value,
      timezone: $('det-edit-tz').value,
      language: $('det-edit-lang').value,
    };
    try {
      const updated = await api('/api/accounts/update', { method: 'POST', body: JSON.stringify(payload) });
      const merged = (lastDetailView && lastDetailView.name === updated.name)
        ? {
            ...lastDetailView,
            ...updated,
            usage: updated.usage || lastDetailView.usage,
            security: updated.security || lastDetailView.security,
            running_desktop_pid: updated.running_desktop_pid ?? lastDetailView.running_desktop_pid,
            cli_command: updated.cli_command || lastDetailView.cli_command,
          }
        : updated;
      renderAccountDetail(merged);
      await Promise.all([refreshAll(), loadAccounts(false)]);
      toast('已保存账号信息与头像', 'ok');
    } catch (e) { toast('保存失败: ' + e.message, 'err'); }
  });
  $('det-btn-clean-dry').addEventListener('click', async () => {
    if (!currentDetailName) return;
    const rep = await api('/api/profiles/clean', { method: 'POST', body: JSON.stringify({ name: currentDetailName, dry_run: true }) });
    $('det-clean-output').textContent = JSON.stringify(rep, null, 2);
  });
  $('det-btn-clean-real').addEventListener('click', async () => {
    if (!currentDetailName) return;
    if (pendingConfirm.clean !== currentDetailName) {
      pendingConfirm.clean = currentDetailName;
      $('det-btn-clean-real').textContent = '确认清理并重生成指纹?';
      setTimeout(() => { pendingConfirm.clean = null; $('det-btn-clean-real').textContent = '清理指纹并备份'; }, 4000);
      return;
    }
    pendingConfirm.clean = null;
    $('det-btn-clean-real').textContent = '清理指纹并备份';
    const rep = await api('/api/profiles/clean', { method: 'POST', body: JSON.stringify({ name: currentDetailName, dry_run: false }) });
    $('det-clean-output').textContent = JSON.stringify(rep, null, 2);
    await openAccountDetail(currentDetailName, false);
    await loadAccounts(false);
    toast('已备份并重生成设备 UUID');
  });
  $('det-btn-delete').addEventListener('click', async () => {
    if (!currentDetailName) return;
    if (pendingConfirm.del !== currentDetailName) {
      pendingConfirm.del = currentDetailName;
      $('det-btn-delete').textContent = '确认永久删除?';
      setTimeout(() => { pendingConfirm.del = null; $('det-btn-delete').textContent = '删除账号'; }, 4000);
      return;
    }
    pendingConfirm.del = null;
    $('det-btn-delete').textContent = '删除账号';
    await api('/api/accounts/delete', { method: 'POST', body: JSON.stringify({ name: currentDetailName }) });
    $('account-detail-modal').classList.add('hidden');
    await Promise.all([refreshAll(), loadAccounts(false)]);
    toast('已删除账号', 'ok');
  });

  async function runDoctorFix(payload) {
    const res = await fetch('/api/doctor/fix', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload || {}),
    });
    const text = await res.text();
    let data = {};
    try { data = text ? JSON.parse(text) : {}; } catch { data = { raw: text }; }
    if (data.doctor) renderDoctor(data.doctor);
    await Promise.all([loadDoctor(), refreshAll(), loadAccounts(false)]);
    if (data.open_wizard) {
      openSetupWizard('direct');
    }
    const acts = data.actions || [];
    const errs = data.errors || (data.error ? [data.error] : []);
    if (errs.length > 0 && acts.length === 0) {
      toast('修复未完成：' + errs.join('；'), 'err');
      return;
    }
    if (errs.length > 0) {
      toast(`${acts.join('；')}（部分仍需处理：${errs.join('；')}）`, 'warn');
      return;
    }
    if (data.open_wizard && acts.length === 0) {
      toast('已为你打开「新设备 30 秒接入向导」，完成静态出口配置即可放行', 'ok');
      return;
    }
    toast(acts.length > 0 ? acts.join('；') : '当前无需要自动修复的风险项', acts.length > 0 ? 'ok' : 'warn');
  }

  function renderAutoHealStatus(ah, docSum) {
    const pill = $('btn-toggle-auto-heal');
    const pillTxt = $('auto-heal-pill-text');
    const banner = $('security-auto-heal-banner');
    const enabled = !ah || ah.enabled !== false;
    if (pill) {
      pill.classList.toggle('is-paused', !enabled);
      pill.dataset.enabled = enabled ? '1' : '0';
      pill.setAttribute('aria-pressed', enabled ? 'true' : 'false');
    }
    if (pillTxt) {
      pillTxt.textContent = enabled ? '自动巡检修复已开启' : '自动巡检修复已暂停';
    }
    if (banner) {
      const hasHeal = ah && ah.last_heal_at && !String(ah.last_heal_at).startsWith('0001-') && Array.isArray(ah.last_heal_actions) && ah.last_heal_actions.length > 0;
      const inCooldown = ah && ah.paused_until && !String(ah.paused_until).startsWith('0001-') && Date.parse(ah.paused_until) > Date.now();
      if (!enabled) {
        banner.className = 'auto-heal-banner is-paused';
        banner.textContent = '自动巡检修复已暂停：检测到异常时需手动点击「一键修复全部」；点击右上角胶囊可随时恢复自动守护。';
      } else if (inCooldown) {
        banner.className = 'auto-heal-banner is-paused';
        banner.textContent = `后台自动修复已进入冷却保护（避免频繁重试）：${ah.last_heal_error || '请检查网络波动后再试'}`;
      } else if (hasHeal) {
        banner.className = 'auto-heal-banner';
        banner.textContent = `最近已于 ${fmtTime(ah.last_heal_at)} 自动自愈：${ah.last_heal_actions.join('、')}（累计自动修复 ${ah.healed_total || 0} 次；管理员授权与手动熔断仍由你确认）`;
      } else {
        banner.className = 'auto-heal-banner hidden';
      }
    }
    if (docSum && docSum.critical_total > 0) {
      const secBadge = $('nav-security-badge');
      if (secBadge) {
        const anomalies = Number(docSum.fail_count || 0) + Number(docSum.warn_count || 0);
        if (anomalies === 0) {
          secBadge.textContent = `${docSum.critical_passed || docSum.critical_total}/${docSum.critical_total}`;
          secBadge.className = 'nav-count';
        } else {
          secBadge.textContent = `${anomalies} 异常`;
          secBadge.className = 'nav-count ' + ((docSum.fail_count || 0) > 0 ? 'danger' : 'warn');
        }
      }
    }
  }

  $('btn-toggle-auto-heal')?.addEventListener('click', () => withBtnBusy($('btn-toggle-auto-heal'), '切换中…', async () => {
    const curEnabled = $('btn-toggle-auto-heal')?.dataset.enabled !== '0';
    const next = !curEnabled;
    await api('/api/config/update', { method: 'POST', body: JSON.stringify({ auto_heal: next }) });
    await refreshAll();
    toast(next ? '已开启后台定期自动巡检修复（每 3 分钟静默自愈）' : '已暂停后台自动修复，改为手动点击修复', next ? 'ok' : 'warn');
  }));

  // Security / Leaks / Captures
  $('btn-run-doctor').addEventListener('click', () => withBtnBusy($('btn-run-doctor'), '检测中…', async () => {
    await loadDoctor();
    toast('全量 11 项安全检测已完成', 'ok');
  }));
  $('btn-fix-all-doctor')?.addEventListener('click', () => withBtnBusy($('btn-fix-all-doctor'), '修复中…', async () => {
    await runDoctorFix({ fix_all: true });
  }));
  $('btn-install-pf-card')?.addEventListener('click', () => withBtnBusy($('btn-install-pf-card'), '等待授权…', async () => {
    await runDoctorFix({ action: 'install_pf' });
  }));
  $('doctor-checks')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-doc-fix-id]');
    if (!btn) return;
    const act = btn.dataset.docFixAct;
    if (handleClientGuideAction(act)) return;
    withBtnBusy(btn, '修复中…', async () => {
      await runDoctorFix({ check_id: btn.dataset.docFixId, action: act });
    });
  });
  $('host-sockets-banner')?.addEventListener('click', async (ev) => {
    const pacBtn = ev.target.closest('#btn-leak-enable-pac');
    if (pacBtn) {
      return withBtnBusy(pacBtn, '开启中…', async () => {
        const res = await api('/api/browser-pac', { method: 'POST', body: JSON.stringify({ enabled: true }) });
        const pac = res.status || res;
        renderPACStatus(pac);
        await refreshAll();
        await loadLeaks();
        toast(pac.matches_peaceclaude ? '已开启系统浏览器 PAC 接管' : (pac.note || 'PAC 开启未生效'), pac.matches_peaceclaude ? 'ok' : 'err');
      });
    }
    const rescanBtn = ev.target.closest('#btn-leak-rescan');
    if (rescanBtn) {
      return withBtnBusy(rescanBtn, '扫描中…', async () => {
        await Promise.all([loadLeaks(), refreshAll()]);
        toast('已完成宿主机 Socket 重扫', 'ok');
      });
    }
  });
  $('btn-pause-recheck').addEventListener('click', () => withBtnBusy($('btn-pause-recheck'), '重检中…', async () => {
    const res = await api('/api/pause-and-recheck', { method: 'POST', body: '{}' });
    if (res.doctor) renderDoctor(res.doctor);
    await refreshAll();
    toast(`已暂停外网（切断 ${res.closed_conns || 0} 条连接）并完成重检`, 'ok');
  }));
  $('btn-copy-report').addEventListener('click', async () => {
    try {
      const txt = JSON.stringify({ status: statusData, doctor: await api('/api/doctor') }, null, 2);
      await navigator.clipboard.writeText(txt);
      toast('已复制诊断报告', 'ok');
    } catch (e) { toast('复制失败: ' + e.message, 'err'); }
  });
  $('btn-inspect-desktop').addEventListener('click', async () => {
    try {
      const rep = await api('/api/inspect/desktop');
      toast(rep.summary, rep.exposed_count > 0 ? 'warn' : 'ok');
    } catch (e) { toast(e.message, 'err'); }
  });
  $('btn-check-browser-fp').addEventListener('click', () => { checkBrowserFingerprint(); toast('浏览器指纹已刷新', 'ok'); });
  $('btn-go-native-shield')?.addEventListener('click', () => {
    switchTab('network');
    switchNetSub('proxy');
    setTimeout(() => {
      $('native-browsers-card')?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }, 80);
  });
  $('btn-launch-browser-fc')?.addEventListener('click', () => {
    if (guardLaunchNeedsSetup('隔离浏览器实测')) return;
    return withBtnBusy($('btn-launch-browser-fc'), '启动中…', async () => {
      const r = await api('/api/launch/browser', { method: 'POST', body: JSON.stringify({ url: 'https://fuck-claude.app/' }) });
      const bName = (r.browser || '').split('/').pop() || 'Browser';
      notifyBrowserLaunch(r, `已用 ${r.profile || 'default'} 隔离浏览器打开 fuck-claude.app（${bName}${r.pid ? ' · PID ' + r.pid : ''}），请点击 START SCAN 实测`);
    });
  });
  $('btn-run-diagnose').addEventListener('click', () => withBtnBusy($('btn-run-diagnose'), '探测中…', async () => {
    const el = $('diagnose-result');
    el.innerHTML = '<p class="muted">正在经静态 IP 探测上游端点…</p>';
    const rep = await api('/api/diagnose');
    const verdict = rep.classification || rep.verdict || 'unknown';
    const eps = rep.endpoints || rep.probes || [];
    el.innerHTML =
      `<div class="kv-row"><span>分诊结论 (${esc(verdict)})</span><code>${esc(rep.summary || '')}</code></div>` +
      (rep.recommendation ? `<div class="kv-row"><span>处理建议</span><code>${esc(rep.recommendation)}</code></div>` : '') +
      eps.map((p) => {
        const label = p.url || p.endpoint || '';
        const detail = p.detail || (p.error ? `失败: ${p.error}` : `HTTP ${p.status_code || '—'} · ${p.latency_ms || 0}ms`);
        return `<div class="kv-row"><span>${esc(label)}</span><code>${esc(detail)}</code></div>`;
      }).join('');
    toast(`三分诊完成：${verdict}`, verdict === 'healthy' ? 'ok' : 'warn');
  }));
  $('btn-refresh-leaks').addEventListener('click', loadLeaks);
  $('btn-clear-leaks').addEventListener('click', async () => {
    try { await api('/api/leaks/clear', { method: 'POST', body: '{}' }); loadLeaks(); refreshAll(); toast('已清空泄漏记录', 'ok'); } catch (e) { toast(e.message, 'err'); }
  });
  $('leaks-product-filters')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-leaks-prod]');
    if (!btn) return;
    currentLeaksProduct = btn.dataset.leaksProd || 'all';
    loadLeaks();
  });
  $('leaks-tbody')?.addEventListener('click', async (ev) => {
    const tr = ev.target.closest('tr[data-leak-id]');
    if (!tr) return;
    const id = tr.dataset.leakId;
    try {
      const item = cachedLeaksById.get(id) || await api('/api/leaks?id=' + encodeURIComponent(id));
      openInspectDrawer('leak', item);
    } catch (e) { toast('读取审计详情失败: ' + e.message, 'err'); }
  });
  $('toggle-capture').addEventListener('change', async (ev) => {
    try { await api('/api/capture/toggle', { method: 'POST', body: JSON.stringify({ enabled: ev.target.checked }) }); toast(ev.target.checked ? '已开启脱敏抓包' : '已关闭脱敏抓包', 'ok'); } catch (e) { toast(e.message, 'err'); }
  });
  $('btn-refresh-capture').addEventListener('click', loadCaptures);
  $('btn-clear-capture').addEventListener('click', async () => {
    try { await api('/api/capture/clear', { method: 'POST', body: '{}' }); loadCaptures(); refreshAll(); toast('已清空抓包记录', 'ok'); } catch (e) { toast(e.message, 'err'); }
  });
  $('capture-product-filters')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-cap-prod]');
    if (!btn) return;
    currentCaptureProduct = btn.dataset.capProd || 'all';
    loadCaptures();
  });
  $('capture-tbody').addEventListener('click', async (ev) => {
    const tr = ev.target.closest('tr[data-cap-id]');
    if (!tr) return;
    try {
      const item = await api('/api/capture?id=' + encodeURIComponent(tr.dataset.capId));
      openInspectDrawer('capture', item);
    } catch (e) { toast('读取抓包详情失败: ' + e.message, 'err'); }
  });
  $('btn-inspect-close')?.addEventListener('click', closeInspectDrawer);
  $('inspect-drawer-backdrop')?.addEventListener('click', closeInspectDrawer);
  $('btn-inspect-copy-json')?.addEventListener('click', async () => {
    if (!currentDrawerJSON) return;
    try { await navigator.clipboard.writeText(currentDrawerJSON); toast('已复制脱敏 JSON 详情', 'ok'); } catch { toast('复制失败', 'err'); }
  });
  $('btn-go-products-center')?.addEventListener('click', () => switchTab('integrations', 'products'));
  $('home-prod-grid')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('[data-home-prod]');
    if (!btn) return;
    selectAccountsProduct(btn.dataset.homeProd || 'claude');
  });
  $('btn-products-refresh')?.addEventListener('click', () => withBtnBusy($('btn-products-refresh'), '刷新中…', async () => {
    await loadProductsOverview(false);
    toast('多 AI 产品矩阵已刷新', 'ok');
  }));

  // Network & General Strategy Forms
  async function saveConfigPayload(payload, okMsg) {
    try {
      await api('/api/config/update', { method: 'POST', body: JSON.stringify(payload) });
      populateSettings._dirty = false;
      if ($('cfg-upstream-pass')) $('cfg-upstream-pass').value = '';
      await refreshAll();
      toast(okMsg);
    } catch (e) { toast('保存失败: ' + e.message); }
  }
  const parseDomainInputList = (raw) => {
    const seen = new Set();
    const out = [];
    for (const item of String(raw || '').split(/[\s,;，；]+/)) {
      const clean = item.trim().toLowerCase();
      if (!clean || seen.has(clean)) continue;
      seen.add(clean);
      out.push(clean);
    }
    return out;
  };
  const gatherAllSettings = () => ({
    upstream_mode: $('cfg-upstream-mode').value,
    upstream_address: $('cfg-upstream-addr').value.trim(),
    upstream_username: $('cfg-upstream-user').value,
    upstream_password: $('cfg-upstream-pass').value,
    expected_ip: $('cfg-expected-ip').value.trim(),
    allowed_countries: $('cfg-allowed-countries').value.split(',').map((s) => s.trim()).filter(Boolean),
    language: $('cfg-language').value.trim(),
    timezone: $('cfg-timezone').value.trim(),
    single_active_desktop: $('cfg-single-active').checked,
    auto_peace_desktop: $('cfg-auto-peace').checked,
    fail_closed: $('cfg-fail-closed').checked,
    sync_timezone: $('cfg-sync-tz').checked,
    telemetry_shield: $('cfg-telemetry-shield').checked,
    strict_domain_isolation: $('cfg-strict-split').checked,
    skip_probe_during_sse: $('cfg-skip-sse').checked,
    strip_host_anthropic_env: $('cfg-strip-host-env').checked,
    allow_corporate_direct: $('cfg-corp-direct').checked,
    proxy_auth_domains: $('cfg-proxy-auth-domains') ? $('cfg-proxy-auth-domains').checked : false,
    desktop_proxy_mode: $('cfg-desktop-proxy-mode') ? $('cfg-desktop-proxy-mode').value : 'pac',
    corporate_domains: $('cfg-corporate-domains') ? parseDomainInputList($('cfg-corporate-domains').value) : [],
    extra_claude_domains: $('cfg-extra-claude-domains') ? parseDomainInputList($('cfg-extra-claude-domains').value) : [],
    extra_blocked_domains: $('cfg-extra-blocked-domains') ? parseDomainInputList($('cfg-extra-blocked-domains').value) : [],
    pac_fallback_proxy: $('cfg-pac-fallback-proxy') ? $('cfg-pac-fallback-proxy').value.trim() : '',
    bypass_vpn: $('cfg-bypass-vpn') ? $('cfg-bypass-vpn').checked : true,
    vm_proxy_enabled: $('cfg-vm-proxy').checked,
  });
  $('cfg-desktop-proxy-mode')?.addEventListener('change', () => {
    saveConfigPayload(gatherAllSettings(), $('cfg-desktop-proxy-mode').value === 'pac'
      ? '已切换为智能分流 PAC 模式（重启 Claude Desktop 后生效）'
      : '已切换为强制全代理 + 绕过列表模式（重启 Claude Desktop 后生效）');
  });
  $('cfg-proxy-auth-domains')?.addEventListener('change', () => {
    saveConfigPayload(gatherAllSettings(), $('cfg-proxy-auth-domains').checked
      ? '已启用登录辅助域经静态 IP 代理，PAC 已热更新'
      : '已切换为仅分流 Claude 及已启用的 AI 安全域包（Google 登录与其余网站直连）');
  });
  $('cfg-bypass-vpn')?.addEventListener('change', () => {
    saveConfigPayload(gatherAllSettings(), $('cfg-bypass-vpn').checked
      ? '已开启直连物理网卡绕开 VPN，并立即重测静态出口链路'
      : '已切换为走系统默认路由（不再跳过公司 VPN）');
  });
  $('btn-clear-pac-fallback')?.addEventListener('click', () => {
    if ($('cfg-pac-fallback-proxy')) $('cfg-pac-fallback-proxy').value = '';
    saveConfigPayload(gatherAllSettings(), '已清空 PAC 兜底代理，非受护域名已恢复本机直连 (DIRECT)');
  });
  $('form-network').addEventListener('input', () => { populateSettings._dirty = true; });
  $('form-general').addEventListener('input', () => { populateSettings._dirty = true; });
  $('form-network').addEventListener('submit', (ev) => { ev.preventDefault(); saveConfigPayload(gatherAllSettings(), '代理配置已保存并热生效'); });
  $('form-general').addEventListener('submit', (ev) => { ev.preventDefault(); saveConfigPayload(gatherAllSettings(), '隔离与切号策略已保存'); });
  $('toggle-shared-rules').addEventListener('change', async (ev) => {
    const st = await api('/api/rules/toggle', { method: 'POST', body: JSON.stringify({ enabled: ev.target.checked }) });
    renderRules(st);
    toast(ev.target.checked ? '已开启跨账号规则共享' : '已关闭全局规则共享');
  });
  $('btn-toggle-pac').addEventListener('click', () => withBtnBusy($('btn-toggle-pac'), pacEnabled ? '关闭中…' : '开启中…', async () => {
    const want = !pacEnabled;
    const res = await api('/api/browser-pac', { method: 'POST', body: JSON.stringify({ enabled: want }) });
    if (res && res.approval_required) {
      toast(res.message || '已发送至手机端 PeaceClaude，请使用 FaceID 批准关闭 PAC', 'warn', () => switchTab('remote'));
      loadRemoteGuard();
      pollRemoteApproval(res.approval?.id, async () => {
        toast('手机端已批准关闭系统浏览器 PAC', 'ok');
      });
      return;
    }
    const pac = res.status || res;
    renderPACStatus(pac);
    await refreshAll();
    if (want) {
      if (pac.matches_peaceclaude) {
        toast('已为系统浏览器开启 PeaceClaude PAC（仅 Claude 及已启用的 AI 安全域包走静态 IP）', 'ok');
      } else {
        toast('开启 PAC 后检测未匹配：' + (pac.note || '请检查系统网络代理设置'), 'err');
      }
    } else {
      toast(pac.matches_peaceclaude ? '关闭 PAC 后仍生效，请检查系统网络' : '已关闭系统浏览器 PAC', pac.matches_peaceclaude ? 'warn' : 'ok');
    }
  }));
  $('btn-toggle-autostart')?.addEventListener('click', () => withBtnBusy($('btn-toggle-autostart'), '处理中…', async () => {
    const want = !autostartPolicyEnabled;
    const res = await api('/api/service/autostart', { method: 'POST', body: JSON.stringify({ enabled: want }) });
    if (res.service) renderServiceAutostart(res.service);
    await refreshAll();
    toast(res.message || (want ? '已开启开机自启守护' : '已关闭开机自启守护'), 'ok');
  }));

  async function openNativeBrowserGuide(browserID, showToast = true) {
    lastGuideBrowserID = browserID;
    const res = await api('/api/native-browsers/guide', {
      method: 'POST',
      body: JSON.stringify({ browser_id: browserID }),
    });
    lastGuideExtURL = res.extensions_url || '';
    if (lastGuideExtURL) {
      try { await navigator.clipboard.writeText(lastGuideExtURL); } catch {}
    }
    const box = $('nb-guide-box');
    if (box) {
      $('nb-guide-title').textContent = `${res.browser_name || browserID} 定向护航扩展加载指引（只需一次性拖入，重启不会自动加载）`;
      $('nb-guide-steps').innerHTML = (res.steps || []).map((s) => `<li>${esc(s)}</li>`).join('');
      box.classList.remove('hidden');
    }
    if (showToast) {
      toast(res.message + (lastGuideExtURL ? `（已复制 ${lastGuideExtURL}）` : ''), 'ok');
    }
    return res;
  }

  // Native Browser Multi-Select Protection Events
  $('nb-browser-grid')?.addEventListener('change', (ev) => {
    const cb = ev.target.closest('.nb-browser-cb');
    if (!cb) return;
    cb.closest('.nb-card')?.classList.toggle('is-selected', cb.checked);
  });
  $('nb-browser-grid')?.addEventListener('click', async (ev) => {
    const arcSelBtn = ev.target.closest('button[data-arc-select]');
    if (arcSelBtn) {
      const mode = arcSelBtn.dataset.arcSelect;
      const box = arcSelBtn.closest('.arc-spaces-box');
      if (box) {
        box.querySelectorAll('.arc-space-cb').forEach((cb) => {
          cb.checked = mode === 'all' ? true : cb.dataset.loaded === '1';
        });
      }
      return;
    }
    const btn = ev.target.closest('button[data-nb-guide]');
    if (!btn) return;
    const browserID = btn.dataset.nbGuide;
    await withBtnBusy(btn, '打开中…', () => openNativeBrowserGuide(browserID, true));
  });
  $('btn-nb-refresh')?.addEventListener('click', () => withBtnBusy($('btn-nb-refresh'), '检测中…', async () => {
    await loadNativeBrowsers();
    toast('原生浏览器护航状态已刷新', 'ok');
  }));
  const copyExtDirPath = async () => {
    const p = nativeBrowsersData?.extension_dir || '~/.peaceclaude/extensions/native-browser-shield';
    try { await navigator.clipboard.writeText(p); toast('已复制扩展目录: ' + p, 'ok'); } catch { toast(p); }
  };
  $('btn-nb-copy-path')?.addEventListener('click', copyExtDirPath);
  $('btn-nb-copy-path-guide')?.addEventListener('click', copyExtDirPath);
  $('btn-nb-open-finder')?.addEventListener('click', () => withBtnBusy($('btn-nb-open-finder'), '打开中…', async () => {
    const id = lastGuideBrowserID || (nativeBrowsersData?.browsers || []).find((b) => b.installed && b.supports_extension)?.id || 'arc';
    await openNativeBrowserGuide(id, true);
  }));
  $('btn-nb-copy-exturl')?.addEventListener('click', async () => {
    if (!lastGuideExtURL) return;
    try { await navigator.clipboard.writeText(lastGuideExtURL); toast('已复制扩展管理页地址: ' + lastGuideExtURL, 'ok'); } catch { toast(lastGuideExtURL); }
  });
  $('btn-nb-close-guide')?.addEventListener('click', () => $('nb-guide-box')?.classList.add('hidden'));
  $('btn-nb-apply')?.addEventListener('click', () => withBtnBusy($('btn-nb-apply'), '开启中…', async () => {
    const selected = Array.from(document.querySelectorAll('.nb-browser-cb:checked')).map((el) => el.value);
    const arcCheckboxes = Array.from(document.querySelectorAll('.arc-space-cb'));
    const arcProtectedProfiles = arcCheckboxes.length
      ? arcCheckboxes.filter((el) => el.checked).map((el) => el.value)
      : undefined;
    const body = { browsers: selected, enable_pac: true };
    if (arcProtectedProfiles !== undefined) body.arc_protected_profiles = arcProtectedProfiles;
    const res = await api('/api/native-browsers/protect', {
      method: 'POST',
      body: JSON.stringify(body),
    });
    if (res.report) renderNativeBrowsers(res.report);
    await refreshAll();
    const pendingExt = (res.report?.browsers || []).filter(
      (b) => selected.includes(b.id) && b.supports_extension && b.protection_level !== 'full'
    );
    if (pendingExt.length > 0) {
      await openNativeBrowserGuide(pendingExt[0].id, false);
      toast(`PAC 已开启！注意单纯重启浏览器不会自动加载扩展，请按下方指引把目录拖入 ${pendingExt[0].extensions_url || '扩展页'}`, 'warn');
    } else {
      toast('所选原生浏览器及 Arc Space 均已处于全链路护航状态！', 'ok');
    }
  }));

  // Smart Browser Router controls
  $('btn-router-save')?.addEventListener('click', () => withBtnBusy($('btn-router-save'), '保存中…', async () => {
    const extras = ($('cfg-router-extra-domains')?.value || '')
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);
    const st = await api('/api/router/config', {
      method: 'POST',
      body: JSON.stringify({
        fallback_browser_bundle: $('cfg-router-fallback')?.value || '',
        cli_auto_isolated_browser: !!$('cfg-router-cli-auto')?.checked,
        route_auth_domains: !!$('cfg-router-auth-domains')?.checked,
        extra_isolated_domains: extras,
      }),
    });
    renderBrowserRouter(st);
    await refreshAll();
    toast('智能浏览器路由设置已保存', 'ok');
  }));
  $('btn-router-set-default')?.addEventListener('click', () => withBtnBusy($('btn-router-set-default'), '切换中…', async () => {
    const fb = $('cfg-router-fallback')?.value || '';
    await enableSmartBrowserRouter({
      fallbackBundle: fb,
      onTimeout: () => {
        toast('尚未检测到系统默认浏览器变更；如未看到确认窗，可点「打开系统设置」手动选择 PeaceClaude', 'warn');
      },
    });
  }));
  $('btn-router-restore-default')?.addEventListener('click', () => withBtnBusy($('btn-router-restore-default'), '还原中…', async () => {
    const r = await api('/api/router/default-browser', { method: 'POST', body: JSON.stringify({ action: 'restore_fallback' }) });
    if (r.status) renderBrowserRouter(r.status);
    toast(r.message || '已还原系统默认浏览器', 'ok');
    pollBrowserRouterUntilTarget(false, {
      timeoutMs: 15000,
      onMatched: () => toast('系统默认浏览器已还原', 'ok'),
    });
    await refreshAll();
  }));
  $('btn-router-open-settings')?.addEventListener('click', () => withBtnBusy($('btn-router-open-settings'), '打开中…', async () => {
    const r = await api('/api/router/default-browser', { method: 'POST', body: JSON.stringify({ action: 'open_settings' }) });
    toast(r.message || '已打开 macOS 系统设置', 'ok');
  }));
  $('btn-router-test')?.addEventListener('click', () => withBtnBusy($('btn-router-test'), '判定中…', async () => {
    const url = ($('router-test-url')?.value || '').trim();
    if (!url) { toast('请先输入测试链接', 'warn'); return; }
    const box = $('router-test-result');
    const dec = await api('/api/router/test', { method: 'POST', body: JSON.stringify({ url }) });
    if (!box) return;
    const cls = dec.target === 'isolated_browser' ? 'isolated' : (dec.target === 'reject' ? 'reject' : 'fallback');
    const targetTxt = dec.target === 'isolated_browser'
      ? `隔离 Chrome（档案 ${dec.profile || 'default'}）`
      : dec.target === 'fallback_browser'
      ? `日常浏览器（${dec.fallback_name || dec.fallback_bundle || '原浏览器'}）`
      : dec.target === 'peaceclaude_ui'
      ? 'PeaceClaude 本地控制台'
      : '已拒绝';
    box.className = `router-test-result ${cls}`;
    box.innerHTML = `<strong>判定目标：${esc(targetTxt)}</strong><br/><span class="muted">脱敏地址：</span><code>${esc(dec.sanitized_url || '')}</code> · <span class="muted">${esc(dec.reason || '')}</span>`;
    box.classList.remove('hidden');
  }));

  // Appearance Studio Events
  $('app-theme-mode-seg').addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-mode]');
    if (!btn) return;
    appearanceState.theme_mode = btn.dataset.mode;
    editingSidePinned = false;
    saveAppearanceDebounced();
  });
  $('edit-side-seg').addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-eside]');
    if (!btn) return;
    editingSide = btn.dataset.eside;
    editingSidePinned = true;
    renderAppearanceUI();
  });
  $('preset-swatch-grid').addEventListener('click', (ev) => {
    const card = ev.target.closest('[data-preset-key]');
    if (!card) return;
    const key = card.dataset.presetKey;
    if (editingSide === 'light') {
      appearanceState.preset_light = key;
      appearanceState.custom_light = null;
    } else {
      appearanceState.preset_dark = key;
      appearanceState.custom_dark = null;
    }
    appearanceState.active_saved_theme = '';
    saveAppearanceDebounced();
  });
  $('texture-picker-grid')?.addEventListener('click', (ev) => {
    const card = ev.target.closest('[data-texture-key]');
    if (!card) return;
    appearanceState.surface_texture = card.dataset.textureKey || 'none';
    saveAppearanceDebounced();
  });
  $('btn-reset-side').addEventListener('click', () => {
    if (editingSide === 'light') appearanceState.custom_light = null;
    else appearanceState.custom_dark = null;
    saveAppearanceDebounced();
    toast('已恢复当前方案预设颜色');
  });
  ['accent', 'bg', 'text'].forEach((field) => {
    const updateHex = (val) => {
      if (!/^#[0-9a-f]{6}$/i.test(val.trim())) return;
      const customKey = editingSide === 'light' ? 'custom_light' : 'custom_dark';
      appearanceState[customKey] = { ...(appearanceState[customKey] || {}), [field]: val.toLowerCase() };
      appearanceState.active_saved_theme = '';
      saveAppearanceDebounced();
    };
    $(`pick-side-${field}`).addEventListener('input', (ev) => updateHex(ev.target.value));
    $(`hex-side-${field}`).addEventListener('change', (ev) => updateHex(ev.target.value));
  });
  $('select-ui-font').addEventListener('change', (ev) => { appearanceState.ui_font = ev.target.value; saveAppearanceDebounced(); });
  $('select-code-font').addEventListener('change', (ev) => { appearanceState.code_font = ev.target.value; saveAppearanceDebounced(); });
  $('select-ui-size').addEventListener('change', (ev) => { appearanceState.ui_font_size = Number(ev.target.value); saveAppearanceDebounced(); });
  $('select-code-size').addEventListener('change', (ev) => { appearanceState.code_font_size = Number(ev.target.value); saveAppearanceDebounced(); });

  $('btn-save-appearance')?.addEventListener('click', () => withBtnBusy($('btn-save-appearance'), '保存中…', async () => {
    clearTimeout(saveAppTimer);
    applyAppearance();
    await api('/api/appearance/update', { method: 'POST', body: JSON.stringify(appearanceState) });
    toast('已保存并应用当前主题配置', 'ok');
  }));

  // Remote Pairing Events
  $('remote-mode-seg').addEventListener('click', async (ev) => {
    const btn = ev.target.closest('button[data-rmode]');
    if (!btn) return;
    try {
      const res = await api('/api/remote/relay', { method: 'POST', body: JSON.stringify({ relay_mode: btn.dataset.rmode }) });
      if (res.status) renderRemote(res.status);
    } catch (e) { toast(e.message); }
  });
  $('btn-gen-pair-qr').addEventListener('click', async () => {
    try {
      const res = await api('/api/remote/pair', { method: 'POST', body: '{}' });
      if (res.status) renderRemote(res.status);
      toast('已签发 120 秒有效一次性配对通行证');
    } catch (e) { toast(e.message); }
  });
  $('btn-copy-pair-code').addEventListener('click', async () => {
    const code = remoteData?.active_pair?.code;
    if (!code) return;
    try { await navigator.clipboard.writeText(code); toast('已复制一次性配对码'); } catch { toast(code); }
  });
  $('btn-revoke-remote').addEventListener('click', async () => {
    const res = await api('/api/remote/revoke', { method: 'POST', body: '{}' });
    if (res.status) renderRemote(res.status);
    toast('已撤销所有已授权手机会话');
  });
  $('remote-devices-list').addEventListener('click', async (ev) => {
    const btn = ev.target.closest('[data-revoke-dev]');
    if (!btn) return;
    const res = await api('/api/remote/revoke', { method: 'POST', body: JSON.stringify({ id: btn.dataset.revokeDev }) });
    if (res.status) renderRemote(res.status);
    toast('已断开指定设备');
  });
  $('btn-save-remote').addEventListener('click', async () => {
    try {
      const res = await api('/api/remote/relay', {
        method: 'POST',
        body: JSON.stringify({
          relay_mode: 'lan',
          enabled: $('cfg-remote-enabled').checked,
          mobile_port: Number($('cfg-remote-port').value) || 18900,
        }),
      });
      if (res.status) renderRemote(res.status);
      toast('局域网 / Tailscale 端口配置已更新');
    } catch (e) { toast(e.message); }
  });
  $('btn-test-relay').addEventListener('click', async () => {
    const url = $('cfg-custom-relay-url').value.trim();
    $('remote-relay-test-msg').textContent = '探测中…';
    try {
      const res = await api('/api/remote/relay', { method: 'POST', body: JSON.stringify({ test_only: true, custom_relay_url: url }) });
      $('remote-relay-test-msg').textContent = res.health?.detail || (res.ok ? '连通正常' : '不可达');
    } catch (e) { $('remote-relay-test-msg').textContent = e.message; }
  });
  $('btn-save-custom-relay').addEventListener('click', async () => {
    try {
      const res = await api('/api/remote/relay', {
        method: 'POST',
        body: JSON.stringify({
          relay_mode: 'custom',
          custom_relay_url: $('cfg-custom-relay-url').value.trim(),
          relay_admin_token: $('cfg-custom-relay-token').value,
        }),
      });
      $('cfg-custom-relay-token').value = '';
      if (res.status) renderRemote(res.status);
      toast(res.health?.ok ? '自建中继已保存并探测通过' : '已保存自建中继（探测未通: ' + (res.health?.detail || '') + '）');
    } catch (e) { toast(e.message); }
  });
  async function saveRemoteSecurityPolicy() {
    try {
      await api('/api/remote/security-policy', {
        method: 'POST',
        body: JSON.stringify({
          allow_mobile_proxy_sync: $('cfg-remote-allow-proxy-sync').checked,
          require_mobile_approval: $('cfg-remote-require-approval').checked,
        }),
      });
      await loadRemoteGuard();
      toast('手机安全联动策略已更新', 'ok');
    } catch (e) {
      toast('保存联动策略失败: ' + e.message, 'err');
      await loadRemoteGuard();
    }
  }
  $('cfg-remote-allow-proxy-sync')?.addEventListener('change', saveRemoteSecurityPolicy);
  $('cfg-remote-require-approval')?.addEventListener('change', saveRemoteSecurityPolicy);
  $('remote-fences-list')?.addEventListener('click', async (ev) => {
    const btn = ev.target.closest('[data-release-fence]');
    if (!btn) return;
    try {
      await api('/api/remote/fences/release', {
        method: 'POST',
        body: JSON.stringify({ profile: btn.dataset.releaseFence }),
      });
      toast(`已解除账号 ${btn.dataset.releaseFence} 的多机隔离锁`, 'ok');
      await loadRemoteGuard();
    } catch (e) {
      toast('解除隔离失败: ' + e.message, 'err');
    }
  });


  // ===== 工作台接入：多 AI 安全域包 + Orca / T3 Code / Claude CLI 一键接入 =====
  const INT_CLIENT_NAMES = { claude_cli: 'Claude Code CLI', orca: 'Orca', t3code: 'T3 Code' };
  const INT_CLIENT_ORDER = ['claude_cli', 'orca', 't3code'];
  const INT_CLIENT_ICONS = { claude_cli: 'terminal', orca: 'activity', t3code: 'monitor' };
  const INT_PROVIDER_NAMES = { claude: 'Claude', antigravity: 'Antigravity', cursor: 'Cursor', codex: 'GPT·Codex' };
  const INT_PROVIDER_ORDER = ['claude', 'antigravity', 'cursor', 'codex'];
  const INT_STATUS = {
    integrated: ['已接入', 'pass'],
    out_of_sync: ['需同步', 'warn'],
    not_integrated: ['未接入', 'muted-tag'],
    not_installed: ['未安装', 'muted-tag'],
    error: ['异常', 'fail'],
  };
  let intData = null;        // GET /api/integrations
  let packData = null;       // GET /api/providers
  let intBusy = 0;           // 进行中的写操作数：期间静默刷新让路，避免重绘打断
  let intSig = '';
  let packSig = '';
  let intLastResults = [];
  let intLastOpMeta = { label: '最近一次操作结果', ts: 0, batch: false };
  const intUI = {};          // client -> { providers:Set, touched:bool, restart:bool }
  const intOpenPacks = new Set();
  const INT_PACK_DESC_OVERRIDES = {
    cursor: 'Cursor IDE / Agent 账号与接口',
  };

  const midTrunc = (str, max = 56) => {
    const t = String(str || '');
    if (t.length <= max) return t;
    const k = Math.floor((max - 1) / 2);
    return t.slice(0, k) + '…' + t.slice(t.length - k);
  };

  function intUIState(c) {
    let u = intUI[c.id];
    if (!u) u = intUI[c.id] = { providers: new Set(INT_PROVIDER_ORDER), touched: false, restart: true };
    // 未手动改过：已接入的提供方预选，否则默认全选
    if (!u.touched) {
      const cur = (c.providers || []).filter((p) => INT_PROVIDER_ORDER.includes(p));
      u.providers = new Set((c.status === 'integrated' || c.status === 'out_of_sync') && cur.length ? cur : INT_PROVIDER_ORDER);
    }
    return u;
  }

  const ISOLATION_MODE_LABELS = {
    env_dir: '独立目录环境变量',
    env_home_parent: '专属 HOME 父目录',
    isolated_home: '按需 HOME 沙盒 / 默认原生',
    native_only: '原生配置直通（只读）',
  };
  let productsOverviewData = null;
  let productsSig = '';
  let highlightedProductID = '';
  let prodExpandedCreate = '';
  let accountsSelectedProduct = 'claude';
  let accountsDetailOpen = false;
  let accountsProdCreateOpen = false;
  const prodExpandedProfiles = new Set();

  const PRODUCT_BADGE_MONO = {
    claude: { glyph: 'C', bg: 'rgba(224, 122, 85, 0.16)', fg: '#e07a55' },
    antigravity: { glyph: 'A', bg: 'rgba(99, 102, 241, 0.16)', fg: '#818cf8' },
    codex: { glyph: 'G', bg: 'rgba(16, 185, 129, 0.16)', fg: '#34d399' },
    gemini: { glyph: '✦', bg: 'rgba(56, 189, 248, 0.16)', fg: '#38bdf8' },
    cursor: { glyph: '⌘', bg: 'rgba(168, 85, 247, 0.16)', fg: '#c084fc' },
  };

  function selectAccountsProduct(productID) {
    const nextID = productID || 'claude';
    if (accountsSelectedProduct !== nextID) {
      accountsSelectedProduct = nextID;
      accountsProdCreateOpen = false;
    }
    renderProductsOverview(null, true);
    renderAccountsProductView();
  }

  function renderAccountsProductDetail(p) {
    const panel = $('accounts-product-detail-panel');
    if (!panel) return;
    if (!accountsDetailOpen || !p) {
      panel.classList.add('hidden');
      panel.innerHTML = '';
      return;
    }
    const t = p.traffic || {};
    const doms = p.protected_domains || [];
    const cli = p.cli_tool;
    const desk = p.desktop_tool;
    const deskInstall = p.desktop_install || null;
    let deskText = '桌面端未检测';
    if (desk && desk.installed) {
      deskText = desk.update_available
        ? `Desktop ${desk.current_version || '已装'} → ${desk.latest_version}`
        : `Desktop ${desk.current_version || '已安装'}`;
    } else if (deskInstall) {
      deskText = deskInstall.installed
        ? `Desktop ${deskInstall.version || '已安装'}`
        : (deskInstall.supported ? '桌面端未安装' : '仅 CLI / 网页');
    }
    const cliText = cli
      ? (cli.installed ? (cli.update_available ? `CLI ${cli.current_version} → ${cli.latest_version}` : `CLI ${cli.current_version || '已安装'}`) : 'CLI 未安装')
      : '无独立 CLI';
    const rootDir = p.profiles_root || p.native_dir || '';
    const packCtrl = p.pack_required
      ? `<span class="status-tag pass">必选护航域包</span>`
      : `<label class="prod-detail-pack-toggle" title="开关 ${esc(p.name)} 静态出口安全域包"><input type="checkbox" data-acc-prod-pack="${esc(p.pack_id)}"${p.pack_enabled ? ' checked' : ''} /><span>${p.pack_enabled ? '域包已开启' : '域包未开启'}</span></label>`;
    const oneStopBtn = deskInstall
      ? `<button type="button" class="btn ${p.onestop_ready ? 'btn-installed-state' : 'btn-secondary'} btn-sm" data-prod-act="onestop" data-product="${esc(p.id)}">${p.onestop_ready ? '✓ 已配置就绪' : '⚡ 一键安装配置'}</button>`
      : '';
    panel.classList.remove('hidden');
    panel.innerHTML = `
      <div class="prod-detail-head">
        <div class="prod-detail-title">
          <strong>${esc(p.name)} 产品详情</strong>
          <span class="status-tag muted-tag">${esc(ISOLATION_MODE_LABELS[p.isolation_mode] || p.isolation_mode || '隔离模式')}</span>
          ${packCtrl}
        </div>
        <div class="btn-row" style="flex-shrink:0;">
          ${oneStopBtn}
          <button type="button" class="btn btn-ghost btn-sm" data-acc-detail-act="go-matrix" data-product="${esc(p.id)}">前往产品与工作台 →</button>
          <button type="button" class="btn btn-ghost btn-sm" data-acc-detail-act="close">收起</button>
        </div>
      </div>
      <div class="prod-detail-grid">
        <div class="prod-detail-cell">
          <small class="muted">客户端与 CLI 版本</small>
          <div><strong>${esc(deskText)}</strong> · <span class="muted">${esc(cliText)}</span></div>
        </div>
        <div class="prod-detail-cell">
          <small class="muted">实时流量统计</small>
          <div class="prod-detail-inline">
            <span class="mono">放行 ${t.proxied || 0} · 拦截 ${t.blocked || 0}</span>
            <button type="button" class="btn btn-ghost btn-sm" data-prod-act="go-capture" data-pack="${esc(p.pack_id)}">抓包</button>
            <button type="button" class="btn btn-ghost btn-sm" data-prod-act="go-leaks" data-pack="${esc(p.pack_id)}">审计</button>
          </div>
        </div>
        <div class="prod-detail-cell prod-detail-wide">
          <small class="muted">隔离机制</small>
          <div>${esc(p.isolation_note || '—')}</div>
        </div>
        <div class="prod-detail-cell prod-detail-wide">
          <small class="muted">配置根目录</small>
          <div class="prod-detail-inline">
            <code class="prod-path-inline" title="${esc(rootDir)}">${esc(midTrunc(rootDir || '—', 72))}</code>
            ${rootDir ? `<button type="button" class="btn btn-ghost btn-sm" data-prod-act="copy-path" data-path="${esc(rootDir)}">复制</button><button type="button" class="btn btn-ghost btn-sm" data-prod-act="open-path" data-path="${esc(rootDir)}">Finder</button>` : ''}
          </div>
        </div>
      </div>
      ${doms.length ? `<div class="prod-detail-domains"><small class="muted">受护域名（${doms.length}）</small><div class="prod-domain-pills">${doms.map((d) => `<span class="prod-domain-pill mono">${esc(d)}</span>`).join('')}</div></div>` : ''}`;
  }

  function productAvatarHTML(mono, avatarURL, sizeCls) {
    const safeURL = (typeof avatarURL === 'string' && avatarURL.startsWith('https://')) ? avatarURL : '';
    const imgHTML = safeURL
      ? `<img class="prod-acc-avatar-img" src="${esc(safeURL)}" alt="" referrerpolicy="no-referrer" onload="this.classList.add('loaded')" onerror="this.remove()" />`
      : '';
    return `<div class="prod-acc-avatar${sizeCls ? ' ' + sizeCls : ''}" style="background:${mono.bg};color:${mono.fg};"><span>${esc(mono.glyph)}</span>${imgHTML}</div>`;
  }

  function productPlanBadgeHTML(acct) {
    if (!acct || !acct.plan) return '';
    let tierCls = '';
    if (acct.plan_tier === 'max') tierCls = 'tier-max';
    else if (acct.plan_tier === 'pro') tierCls = 'tier-pro';
    else if (acct.plan_tier === 'free') tierCls = 'tier-free';
    else tierCls = planTierClass(acct.plan);
    return `<span class="plan-badge ${tierCls}">${esc(acct.plan)}</span>`;
  }

  function productAccountHasIdentity(acct) {
    return !!(acct && (acct.display_name || acct.email || acct.plan || acct.auth_method || acct.account_id));
  }

  function formatSubStatusLabel(st) {
    const low = String(st || '').toLowerCase();
    if (!low) return '';
    if (low === 'active') return '订阅有效';
    if (low === 'trialing') return '试用中';
    if (low === 'past_due') return '待续费';
    if (low === 'canceled' || low === 'cancelled') return '已取消';
    return st;
  }

  function formatDateShort(raw) {
    const s = String(raw || '').trim();
    if (!s) return '';
    const d = new Date(s);
    if (Number.isNaN(d.getTime())) return s.slice(0, 10);
    return d.toISOString().slice(0, 10);
  }

  function renderAccountsProductView() {
    const products = productsOverviewData?.products || [];
    const selID = accountsSelectedProduct || 'claude';
    const selProd = products.find((x) => x.id === selID) || null;
    const isClaude = selID === 'claude';

    const detailBtn = $('btn-accounts-product-detail');
    if (detailBtn) {
      detailBtn.textContent = accountsDetailOpen ? '收起产品详情' : '产品详情';
      detailBtn.classList.toggle('btn-secondary', accountsDetailOpen);
      detailBtn.classList.toggle('btn-ghost', !accountsDetailOpen);
    }

    renderAccountsProductDetail(selProd);

    const heroSlot = $('account-hero-slot');
    const rosterWrap = $('account-roster-wrap');
    const claudeStrip = $('account-claude-cli-strip');
    const prodStage = $('product-accounts-stage');
    const refreshBtn = $('btn-refresh-accounts');
    const createBtn = $('btn-open-create-account');
    const summaryEl = $('accounts-summary-line');

    if (isClaude) {
      heroSlot?.classList.remove('hidden');
      claudeStrip?.classList.remove('hidden');
      prodStage?.classList.add('hidden');
      if (prodStage) prodStage.innerHTML = '';
      if (refreshBtn) refreshBtn.textContent = '刷新额度';
      if (createBtn) {
        createBtn.classList.remove('hidden');
        createBtn.textContent = '新增账号';
      }
      if (accountsData) {
        const items = accountsData.accounts || [];
        const runningItems = items.filter((a) => !!a.running_desktop_pid);
        const activatedCount = items.filter(isAccountActivated).length;
        const rec = accountsData.recommended_profile ? ` · 优先建议 ${accountsData.recommended_profile}` : '';
        if (summaryEl) {
          summaryEl.textContent = `${items.length} 个隔离档案 · ${activatedCount} 个已激活 · ${runningItems.length} 个 Desktop 运行中${rec}`;
        }
        $('account-multi-warn')?.classList.toggle('hidden', runningItems.length <= 1);
        rosterWrap?.classList.toggle('hidden', items.length <= 1);
      }
      return;
    }

    heroSlot?.classList.add('hidden');
    rosterWrap?.classList.add('hidden');
    claudeStrip?.classList.add('hidden');
    $('account-multi-warn')?.classList.add('hidden');
    prodStage?.classList.remove('hidden');
    if (refreshBtn) refreshBtn.textContent = '刷新状态';

    if (!selProd) {
      if (prodStage) prodStage.innerHTML = '<div class="card"><p class="muted">正在加载该产品账号与隔离档案…</p></div>';
      if (createBtn) createBtn.classList.add('hidden');
      return;
    }

    const profs = selProd.profiles || [];
    const activeProf = profs.find((x) => x.active) || profs[0] || {
      product: selProd.id,
      name: selProd.active_profile || 'default',
      display_name: selProd.active_profile || 'default',
      path: selProd.active_path || selProd.native_dir || '',
      auth_detected: !!selProd.active_auth_detected,
      auth_hint: selProd.active_auth_hint || '',
      launch_command: selProd.launch_command || selProd.launch_hint || '',
      is_default: true,
      active: true,
    };
    const otherProfs = profs.filter((x) => x.name !== activeProf.name);

    if (summaryEl) {
      if (selProd.supports_multi_profile) {
        summaryEl.textContent = `${selProd.name} · ${profs.length || 1} 个隔离档案 · 当前使用 @${activeProf.name} · ${selProd.pack_enabled ? '安全域包已护航' : '安全域包未开启'}`;
      } else {
        summaryEl.textContent = `${selProd.name} · 本机原生账号目录 · ${selProd.pack_enabled ? '安全域包已护航' : '安全域包未开启'}`;
      }
    }
    if (createBtn) {
      createBtn.classList.toggle('hidden', !selProd.supports_multi_profile);
      if (selProd.supports_multi_profile) {
        createBtn.textContent = `新增 ${selProd.name} 账号`;
      }
    }

    const mono = PRODUCT_BADGE_MONO[selProd.id] || { glyph: selProd.name.slice(0, 1), bg: 'var(--bg-subtle)', fg: 'var(--text)' };
    const acct = activeProf.account || selProd.active_account || null;
    const hasAcct = productAccountHasIdentity(acct);
    const heroTitle = (acct && (acct.display_name || acct.email)) || activeProf.display_name || activeProf.name;
    const heroStateLabel = (acct && (acct.email || acct.display_name))
      ? '● 已登录'
      : (activeProf.auth_detected ? '● 已检测到凭据' : '○ 待登录');
    const heroSubParts = [];
    if (hasAcct) {
      if (acct.email && acct.display_name) heroSubParts.push(acct.email);
      else if (acct.email && !acct.display_name && heroTitle !== acct.email) heroSubParts.push(acct.email);
      heroSubParts.push(`@${activeProf.name}`);
      if (acct.auth_method) heroSubParts.push(acct.auth_method);
      if (!acct.email && activeProf.auth_hint) heroSubParts.push(activeProf.auth_hint);
    }
    const heroSubText = hasAcct ? heroSubParts.join(' · ') : (activeProf.auth_hint || selProd.isolation_note || '');
    const privacyBadge = (acct && acct.privacy_mode === true) ? '<span class="status-tag pass">隐私模式</span>' : '';
    const launchMeta = OS_LAUNCH_META[selProd.id] || null;
    const deskInstalled = !!(selProd.desktop_install && selProd.desktop_install.installed);
    const launchBtns = [];
    if (launchMeta && deskInstalled && launchMeta.desktopLabel) {
      launchBtns.push(`<button type="button" class="btn btn-primary btn-sm" data-acc-launch-kind="desktop" data-acc-launch-product="${esc(selProd.id)}">${esc(launchMeta.desktopLabel)}</button>`);
    }
    if (launchMeta && launchMeta.webURL && launchMeta.webLabel) {
      const cls = launchBtns.length ? 'btn btn-secondary btn-sm' : 'btn btn-primary btn-sm';
      launchBtns.push(`<button type="button" class="${cls}" data-acc-launch-kind="browser" data-acc-launch-product="${esc(selProd.id)}">${esc(launchMeta.webLabel)}</button>`);
    }
    if (selProd.id !== 'cursor' && activeProf.launch_command) {
      launchBtns.push(`<button type="button" class="btn btn-secondary btn-sm" data-prod-act="copy-path" data-path="${esc(activeProf.launch_command)}">复制 CLI</button>`);
    }
    launchBtns.push(`<button type="button" class="btn btn-ghost btn-sm" data-acc-detail-act="toggle">${accountsDetailOpen ? '收起详情' : '产品详情'}</button>`);

    const envHint = selProd.env_var_name
      ? `${selProd.env_var_name}${activeProf.env_value ? '=' + activeProf.env_value : ''}`
      : '使用本机原生配置目录';

    const createFormHTML = (accountsProdCreateOpen && selProd.supports_multi_profile) ? `
      <div class="card prod-acc-create-card">
        <div class="roster-head" style="margin-bottom:10px;">
          <span class="roster-title">新增 ${esc(selProd.name)} 隔离账号档案</span>
          <span class="muted">自动创建独立配置目录，与现有账号登录态互不覆盖</span>
        </div>
        <div class="prod-inline-form" data-prod-form="${esc(selProd.id)}" data-acc-stage-form="1">
          <input type="text" data-prod-input="name" placeholder="档案英文 ID（如 work-2）" />
          <input type="text" data-prod-input="display_name" placeholder="展示名称（可选）" />
          <input type="text" data-prod-input="note" placeholder="备注说明（可选）" />
          <div class="prod-inline-form-actions">
            <label class="muted" style="display:inline-flex;align-items:center;gap:5px;margin-right:auto;font-size:12px;">
              <input type="checkbox" data-prod-input="use_now" checked /> 创建后设为当前使用
            </label>
            <button type="button" class="btn btn-ghost btn-sm" data-prod-act="toggle-create" data-product="${esc(selProd.id)}">取消</button>
            <button type="button" class="btn btn-primary btn-sm" data-prod-act="create-submit" data-product="${esc(selProd.id)}">确认创建</button>
          </div>
        </div>
      </div>` : '';

    let rosterInnerHTML = '';
    if (otherProfs.length > 0) {
      rosterInnerHTML = otherProfs.map((prof) => {
        const delKey = `${selProd.id}:${prof.name}`;
        const confirming = pendingConfirm.prodDelete === delKey;
        const canDel = !prof.is_default && !prof.active;
        const pAcct = prof.account || null;
        const pTitle = (pAcct && (pAcct.display_name || pAcct.email)) || prof.display_name || prof.name;
        const pSub = (pAcct && (pAcct.email || pAcct.auth_method))
          ? [pAcct.email, pAcct.auth_method].filter(Boolean).join(' · ')
          : (prof.auth_hint || midTrunc(prof.path || '', 68));
        const pStateText = (pAcct && (pAcct.email || pAcct.display_name))
          ? '已登录'
          : (prof.auth_detected ? '已检测到凭据' : '待登录');
        return `
          <div class="roster-row">
            <div class="roster-col-id">
              ${productAvatarHTML(mono, pAcct?.avatar_url, 'sm')}
              <div style="min-width:0;">
                <div class="roster-name-line">
                  <strong class="name-ellipsis" title="${esc(pTitle)}">${esc(pTitle)}</strong>
                  <span class="mono muted" style="font-size:11.5px;">@${esc(prof.name)}</span>
                  ${productPlanBadgeHTML(pAcct)}
                  <span class="status-tag ${prof.auth_detected ? 'pass' : 'muted-tag'}" style="font-size:10.5px;">${pStateText}</span>
                </div>
                <div class="roster-sub" title="${esc(pSub || prof.path || '')}">${esc(pSub)}</div>
              </div>
            </div>
            <div class="roster-col-state" style="min-width:170px;">
              <span class="mono-tag" title="${esc(prof.path || '')}">${esc(midTrunc(prof.path || '', 34))}</span>
            </div>
            <div class="btn-row">
              ${prof.launch_command ? `<button type="button" class="btn btn-ghost btn-sm" data-prod-act="copy-path" data-path="${esc(prof.launch_command)}">复制命令</button>` : ''}
              ${prof.path ? `<button type="button" class="btn btn-ghost btn-sm" data-prod-act="open-path" data-path="${esc(prof.path)}">Finder</button>` : ''}
              <button type="button" class="btn btn-secondary btn-sm" data-prod-act="use" data-product="${esc(selProd.id)}" data-profile="${esc(prof.name)}">设为使用</button>
              ${canDel ? `<button type="button" class="btn btn-danger-ghost btn-sm${confirming ? ' confirming' : ''}" data-prod-act="delete" data-product="${esc(selProd.id)}" data-profile="${esc(prof.name)}">${confirming ? '确认删除?' : '删除'}</button>` : ''}
            </div>
          </div>`;
      }).join('');
    } else if (selProd.supports_multi_profile) {
      rosterInnerHTML = `
        <div class="prod-acc-empty-hint">
          <span class="muted">当前仅启用默认档案，新增后即可为 ${esc(selProd.name)} 创建独立隔离目录，账号登录态与会话互不覆盖。</span>
          <button type="button" class="btn btn-secondary btn-sm" data-prod-act="toggle-create" data-product="${esc(selProd.id)}">新增隔离账号</button>
        </div>`;
    } else {
      rosterInnerHTML = `
        <div class="prod-acc-empty-hint">
          <span class="muted">${esc(selProd.name)} 使用本机原生账号目录（<code>${esc(selProd.native_dir || '~/.cursor')}</code>），网络出口与登录路由全程由 PeaceClaude 安全域包护航；切换账号请直接在 ${esc(selProd.name)} 应用内操作。</span>
        </div>`;
    }

    const cliStripHTML = selProd.id === 'cursor'
      ? `<div class="cli-strip"><div class="cli-strip-cmds"><span class="muted">护航方式</span><code>cursor 安全域包</code><code>${esc(selProd.native_dir || '~/.cursor')}</code></div><span class="muted">${esc(selProd.isolation_note || '')}</span></div>`
      : `<div class="cli-strip"><div class="cli-strip-cmds"><span class="muted">终端直连</span><code>peaceclaude run ${esc(selProd.id)}</code><code>peaceclaude run ${esc(selProd.id)} --profile &lt;ID&gt;</code></div><span class="muted">各档案物理隔离目录，互不覆盖登录态与历史会话</span></div>`;

    const metaCells = [];
    if (hasAcct) {
      const emailMethod = [acct.email || '—', acct.auth_method || ''].filter(Boolean).join(' · ');
      metaCells.push(`
        <div class="prod-acc-meta-cell">
          <small class="muted">账号邮箱 / 登录方式</small>
          <span class="prod-path-inline" title="${esc(emailMethod)}">${esc(emailMethod)}</span>
        </div>`);
      const planParts = [];
      if (acct.plan) planParts.push(acct.plan);
      if (acct.subscription_status) planParts.push(formatSubStatusLabel(acct.subscription_status));
      if (acct.account_id) planParts.push(acct.account_id);
      if (acct.subscription_until) planParts.push(`至 ${formatDateShort(acct.subscription_until)}`);
      const planSummary = planParts.length ? planParts.join(' · ') : (acct.source ? `来源 ${acct.source}` : '—');
      metaCells.push(`
        <div class="prod-acc-meta-cell">
          <small class="muted">订阅套餐 / 账号 ID</small>
          <span class="prod-path-inline" title="${esc(planSummary)}">${esc(planSummary)}</span>
        </div>`);
    }
    metaCells.push(`
      <div class="prod-acc-meta-cell">
        <small class="muted">隔离环境变量 / 策略</small>
        <code class="prod-path-inline" title="${esc(envHint)}">${esc(midTrunc(envHint, 58))}</code>
      </div>`);
    metaCells.push(`
      <div class="prod-acc-meta-cell">
        <small class="muted">档案配置目录</small>
        <div class="prod-detail-inline">
          <code class="prod-path-inline" title="${esc(activeProf.path || '')}">${esc(midTrunc(activeProf.path || '—', 58))}</code>
          ${activeProf.path ? `<button type="button" class="btn btn-ghost btn-sm" data-prod-act="copy-path" data-path="${esc(activeProf.path)}">复制</button><button type="button" class="btn btn-ghost btn-sm" data-prod-act="open-path" data-path="${esc(activeProf.path)}">Finder</button>` : ''}
        </div>
      </div>`);

    if (prodStage) {
      prodStage.innerHTML = `
        <article class="card prod-acc-hero">
          <div class="prod-acc-hero-top">
            <div class="prod-acc-hero-id">
              ${productAvatarHTML(mono, acct?.avatar_url, '')}
              <div style="min-width:0;">
                <div class="prod-acc-title-row">
                  <strong class="name-ellipsis" title="${esc(heroTitle)}">${esc(heroTitle)}</strong>
                  ${productPlanBadgeHTML(acct)}
                  <span class="active-use-badge">当前使用</span>
                  <span class="status-tag ${activeProf.auth_detected ? 'pass' : 'muted-tag'}">${heroStateLabel}</span>
                  ${privacyBadge}
                </div>
                <div class="prod-acc-sub" title="${esc(heroSubText)}">${esc(heroSubText)}</div>
              </div>
            </div>
            <div class="btn-row prod-acc-actions">${launchBtns.join('')}</div>
          </div>
          <div class="prod-acc-meta-row">${metaCells.join('')}</div>
        </article>
        ${createFormHTML}
        <div class="card roster-card" style="margin-top:var(--sp-3);">
          <div class="roster-head">
            <span class="roster-title">${selProd.supports_multi_profile ? `其他 ${esc(selProd.name)} 隔离档案` : `${esc(selProd.name)} 账号模式说明`}</span>
            <span class="muted">${selProd.supports_multi_profile ? (otherProfs.length ? `共 ${otherProfs.length} 个待命档案` : '暂无其他待命档案') : '原生单目录'}</span>
          </div>
          <div class="roster-rows">${rosterInnerHTML}</div>
        </div>
        ${cliStripHTML}`;
    }
  }

  function renderProductsOverview(data, force = false) {
    if (data) productsOverviewData = data;
    if (!productsOverviewData) return;
    const products = productsOverviewData.products || [];
    updateOneStopEntryButtons(products);
    const sig = JSON.stringify([
      products,
      prodExpandedCreate,
      Array.from(prodExpandedProfiles).sort(),
      highlightedProductID,
      pendingConfirm.prodDelete,
      Array.from(intOpenPacks),
      accountsSelectedProduct,
      accountsDetailOpen,
      accountsProdCreateOpen,
      (accountsData?.accounts || []).length,
    ]);
    updateIntSubBadges();
    if (sig === productsSig && !force) return;
    productsSig = sig;

    // 1. 多账号中心：顶部多 AI 护航矩阵产品切换卡
    const homeGrid = $('home-prod-grid');
    if (homeGrid) {
      homeGrid.innerHTML = products.map((p) => {
        const t = p.traffic || {};
        const isSel = p.id === accountsSelectedProduct;
        const stDot = p.pack_enabled ? 'ok' : 'warn';
        const stText = p.pack_enabled ? '已护航' : '未开启';
        let subFull = '';
        const pa = p.active_account || null;
        if (p.id === 'claude') {
          const cnt = (accountsData?.accounts?.length) || (p.profiles || []).length || 1;
          subFull = `${cnt} 个账号 · 当前: ${p.active_profile || 'default'}`;
        } else if (pa && (pa.display_name || pa.email)) {
          const who = pa.display_name || pa.email;
          subFull = pa.plan ? `${pa.plan} · ${who}` : `当前: ${who}`;
        } else if (pa && pa.auth_method) {
          const cnt = (p.profiles || []).length || 1;
          subFull = `${cnt} 个档案 · ${pa.auth_method}`;
        } else if (p.supports_multi_profile) {
          const cnt = (p.profiles || []).length || 1;
          subFull = `${cnt} 个档案 · 当前: ${p.active_profile || 'default'}`;
        } else {
          subFull = `原生目录 · ${p.active_auth_detected ? '已登录' : '待检测'}`;
        }
        return `
          <button type="button" class="home-prod-chip${isSel ? ' active' : ''}" data-home-prod="${esc(p.id)}" aria-pressed="${isSel ? 'true' : 'false'}" title="${esc(p.name)} · 点击查看该产品账号列表与详情">
            <div class="home-prod-chip-top">
              <span class="home-prod-chip-name">${esc(p.name)}</span>
              <span class="status-tag ${p.pack_enabled ? 'pass' : 'muted-tag'}" style="padding:1px 6px;font-size:10.5px;">
                <span class="status-dot ${stDot}" style="width:6px;height:6px;margin-right:4px;"></span>${stText}
              </span>
            </div>
            <div class="home-prod-chip-sub">${esc(subFull)}</div>
            <div class="home-prod-chip-meta">放行 ${t.proxied || 0} · 拦截 ${t.blocked || 0}</div>
          </button>`;
      }).join('') || '<span class="muted">暂无 AI 产品信息</span>';
    }
    renderAccountsProductView();

    // 2. AI 产品与工作台中心：受护 AI 产品矩阵
    const matrix = $('int-products-matrix');
    if (matrix) {
      matrix.innerHTML = products.map((p) => {
        const t = p.traffic || {};
        const doms = p.protected_domains || [];
        const cli = p.cli_tool;
        let cliBadge = '<span class="status-tag muted-tag">桌面 / 扩展为主</span>';
        if (cli) {
          if (!cli.installed) cliBadge = '<span class="status-tag muted-tag">CLI 未安装</span>';
          else if (cli.update_available) cliBadge = `<span class="status-tag warn">CLI ${esc(cli.current_version)} → ${esc(cli.latest_version)}</span>`;
          else cliBadge = `<span class="status-tag pass">CLI ${esc(cli.current_version || '已安装')}</span>`;
        }
        const desktop = p.desktop_tool;
        const deskInstall = p.desktop_install || null;
        let desktopBadge = '';
        if (desktop && desktop.installed) {
          if (desktop.upgrading) {
            desktopBadge = `<button type="button" class="status-tag warn prod-desktop-badge-btn" data-prod-act="go-updates" title="正在升级 Claude Desktop，点击查看进度"><span class="btn-spinner btn-spinner-xs" aria-hidden="true"></span><span>Desktop 升级中…</span></button>`;
          } else if (desktop.update_available) {
            desktopBadge = `<button type="button" class="status-tag warn prod-desktop-badge-btn" data-prod-act="upgrade-desktop" title="点击从官方源下载校验签名，自动重启原隔离窗口并升级 Claude Desktop">Desktop ${esc(desktop.current_version)} → ${esc(desktop.latest_version)} · 升级</button>`;
          } else if (desktop.current_version) {
            desktopBadge = `<span class="status-tag pass">Desktop ${esc(desktop.current_version)}</span>`;
          }
        } else if (deskInstall) {
          if (deskInstall.installed) {
            desktopBadge = `<span class="status-tag pass">Desktop ${esc(deskInstall.version || '已安装')}</span>`;
          } else if (deskInstall.supported) {
            desktopBadge = `<span class="status-tag muted-tag">桌面端未安装</span>`;
          } else {
            desktopBadge = `<span class="status-tag muted-tag" title="${esc(deskInstall.unsupported_reason || '')}">仅 CLI / 网页</span>`;
          }
        }
        const oneStopBtn = deskInstall
          ? `<button type="button" class="btn ${p.onestop_ready ? 'btn-installed-state' : 'btn-secondary'} btn-sm prod-onestop-btn" data-prod-act="onestop" data-product="${esc(p.id)}" title="${esc(p.onestop_ready ? '已安装并配置完成，无需重复点击；点击可查看详情或快捷启动' : '一键下载、校验并配置该产品')}">${p.onestop_ready ? '✓ 已配置就绪' : '⚡ 一键安装配置'}</button>`
          : '';
        const isoLabel = ISOLATION_MODE_LABELS[p.isolation_mode] || p.isolation_mode || '隔离模式';
        const isCreating = prodExpandedCreate === p.id;
        const profList = p.profiles || [];
        let profilesHTML = '';
        if (p.supports_multi_profile) {
          const activeProf = profList.find((x) => x.active) || profList[0];
          const otherProfs = activeProf ? profList.filter((x) => x !== activeProf) : [];
          const orderedProfs = activeProf ? [activeProf, ...otherProfs] : profList;
          const hasPendingDelInOthers = otherProfs.some((x) => pendingConfirm.prodDelete === `${p.id}:${x.name}`);
          const isExpanded = prodExpandedProfiles.has(p.id) || hasPendingDelInOthers;
          const visibleProfs = (otherProfs.length > 0 && !isExpanded && activeProf) ? [activeProf] : orderedProfs;
          const rows = visibleProfs.map((prof) => {
            const delKey = `${p.id}:${prof.name}`;
            const confirming = pendingConfirm.prodDelete === delKey;
            const canDel = !prof.is_default && !prof.active;
            return `
              <div class="prod-profile-item ${prof.active ? 'active' : ''}">
                <div class="prod-profile-top">
                  <div class="prod-profile-name-row">
                    <strong>${esc(prof.display_name || prof.name)}</strong>
                    <span class="mono muted" style="font-size:11px;">@${esc(prof.name)}</span>
                    ${prof.active ? '<span class="status-tag pass" style="padding:1px 6px;font-size:10.5px;">当前使用</span>' : ''}
                    ${prof.auth_hint ? `<span class="muted" style="font-size:11px;">· ${esc(prof.auth_hint)}</span>` : ''}
                  </div>
                  <div class="btn-row" style="flex-shrink:0;">
                    <button type="button" class="btn btn-ghost btn-sm" data-prod-act="copy-path" data-path="${esc(prof.path || '')}">复制</button>
                    <button type="button" class="btn btn-ghost btn-sm" data-prod-act="open-path" data-path="${esc(prof.path || '')}">Finder</button>
                    ${prof.active ? '' : `<button type="button" class="btn btn-secondary btn-sm" data-prod-act="use" data-product="${esc(p.id)}" data-profile="${esc(prof.name)}">设为当前</button>`}
                    ${canDel ? `<button type="button" class="btn btn-danger-ghost btn-sm${confirming ? ' confirming' : ''}" data-prod-act="delete" data-product="${esc(p.id)}" data-profile="${esc(prof.name)}">${confirming ? '确认删除?' : '删除'}</button>` : ''}
                  </div>
                </div>
                <div class="prod-path-code" title="${esc(prof.path || '')}">${esc(midTrunc(prof.path || '', 68))}</div>
              </div>`;
          }).join('');
          const expandBtnHTML = otherProfs.length > 0 ? `
            <button type="button" class="prod-profile-expand-btn" data-prod-act="toggle-profiles" data-product="${esc(p.id)}" aria-expanded="${isExpanded}">
              <span>${isExpanded ? `收起其余 ${otherProfs.length} 个待命档案` : `展开全部 ${profList.length} 个隔离档案（另有 ${otherProfs.length} 个待命）`}</span>
            </button>` : '';
          const createForm = isCreating ? `
            <div class="prod-inline-form" data-prod-form="${esc(p.id)}">
              <input type="text" data-prod-input="name" placeholder="档案英文 ID（如 work-2）" />
              <input type="text" data-prod-input="display_name" placeholder="展示名称（可选）" />
              <input type="text" data-prod-input="note" placeholder="备注说明（可选）" />
              <div class="prod-inline-form-actions">
                <label class="muted" style="display:inline-flex;align-items:center;gap:5px;margin-right:auto;font-size:12px;">
                  <input type="checkbox" data-prod-input="use_now" checked /> 创建后设为当前使用
                </label>
                <button type="button" class="btn btn-ghost btn-sm" data-prod-act="toggle-create" data-product="${esc(p.id)}">取消</button>
                <button type="button" class="btn btn-primary btn-sm" data-prod-act="create-submit" data-product="${esc(p.id)}">确认创建</button>
              </div>
            </div>` : '';
          profilesHTML = `
            <div class="prod-profiles-box">
              <div class="prod-profiles-head">
                <span><strong>${esc(p.name)} 隔离档案（${profList.length}）</strong> · <span class="muted">${esc(p.env_var_name || '独立目录')}</span></span>
                <div class="btn-row">
                  ${p.id === 'claude' ? '<button type="button" class="btn btn-ghost btn-sm" data-prod-act="go-accounts">去多账号中心</button>' : ''}
                  <button type="button" class="btn btn-secondary btn-sm" data-prod-act="toggle-create" data-product="${esc(p.id)}">${isCreating ? '收起新建' : '+ 新建隔离档案'}</button>
                </div>
              </div>
              ${createForm}
              <div class="prod-profile-list">${rows}</div>
              ${expandBtnHTML}
            </div>`;
        } else {
          profilesHTML = `
            <div class="prod-profiles-box">
              <div class="prod-profiles-head">
                <span><strong>原生配置模式</strong> · <span class="muted">${esc(p.isolation_note || '仅复用本机原生目录，通过安全域包与工作台集成护航')}</span></span>
              </div>
            </div>`;
        }

        return `
          <article class="prod-card${p.pack_enabled ? ' on' : ''}${highlightedProductID === p.id ? ' highlight' : ''}" data-product-card="${esc(p.id)}">
            <div class="prod-card-head">
              <div class="prod-card-title-wrap">
                <div class="prod-card-title">
                  <h3>${esc(p.name)}</h3>
                  <span class="status-tag muted-tag">${esc(isoLabel)}</span>
                  ${p.pack_required ? '<span class="status-tag pass">核心必选</span>' : ''}
                  ${desktopBadge}
                  ${cliBadge}
                </div>
                <p class="muted" style="font-size:12px;">${esc(p.pack_desc || p.isolation_note || '')}</p>
              </div>
              <div class="prod-card-controls">
                ${oneStopBtn}
                <label class="switch" title="${p.pack_required ? 'Claude 为核心必选安全域包，不可关闭' : '开启后对应 AI 域名强制经静态 IP 出口'}">
                  <input type="checkbox" data-int-act="pack" data-pack="${esc(p.pack_id)}"${p.pack_enabled ? ' checked' : ''}${p.pack_required ? ' disabled' : ''} />
                  <span class="slider"></span>
                </label>
              </div>
            </div>

            <div class="prod-stats-row">
              <div class="prod-stats-nums">
                <span style="color:var(--green);">放行 ${t.proxied || 0}</span>
                <span style="color:var(--amber);">拦截 ${t.blocked || 0}</span>
                <span style="color:${(t.leaks || 0) > 0 ? 'var(--red)' : 'var(--muted)'};">泄漏 ${t.leaks || 0}</span>
              </div>
              <div class="btn-row">
                <button type="button" class="btn btn-ghost btn-sm" data-prod-act="go-capture" data-pack="${esc(p.pack_id)}">查抓包</button>
                <button type="button" class="btn btn-ghost btn-sm" data-prod-act="go-leaks" data-pack="${esc(p.pack_id)}">查审计</button>
              </div>
            </div>

            <div class="prod-path-row">
              <div class="prod-path-top">
                <span class="muted">当前使用路径</span>
                <div class="btn-row">
                  <button type="button" class="btn btn-ghost btn-sm" data-prod-act="copy-path" data-path="${esc(p.active_path || p.native_dir || '')}">复制路径</button>
                  <button type="button" class="btn btn-ghost btn-sm" data-prod-act="open-path" data-path="${esc(p.active_path || p.native_dir || '')}">Finder</button>
                  ${p.launch_command ? `<button type="button" class="btn btn-secondary btn-sm" data-prod-act="copy-cmd" data-cmd="${esc(p.launch_command)}" title="${esc(p.launch_command)}">复制启动命令</button>` : ''}
                </div>
              </div>
              <code class="prod-path-code" title="${esc(p.active_path || '')}">${esc(midTrunc(p.active_path || p.native_dir || '—', 70))}</code>
            </div>

            <details data-pack-details="${esc(p.pack_id)}"${intOpenPacks.has(p.pack_id) ? ' open' : ''}>
              <summary style="cursor:pointer;font-size:12px;color:var(--text-sec);">受护域名 ${doms.length} 个（${esc(doms.slice(0, 3).join(' · '))}${doms.length > 3 ? ' …' : ''}）</summary>
              <div class="int-domain-list" style="margin-top:6px;">${doms.map((d) => `<span title="${esc(d)}">${esc(d)}</span>`).join('')}</div>
            </details>

            ${profilesHTML}
          </article>`;
      }).join('') || '<p class="muted">暂无可展示的 AI 产品</p>';
      if (highlightedProductID) {
        requestAnimationFrame(() => {
          matrix.querySelector(`[data-product-card="${highlightedProductID}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
        });
      }
    }

    // 3. 存储与边界：各 AI 产品隔离目录总览
    const storageBox = $('storage-product-profiles-box');
    if (storageBox) {
      storageBox.innerHTML = products.map((p) => `
        <div class="storage-prod-card">
          <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;">
            <strong>${esc(p.name)}</strong>
            <span class="status-tag ${p.supports_multi_profile ? 'pass' : 'muted-tag'}" style="font-size:11px;">${esc(ISOLATION_MODE_LABELS[p.isolation_mode] || p.isolation_mode)}</span>
          </div>
          <div class="kv-row"><span>原生目录</span><code title="${esc(p.native_dir || '')}">${esc(midTrunc(p.native_dir || '—', 44))}</code></div>
          <div class="kv-row"><span>隔离根目录</span><code title="${esc(p.profiles_root || '')}">${esc(midTrunc(p.profiles_root || '仅原生目录', 44))}</code></div>
          <div class="kv-row"><span>当前生效 (${esc(p.active_profile || 'default')})</span><code title="${esc(p.active_path || '')}">${esc(midTrunc(p.active_path || '—', 44))}</code></div>
          <div class="btn-row" style="justify-content:flex-end;margin-top:4px;">
            <button type="button" class="btn btn-ghost btn-sm" data-prod-act="copy-path" data-path="${esc(p.active_path || p.native_dir || '')}">复制路径</button>
            <button type="button" class="btn btn-secondary btn-sm" data-prod-act="open-path" data-path="${esc(p.active_path || p.native_dir || '')}">Finder</button>
          </div>
        </div>`).join('');
    }
  }

  async function loadProductsOverview(silent = true) {
    try {
      const d = await api('/api/products/overview');
      renderProductsOverview(d);
    } catch (e) { if (!silent) toast('读取多 AI 产品矩阵失败: ' + e.message, 'err'); }
  }

  function intClientHTML(c) {
    const active = intData?.active_profile || '';
    const [stText, stCls] = INT_STATUS[c.status] || [c.status || '未知', 'muted-tag'];
    const isWb = c.id === 'orca' || c.id === 't3code';
    const installed = c.status !== 'not_installed';
    const attached = c.status === 'integrated' || c.status === 'out_of_sync';
    const u = intUIState(c);
    const name = INT_CLIENT_NAMES[c.id] || c.name || c.id;
    const provs = (c.providers || []).map((p) => `<span class="int-tag">${esc(INT_PROVIDER_NAMES[p] || p)}</span>`).join('');
    let bound = '';
    if (c.bound_profile) {
      const mismatch = active && c.bound_profile !== active;
      bound = `<span class="int-bound${mismatch ? ' mismatch' : ''}" title="${esc(mismatch ? `已绑定 ${c.bound_profile}，当前使用 ${active}，需同步当前档案` : 'Claude 绑定档案')}">Claude 档案：${esc(c.bound_profile)}${mismatch ? `（当前使用：${esc(active)}）` : ''}</span>`;
    }
    const codexBound = c.codex_bound_profile
      ? `<span class="int-bound" title="已联动 CODEX_HOME 隔离档案">Codex 档案：${esc(c.codex_bound_profile)}</span>`
      : '';
    const authTag = c.cli_auth_checked && c.cli_auth_logged_in
      ? '<span class="status-tag pass" style="font-size:11px;">CLI 已登录</span>'
      : (c.cli_auth_checked ? '<span class="status-tag warn" style="font-size:11px;">CLI 未登录</span>' : '');
    let authAlert = '';
    if (c.cli_auth_checked && !c.cli_auth_logged_in && installed) {
      const cmd = c.cli_auth_command || 'peaceclaude cli auth login';
      const hint = c.cli_auth_hint || '当前绑定的隔离档案尚未在终端登录 Claude Code CLI；PeaceClaude 不会跨目录复制本机 ~/.claude 凭据以免串号，请执行下方命令登录：';
      authAlert = `
        <div class="int-auth-alert">
          <div class="int-auth-alert-head">
            <span>隔离档案（${esc(c.cli_auth_profile || active || 'default')}）的 Claude CLI 尚未登录</span>
            <span class="status-tag warn">需要终端登录</span>
          </div>
          <span>${esc(hint)}</span>
          <div class="int-auth-cmd">
            <code>${esc(cmd)}</code>
            <button type="button" class="btn btn-secondary btn-sm" data-int-act="copy-cmd" data-cmd="${esc(cmd)}">复制登录命令</button>
          </div>
        </div>`;
    }
    const issues = (c.issues || []).length ? `<ul class="int-issues">${c.issues.map((i) => `<li>${esc(i)}</li>`).join('')}</ul>` : '';
    const caches = (c.caches || []).length ? `<div class="int-caches">${c.caches.map((k) => {
      const line = `${k.id} · ${k.status} · ${k.auth} · ${k.models} 模型${k.message ? ' · ' + k.message : ''}`;
      return `<div title="${esc(line)}">${esc(line)}</div>`;
    }).join('')}</div>` : '';
    const backup = c.last_backup ? `<div class="int-card-backup"><span class="muted">最近备份</span><code class="mono int-path" title="${esc(c.last_backup)}">${esc(midTrunc(c.last_backup))}</code><button class="btn btn-ghost btn-sm" type="button" data-int-act="copy-path" data-path="${esc(c.last_backup)}">复制</button></div>` : '';
    const picker = isWb ? `
      <div class="int-picker">
        <span class="lbl">AI 提供方</span>
        ${INT_PROVIDER_ORDER.map((p) => `<button class="int-chip" type="button" data-int-act="chip" data-client="${esc(c.id)}" data-prov="${esc(p)}" aria-pressed="${u.providers.has(p)}"${installed ? '' : ' disabled'}>${esc(INT_PROVIDER_NAMES[p])}</button>`).join('')}
        <label class="int-restart"><input type="checkbox" data-int-act="restart" data-client="${esc(c.id)}"${u.restart ? ' checked' : ''}${installed ? '' : ' disabled'} />接入时优雅重启应用（推荐）</label>
      </div>` : '';
    const rbConfirm = pendingConfirm.intRollback === c.id;
    const canRollback = installed && (attached || c.last_backup || c.status === 'error');
    const isSynced = c.status === 'integrated';
    const applyBtnCls = isSynced ? 'btn btn-installed-state btn-sm' : 'btn btn-primary btn-sm';
    const applyBtnText = isSynced ? '✓ 已接入' : (c.status === 'out_of_sync' ? '更新接入' : (isWb ? '一键安全接入' : '一键接入'));
    const applyBtnTitle = isSynced ? '已安全接入且配置同步，无需重复点击；点击可幂等复检' : '';
    const btns = `
      <button class="${applyBtnCls}" type="button" data-int-act="apply" data-client="${esc(c.id)}" title="${esc(applyBtnTitle)}"${installed ? '' : ' disabled'}>${applyBtnText}</button>
      ${isWb ? `<button class="btn btn-secondary btn-sm" type="button" data-int-act="sync" data-client="${esc(c.id)}" title="仅将 ${esc(name)} 重新绑定到当前激活的 Claude / Codex 档案"${attached ? '' : ' disabled'}>同步当前档案</button>` : ''}
      <button class="btn btn-danger-ghost btn-sm${rbConfirm ? ' confirming' : ''}" type="button" data-int-act="rollback" data-client="${esc(c.id)}"${canRollback ? '' : ' disabled'}>${rbConfirm ? '确认回滚?' : '回滚到接入前'}</button>`;
    return `
      <article class="int-card st-${esc(c.status)}" data-client="${esc(c.id)}">
        <div class="int-card-head">
          <div class="int-card-title">
            <span class="int-ico nav-ico" data-icon="${INT_CLIENT_ICONS[c.id] || 'plug'}"></span>
            <h3 title="${esc(name)}">${esc(name)}</h3>
            <span class="status-tag ${stCls}">${esc(stText)}</span>
            ${authTag}
            ${c.running ? '<span class="int-run-tag">运行中</span>' : ''}
          </div>
          <div class="btn-row int-card-actions">${btns}</div>
        </div>
        <p class="int-summary">${esc(c.summary || '')}</p>
        ${(provs || bound || codexBound) ? `<div class="int-meta">${provs}${bound}${codexBound}</div>` : ''}
        ${authAlert}${issues}${caches}${backup}${picker}
      </article>`;
  }

  function renderIntegrations(data, force = false) {
    if (data) intData = { ...(intData || {}), ...data };
    if (!intData) return;
    const clients = [...(intData.clients || [])].sort((a, b) => INT_CLIENT_ORDER.indexOf(a.id) - INT_CLIENT_ORDER.indexOf(b.id));
    const applyAllBtn = $('btn-int-apply-all');
    if (applyAllBtn && !intBusy) {
      const installedList = clients.filter((c) => c.status !== 'not_installed');
      const integratedList = installedList.filter((c) => c.status === 'integrated');
      const pendingCount = installedList.length - integratedList.length;
      const allDone = installedList.length > 0 && pendingCount === 0;
      applyAllBtn.classList.toggle('btn-installed-state', allDone);
      applyAllBtn.classList.toggle('btn-primary', !allDone);
      applyAllBtn.textContent = allDone
        ? `✓ 全部工作台已接入 (${integratedList.length}/${installedList.length})`
        : (pendingCount > 0 ? `全部一键接入 (${pendingCount} 项待接入)` : '全部一键接入');
      applyAllBtn.title = allDone
        ? '所有已安装工作台均已安全接入并同步，无需重复点击；点击可幂等复检'
        : '一键安全接入所有待接入或待同步的工作台';
    }
    const sig = JSON.stringify([clients, intData.active_profile, intData.auto_sync, intData.backup_root, pendingConfirm.intRollback, intLastResults]);
    updateIntNavBadge();
    if (sig === intSig && !force) return;
    intSig = sig;

    const grid = $('int-client-grid');
    grid.innerHTML = clients.length ? clients.map(intClientHTML).join('') : '<p class="muted">暂无可接入的工作台</p>';
    hydrateIcons(grid);

    const sw = $('int-auto-sync');
    if (sw && document.activeElement !== sw) sw.checked = !!intData.auto_sync;
    const root = $('int-backup-root');
    root.textContent = midTrunc(intData.backup_root || '—', 72);
    root.title = intData.backup_root || '';

    const box = $('int-results');
    if (intLastResults.length) {
      box.classList.remove('hidden');
      const title = esc(intLastOpMeta?.label || '最近一次操作结果');
      box.innerHTML = `<div class="int-results-head"><span class="muted">${title}</span></div>` + intLastResults.map((r) => {
        const isUnchanged = !!(r.ok && r.changed === false);
        const cls = !r.ok ? 'err' : (isUnchanged ? 'unchanged' : (r.needs_restart ? 'warn' : ''));
        const actTag = r._op ? `[${r._op}] ` : '';
        const tail = [isUnchanged ? '配置无变更已跳过' : '', r.restarted ? '已重启应用' : '', ...(r.warnings || [])].filter(Boolean).join('；');
        const text = `${actTag}${INT_CLIENT_NAMES[r.client] || r.client}：${r.message || (r.ok ? '完成' : '失败')}${tail ? '（' + tail + '）' : ''}`;
        return `<div class="line ${cls}" title="${esc(text)}"><span class="msg">${esc(text)}</span></div>`;
      }).join('');
    } else {
      box.classList.add('hidden');
      box.innerHTML = '';
    }
  }

  function renderPacks(data, force = false) {
    if (data) packData = data;
    if (!packData) return;
    const packs = packData.packs || [];
    const sig = JSON.stringify(packs);
    if (sig === packSig && !force) return;
    packSig = sig;
  }

  async function loadIntegrations(silent = true) {
    try {
      const d = await api('/api/integrations');
      if (silent && intBusy) return;
      renderIntegrations(d);
    } catch (e) { if (!silent) toast('读取工作台接入状态失败: ' + e.message, 'err'); }
  }
  async function loadProviders(silent = true) {
    try {
      const d = await api('/api/providers');
      if (silent && intBusy) return;
      renderPacks(d);
    } catch (e) { if (!silent) toast('读取安全域包失败: ' + e.message, 'err'); }
  }
  async function loadIntegrationsPage(silent) {
    await Promise.all([loadProductsOverview(silent), loadProviders(silent), loadIntegrations(silent), loadCLITools(silent, false)]);
  }

  // 写操作后：用响应里的 clients 立即重绘，再强制重拉，禁止显示旧状态
  async function afterIntWrite(resp) {
    if (resp && resp.clients) renderIntegrations({ clients: resp.clients });
    await Promise.all([loadIntegrations(false), loadProviders(false), loadProductsOverview(false), refreshAll()]);
  }

  function intToastResults(results) {
    const list = results || [];
    list.forEach((r, i) => {
      setTimeout(() => {
        const name = INT_CLIENT_NAMES[r.client] || r.client;
        const tailParts = [];
        if (r.ok && r.changed === false) tailParts.push('无变更已跳过');
        if (r.warnings && r.warnings.length) tailParts.push(...r.warnings);
        const warn = tailParts.length ? `（${tailParts.join('；')}）` : '';
        const msg = `${name}：${r.message || (r.ok ? '已完成' : '失败')}${warn}`;
        toast(msg, !r.ok ? 'err' : (r.needs_restart ? 'warn' : 'ok'));
      }, i * 1600);
    });
  }

  function recordIntResults(results, opLabel, isBatch = false) {
    const now = Date.now();
    const tagged = (results || []).map((r) => ({ ...r, _op: opLabel || '' }));
    if (isBatch || !intLastResults.length || intLastOpMeta.batch || (now - intLastOpMeta.ts > 60000)) {
      intLastResults = tagged;
      intLastOpMeta = {
        label: isBatch ? `${opLabel || '批量操作'}结果汇总（${tagged.length} 项）` : '最近操作结果汇总',
        ts: now,
        batch: isBatch,
      };
      return;
    }
    const merged = [...intLastResults];
    for (const r of tagged) {
      const idx = merged.findIndex((x) => x.client === r.client);
      if (idx >= 0) merged[idx] = r;
      else merged.push(r);
    }
    intLastResults = merged;
    intLastOpMeta = { label: `最近操作结果汇总（${merged.length} 项）`, ts: now, batch: false };
  }

  async function intWrite(url, body, opLabel = '') {
    intBusy += 1;
    try {
      const resp = await api(url, { method: 'POST', body: JSON.stringify(body) });
      const resList = resp.results || [];
      recordIntResults(resList, opLabel, false);
      intToastResults(resList);
      renderIntegrations(resp.clients ? { clients: resp.clients } : null, true);
      await afterIntWrite(resp);
      renderIntegrations(null, true);
      return resp;
    } finally { intBusy -= 1; }
  }

  function intSelectedProviders(id) {
    const u = intUI[id];
    return u ? INT_PROVIDER_ORDER.filter((p) => u.providers.has(p)) : [...INT_PROVIDER_ORDER];
  }

  function getSelectedProvidersForClient(id) {
    if (id === 'orca' || id === 't3code') return intSelectedProviders(id);
    return ['claude'];
  }

  async function handleProductAction(btn) {
    const act = btn.dataset.prodAct;
    if (!act) return;
    if (act === 'copy-path') {
      const path = btn.dataset.path || '';
      if (!path) return;
      try { await navigator.clipboard.writeText(path); toast('已复制目录路径: ' + path, 'ok'); } catch { toast(path); }
      return;
    }
    if (act === 'copy-cmd') {
      const cmd = btn.dataset.cmd || '';
      if (!cmd) return;
      try { await navigator.clipboard.writeText(cmd); toast('已复制启动命令: ' + cmd, 'ok'); } catch { toast(cmd); }
      return;
    }
    if (act === 'open-path') {
      const path = btn.dataset.path || '';
      if (!path) return;
      return withBtnBusy(btn, '打开中…', async () => {
        const res = await api('/api/products/profiles/open', { method: 'POST', body: JSON.stringify({ path }) });
        toast(res.simulated ? `目录白名单校验通过（当前环境禁用 Finder 拉起）：${res.path}` : `已在 Finder 打开：${res.path}`, 'ok');
      });
    }
    if (act === 'go-capture') {
      currentCaptureProduct = btn.dataset.pack || 'all';
      switchTab('capture');
      return;
    }
    if (act === 'go-leaks') {
      currentLeaksProduct = btn.dataset.pack || 'all';
      switchTab('leaks');
      return;
    }
    if (act === 'go-accounts') {
      switchTab('accounts');
      return;
    }
    if (act === 'go-updates') {
      switchTab('integrations', 'cli');
      return;
    }
    if (act === 'onestop') {
      const targetProd = btn.dataset.product || '';
      openOneStopModal(targetProd ? [targetProd] : null);
      return;
    }
    if (act === 'upgrade-desktop') {
      switchTab('integrations', 'cli');
      requestAnimationFrame(() => {
        $('int-subnav-bar')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      });
      runCLIToolUpgrade('claude-desktop');
      return;
    }
    const prod = btn.dataset.product || '';
    if (act === 'toggle-profiles') {
      if (prodExpandedProfiles.has(prod)) prodExpandedProfiles.delete(prod);
      else prodExpandedProfiles.add(prod);
      renderProductsOverview(null, true);
      return;
    }
    if (act === 'toggle-create') {
      if (btn.closest('#product-accounts-stage')) {
        accountsProdCreateOpen = !accountsProdCreateOpen;
        renderAccountsProductView();
        if (accountsProdCreateOpen) {
          requestAnimationFrame(() => $('product-accounts-stage')?.querySelector('[data-prod-input="name"]')?.focus());
        }
        return;
      }
      prodExpandedCreate = prodExpandedCreate === prod ? '' : prod;
      renderProductsOverview(null, true);
      return;
    }
    if (act === 'create-submit') {
      const form = btn.closest('.prod-inline-form') || document.querySelector(`.prod-inline-form[data-prod-form="${prod}"]`);
      if (!form) return;
      const fromAccStage = !!form.dataset.accStageForm;
      const name = form.querySelector('[data-prod-input="name"]')?.value?.trim() || '';
      const displayName = form.querySelector('[data-prod-input="display_name"]')?.value?.trim() || '';
      const note = form.querySelector('[data-prod-input="note"]')?.value?.trim() || '';
      const useNow = !!form.querySelector('[data-prod-input="use_now"]')?.checked;
      if (!name) { toast('请输入英文 Profile 名称', 'warn'); return; }
      return withBtnBusy(btn, '创建中…', async () => {
        const res = await api('/api/products/profiles/create', {
          method: 'POST',
          body: JSON.stringify({ product: prod, name, display_name: displayName, note, use_now: useNow }),
        });
        if (fromAccStage) accountsProdCreateOpen = false;
        else prodExpandedCreate = '';
        await Promise.all([loadProductsOverview(false), loadIntegrations(false), refreshAll()]);
        if (prod === 'claude') await loadAccounts(false);
        notifySyncResults(res, `已创建 ${prod} 隔离档案：${res.profile?.name || name}`);
      });
    }
    if (act === 'use') {
      const name = btn.dataset.profile || '';
      if (!prod || !name) return;
      return withBtnBusy(btn, '切换中…', async () => {
        const res = await api('/api/products/profiles/use', {
          method: 'POST',
          body: JSON.stringify({ product: prod, name }),
        });
        await Promise.all([loadProductsOverview(false), loadIntegrations(false), refreshAll()]);
        if (prod === 'claude') await loadAccounts(false);
        notifySyncResults(res, `已切换 ${prod} 当前档案为：${name}`);
      });
    }
    if (act === 'delete') {
      const name = btn.dataset.profile || '';
      const key = `${prod}:${name}`;
      if (pendingConfirm.prodDelete !== key) {
        pendingConfirm.prodDelete = key;
        clearTimeout(pendingConfirm.prodDeleteTimer);
        pendingConfirm.prodDeleteTimer = setTimeout(() => {
          if (pendingConfirm.prodDelete === key) pendingConfirm.prodDelete = '';
          renderProductsOverview(null, true);
        }, 4000);
        renderProductsOverview(null, true);
        return;
      }
      clearTimeout(pendingConfirm.prodDeleteTimer);
      pendingConfirm.prodDelete = '';
      return withBtnBusy(btn, '删除中…', async () => {
        await api('/api/products/profiles/delete', {
          method: 'POST',
          body: JSON.stringify({ product: prod, name }),
        });
        await Promise.all([loadProductsOverview(false), loadIntegrations(false), refreshAll()]);
        if (prod === 'claude') await loadAccounts(false);
        toast(`已删除 ${prod} 档案：${name}`, 'ok');
      });
    }
  }

  $('storage-product-profiles-box')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('[data-prod-act]');
    if (btn) handleProductAction(btn);
  });

  const handleAccountsStageClick = (ev) => {
    const detBtn = ev.target.closest('[data-acc-detail-act]');
    if (detBtn) {
      const act = detBtn.dataset.accDetailAct;
      if (act === 'close') { accountsDetailOpen = false; renderAccountsProductView(); return; }
      if (act === 'toggle') { accountsDetailOpen = !accountsDetailOpen; renderAccountsProductView(); return; }
      if (act === 'go-matrix') {
        highlightedProductID = detBtn.dataset.product || accountsSelectedProduct || '';
        switchTab('integrations', 'products');
        return;
      }
    }
    const launchBtn = ev.target.closest('[data-acc-launch-product][data-acc-launch-kind]');
    if (launchBtn) {
      launchOneStopProduct(launchBtn.dataset.accLaunchProduct, launchBtn.dataset.accLaunchKind, launchBtn);
      return;
    }
    const prodBtn = ev.target.closest('[data-prod-act]');
    if (prodBtn) handleProductAction(prodBtn);
  };
  $('accounts-product-detail-panel')?.addEventListener('click', handleAccountsStageClick);
  $('product-accounts-stage')?.addEventListener('click', handleAccountsStageClick);
  $('accounts-product-detail-panel')?.addEventListener('change', async (ev) => {
    const el = ev.target.closest('input[data-acc-prod-pack]');
    if (!el) return;
    const id = el.dataset.accProdPack;
    const packs = (packData?.packs && packData.packs.length)
      ? packData.packs
      : (productsOverviewData?.products || []).map((p) => ({ id: p.pack_id, name: p.name, enabled: p.pack_enabled }));
    const target = packs.find((x) => x.id === id);
    const enabledIDs = packs.filter((x) => (x.id === id ? el.checked : x.enabled)).map((x) => x.id);
    el.disabled = true;
    try {
      const r = await api('/api/providers/update', { method: 'POST', body: JSON.stringify({ enabled_provider_packs: enabledIDs }) });
      toast(`已${el.checked ? '启用' : '关闭'} ${target?.name || id} 安全域包，PAC 与网关已热生效`, 'ok');
      if (r && r.packs) renderPacks(r, true);
      await Promise.all([loadProviders(false), loadProductsOverview(false), refreshAll()]);
    } catch (e) {
      toast(`切换安全域包失败: ${e.message}`, 'err');
      await Promise.all([loadProviders(false), loadProductsOverview(false)]);
    } finally {
      el.disabled = false;
    }
  });

  $('tab-integrations')?.addEventListener('change', async (ev) => {
    const el = ev.target;
    const act = el.dataset?.intAct;
    if (act === 'restart') {
      const u = intUI[el.dataset.client];
      if (u) u.restart = el.checked;
    } else if (act === 'pack') {
      const id = el.dataset.pack;
      const packs = (packData?.packs && packData.packs.length)
        ? packData.packs
        : (productsOverviewData?.products || []).map((p) => ({ id: p.pack_id, name: p.name, enabled: p.pack_enabled }));
      const target = packs.find((x) => x.id === id);
      const enabledIDs = packs.filter((x) => (x.id === id ? el.checked : x.enabled)).map((x) => x.id);
      el.disabled = true;
      intBusy += 1;
      try {
        const r = await api('/api/providers/update', { method: 'POST', body: JSON.stringify({ enabled_provider_packs: enabledIDs }) });
        toast(`已${el.checked ? '启用' : '关闭'} ${target?.name || id} 安全域包，PAC 与网关已热生效`, 'ok');
        if (r && r.packs) renderPacks(r, true);
        await Promise.all([loadProviders(false), loadProductsOverview(false), loadIntegrations(false), refreshAll()]);
      } catch (e) {
        toast(`切换安全域包失败: ${e.message}`, 'err');
        await Promise.all([loadProviders(false), loadProductsOverview(false)]);
        renderPacks(null, true);
      } finally { intBusy -= 1; el.disabled = false; }
    }
  });

  $('int-auto-sync')?.addEventListener('change', async (ev) => {
    const el = ev.target;
    el.disabled = true;
    intBusy += 1;
    try {
      await api('/api/integrations/settings', { method: 'POST', body: JSON.stringify({ auto_sync_on_profile_switch: el.checked }) });
      toast(el.checked ? '已开启：切换账号档案时自动同步 Orca / T3 Code' : '已关闭：切换账号档案时不再自动同步', 'ok');
    } catch (e) { toast('保存联动设置失败: ' + e.message, 'err'); }
    finally {
      intBusy -= 1; el.disabled = false;
      await loadIntegrations(false);
      if (intData) el.checked = !!intData.auto_sync;
    }
  });

  $('tab-integrations')?.addEventListener('toggle', (ev) => {
    const d = ev.target;
    const id = d.dataset?.packDetails;
    if (!id) return;
    if (d.open) intOpenPacks.add(id); else intOpenPacks.delete(id);
  }, true);

  $('tab-integrations')?.addEventListener('click', async (ev) => {
    const prodBtn = ev.target.closest('[data-prod-act]');
    if (prodBtn) {
      return handleProductAction(prodBtn);
    }
    const btn = ev.target.closest('[data-int-act]');
    if (!btn) return;
    const act = btn.dataset.intAct;
    const id = btn.dataset.client;
    if (act === 'chip') {
      const u = intUIState((intData?.clients || []).find((c) => c.id === id) || { id });
      const p = btn.dataset.prov;
      if (u.providers.has(p) && u.providers.size === 1) { toast('至少保留一个 AI 提供方', 'warn'); return; }
      u.touched = true;
      if (u.providers.has(p)) u.providers.delete(p); else u.providers.add(p);
      btn.setAttribute('aria-pressed', String(u.providers.has(p)));
      return;
    }
    if (act === 'copy-path') {
      const path = btn.dataset.path || '';
      try { await navigator.clipboard.writeText(path); toast('已复制备份目录', 'ok'); } catch { toast(path); }
      return;
    }
    if (act === 'copy-cmd') {
      const cmd = btn.dataset.cmd || '';
      if (!cmd) return;
      try { await navigator.clipboard.writeText(cmd); toast('已复制终端登录命令: ' + cmd, 'ok'); } catch { toast(cmd); }
      return;
    }
    if (act === 'apply-all') {
      return withBtnBusy(btn, '接入中…', async () => {
        if (!intData || !Array.isArray(intData.clients)) await loadIntegrations(false);
        const clients = intData?.clients || [];
        const detected = new Set(clients.filter((c) => c.status !== 'not_installed').map((c) => c.id));
        const targets = INT_CLIENT_ORDER.filter((cid) => cid === 'claude_cli' || detected.has(cid));
        const allResults = [];
        let latestClients = null;
        intBusy += 1;
        try {
          for (const cid of INT_CLIENT_ORDER) {
            if (!targets.includes(cid)) {
              allResults.push({ client: cid, ok: true, skipped: true, message: `未检测到 ${INT_CLIENT_NAMES[cid] || cid}，已跳过` });
              continue;
            }
            const isWb = cid === 'orca' || cid === 't3code';
            const restartBox = document.querySelector(`#int-client-grid input[data-int-act="restart"][data-client="${cid}"]`);
            const restartApp = isWb ? (restartBox ? !!restartBox.checked : (intUI[cid]?.restart ?? true)) : false;
            const providers = getSelectedProvidersForClient(cid);
            try {
              const resp = await api('/api/integrations/apply', {
                method: 'POST',
                body: JSON.stringify({ client: cid, providers, restart_app: restartApp }),
              });
              if (Array.isArray(resp.results)) allResults.push(...resp.results);
              if (resp.clients) latestClients = resp.clients;
            } catch (e) {
              allResults.push({ client: cid, ok: false, message: e?.message || '接入失败' });
            }
          }
          recordIntResults(allResults, '全部一键接入', true);
          intToastResults(allResults.filter((r) => !r.skipped));
          renderIntegrations(latestClients ? { clients: latestClients } : null, true);
          await afterIntWrite(latestClients ? { clients: latestClients } : null);
          renderIntegrations(null, true);
        } finally {
          intBusy -= 1;
        }
      });
    }
    if (act === 'apply') {
      const isWb = id === 'orca' || id === 't3code';
      const restartBox = document.querySelector(`#int-client-grid input[data-int-act="restart"][data-client="${id}"]`);
      const restartApp = isWb ? (restartBox ? !!restartBox.checked : (intUI[id]?.restart ?? true)) : false;
      const body = { client: id, providers: getSelectedProvidersForClient(id), restart_app: restartApp };
      return withBtnBusy(btn, '接入中…', () => intWrite('/api/integrations/apply', body, '接入'));
    }
    if (act === 'sync') {
      const restartBox = document.querySelector(`#int-client-grid input[data-int-act="restart"][data-client="${id}"]`);
      const restartApp = restartBox ? !!restartBox.checked : (intUI[id]?.restart ?? true);
      return withBtnBusy(btn, '同步中…', () => intWrite('/api/integrations/sync-profile', { client: id, restart_app: restartApp }, '同步'));
    }
    if (act === 'rollback') {
      if (pendingConfirm.intRollback !== id) {
        pendingConfirm.intRollback = id;
        clearTimeout(pendingConfirm.intRollbackTimer);
        pendingConfirm.intRollbackTimer = setTimeout(() => { pendingConfirm.intRollback = null; renderIntegrations(null, true); }, 4000);
        renderIntegrations(null, true);
        return;
      }
      clearTimeout(pendingConfirm.intRollbackTimer);
      pendingConfirm.intRollback = null;
      renderIntegrations(null, true);
      const live = document.querySelector(`#int-client-grid [data-int-act="rollback"][data-client="${id}"]`);
      const isWb = id === 'orca' || id === 't3code';
      const restartBox = document.querySelector(`#int-client-grid input[data-int-act="restart"][data-client="${id}"]`);
      const restartApp = isWb ? (restartBox ? !!restartBox.checked : (intUI[id]?.restart ?? true)) : false;
      return withBtnBusy(live, '回滚中…', () => intWrite('/api/integrations/rollback', { client: id, restart_app: restartApp }, '回滚'));
    }
  });

  $('btn-int-copy-root')?.addEventListener('click', async () => {
    const path = intData?.backup_root || '';
    if (!path) return;
    try { await navigator.clipboard.writeText(path); toast('已复制备份根目录', 'ok'); } catch { toast(path); }
  });

  // ===== 本机 AI CLI 版本检测、更新提示与一键升级 =====
  let cliToolsData = null;
  let cliToolsSig = '';
  let cliToolsBusy = 0;
  let cliToolsAutoChecked = false;
  let cliToolsResults = [];
  let cliUpdatesSummary = null;
  const cliToolsUpgradingIDs = new Set();
  let cliToolsUpgradingAll = false;
  let cliToolsChecking = false;

  const CLI_METHOD_LABELS = {
    app_bundle: 'macOS 应用',
    native: '官方原生',
    npm: 'npm',
    homebrew: 'Homebrew',
    unknown: '未知来源',
    none: '未安装',
  };

  function updateIntSubBadges() {
    const prodBadge = $('int-sub-badge-products');
    if (prodBadge) {
      const products = productsOverviewData?.products || [];
      if (products.length > 0) {
        const enabled = products.filter((p) => p.pack_enabled).length;
        prodBadge.textContent = `${enabled}/${products.length}`;
      } else {
        prodBadge.textContent = '—';
      }
    }
    const wbBadge = $('int-sub-badge-workbench');
    if (wbBadge) {
      const clients = intData?.clients || [];
      if (clients.length > 0) {
        const attached = clients.filter((c) => c.status === 'integrated').length;
        wbBadge.textContent = `${attached}/${clients.length}`;
      } else {
        wbBadge.textContent = '—';
      }
    }
    const cliBadge = $('int-sub-badge-cli');
    if (cliBadge) {
      const avail = Number(cliUpdatesSummary?.available_count || 0);
      const tools = cliToolsData?.tools || [];
      const installed = tools.filter((t) => t.installed).length;
      cliBadge.classList.toggle('has-update', avail > 0);
      if (avail > 0) {
        cliBadge.textContent = `${avail}↑`;
      } else if (tools.length > 0) {
        cliBadge.textContent = cliToolsData?.checked_at ? '最新' : String(installed);
      } else {
        cliBadge.textContent = '—';
      }
    }
  }

  function updateIntNavBadge() {
    updateIntSubBadges();
    const badge = $('nav-int-count');
    if (!badge) return;
    const avail = Number(cliUpdatesSummary?.available_count || 0);
    const clients = intData?.clients;
    let baseTxt = '—';
    if (Array.isArray(clients) && clients.length > 0) {
      const attached = clients.filter((c) => c.status === 'integrated').length;
      baseTxt = `${attached}/${clients.length}`;
    }
    badge.classList.toggle('has-update', avail > 0);
    if (avail > 0) {
      badge.textContent = baseTxt === '—' ? `${avail}↑` : `${baseTxt} · ${avail}↑`;
      const names = (cliUpdatesSummary?.items || [])
        .filter((x) => x.update_available)
        .map((x) => `${x.name} ${x.current_version}→${x.latest_version}`)
        .join('；');
      badge.title = names ? `检测到本机 AI CLI 更新：${names}` : `检测到 ${avail} 个本机 CLI 可升级`;
    } else {
      badge.textContent = baseTxt;
      badge.title = '';
    }
  }

  function renderCLIUpdateIndicators(summary) {
    if (summary) cliUpdatesSummary = summary;
    updateIntNavBadge();
    const banner = $('account-cli-update-banner');
    const txt = $('account-cli-update-text');
    if (!banner || !txt) return;
    const availItems = (cliUpdatesSummary?.items || []).filter((x) => x.update_available);
    if (availItems.length > 0) {
      const desc = availItems.map((x) => `${x.name} (${x.current_version} → ${x.latest_version})`).join('、');
      txt.textContent = `检测到 ${availItems.length} 个本机 AI 客户端 / CLI 有可用更新：${desc}`;
      banner.classList.remove('hidden');
    } else {
      banner.classList.add('hidden');
    }
  }

  $('btn-go-cli-upgrade')?.addEventListener('click', () => {
    switchTab('integrations', 'cli');
    requestAnimationFrame(() => {
      $('int-subnav-bar')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    });
  });

  function compareSemverSimple(a, b) {
    const parse = (v) => String(v || '').trim().replace(/^v/i, '').split(/[-+]/)[0].split('.').map((n) => parseInt(n, 10) || 0);
    const pa = parse(a);
    const pb = parse(b);
    const len = Math.max(pa.length, pb.length);
    for (let i = 0; i < len; i++) {
      const da = pa[i] || 0;
      const db = pb[i] || 0;
      if (da !== db) return da > db ? 1 : -1;
    }
    return 0;
  }

  function cliToolCardHTML(t) {
    const curVer = t.installed ? (t.current_version || '未知版本') : '未安装';
    const hasUpd = !!t.update_available;
    const upgrading = !!t.upgrading || cliToolsUpgradingIDs.has(t.id);
    const anyBusy = cliToolsBusy > 0 || cliToolsUpgradingIDs.size > 0 || cliToolsChecking;
    const methodLabel = CLI_METHOD_LABELS[t.install_method] || t.install_method || '—';
    const pkgLabel = (t.install_method === 'homebrew' && t.upgrade_command)
      ? (t.upgrade_command.trim().split(/\s+/).pop() || t.package_name || t.command)
      : (t.package_name || t.command);
    const localNewer = !hasUpd && t.installed && t.current_version && t.latest_version && compareSemverSimple(t.current_version, t.latest_version) > 0;

    let statusBadge = '<span class="status-tag muted-tag">未安装</span>';
    if (upgrading) {
      statusBadge = '<span class="status-tag warn is-upgrading"><span class="btn-spinner btn-spinner-xs" aria-hidden="true"></span><span>升级中…</span></span>';
    } else if (t.installed && hasUpd) {
      statusBadge = '<span class="status-tag warn">有可用更新</span>';
    } else if (t.installed && t.latest_version) {
      statusBadge = '<span class="status-tag pass">已是最新</span>';
    } else if (t.installed) {
      statusBadge = '<span class="status-tag muted-tag">已安装</span>';
    }

    let verLine = `<span class="cli-ver-cur">${esc(curVer)}</span>`;
    if (hasUpd && t.latest_version) {
      verLine += `<span class="cli-ver-arrow">→</span><span class="cli-ver-next">${esc(t.latest_version)}</span>`;
    } else if (localNewer) {
      verLine += `<span class="cli-ver-arrow">·</span><span class="muted">稳定通道 ${esc(t.latest_version)}（本机更新）</span>`;
    } else if (t.latest_version) {
      verLine += `<span class="cli-ver-arrow">·</span><span class="muted">最新 ${esc(t.latest_version)}</span>`;
    }
    const verTitle = t.latest_source ? `版本检查源：${t.latest_source}` : '';

    const canBtn = t.installed && t.can_upgrade && !upgrading && !anyBusy;
    const btnCls = (hasUpd ? 'btn btn-primary btn-sm' : 'btn btn-secondary btn-sm') + (upgrading ? ' is-loading' : '');
    const btnHTML = upgrading
      ? '<span class="btn-spinner" aria-hidden="true"></span><span>升级中…</span>'
      : esc(hasUpd ? '立即升级' : (t.installed && t.can_upgrade ? '重新校验' : '暂不可用'));

    const mainPath = t.resolved_path || t.binary_path || '';
    const pathLine = mainPath
      ? `<div class="cli-tool-path" title="${esc(mainPath)}">路径：${esc(midTrunc(mainPath, 44))}</div>`
      : '';
    const wrapLine = t.wrapper_path
      ? `<div class="cli-tool-path" title="${esc(t.wrapper_path)}">包装：${esc(midTrunc(t.wrapper_path, 44))}</div>`
      : '';
    const noteLine = t.note ? `<p class="cli-tool-note">${esc(t.note)}</p>` : '';
    const errLine = t.check_error ? `<p class="cli-tool-err">更新检查异常：${esc(t.check_error)}</p>` : '';

    const iconName = t.id === 'claude-desktop' ? 'monitor' : 'terminal';
    const progressLine = upgrading
      ? `<div class="cli-tool-progress"><span class="btn-spinner btn-spinner-xs" aria-hidden="true"></span><span>${esc(t.progress_text || '正在准备升级…')}</span></div>`
      : '';

    return `
      <article class="cli-tool-card${hasUpd ? ' has-update' : ''}${upgrading ? ' is-upgrading' : ''}${t.installed ? '' : ' st-missing'}" data-cli-tool="${esc(t.id)}">
        <div class="cli-tool-head">
          <div class="cli-tool-title">
            <span class="int-ico nav-ico" data-icon="${iconName}"></span>
            <div class="cli-tool-title-meta">
              <div class="cli-tool-name-row">
                <h3 title="${esc(t.name)}">${esc(t.name)}</h3>
              </div>
              <div class="cli-tool-pkg" title="${esc(`${methodLabel} · ${pkgLabel}`)}">${esc(methodLabel)} · ${esc(pkgLabel)}</div>
            </div>
          </div>
          <div class="cli-tool-actions">
            <button class="${btnCls}" type="button" data-cli-tool-upgrade="${esc(t.id)}"${upgrading ? ' aria-busy="true"' : ''}${canBtn ? '' : ' disabled'}>${btnHTML}</button>
          </div>
        </div>
        <div class="cli-ver-row" title="${esc(verTitle)}"><span class="cli-ver-pair">${verLine}</span>${statusBadge}</div>
        ${progressLine}${pathLine}${wrapLine}${noteLine}${errLine}
      </article>`;
  }

  function renderCLITools(data, force = false) {
    if (data) {
      cliToolsData = data;
      if (data.summary) renderCLIUpdateIndicators(data.summary);
      else updateIntSubBadges();
    }
    if (!cliToolsData) return;
    const tools = cliToolsData.tools || [];
    const summary = cliToolsData.summary || {};
    const avail = Number(summary.available_count || 0);
    const anyBusy = cliToolsBusy > 0 || cliToolsUpgradingIDs.size > 0 || cliToolsChecking;

    const metaEl = $('cli-tools-meta');
    if (metaEl) {
      const checkedStr = cliToolsData.checked_at ? `最近检查 ${fmtTime(cliToolsData.checked_at)}` : '尚未检查远端最新版本（点击右侧检查更新）';
      const availStr = avail > 0 ? ` · 发现 ${avail} 个更新待升级` : (cliToolsData.checked_at ? ' · 本机已安装客户端与 CLI 均为最新' : '');
      metaEl.textContent = `${checkedStr}${availStr}`;
    }

    const upgradeAllBtn = $('btn-cli-tools-upgrade-all');
    if (upgradeAllBtn) {
      const anyUpgradable = tools.some((t) => t.installed && t.can_upgrade && !t.upgrading);
      const allUpToDate = avail === 0 && !!cliToolsData.checked_at && anyUpgradable;
      upgradeAllBtn.classList.toggle('is-loading', cliToolsUpgradingAll);
      if (cliToolsUpgradingAll) {
        upgradeAllBtn.disabled = true;
        upgradeAllBtn.classList.remove('btn-installed-state');
        upgradeAllBtn.classList.add('btn-primary');
        upgradeAllBtn.setAttribute('aria-busy', 'true');
        upgradeAllBtn.innerHTML = '<span class="btn-spinner" aria-hidden="true"></span><span>全部升级中…</span>';
      } else if (allUpToDate) {
        upgradeAllBtn.removeAttribute('aria-busy');
        upgradeAllBtn.classList.remove('btn-primary');
        upgradeAllBtn.classList.add('btn-installed-state');
        upgradeAllBtn.disabled = true;
        upgradeAllBtn.textContent = '✓ 全部已是最新';
        upgradeAllBtn.title = '全部已安装客户端与 CLI 均为最新，无需升级；如需强制复检可点单卡重新校验';
      } else {
        upgradeAllBtn.removeAttribute('aria-busy');
        upgradeAllBtn.classList.remove('btn-installed-state');
        upgradeAllBtn.classList.add('btn-primary');
        upgradeAllBtn.disabled = !anyUpgradable || anyBusy || avail === 0;
        upgradeAllBtn.textContent = avail > 0 ? `全部升级 (${avail})` : '全部升级';
        upgradeAllBtn.title = avail > 0 ? `升级 ${avail} 个有可用更新的客户端/CLI` : '请先点击「检查更新」';
      }
    }

    const checkBtn = $('btn-cli-tools-check');
    if (checkBtn) {
      checkBtn.classList.toggle('is-loading', cliToolsChecking);
      if (cliToolsChecking) {
        checkBtn.disabled = true;
        checkBtn.setAttribute('aria-busy', 'true');
        checkBtn.innerHTML = '<span class="btn-spinner" aria-hidden="true"></span><span>检查中…</span>';
      } else {
        checkBtn.removeAttribute('aria-busy');
        checkBtn.disabled = anyBusy;
        checkBtn.textContent = '检查更新';
      }
    }

    const sig = JSON.stringify([tools, cliToolsData.checked_at, cliToolsResults, Array.from(cliToolsUpgradingIDs).sort(), cliToolsUpgradingAll, cliToolsChecking, cliToolsBusy]);
    if (sig === cliToolsSig && !force) return;
    cliToolsSig = sig;

    const grid = $('cli-tools-grid');
    if (grid) {
      grid.innerHTML = tools.length ? tools.map(cliToolCardHTML).join('') : '<p class="muted">未检测到受支持的 CLI 工具</p>';
      hydrateIcons(grid);
    }

    const resBox = $('cli-tools-results');
    if (resBox) {
      if (cliToolsResults.length) {
        resBox.classList.remove('hidden');
        resBox.innerHTML = `<div class="int-results-head"><span class="muted">最近一次升级输出（已自动脱敏）</span></div>` + cliToolsResults.map((r) => {
          const cls = !r.ok ? 'err' : '';
          const tail = r.output_tail ? `<details class="cli-tool-log"><summary>查看命令输出 (${r.duration_ms || 0}ms)</summary><pre>${esc(r.output_tail)}</pre></details>` : '';
          return `<div class="line ${cls}"><div class="msg"><strong>${esc(r.name || r.id)}</strong>：${esc(r.message)}${tail}</div></div>`;
        }).join('');
      } else {
        resBox.classList.add('hidden');
        resBox.innerHTML = '';
      }
    }
  }

  async function loadCLITools(silent = true, refresh = false) {
    try {
      const url = refresh ? '/api/cli-tools?refresh=1' : '/api/cli-tools';
      const d = await api(url);
      if (silent && cliToolsBusy > 0 && !refresh) return;
      renderCLITools(d, refresh);
      if (!silent && !refresh && !d.checked_at && !cliToolsAutoChecked) {
        cliToolsAutoChecked = true;
        loadCLITools(true, true);
      }
    } catch (e) {
      if (!silent) toast('读取 CLI 工具版本失败: ' + e.message, 'err');
    }
  }

  $('btn-cli-tools-check')?.addEventListener('click', async () => {
    if (cliToolsBusy > 0 || cliToolsChecking) return;
    cliToolsChecking = true;
    cliToolsBusy += 1;
    renderCLITools(null, true);
    let d = null;
    try {
      d = await api('/api/cli-tools/check', { method: 'POST', body: '{}' });
    } catch (e) {
      toast('检查 CLI 更新失败: ' + e.message, 'err');
      return;
    } finally {
      cliToolsChecking = false;
      cliToolsBusy = Math.max(0, cliToolsBusy - 1);
      renderCLITools(null, true);
    }
    renderCLITools(d, true);
    await refreshAll();
    const avail = Number(d?.summary?.available_count || 0);
    toast(avail > 0 ? `检查完成：发现 ${avail} 个 CLI 有新版本` : '检查完成：本机 CLI 已是最新版本', 'ok');
  });

  async function runCLIToolUpgrade(toolTarget) {
    if (cliToolsBusy > 0 || cliToolsUpgradingIDs.size > 0) return;
    const tools = cliToolsData?.tools || [];
    if (toolTarget === 'all') {
      cliToolsUpgradingAll = true;
      let targets = tools.filter((t) => t.installed && t.can_upgrade && !(t.latest_version && !t.update_available));
      if (!targets.length) {
        targets = tools.filter((t) => t.installed && t.can_upgrade);
      }
      targets.forEach((t) => cliToolsUpgradingIDs.add(t.id));
    } else if (toolTarget) {
      cliToolsUpgradingIDs.add(toolTarget);
    }
    cliToolsBusy += 1;
    renderCLITools(null, true);

    const progressTimer = setInterval(async () => {
      try {
        const snap = await api('/api/cli-tools');
        if (snap && Array.isArray(snap.tools)) {
          renderCLITools(snap, true);
        }
      } catch {
        // Ignore transient poll errors while upgrade runs.
      }
    }, 1200);

    let resp = null;
    try {
      resp = await api('/api/cli-tools/upgrade', {
        method: 'POST',
        body: JSON.stringify({ tool: toolTarget }),
      });
    } catch (e) {
      toast('升级失败: ' + e.message, 'err');
      return;
    } finally {
      clearInterval(progressTimer);
      cliToolsUpgradingIDs.clear();
      cliToolsUpgradingAll = false;
      cliToolsBusy = Math.max(0, cliToolsBusy - 1);
      renderCLITools(null, true);
    }

    const results = resp.results || [];
    cliToolsResults = results;
    renderCLITools({ tools: resp.tools, summary: resp.summary, checked_at: resp.summary?.checked_at || cliToolsData?.checked_at }, true);
    const failCount = results.filter((r) => !r.ok).length;
    const upgraded = results.filter((r) => r.upgraded).length;
    const staleWarn = results.some((r) => /brew update|镜像缓存尚未同步|索引可能未更新/.test(r.message || ''));
    if (failCount > 0) {
      toast(`部分升级失败（${failCount} 项），详情见卡片下方日志`, 'err');
    } else if (upgraded > 0) {
      toast(`升级完成：${upgraded} 项已更新到最新版本`, 'ok');
    } else if (staleWarn) {
      toast(results.find((r) => /brew update|镜像缓存尚未同步|索引可能未更新/.test(r.message || ''))?.message || '本地包源索引尚未更新', 'warn');
    } else {
      toast(results[0]?.message || '检查升级完成', 'ok');
    }
    // 同一轮强制重拉客户端/CLI、产品矩阵、工作台接入、账号进程 PID 与顶部全局状态
    await Promise.all([loadCLITools(false, false), loadProductsOverview(true), loadIntegrations(false), loadAccounts(false), refreshAll()]);
  }

  $('btn-cli-tools-upgrade-all')?.addEventListener('click', () => runCLIToolUpgrade('all'));
  $('cli-tools-grid')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('[data-cli-tool-upgrade]');
    if (!btn || btn.disabled) return;
    runCLIToolUpgrade(btn.dataset.cliToolUpgrade);
  });

  // 每 15 秒在页面可见时静默刷新（仅比对变化才重绘，不重置芯片与勾选）
  setInterval(() => {
    if (currentTab === 'integrations' && !document.hidden && !intBusy && !cliToolsBusy) loadIntegrationsPage(true);
  }, 15000);

  // CLI Guide Copy Actions
  $('tab-cli')?.addEventListener('click', async (ev) => {
    const btn = ev.target.closest('button[data-copy-cmd]');
    if (!btn) return;
    const cmd = btn.dataset.copyCmd || '';
    try { await navigator.clipboard.writeText(cmd); toast('已复制命令: ' + cmd, 'ok'); } catch { toast(cmd); }
  });
  $('btn-cli-copy-active')?.addEventListener('click', async () => {
    const active = (statusData && statusData.active_profile) || 'default';
    const cmd = `peaceclaude cli --profile ${active}`;
    try { await navigator.clipboard.writeText(cmd); toast('已复制当前使用账号命令: ' + cmd, 'ok'); } catch { toast(cmd); }
  });

  // --- Cloud Account & Multi-Device Sync (GitHub Private Repo + E2EE) ---
  let cloudData = null;
  let cloudAuthMode = 'gh';
  let cloudPollTimer = null;
  let cloudPollTargetMs = 0;
  let cloudPollInFlight = false;
  let cloudBusy = false;
  let cloudDeviceDismissed = false;
  let cloudVaultModalNew = true;

  function generateRecoveryCode() {
    const alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';
    const bytes = new Uint8Array(16);
    if (window.crypto && window.crypto.getRandomValues) {
      window.crypto.getRandomValues(bytes);
    } else {
      throw new Error('当前环境不支持安全随机数生成，请手动输入强密码');
    }
    const groups = [];
    for (let g = 0; g < 4; g += 1) {
      let s = '';
      for (let i = 0; i < 4; i += 1) {
        s += alphabet[bytes[g * 4 + i] % alphabet.length];
      }
      groups.push(s);
    }
    return 'PC-' + groups.join('-');
  }

  function openCloudVaultModal(st) {
    const modal = $('cloud-vault-modal');
    if (!modal || !st || st.vault_unlocked) return;
    const hasCanary = !!st.vault_has_canary;
    cloudVaultModalNew = !hasCanary;
    if ($('cvm-title')) {
      $('cvm-title').textContent = hasCanary ? '最后一步：输入同步密码解锁' : '最后一步：设置云端同步密码';
    }
    if ($('cvm-sub')) {
      $('cvm-sub').textContent = hasCanary
        ? '检测到云端私有库已有加密保险箱，请输入首台设备设置的同步密码以恢复代理与 CLI 凭据'
        : '设置一次即可端到端加密代理账密与 CLI 凭据，以后换新设备输入同一密码即可恢复';
    }
    if ($('cvm-pass-label')) {
      $('cvm-pass-label').textContent = hasCanary
        ? '云端同步密码（或此前生成的恢复码）'
        : '设置同步密码（建议保存至 Apple 密码 / 1Password）';
    }
    if ($('cvm-gen-row')) $('cvm-gen-row').classList.toggle('hidden', hasCanary);
    if ($('cvm-btn-submit')) $('cvm-btn-submit').textContent = hasCanary ? '解锁并同步本机' : '启用加密并立即同步';
    if ($('cvm-pass-input')) {
      $('cvm-pass-input').value = '';
      $('cvm-pass-input').type = 'password';
      $('cvm-pass-input').autocomplete = hasCanary ? 'current-password' : 'new-password';
    }
    if ($('cvm-btn-toggle-vis')) $('cvm-btn-toggle-vis').textContent = '显示';
    if ($('cvm-gen-hint')) $('cvm-gen-hint').textContent = '无须记复杂密码，生成后请妥善留存';
    modal.classList.remove('hidden');
    setTimeout(() => $('cvm-pass-input')?.focus(), 60);
  }

  function closeCloudVaultModal() {
    $('cloud-vault-modal')?.classList.add('hidden');
  }

  async function onCloudLoginSuccess(st) {
    cloudDeviceDismissed = false;
    stopCloudPoll();
    renderCloud(st);
    await refreshAll();
    if (st && st.auth && st.auth.logged_in && !st.vault_unlocked) {
      openCloudVaultModal(st);
    } else if (st && st.auth && st.auth.logged_in) {
      await runCloudSync('both');
    }
  }

  function formatShortDeviceName(raw) {
    const s = String(raw || '').trim();
    if (!s) return '其他设备';
    return s.replace(/\.(local|lan|home|internal)$/i, '') || s;
  }

  function leaseBadgeHTML(acct, opts) {
    const l = acct && acct.remote_lease;
    if (!l || !l.host_id) return '';
    const localHost = (cloudData && cloudData.host_id) || '';
    if (!localHost || l.host_id === localHost) return '';
    if (statusData && statusData.cloud_sync && !statusData.cloud_sync.logged_in) return '';
    const compact = !!(opts && opts.compact);
    const rawDev = l.device_name || l.host_id || '其他设备';
    const shortDev = formatShortDeviceName(rawDev);
    const title = `账号最近由设备「${rawDev}」(${l.egress_ip || '未知 IP'}) 活跃使用，点击前往「账号与多机同步」查看或接管`;
    return `<button type="button" class="lease-warn-badge ${compact ? 'is-compact' : ''}" data-jump-cloud="1" title="${esc(title)}"><span class="lease-dot" aria-hidden="true"></span><span class="lease-warn-txt">他机活跃 · ${esc(shortDev)}</span>${compact ? '<span class="lease-arrow" aria-hidden="true">↗</span>' : ''}</button>`;
  }

  function setCloudAuthMode(mode) {
    cloudAuthMode = mode;
    document.querySelectorAll('#cloud-auth-seg button[data-cauth]').forEach((b) => {
      b.classList.toggle('active', b.dataset.cauth === mode);
    });
    ['gh', 'pat', 'device'].forEach((m) => {
      $(`cloud-auth-${m}`)?.classList.toggle('hidden', m !== mode);
    });
  }

  function stopCloudPoll() {
    if (cloudPollTimer) {
      clearTimeout(cloudPollTimer);
      cloudPollTimer = null;
    }
    cloudPollTargetMs = 0;
  }

  function computeNextPollDelayMs(pf, retryAfterSec) {
    if (retryAfterSec && retryAfterSec > 0) {
      return Math.max(1000, retryAfterSec * 1000 + 250);
    }
    if (pf && pf.next_poll_at) {
      const rem = Date.parse(pf.next_poll_at) - Date.now();
      if (!Number.isNaN(rem)) {
        return Math.max(1000, rem + 250);
      }
    }
    return Math.max(6000, ((pf && pf.interval_sec) || 5) * 1000 + 1000);
  }

  function scheduleCloudPoll(delayMs, forceReplace) {
    const ms = Math.max(1000, Math.round(delayMs || 6000));
    const target = Date.now() + ms;
    if (cloudPollTimer && !forceReplace && cloudPollTargetMs >= target - 500) {
      return;
    }
    stopCloudPoll();
    cloudPollTargetMs = target;
    cloudPollTimer = setTimeout(() => {
      cloudPollTimer = null;
      cloudPollTargetMs = 0;
      pollDeviceFlowOnce(false);
    }, ms);
  }

  function renderCloud(st) {
    cloudData = st;
    if (!st) return;
    const auth = st.auth || {};
    const cfg = st.config || {};
    const loggedIn = !!auth.logged_in;
    const devices = st.devices || [];
    const profiles = st.profiles || [];
    const leases = st.leases || [];
    const diffs = st.env_diffs || [];
    const leaseByProf = Object.fromEntries(leases.map((l) => [l.profile, l]));

    const isValidISO = (iso) => !!iso && !String(iso).startsWith('0001-');
    if ($('nav-cloud-badge')) {
      const warnCount = diffs.filter((d) => d.severity === 'warn').length;
      if (!loggedIn) $('nav-cloud-badge').textContent = '未连';
      else if (devices.length === 0) $('nav-cloud-badge').textContent = '待同步';
      else $('nav-cloud-badge').textContent = warnCount > 0 ? `${devices.length}机·${warnCount}!` : `${devices.length}机`;
    }
    if ($('cloud-error-banner')) {
      const rawErr = st.last_error || '';
      const isAuthExpired = !!rawErr && /401|Bad credentials|token|Unauthorized/i.test(rawErr);
      $('cloud-error-banner').classList.toggle('hidden', !rawErr);
      if ($('cloud-error-text')) {
        $('cloud-error-text').textContent = isAuthExpired
          ? 'GitHub 授权凭证已过期或失效（401），多机同步已暂停。点击右侧一键重新授权即可恢复，现有仓库与加密配置不会丢失。'
          : rawErr;
      }
      $('btn-cloud-reauth')?.classList.toggle('hidden', !isAuthExpired);
    }
    if (typeof renderGlobalActionBar === 'function') renderGlobalActionBar();
    ['btn-cloud-sync-now', 'btn-cloud-push', 'btn-cloud-pull'].forEach((id) => {
      if (id === 'btn-cloud-sync-now') $(id)?.classList.toggle('hidden', !loggedIn);
      if ($(id)) $(id).disabled = cloudBusy || !!st.syncing;
    });
    $('cloud-auto-pill')?.classList.toggle('hidden', !loggedIn);
    $('cloud-adv-menu-wrap')?.classList.toggle('hidden', !loggedIn);
    if ($('btn-cloud-adv-menu')) $('btn-cloud-adv-menu').disabled = cloudBusy || !!st.syncing;
    if ($('cloud-auto-pill')) {
      const autoOn = cfg.auto_sync !== false;
      $('cloud-auto-pill').classList.toggle('is-paused', !autoOn);
      if ($('cloud-auto-pill-text')) {
        $('cloud-auto-pill-text').textContent = autoOn ? '自动双向同步已开启' : '自动同步已暂停';
      }
    }
    if (!loggedIn) {
      $('cloud-adv-menu-pop')?.classList.add('hidden');
      $('btn-cloud-adv-menu')?.setAttribute('aria-expanded', 'false');
    }
    if ($('btn-cloud-sync-now')) {
      $('btn-cloud-sync-now').textContent = (cloudBusy || st.syncing) ? '同步中…' : '立即同步';
    }

    $('cloud-login-panel')?.classList.toggle('hidden', loggedIn);
    $('cloud-profile-panel')?.classList.toggle('hidden', !loggedIn);
    if ($('cloud-auth-tag')) {
      $('cloud-auth-tag').textContent = loggedIn ? `@${auth.login}` : '未登录';
      $('cloud-auth-tag').className = 'status-tag ' + (loggedIn ? 'ok-tag' : 'muted-tag');
    }
    if ($('cloud-device-name') && document.activeElement !== $('cloud-device-name')) {
      $('cloud-device-name').value = cfg.device_name || st.device_name || '';
    }
    if ($('cloud-repo-name') && document.activeElement !== $('cloud-repo-name')) {
      $('cloud-repo-name').value = cfg.repo_name || 'peaceclaude-sync';
    }
    if ($('cloud-client-id') && document.activeElement !== $('cloud-client-id')) {
      $('cloud-client-id').value = cfg.github_client_id || '';
    }
    if ($('cloud-gh-hint')) {
      $('cloud-gh-hint').innerHTML = st.gh_cli_available
        ? '已检测到本机 <code>gh</code> CLI，可一键复用登录态（无 8 小时过期）并自动绑定私有仓库。'
        : '未检测到本机 <code>gh</code> CLI；请先执行 <code>gh auth login</code>，或切换到 PAT 直连 / Device Flow。';
    }
    if ($('btn-cloud-login-gh')) $('btn-cloud-login-gh').disabled = !st.gh_cli_available || cloudBusy;

    const ghAccounts = Array.isArray(st.gh_accounts) ? st.gh_accounts : [];
    const fillGhSelect = (sel) => {
      if (!sel) return;
      const prev = sel.value;
      sel.innerHTML = ghAccounts.map((acc) => `<option value="${esc(acc)}">@${esc(acc)}</option>`).join('');
      const preferred = (auth.login && ghAccounts.some((x) => x.toLowerCase() === auth.login.toLowerCase()))
        ? ghAccounts.find((x) => x.toLowerCase() === auth.login.toLowerCase())
        : (prev && ghAccounts.includes(prev) ? prev : (ghAccounts[0] || ''));
      if (preferred) sel.value = preferred;
    };
    fillGhSelect($('cloud-gh-account'));
    fillGhSelect($('cloud-inplace-gh-account'));
    $('cloud-gh-account-wrap')?.classList.toggle('hidden', ghAccounts.length <= 1);
    $('cloud-inplace-gh-wrap')?.classList.toggle('hidden', !st.gh_cli_available || ghAccounts.length === 0);

    if (loggedIn) {
      $('cloud-summary-line').textContent = `已连接 @${auth.login} · 私有库 ${auth.repo_owner}/${auth.repo_name} · 共 ${devices.length} 台设备 · ${st.vault_unlocked ? '保险箱已解锁' : '保险箱未解锁'}`;
      if ($('cloud-user-avatar')) {
        $('cloud-user-avatar').innerHTML = auth.avatar_url
          ? `<img src="${esc(auth.avatar_url)}" alt="${esc(auth.login)}" />`
          : esc((auth.login || 'G')[0].toUpperCase());
      }
      $('cloud-user-login').textContent = `@${auth.login}${auth.display_name ? ' · ' + auth.display_name : ''}`;
      $('cloud-repo-privacy').textContent = auth.repo_private ? 'Private 私有库' : '风险: 非私有';
      const repoURL = (auth.repo_html_url && auth.repo_html_url.startsWith('https://github.com/'))
        ? auth.repo_html_url
        : `https://github.com/${encodeURIComponent(auth.repo_owner || '')}/${encodeURIComponent(auth.repo_name || '')}`;
      const repoLabel = `${auth.repo_owner}/${auth.repo_name} (${auth.branch || 'main'})`;
      if ($('cloud-repo-link')) {
        $('cloud-repo-link').href = repoURL;
        $('cloud-repo-link').textContent = `${repoLabel} ↗`;
        $('cloud-repo-link').title = repoURL;
      }
      if ($('btn-cloud-open-repo')) {
        $('btn-cloud-open-repo').href = repoURL;
        $('btn-cloud-open-repo').title = repoURL;
      }
      if ($('cloud-local-host')) {
        $('cloud-local-host').textContent = formatShortDeviceName(st.device_name);
        $('cloud-local-host').title = `${st.device_name} · ${st.host_id}`;
      }
      const methodMap = { gh_cli: '本机 gh CLI', pat: 'Personal Access Token', device_flow: 'OAuth Device Flow' };
      const ghSuffix = (auth.auth_method === 'gh_cli' && auth.gh_account) ? ` (@${auth.gh_account})` : '';
      $('cloud-auth-method').textContent = (methodMap[auth.auth_method] || auth.auth_method || '—') + ghSuffix;
      if ($('btn-cloud-open-reauth-drawer')) {
        const isLong = auth.session_durability === 'auto_refresh' || auth.session_durability === 'long_lived';
        $('btn-cloud-open-reauth-drawer').textContent = isLong
          ? '切换登录方式 / 更换账号（免重输同步密码）'
          : '升级长效免登 / 切换登录方式（免重输同步密码）';
      }
      const durEl = $('cloud-token-durability');
      if (durEl) {
        if (auth.session_durability === 'auto_refresh') {
          const refUntil = isValidISO(auth.refresh_token_expires_at) ? `Refresh 有效期至 ${auth.refresh_token_expires_at.slice(0, 10)}` : '支持滚动自动续期';
          durEl.innerHTML = `<span class="status-tag pass" title="${esc(refUntil)}">180 天滚动自动续期（免重登）</span>`;
        } else if (auth.session_durability === 'long_lived') {
          const expNote = isValidISO(auth.token_expires_at) ? `有效期至 ${auth.token_expires_at.slice(0, 10)}` : '长效免登（无 8 小时过期）';
          durEl.innerHTML = `<span class="status-tag pass">${esc(expNote)}</span>`;
        } else {
          let hhmm = '';
          if (isValidISO(auth.token_expires_at)) {
            const dt = new Date(auth.token_expires_at);
            if (!Number.isNaN(dt.getTime())) {
              hhmm = `${String(dt.getHours()).padStart(2, '0')}:${String(dt.getMinutes()).padStart(2, '0')}`;
            }
          }
          const txt = hhmm ? `短期令牌（将于 ${hhmm} 过期，点下方切换长效免登）` : '短期令牌（建议点下方升级长效免登）';
          durEl.innerHTML = `<span class="status-tag warn">${esc(txt)}</span>`;
        }
      }
      $('cloud-last-sync').textContent = isValidISO(st.last_sync_at) ? fmtTime(st.last_sync_at) : '尚未同步';
    } else {
      $('cloud-summary-line').textContent = '使用 GitHub 账号与本人私有仓库零后端加密同步多机 Profile、应用层指纹与静态出口';
    }

    // Device Flow pending card (visible for both initial login and in-place re-authorization)
    const pf = st.pending_flow;
    if (pf && pf.user_code && !cloudDeviceDismissed) {
      $('cloud-device-box')?.classList.remove('hidden');
      $('btn-cloud-device-poll')?.classList.remove('hidden');
      $('cloud-device-code').textContent = pf.user_code;
      scheduleCloudPoll(computeNextPollDelayMs(pf, 0), false);
    } else {
      $('cloud-device-box')?.classList.add('hidden');
      $('btn-cloud-device-poll')?.classList.add('hidden');
      stopCloudPoll();
    }

    // Vault state
    const unlocked = !!st.vault_unlocked;
    if ($('cloud-vault-tag')) {
      $('cloud-vault-tag').textContent = unlocked ? '已解锁' : (st.vault_has_canary ? '已锁定' : '待初始化');
      $('cloud-vault-tag').className = 'status-tag ' + (unlocked ? 'ok-tag' : 'muted-tag');
    }
    $('cloud-vault-unlock-box')?.classList.toggle('hidden', unlocked);
    $('cloud-vault-unlocked-box')?.classList.toggle('hidden', !unlocked);
    if ($('cloud-vault-label')) {
      $('cloud-vault-label').textContent = st.vault_has_canary
        ? '输入既有主口令解锁 E2EE 保险箱（与首台设备设置的一致）'
        : '设置 E2EE 主口令（用于本地加密代理账密与 CLI 凭据，不会上传明文）';
    }
    if ($('cloud-vault-unlocked-text')) {
      $('cloud-vault-unlocked-text').textContent = auth.vault_persisted
        ? '加密同步已就绪 · 重启免输密码'
        : '加密同步已就绪（重启需重输）';
      $('cloud-vault-unlocked-text').title = auth.vault_persisted
        ? '派生密钥已以 0600 权限安全保存在本机，重启免再输入主口令'
        : '当前派生密钥仅驻留进程内存，重启后需重新解锁';
    }

    // Sync toggles
    if ($('cfg-cloud-auto')) $('cfg-cloud-auto').checked = cfg.auto_sync !== false;
    if ($('cfg-cloud-upstream')) $('cfg-cloud-upstream').checked = cfg.sync_upstream_vault !== false;
    if ($('cfg-cloud-cli')) $('cfg-cloud-cli').checked = cfg.sync_cli_creds_vault !== false;
    if ($('cfg-cloud-rules')) $('cfg-cloud-rules').checked = cfg.sync_shared_rules !== false;
    if ($('cfg-cloud-proxy')) $('cfg-cloud-proxy').checked = cfg.use_proxy_for_github !== false;
    if ($('cfg-cloud-auto-handoff')) $('cfg-cloud-auto-handoff').checked = cfg.auto_handoff !== false;
    if ($('cfg-cloud-auto-yield')) $('cfg-cloud-auto-yield').checked = cfg.auto_yield_on_remote_claim !== false;

    const showMultiMacTip = loggedIn && devices.length >= 2 && cfg.sync_cli_creds_vault !== false;
    $('cloud-multi-mac-cli-tip')?.classList.toggle('hidden', !showMultiMacTip);

    const yieldEv = st.last_yield_event;
    if ($('cloud-yield-notice')) {
      if (yieldEv && yieldEv.profile) {
        $('cloud-yield-notice').textContent = `最近自动让出：${isValidISO(yieldEv.at) ? fmtTime(yieldEv.at) : ''} · 账号 @${yieldEv.profile} 已由 ${yieldEv.taken_by_device || yieldEv.taken_by_host_id} 接管，本机同账号 Desktop 已静默退出防并发。`;
        $('cloud-yield-notice').classList.remove('hidden');
      } else {
        $('cloud-yield-notice').classList.add('hidden');
      }
    }

    // Diffs & Devices Radar
    if ($('cloud-devices-count')) $('cloud-devices-count').textContent = `${devices.length} 台`;
    if ($('cloud-diffs-list')) {
      $('cloud-diffs-list').classList.toggle('hidden', diffs.length === 0);
      $('cloud-diffs-list').innerHTML = diffs.map((d) => `
        <div class="cloud-diff-item ${d.severity === 'warn' ? 'is-warn' : ''}">
          <strong>${esc(d.title)}</strong>
          <div class="muted" style="font-size:12px; margin-top:2px;">${esc(d.detail)}</div>
        </div>`).join('');
    }
    if ($('cloud-devices-grid')) {
      if (!devices.length) {
        $('cloud-devices-grid').innerHTML = '<p class="muted">暂无已同步设备快照。登录后点击右上角「立即同步」即可上报本机环境。</p>';
      } else {
        $('cloud-devices-grid').innerHTML = devices.map((d) => {
          const isSelf = d.host_id === st.host_id;
          const env = d.env || {};
          const pills = [
            `<span class="cloud-pill ${env.gate_open ? 'ok' : 'warn'}">${env.gate_open ? '门禁放行' : '门禁锁定'}</span>`,
            `<span class="cloud-pill ${env.pac_matches_peace ? 'ok' : ''}">${env.pac_matches_peace ? 'PAC 已护航' : 'PAC 未绑'}</span>`,
            `<span class="cloud-pill ${env.pf_shield_installed ? 'ok' : ''}">${env.pf_shield_installed ? 'pf 已装' : 'pf 未装'}</span>`,
            env.clash_detected ? '<span class="cloud-pill">Clash</span>' : '',
            env.corporate_vpn_active ? '<span class="cloud-pill warn">企业 VPN</span>' : '',
            env.has_claude_cli ? '<span class="cloud-pill ok">CLI</span>' : '',
            env.has_desktop_app ? '<span class="cloud-pill ok">Desktop</span>' : '',
          ].filter(Boolean).join('');
          const verText = Object.entries(env.cli_versions || {}).map(([k, v]) => `${k} ${v}`).join(' · ') || '—';
          return `
            <div class="cloud-dev-card ${isSelf ? 'is-self' : ''}">
              <div class="cloud-dev-head">
                <div style="min-width:0; flex:1;">
                  <div style="display:flex; align-items:center; gap:6px; min-width:0;">
                    <strong class="name-ellipsis" title="${esc(d.device_name)}">${esc(formatShortDeviceName(d.device_name))}</strong>
                    ${isSelf ? '<span class="active-use-badge">当前设备</span>' : ''}
                  </div>
                  <div class="muted mono name-ellipsis" style="font-size:11.5px;" title="${esc(d.os)}/${esc(d.arch)} · v${esc(d.app_version || '—')} · ${esc(d.host_id)}">${esc(d.os)}/${esc(d.arch)} · v${esc(d.app_version || '—')} · ${esc(d.host_id)}</div>
                </div>
                ${!isSelf ? `<button class="btn btn-danger-ghost btn-sm" data-cloud-rm-dev="${esc(d.host_id)}" type="button">移除</button>` : ''}
              </div>
              <div class="kv-list" style="font-size:12px;">
                <div class="kv-row"><span>出口 IP</span><code class="mono">${esc(env.egress_ip || '—')} ${env.egress_country ? '(' + esc(env.egress_country) + ')' : ''}</code></div>
                <div class="kv-row"><span>活跃档案</span><code class="mono">${esc(d.active_profile || '—')}</code></div>
                <div class="kv-row"><span>CLI 版本</span><span class="mono name-ellipsis" title="${esc(verText)}">${esc(verText)}</span></div>
                <div class="kv-row"><span>最近上报</span><span class="mono">${d.updated_at ? esc(fmtTime(d.updated_at)) : '—'}</span></div>
              </div>
              <div class="cloud-dev-pills">${pills}</div>
            </div>`;
        }).join('');
      }
    }

    // Shared Profiles & Leases
    if ($('cloud-profiles-count')) $('cloud-profiles-count').textContent = `${profiles.length} 个`;
    if ($('cloud-profiles-list')) {
      if (!profiles.length) {
        $('cloud-profiles-list').innerHTML = '<p class="muted">暂无已同步共享档案。</p>';
      } else {
        $('cloud-profiles-list').innerHTML = profiles.map((p) => {
          const lease = leaseByProf[p.name];
          const heldByOther = lease && lease.host_id && lease.host_id !== st.host_id;
          const heldBySelf = lease && lease.host_id === st.host_id;
          const fp = p.fingerprint || {};
          const midShort = fp.cli_machine_id ? fp.cli_machine_id.slice(0, 12) + '…' : '—';
          const antShort = fp.desktop_ant_id ? fp.desktop_ant_id.slice(0, 12) + '…' : '—';
          return `
            <div class="cloud-prof-row">
              <div style="min-width:0; flex:1;">
                <div style="display:flex; align-items:center; gap:8px; flex-wrap:wrap;">
                  <strong class="name-ellipsis" title="${esc(p.display_name || p.name)}">${esc(p.display_name || p.name)}</strong>
                  <code class="mono" style="font-size:11.5px; color:var(--muted);">@${esc(p.name)}</code>
                  ${heldBySelf ? '<span class="status-tag ok-tag">本机持有</span>' : ''}
                  ${heldByOther ? `<span class="status-tag warn-tag" title="${esc(lease.device_name || lease.host_id)}">他机活跃 · ${esc(formatShortDeviceName(lease.device_name || lease.host_id))}</span>` : ''}
                  ${!lease ? '<span class="status-tag muted-tag">未占租约</span>' : ''}
                  ${p.has_cli_creds_vault ? '<span class="cloud-pill ok">含加密 CLI 凭据</span>' : ''}
                </div>
                <div class="muted mono" style="font-size:11.5px; margin-top:4px;">
                  预期 IP: ${esc(p.expected_ip || '继承全局')} · 时区: ${esc(p.timezone || '随出口')} · machineID: ${esc(midShort)} · ant-did: ${esc(antShort)}
                </div>
              </div>
              <div class="btn-row" style="flex-shrink:0;">
                ${heldByOther || !lease ? `<button class="btn btn-secondary btn-sm" data-cloud-claim="${esc(p.name)}" type="button">接管到本机</button>` : ''}
              </div>
            </div>`;
        }).join('');
      }
    }
  }

  async function loadCloud() {
    try {
      const prevHost = (cloudData && cloudData.host_id) || '';
      const st = await api('/api/cloud/status');
      renderCloud(st);
      if (st && st.host_id && st.host_id !== prevHost && accountsData && Array.isArray(accountsData.accounts)) {
        renderAccounts(accountsData);
      }
    } catch (e) { toast('读取云同步状态失败: ' + e.message, 'err'); }
  }

  async function runCloudSync(direction) {
    if (cloudBusy) return;
    cloudBusy = true;
    if (cloudData) renderCloud(cloudData);
    try {
      const resp = await api('/api/cloud/sync', {
        method: 'POST',
        body: JSON.stringify({ direction: direction || 'both', claim_active: direction !== 'pull' }),
      });
      if (resp.status) renderCloud(resp.status);
      const rep = resp.report || {};
      const warnN = (rep.warnings || []).length;
      toast(warnN > 0 ? `同步完成（有 ${warnN} 条提醒，见详情）` : `同步完成：${rep.devices_count || 0} 台设备 · 推 ${(rep.profiles_pushed || []).length} / 拉 ${(rep.profiles_pulled || []).length}`, warnN > 0 ? 'warn' : 'ok');
      await Promise.all([refreshAll(), loadAccounts(false)]);
    } catch (e) {
      toast('同步失败: ' + e.message, 'err');
      await loadCloud();
    } finally {
      cloudBusy = false;
      if (cloudData) renderCloud(cloudData);
    }
  }

  document.querySelectorAll('#cloud-auth-seg button[data-cauth]').forEach((btn) => {
    btn.addEventListener('click', () => setCloudAuthMode(btn.dataset.cauth));
  });
  async function startGitHubDeviceFlow(customClientID) {
    cloudDeviceDismissed = false;
    cloudBusy = true;
    const btn = $('btn-cloud-oneclick-github');
    if (btn) btn.disabled = true;
    try {
      const pf = await api('/api/cloud/auth/device/start', {
        method: 'POST',
        body: JSON.stringify({
          client_id: customClientID || '',
          repo_name: $('cloud-repo-name')?.value.trim() || 'peaceclaude-sync',
          device_name: $('cloud-device-name')?.value.trim() || '',
          open_browser: true,
        }),
      });
      if ($('cloud-device-status')) {
        const parts = [];
        parts.push(pf.code_copied ? '授权码已复制到剪贴板' : '请点击下方按钮复制授权码');
        parts.push(pf.browser_opened ? '已尝试打开 GitHub 授权页' : '请点击「重新打开 GitHub 授权页」');
        $('cloud-device-status').textContent = parts.join('，') + '，等待确认中…';
      }
      toast(pf.code_copied ? `授权码 ${pf.user_code} 已复制，请在浏览器粘贴授权` : `已生成授权码 ${pf.user_code}`, 'ok');
      await loadCloud();
      scheduleCloudPoll(computeNextPollDelayMs(pf, 0), true);
    } catch (e) {
      toast('发起 GitHub 授权失败: ' + e.message, 'err');
    } finally {
      cloudBusy = false;
      if (btn) btn.disabled = false;
    }
  }

  $('btn-cloud-oneclick-github')?.addEventListener('click', () => startGitHubDeviceFlow(''));
  $('btn-cloud-device-start')?.addEventListener('click', () => startGitHubDeviceFlow($('cloud-client-id')?.value.trim() || ''));
  $('btn-cloud-device-copy')?.addEventListener('click', async () => {
    const code = $('cloud-device-code')?.textContent?.trim() || '';
    if (!code || code === '----') return;
    try { await navigator.clipboard.writeText(code); toast('已复制授权码: ' + code, 'ok'); } catch { toast(code); }
  });
  $('btn-cloud-device-open')?.addEventListener('click', async () => {
    try {
      await api('/api/cloud/open-device-url', { method: 'POST', body: '{}' });
      toast('已在系统浏览器打开 GitHub 授权页', 'ok');
    } catch (e) {
      toast('打开浏览器失败: ' + e.message, 'err');
    }
  });
  $('btn-cloud-device-cancel')?.addEventListener('click', async () => {
    cloudDeviceDismissed = true;
    stopCloudPoll();
    $('cloud-device-box')?.classList.add('hidden');
    try {
      renderCloud(await api('/api/cloud/auth/device/cancel', { method: 'POST', body: '{}' }));
    } catch {}
  });
  $('btn-cloud-reauth')?.addEventListener('click', () => withBtnBusy($('btn-cloud-reauth'), '正在发起授权…', async () => {
    await startGitHubDeviceFlow('');
  }));

  $('btn-cloud-open-reauth-drawer')?.addEventListener('click', () => {
    $('cloud-reauth-drawer')?.classList.toggle('hidden');
  });
  $('btn-cloud-inplace-device')?.addEventListener('click', () => withBtnBusy($('btn-cloud-inplace-device'), '正在发起授权…', async () => {
    await startGitHubDeviceFlow('');
  }));
  $('btn-cloud-inplace-gh')?.addEventListener('click', () => withBtnBusy($('btn-cloud-inplace-gh'), '切换中…', async () => {
    const account = $('cloud-inplace-gh-account')?.value || '';
    const st = await api('/api/cloud/auth/gh-cli', {
      method: 'POST',
      body: JSON.stringify({
        account,
        repo_name: $('cloud-repo-name')?.value.trim() || 'peaceclaude-sync',
        device_name: $('cloud-device-name')?.value.trim() || '',
      }),
    });
    $('cloud-reauth-drawer')?.classList.add('hidden');
    toast(`已切换至本机 gh 账号 @${st.auth?.login}（保留本地同步密钥）`, 'ok');
    await onCloudLoginSuccess(st);
  }));
  $('btn-cloud-inplace-pat')?.addEventListener('click', () => withBtnBusy($('btn-cloud-inplace-pat'), '校验中…', async () => {
    const token = $('cloud-inplace-pat-input')?.value.trim() || '';
    if (!token) { toast('请输入 GitHub 长效 PAT', 'err'); return; }
    const st = await api('/api/cloud/auth/pat', {
      method: 'POST',
      body: JSON.stringify({
        token,
        repo_name: $('cloud-repo-name')?.value.trim() || 'peaceclaude-sync',
        device_name: $('cloud-device-name')?.value.trim() || '',
      }),
    });
    if ($('cloud-inplace-pat-input')) $('cloud-inplace-pat-input').value = '';
    $('cloud-reauth-drawer')?.classList.add('hidden');
    toast(`已绑定长效 PAT (@${st.auth?.login})，同步密码已保留`, 'ok');
    await onCloudLoginSuccess(st);
  }));

  $('btn-cloud-login-gh')?.addEventListener('click', async () => {
    cloudBusy = true;
    try {
      const account = $('cloud-gh-account')?.value || '';
      const st = await api('/api/cloud/auth/gh-cli', {
        method: 'POST',
        body: JSON.stringify({
          account,
          repo_name: $('cloud-repo-name')?.value.trim() || 'peaceclaude-sync',
          device_name: $('cloud-device-name')?.value.trim() || '',
        }),
      });
      toast(`已登录 @${st.auth?.login}，私有库已就绪`, 'ok');
      await onCloudLoginSuccess(st);
    } catch (e) {
      toast('gh 登录失败: ' + e.message, 'err');
    } finally { cloudBusy = false; if (cloudData) renderCloud(cloudData); }
  });
  $('btn-cloud-login-pat')?.addEventListener('click', async () => {
    const token = $('cloud-pat-input')?.value.trim() || '';
    if (!token) { toast('请输入 GitHub PAT', 'err'); return; }
    cloudBusy = true;
    try {
      const st = await api('/api/cloud/auth/pat', {
        method: 'POST',
        body: JSON.stringify({
          token,
          repo_name: $('cloud-repo-name')?.value.trim() || 'peaceclaude-sync',
          device_name: $('cloud-device-name')?.value.trim() || '',
        }),
      });
      if ($('cloud-pat-input')) $('cloud-pat-input').value = '';
      toast(`已登录 @${st.auth?.login}，私有库已就绪`, 'ok');
      await onCloudLoginSuccess(st);
    } catch (e) {
      toast('PAT 登录失败: ' + e.message, 'err');
    } finally { cloudBusy = false; if (cloudData) renderCloud(cloudData); }
  });
  async function pollDeviceFlowOnce(manualClick) {
    if (cloudPollInFlight) return;
    cloudPollInFlight = true;
    try {
      const resp = await api('/api/cloud/auth/device/poll', { method: 'POST', body: '{}' });
      if (resp.authorized && resp.status) {
        stopCloudPoll();
        toast(`欢迎 @${resp.status.auth?.login}！GitHub 授权成功`, 'ok');
        await onCloudLoginSuccess(resp.status);
        return;
      }
      if (resp.status) renderCloud(resp.status);
      const retrySec = Number(resp.retry_after_sec || 0);
      const pf = resp.status && resp.status.pending_flow;
      if (pf && !cloudDeviceDismissed) {
        scheduleCloudPoll(computeNextPollDelayMs(pf, retrySec), true);
      }
      if ($('cloud-device-status')) {
        const waitHint = retrySec > 0 ? `（${retrySec} 秒后自动检查）` : '';
        if (resp.state === 'waiting_interval') {
          $('cloud-device-status').textContent = `正在遵循 GitHub 限频冷却${waitHint}，授权完成后会自动进入下一步…`;
          if (manualClick) toast(`GitHub 限频保护中，${retrySec || 5} 秒后自动检查`, 'ok');
        } else if (resp.state === 'slow_down') {
          $('cloud-device-status').textContent = `已自动调慢轮询防限频${waitHint}，请稍候…`;
        } else if (resp.state === 'authorization_pending') {
          $('cloud-device-status').textContent = `正在等待你在浏览器点击 Authorize${waitHint}…`;
        } else {
          $('cloud-device-status').textContent = `状态: ${resp.state || '等待确认'}${waitHint}…`;
        }
      }
    } catch (e) {
      stopCloudPoll();
      toast('设备授权失败: ' + e.message, 'err');
    } finally {
      cloudPollInFlight = false;
    }
  }
  $('btn-cloud-device-poll')?.addEventListener('click', () => pollDeviceFlowOnce(true));

  // One-step Vault Setup / Unlock Guided Modal
  $('cvm-btn-close')?.addEventListener('click', closeCloudVaultModal);
  $('cvm-btn-toggle-vis')?.addEventListener('click', () => {
    const inp = $('cvm-pass-input');
    const btn = $('cvm-btn-toggle-vis');
    if (!inp || !btn) return;
    const isPwd = inp.type === 'password';
    inp.type = isPwd ? 'text' : 'password';
    btn.textContent = isPwd ? '隐藏' : '显示';
  });
  $('cvm-btn-gen-code')?.addEventListener('click', async () => {
    try {
      const code = generateRecoveryCode();
      const inp = $('cvm-pass-input');
      if (inp) {
        inp.value = code;
        inp.type = 'text';
      }
      if ($('cvm-btn-toggle-vis')) $('cvm-btn-toggle-vis').textContent = '隐藏';
      let copied = false;
      try { await navigator.clipboard.writeText(code); copied = true; } catch {}
      if ($('cvm-gen-hint')) {
        $('cvm-gen-hint').textContent = copied ? '已生成并复制到剪贴板，请存好！' : '已生成，请手动复制保存！';
      }
      toast(copied ? '已生成强恢复码并复制到剪贴板' : '已生成强恢复码，请复制留存', 'ok');
    } catch (e) {
      toast(e.message, 'err');
    }
  });
  $('cvm-btn-skip')?.addEventListener('click', async () => {
    closeCloudVaultModal();
    await runCloudSync('both');
  });
  $('form-cloud-vault-modal')?.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const passphrase = $('cvm-pass-input')?.value || '';
    if (!passphrase) { toast('请输入同步密码', 'err'); return; }
    const submitBtn = $('cvm-btn-submit');
    if (submitBtn) {
      submitBtn.disabled = true;
      submitBtn.textContent = '正在加密并同步…';
    }
    try {
      const st = await api('/api/cloud/vault/unlock', {
        method: 'POST',
        body: JSON.stringify({ passphrase, persist_key: !!$('cvm-persist')?.checked }),
      });
      if ($('cvm-pass-input')) $('cvm-pass-input').value = '';
      renderCloud(st);
      closeCloudVaultModal();
      const claimActive = cloudVaultModalNew;
      const syncResp = await api('/api/cloud/sync', {
        method: 'POST',
        body: JSON.stringify({ direction: 'both', claim_active: claimActive }),
      });
      if (syncResp.status) renderCloud(syncResp.status);
      toast('加密保险箱已启用，首次全量同步已完成！', 'ok');
      await Promise.all([refreshAll(), loadAccounts(false)]);
    } catch (e) {
      toast('同步密码验证失败: ' + e.message, 'err');
    } finally {
      if (submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = cloudVaultModalNew ? '启用加密并立即同步' : '解锁并同步本机';
      }
    }
  });
  $('btn-cloud-logout')?.addEventListener('click', async () => {
    try {
      renderCloud(await api('/api/cloud/auth/logout', { method: 'POST', body: '{}' }));
      toast('已退出 GitHub 云同步会话', 'ok');
      await refreshAll();
    } catch (e) { toast('退出失败: ' + e.message, 'err'); }
  });
  $('btn-cloud-vault-unlock')?.addEventListener('click', async () => {
    const passphrase = $('cloud-vault-pass')?.value || '';
    if (!passphrase) { toast('请输入主口令', 'err'); return; }
    try {
      const st = await api('/api/cloud/vault/unlock', {
        method: 'POST',
        body: JSON.stringify({ passphrase, persist_key: !!$('cloud-vault-persist')?.checked }),
      });
      if ($('cloud-vault-pass')) $('cloud-vault-pass').value = '';
      renderCloud(st);
      toast('E2EE 加密保险箱已解锁', 'ok');
      await refreshAll();
    } catch (e) { toast('解锁失败: ' + e.message, 'err'); }
  });
  $('btn-cloud-vault-lock')?.addEventListener('click', async () => {
    try {
      renderCloud(await api('/api/cloud/vault/lock', { method: 'POST', body: '{}' }));
      toast('保险箱已锁定', 'ok');
      await refreshAll();
    } catch (e) { toast('锁定失败: ' + e.message, 'err'); }
  });
  let cloudPolicySaveTimer = null;
  async function saveCloudPolicy(toastMsg) {
    try {
      const st = await api('/api/cloud/repo/setup', {
        method: 'POST',
        body: JSON.stringify({
          device_name: $('cloud-device-name')?.value.trim() || '',
          auto_sync: !!$('cfg-cloud-auto')?.checked,
          sync_upstream_vault: !!$('cfg-cloud-upstream')?.checked,
          sync_cli_creds_vault: !!$('cfg-cloud-cli')?.checked,
          sync_shared_rules: !!$('cfg-cloud-rules')?.checked,
          use_proxy_for_github: !!$('cfg-cloud-proxy')?.checked,
          auto_handoff: !!$('cfg-cloud-auto-handoff')?.checked,
          auto_yield_on_remote_claim: !!$('cfg-cloud-auto-yield')?.checked,
        }),
      });
      renderCloud(st);
      toast(toastMsg || '同步设置已自动生效', 'ok');
    } catch (e) { toast('保存失败: ' + e.message, 'err'); }
  }
  $('btn-cloud-save-policy')?.addEventListener('click', () => saveCloudPolicy('高级同步策略已保存'));
  ['cfg-cloud-auto', 'cfg-cloud-upstream', 'cfg-cloud-cli', 'cfg-cloud-rules', 'cfg-cloud-proxy', 'cfg-cloud-auto-handoff', 'cfg-cloud-auto-yield'].forEach((id) => {
    $(id)?.addEventListener('change', () => {
      if (cloudPolicySaveTimer) clearTimeout(cloudPolicySaveTimer);
      cloudPolicySaveTimer = setTimeout(() => {
        cloudPolicySaveTimer = null;
        saveCloudPolicy('同步设置已自动生效');
      }, 220);
    });
  });
  $('btn-cloud-preset-dual-mac')?.addEventListener('click', () => withBtnBusy($('btn-cloud-preset-dual-mac'), '应用中…', async () => {
    const st = await api('/api/cloud/repo/setup', {
      method: 'POST',
      body: JSON.stringify({
        sync_cli_creds_vault: false,
        auto_handoff: true,
        auto_yield_on_remote_claim: true,
      }),
    });
    renderCloud(st);
    toast('已优化为双机独立 CLI + 无感接力模式', 'ok');
  }));
  const closeCloudAdvMenu = () => {
    $('cloud-adv-menu-pop')?.classList.add('hidden');
    $('btn-cloud-adv-menu')?.setAttribute('aria-expanded', 'false');
  };
  $('btn-cloud-adv-menu')?.addEventListener('click', (ev) => {
    ev.stopPropagation();
    const pop = $('cloud-adv-menu-pop');
    if (!pop) return;
    const willOpen = pop.classList.contains('hidden');
    pop.classList.toggle('hidden', !willOpen);
    $('btn-cloud-adv-menu')?.setAttribute('aria-expanded', willOpen ? 'true' : 'false');
  });
  document.addEventListener('click', (ev) => {
    if (!$('cloud-adv-menu-wrap')?.contains(ev.target)) closeCloudAdvMenu();
  });
  $('btn-cloud-sync-now')?.addEventListener('click', () => { closeCloudAdvMenu(); runCloudSync('both'); });
  $('btn-cloud-push')?.addEventListener('click', () => { closeCloudAdvMenu(); runCloudSync('push'); });
  $('btn-cloud-pull')?.addEventListener('click', () => { closeCloudAdvMenu(); runCloudSync('pull'); });
  $('cloud-devices-grid')?.addEventListener('click', async (ev) => {
    const rm = ev.target.closest('[data-cloud-rm-dev]');
    if (!rm) return;
    try {
      renderCloud(await api('/api/cloud/device/remove', { method: 'POST', body: JSON.stringify({ host_id: rm.dataset.cloudRmDev }) }));
      toast('已移除远端设备快照', 'ok');
      await refreshAll();
    } catch (e) { toast('移除失败: ' + e.message, 'err'); }
  });
  $('cloud-profiles-list')?.addEventListener('click', async (ev) => {
    const claim = ev.target.closest('[data-cloud-claim]');
    if (!claim) return;
    try {
      const resp = await api('/api/cloud/lease/claim', { method: 'POST', body: JSON.stringify({ profile: claim.dataset.cloudClaim }) });
      if (resp.status) renderCloud(resp.status);
      toast(`已接管档案 ${claim.dataset.cloudClaim} 到本机`, 'ok');
      await Promise.all([refreshAll(), loadAccounts(false)]);
    } catch (e) { toast('接管失败: ' + e.message, 'err'); }
  });
  document.addEventListener('click', (ev) => {
    if (ev.target.closest('[data-jump-cloud]')) {
      switchTab('cloud');
    }
  });

  // ===== 总览与引导起始页 + 隐私暴露面透视 + Claude Code 隐私开关 =====
  function renderGuideHeroFromStatus(s) {
    if (!s) return;
    const g = s.gate || {};
    const ip = (g.last_good && g.last_good.egress_ip) || (g.last_probe && g.last_probe.egress_ip) || '—';
    const ps = s.privacy_summary || latestPrivacySummary || {};
    if ($('guide-egress-ip')) $('guide-egress-ip').textContent = ip;
    if ($('guide-telemetry-blocked')) $('guide-telemetry-blocked').textContent = String(ps.telemetry_blocked_total ?? (s.stats?.blocked_telemetry || 0));
    if ($('guide-privacy-count') && ps.total_count) $('guide-privacy-count').textContent = `${ps.enabled_count}/${ps.total_count} 项`;
    if ($('guide-port-status')) {
      $('guide-port-status').textContent = ps.port_7890_clean === false ? '暴露需改' : '未暴露';
      $('guide-port-status').style.color = ps.port_7890_clean === false ? 'var(--amber)' : 'var(--green)';
    }
    const isNeedsSetup = !!(s.onboarding && s.onboarding.needs_setup && !g.open);
    const gateBadge = $('guide-gate-badge');
    if (gateBadge) {
      if (isNeedsSetup) {
        gateBadge.className = 'status-tag info';
        gateBadge.textContent = '待配置静态出口';
      } else {
        gateBadge.className = g.open ? 'status-tag pass' : 'status-tag fail';
        gateBadge.textContent = g.open ? `静态出口放行 · ${ip}` : 'Fail-Closed 门禁已锁定';
      }
    }
    const sigBadge = $('guide-sig-badge');
    if (sigBadge) {
      if (ps.official_signature_supported) {
        sigBadge.className = ps.official_signature_ok ? 'status-tag pass' : 'status-tag warn';
        sigBadge.textContent = ps.official_signature_ok ? '官方原版签名完整' : 'Desktop 签名需关注';
      } else {
        sigBadge.className = 'status-tag muted-tag';
        sigBadge.textContent = '零篡改原版运行';
      }
    }
    const privBadge = $('guide-privacy-badge');
    if (privBadge && ps.total_count) {
      privBadge.className = ps.enabled_count >= 5 ? 'status-tag pass' : 'status-tag warn';
      privBadge.textContent = `隐私开关 ${ps.enabled_count}/${ps.total_count}`;
    }
    if (latestExposureData) {
      renderGuideShieldGrid(latestExposureData.exposure?.items || []);
    }
    renderGuideChecklist();
    if (typeof renderAccountsProductView === 'function') renderAccountsProductView();
  }

  function renderGuideShieldGrid(items) {
    const guideGrid = $('guide-shield-grid');
    if (!guideGrid) return;
    const hasStatus = !!(statusData && statusData.gate);
    const gateOpen = !!(hasStatus && statusData.gate.open);
    const needsSetup = !!(latestOnboarding && latestOnboarding.needs_setup && !gateOpen);
    const gateCard = !hasStatus
      ? {
          title: '静态 IP Fail-Closed 门禁',
          status: 'boundary',
          badge: '探测中',
          desc: '正在获取网关出口门禁状态…',
        }
      : needsSetup
      ? {
          title: '静态 IP Fail-Closed 门禁',
          status: 'boundary',
          badge: '待配置',
          desc: '尚未绑定静态出口，点击上方「打开 30 秒接入向导」完成配置即可放行。',
        }
      : {
          title: '静态 IP Fail-Closed 门禁',
          status: gateOpen ? 'protected' : 'warning',
          badge: gateOpen ? '已放行' : '已锁定',
          desc: gateOpen
            ? `所有受护 AI 流量强制走已校验静态 IP（${statusData?.gate?.last_good?.egress_ip || '—'}），绝不回退直连。`
            : '出口异常或处于手动熔断状态，已切断 AI 直连路径防止暴露真实 IP。',
        };
    const cards = [
      gateCard,
      ...(items || []).slice(0, 5).map((it) => ({
        title: it.title,
        status: it.status,
        badge: it.value,
        desc: it.detail,
      })),
    ];
    guideGrid.innerHTML = cards.map((c) => {
      const cls = c.status === 'protected' ? 'protected' : (c.status === 'warning' ? 'warning' : 'boundary');
      const tcls = c.status === 'protected' ? 'pass' : (c.status === 'warning' ? 'warn' : 'muted-tag');
      return `<div class="guide-shield-card ${cls}">
        <div class="guide-shield-head"><strong>${esc(c.title)}</strong><span class="status-tag ${tcls}">${esc(c.badge)}</span></div>
        <p>${esc(c.desc)}</p>
      </div>`;
    }).join('');
  }

  function renderExposureAndPrivacy(payload) {
    if (!payload) return;
    latestExposureData = payload;
    const exp = payload.exposure || {};
    const cfg = payload.config || {};
    const sync = payload.privacy_sync || {};
    const desired = sync.desired || {};

    if ($('priv-disable-telemetry')) $('priv-disable-telemetry').checked = desired.disable_telemetry !== undefined ? !!desired.disable_telemetry : cfg.disable_telemetry !== false;
    if ($('priv-disable-error')) $('priv-disable-error').checked = desired.disable_error_reporting !== undefined ? !!desired.disable_error_reporting : cfg.disable_error_reporting !== false;
    if ($('priv-disable-survey')) $('priv-disable-survey').checked = desired.disable_feedback_survey !== undefined ? !!desired.disable_feedback_survey : cfg.disable_feedback_survey !== false;
    if ($('priv-disable-feedback')) $('priv-disable-feedback').checked = desired.disable_feedback_command !== undefined ? !!desired.disable_feedback_command : cfg.disable_feedback_command !== false;
    if ($('priv-disable-bug')) $('priv-disable-bug').checked = desired.disable_bug_command !== undefined ? !!desired.disable_bug_command : cfg.disable_bug_command !== false;
    if ($('priv-strip-host-fp')) $('priv-strip-host-fp').checked = desired.strip_host_fingerprints !== undefined ? !!desired.strip_host_fingerprints : cfg.strip_host_fingerprints !== false;
    if ($('priv-deny-sensitive')) $('priv-deny-sensitive').checked = desired.deny_sensitive_files !== undefined ? !!desired.deny_sensitive_files : cfg.deny_sensitive_files !== false;
    if ($('priv-disable-autoupdater')) $('priv-disable-autoupdater').checked = !!(desired.disable_autoupdater ?? cfg.disable_autoupdater);
    if ($('priv-disable-nonessential')) $('priv-disable-nonessential').checked = !!(desired.disable_nonessential_traffic ?? cfg.disable_nonessential_traffic);

    if ($('privacy-matrix-tag')) {
      const en = Number(exp.privacy_enabled_count || 0);
      const tot = Number(exp.privacy_total_count || 9);
      const coreIds = [
        'priv-disable-telemetry',
        'priv-disable-error',
        'priv-disable-survey',
        'priv-disable-feedback',
        'priv-disable-bug',
        'priv-strip-host-fp',
        'priv-deny-sensitive',
      ];
      const coreOn = coreIds.filter((id) => !!$(id)?.checked).length;
      $('privacy-matrix-tag').className = coreOn >= 7 ? 'status-tag pass' : 'status-tag warn';
      $('privacy-matrix-tag').textContent = coreOn >= 7 ? '核心全开 7/7' : `核心 ${coreOn}/7`;
      $('privacy-matrix-tag').title = `全部 ${tot} 项保护（含 2 项进阶可选）当前已启用 ${en}/${tot}`;
    }
    if ($('privacy-sync-summary')) {
      const profs = sync.profiles || [];
      const banner = $('privacy-health-banner');
      if (sync.errors > 0) {
        if (banner) banner.classList.add('is-warn');
        $('privacy-sync-summary').textContent = `已守护 ${sync.synced || 0}/${profs.length} 个隔离账号，另有 ${sync.errors} 个配置文件格式异常未自动覆盖`;
      } else {
        if (banner) banner.classList.remove('is-warn');
        const denyTotal = Array.isArray(payload.managed_deny_rules) ? payload.managed_deny_rules.length : 11;
        $('privacy-sync-summary').textContent = `已守护全部 ${profs.length} 个隔离账号（${sync.synced || 0}/${profs.length} 同步生效 · ${denyTotal} 条敏感文件禁读规则）`;
      }
    }
    const hostChk = $('priv-also-sync-host');
    const hp = payload.host_privacy;
    if (hostChk && !hostChk.dataset.userTouched) {
      hostChk.checked = !!(hp && hp.synced);
    }
    if ($('privacy-save-hint')) {
      $('privacy-save-hint').textContent = hostChk && hostChk.checked
        ? '将同步到全部隔离账号与本机终端 ~/.claude'
        : '将立即同步到全部隔离账号';
    }
    if ($('privacy-host-summary')) {
      if (!hp) {
        $('privacy-host-summary').textContent = '未检测到本机终端 ~/.claude 配置状态';
      } else if (hp.error) {
        $('privacy-host-summary').textContent = `本机 ~/.claude 配置文件存在格式异常未自动修改：${hp.error}`;
      } else if (hp.synced) {
        $('privacy-host-summary').textContent = '已同步保护本机终端 ~/.claude（仅增量写入隐私保护，完整保留你原有的代理与权限设置）';
      } else {
        $('privacy-host-summary').textContent = '如果你也会在终端直接敲 claude 命令，建议勾选；只补充隐私保护，绝不覆盖你原有的代理或权限模式';
      }
    }
    if ($('privacy-docker-cmd') && payload.docker_command) {
      $('privacy-docker-cmd').textContent = payload.docker_command;
    }

    const items = exp.items || [];
    const listEl = $('exposure-items-list');
    if (listEl) {
      if (!items.length) {
        listEl.innerHTML = '<p class="muted">暂无扫描结果</p>';
      } else {
        listEl.innerHTML = items.map((it) => {
          const stCls = it.status === 'protected' ? 'protected' : (it.status === 'warning' ? 'warning' : 'boundary');
          const tagCls = it.status === 'protected' ? 'pass' : (it.status === 'warning' ? 'warn' : 'muted-tag');
          const tagTxt = it.status === 'protected' ? '已保护' : (it.status === 'warning' ? '需关注' : '边界说明');
          return `<div class="exposure-row ${stCls}">
            <div class="exposure-row-head">
              <strong>${esc(it.title)}</strong>
              <span class="status-tag ${tagCls}">${esc(it.value || tagTxt)}</span>
            </div>
            <p>${esc(it.detail)}</p>
          </div>`;
        }).join('');
      }
    }

    renderGuideShieldGrid(items);
    renderGuideChecklist();
    if (typeof renderAccountsProductView === 'function') renderAccountsProductView();
  }

  async function loadPrivacyExposure(force = false) {
    try {
      const payload = await api(`/api/privacy/exposure${force ? '?refresh=1' : ''}`);
      renderExposureAndPrivacy(payload);
    } catch (e) {
      toast('读取暴露面自检失败: ' + e.message, 'err');
    }
  }

  async function loadGuideOverview(force = false) {
    try {
      const [docRes, acctRes] = await Promise.all([
        api('/api/doctor').catch(() => null),
        api('/api/accounts').catch(() => null),
        loadPrivacyExposure(force),
        loadProductsOverview(true),
      ]);
      if (acctRes && Array.isArray(acctRes.accounts)) {
        accountsData = acctRes;
      }
      if (docRes) {
        const score = docRes.score ?? '--';
        if ($('guide-score-num')) $('guide-score-num').textContent = String(score);
        if ($('guide-score-label')) {
          $('guide-score-label').textContent = docRes.grade === 'safe' ? '环境安全' : (docRes.grade === 'caution' ? '可再加固' : '存在风险');
        }
        const ring = document.querySelector('.guide-hero-ring');
        if (ring) {
          ring.className = 'guide-hero-ring' + (docRes.grade === 'safe' ? '' : (docRes.grade === 'caution' ? ' warn' : ' bad'));
        }
      }
      if (statusData) renderGuideHeroFromStatus(statusData);
      renderGuideChecklist();
    } catch (e) {
      toast('刷新总览状态失败: ' + e.message, 'err');
    }
  }

  // Guide events
  const skipGuideChk = $('chk-skip-guide');
  if (skipGuideChk) {
    try { skipGuideChk.checked = localStorage.getItem('peaceclaude_skip_guide') === '1'; } catch {}
    skipGuideChk.addEventListener('change', () => {
      try { localStorage.setItem('peaceclaude_skip_guide', skipGuideChk.checked ? '1' : '0'); } catch {}
    });
  }
  $('btn-guide-refresh')?.addEventListener('click', () => withBtnBusy($('btn-guide-refresh'), '扫描中…', async () => {
    await Promise.all([refreshAll(), loadGuideOverview(true), loadAccounts(false)]);
    toast('保护状态与暴露面已重新扫描', 'ok');
  }));
  $('btn-guide-top-go')?.addEventListener('click', () => switchTab('accounts'));
  $('btn-guide-enter-accounts')?.addEventListener('click', () => switchTab('accounts'));
  $('btn-guide-go-security')?.addEventListener('click', () => switchTab('security'));
  $('btn-guide-go-cloud')?.addEventListener('click', () => switchTab('cloud'));
  document.querySelectorAll('[data-guide-jump]').forEach((btn) => {
    btn.addEventListener('click', () => switchTab(btn.dataset.guideJump));
  });

  // Security privacy controls
  $('btn-refresh-exposure')?.addEventListener('click', () => withBtnBusy($('btn-refresh-exposure'), '扫描中…', async () => {
    await loadPrivacyExposure(true);
    await refreshAll();
    toast('设备与隐私暴露面扫描完成', 'ok');
  }));
  $('priv-also-sync-host')?.addEventListener('change', () => {
    const chk = $('priv-also-sync-host');
    if (!chk) return;
    chk.dataset.userTouched = '1';
    if ($('privacy-save-hint')) {
      $('privacy-save-hint').textContent = chk.checked
        ? '将同步到全部隔离账号与本机终端 ~/.claude'
        : '将立即同步到全部隔离账号';
    }
  });
  $('btn-save-claude-privacy')?.addEventListener('click', () => withBtnBusy($('btn-save-claude-privacy'), '正在保存…', async () => {
    const alsoHost = !!$('priv-also-sync-host')?.checked;
    const resp = await api('/api/privacy/claude-code', {
      method: 'POST',
      body: JSON.stringify({
        disable_telemetry: !!$('priv-disable-telemetry')?.checked,
        disable_error_reporting: !!$('priv-disable-error')?.checked,
        disable_feedback_survey: !!$('priv-disable-survey')?.checked,
        disable_feedback_command: !!$('priv-disable-feedback')?.checked,
        disable_bug_command: !!$('priv-disable-bug')?.checked,
        disable_autoupdater: !!$('priv-disable-autoupdater')?.checked,
        strip_host_fingerprints: !!$('priv-strip-host-fp')?.checked,
        deny_sensitive_files: !!$('priv-deny-sensitive')?.checked,
        disable_nonessential_traffic: !!$('priv-disable-nonessential')?.checked,
      }),
    });
    let hostErr = '';
    if (alsoHost) {
      try {
        const hr = await api('/api/privacy/claude-code/sync-host', { method: 'POST', body: '{}' });
        if (!hr.ok) hostErr = hr.error || '未知错误';
      } catch (e) {
        hostErr = e.message || '未知错误';
      }
    }
    if (alsoHost) {
      await loadPrivacyExposure(false);
    } else {
      renderExposureAndPrivacy(resp);
    }
    await Promise.all([refreshAll(), loadDoctor()]);
    if (hostErr) {
      toast('隔离账号已保存，但本机终端同步失败: ' + hostErr, 'warn');
    } else if (resp.warning) {
      toast('已保存（部分警告）: ' + resp.warning, 'warn');
    } else if (alsoHost) {
      toast('隐私保护已保存，已同步到全部隔离账号及本机终端 ~/.claude', 'ok');
    } else {
      toast('隐私保护已保存，并已同步到全部隔离账号', 'ok');
    }
  }));
  $('btn-sync-host-privacy')?.addEventListener('click', () => withBtnBusy($('btn-sync-host-privacy'), '同步中…', async () => {
    const resp = await api('/api/privacy/claude-code/sync-host', {
      method: 'POST',
      body: JSON.stringify({}),
    });
    await loadPrivacyExposure(false);
    toast(resp.ok ? '已差量同步隐私开关到宿主 ~/.claude/settings.json（保留原有代理与 defaultMode）' : ('宿主同步失败: ' + (resp.error || '未知错误')), resp.ok ? 'ok' : 'err');
  }));
  $('btn-copy-docker-cmd')?.addEventListener('click', async () => {
    const text = $('privacy-docker-cmd')?.textContent?.trim() || '';
    if (!text) return;
    try {
      await navigator.clipboard.writeText(text);
      toast('已复制 Docker 隔离启动命令', 'ok');
    } catch {
      toast('复制失败，请手动选中命令复制', 'warn');
    }
  });

  // ===== 新设备 30 秒接入向导与大白话横幅 =====
  function handleClientGuideAction(act) {
    if (act === 'open_setup_wizard') { openSetupWizard('direct'); return true; }
    if (act === 'open_cloud_sync') { switchTab('cloud'); return true; }
    if (act === 'open_network_upstream') { switchTab('network', 'upstream'); return true; }
    if (act === 'open_security') { switchTab('security'); return true; }
    return false;
  }

  function renderGateAlertStructured(alertEl, diag) {
    if (!alertEl || !diag) return;
    const sev = diag.severity === 'info' ? 'info' : (diag.severity === 'warn' ? 'warn' : 'error');
    alertEl.dataset.severity = sev;
    const tech = diag.detail && diag.code !== 'needs_setup'
      ? `<details class="gate-alert-tech"><summary>查看技术细节</summary><code>${esc(diag.detail)}</code></details>`
      : '';
    const primBtn = diag.primary_action
      ? `<button type="button" class="btn btn-primary btn-sm" data-gate-act="${esc(diag.primary_action)}">${esc(diag.primary_action_label || '立即处理')}</button>`
      : '';
    const secBtn = diag.secondary_action
      ? `<button type="button" class="btn btn-secondary btn-sm" data-gate-act="${esc(diag.secondary_action)}">${esc(diag.secondary_action_label || '查看更多')}</button>`
      : '';
    alertEl.innerHTML = `<div class="gate-alert-main">
      <div class="gate-alert-title">${esc(diag.title || '静态出口未就绪')}</div>
      <div class="gate-alert-desc">${esc(diag.summary || '')}</div>
      ${tech}
    </div>
    <div class="gate-alert-actions">${secBtn}${primBtn}</div>`;
    alertEl.classList.remove('hidden');
  }

  function renderOnboardingBanner(onb, gateOpen) {
    const banner = $('guide-onboarding-banner');
    if (!banner) return;
    const show = !!(onb && onb.needs_setup && !gateOpen);
    banner.classList.toggle('hidden', !show);
    if (!show) return;
    const diag = onb.diagnosis || {};
    if ($('onb-banner-title') && diag.title) $('onb-banner-title').textContent = `${diag.title}（30 秒完成接入）`;
    if ($('onb-banner-desc') && diag.summary) $('onb-banner-desc').textContent = diag.summary;
    const localCount = (onb.local_proxies || []).length;
    if ($('onb-local-path-desc')) {
      $('onb-local-path-desc').textContent = localCount > 0
        ? `已在本机侦测到 ${localCount} 个运行中的代理端口（如 ${onb.local_proxies[0].name} ${onb.local_proxies[0].address}），点击一键接入。`
        : '自动扫描本机 Clash Verge / Surge / V2Ray 等监听端口（高危 7890 会主动提示）。';
    }
  }

  function switchWizardTab(tab) {
    currentWizardTab = ['direct', 'cloud', 'local'].includes(tab) ? tab : 'direct';
    $('wizard-tabs')?.classList.remove('hidden');
    $('wiz-pane-success')?.classList.add('hidden');
    document.querySelectorAll('#wizard-tabs [data-wiz-tab]').forEach((btn) => {
      const active = btn.dataset.wizTab === currentWizardTab;
      btn.classList.toggle('active', active);
      btn.setAttribute('aria-selected', String(active));
    });
    ['direct', 'cloud', 'local'].forEach((k) => {
      $(`wiz-pane-${k}`)?.classList.toggle('hidden', k !== currentWizardTab);
    });
    if (currentWizardTab === 'local') {
      scanWizardLocalProxies(false);
    }
  }

  function showWizardSuccessPane(resp) {
    const p = resp?.probe || {};
    $('wizard-tabs')?.classList.add('hidden');
    ['direct', 'cloud', 'local'].forEach((k) => $(`wiz-pane-${k}`)?.classList.add('hidden'));
    const pane = $('wiz-pane-success');
    if (pane) pane.classList.remove('hidden');
    const summaryEl = $('wiz-success-summary');
    if (summaryEl) {
      summaryEl.textContent = resp?.effective_mode === 'local-proxy'
        ? '已成功接管本机代理并解除门禁。现在可以使用隔离浏览器或 Claude Desktop 安全登录 AI 账号。'
        : '已完成静态出口核验并锁定预期 IP，浏览器 PAC 与隐私护盾正在后台热同步。接下来用隔离浏览器或 Desktop 登录即可。';
    }
    const metaEl = $('wiz-success-meta');
    if (metaEl) {
      metaEl.textContent = `出口 IP: ${p.egress_ip || '—'} · 地区: ${p.country || '—'} ${p.city || ''} · 时区: ${p.timezone || '自动'} · 延迟: ${p.latency_ms || 0}ms`;
    }
    renderWizardSuccessRouterCard();
    if (!latestRouterSummary) {
      loadBrowserRouter().then(renderWizardSuccessRouterCard);
    }
  }

  function openSetupWizard(initialTab = 'direct') {
    const modal = $('setup-wizard-modal');
    if (!modal) return;
    $('welcome-tour-modal')?.classList.add('hidden');
    wizardLastDetectedCountry = '';
    $('wiz-test-result')?.classList.add('hidden');
    $('wiz-local-result')?.classList.add('hidden');
    $('wiz-pane-success')?.classList.add('hidden');
    $('wizard-tabs')?.classList.remove('hidden');
    const curUp = statusData?.config?.upstream || {};
    if (curUp.mode && curUp.mode !== 'local-proxy') {
      if ($('wiz-mode')) $('wiz-mode').value = curUp.mode;
      if ($('wiz-addr') && !$('wiz-addr').value) $('wiz-addr').value = curUp.address || '';
    }
    modal.classList.remove('hidden');
    switchWizardTab(initialTab);
    if (initialTab === 'direct') {
      setTimeout(() => $('wiz-raw-uri')?.focus(), 40);
    }
  }

  function closeSetupWizard() {
    $('setup-wizard-modal')?.classList.add('hidden');
    $('wiz-pane-success')?.classList.add('hidden');
    $('wizard-tabs')?.classList.remove('hidden');
    if ($('wiz-pass')) $('wiz-pass').value = '';
    if ($('wiz-raw-uri')) $('wiz-raw-uri').value = '';
  }

  function guardLaunchNeedsSetup(targetLabel) {
    if (latestOnboarding && latestOnboarding.needs_setup && !(statusData && statusData.gate && statusData.gate.open)) {
      toast(`为防止暴露本机真实 IP，请先完成 30 秒静态出口配置再启动${targetLabel}`, 'warn');
      openSetupWizard('direct');
      return true;
    }
    return false;
  }

  function openWelcomeTour() {
    const modal = $('welcome-tour-modal');
    if (!modal) return;
    if (!$('setup-wizard-modal')?.classList.contains('hidden')) return;
    modal.classList.remove('hidden');
  }

  function closeWelcomeTour(rememberSession = true) {
    $('welcome-tour-modal')?.classList.add('hidden');
    if (rememberSession) {
      try { sessionStorage.setItem('peaceclaude_welcome_dismissed', '1'); } catch {}
    }
  }

  function maybeAutoShowWelcomeTour(isNeedsSetup) {
    if (!isNeedsSetup || welcomeAutoShown) return;
    let dismissed = false;
    try { dismissed = sessionStorage.getItem('peaceclaude_welcome_dismissed') === '1'; } catch {}
    if (dismissed) return;
    welcomeAutoShown = true;
    openWelcomeTour();
  }

  function renderGuideChecklist() {
    const listEl = $('guide-checklist-list');
    if (!listEl) return;
    if (!statusData) {
      listEl.innerHTML = `<div class="guide-check-item" style="opacity:0.75;"><div class="guide-check-body"><strong>正在检测本机静态出口与保护状态…</strong><p class="muted" style="margin:2px 0 0;">稍候片刻即可查看你的真实完成进度。</p></div></div>`;
      if ($('guide-checklist-progress')) $('guide-checklist-progress').textContent = '检测中…';
      return;
    }
    const g = statusData?.gate || {};
    const gateOpen = !!g.open;
    const ip = (g.last_good && g.last_good.egress_ip) || (g.last_probe && g.last_probe.egress_ip) || '—';

    const exp = latestExposureData?.exposure || {};
    const ps = statusData?.privacy_summary || latestPrivacySummary || {};
    const portClean = exp.port_7890_exposed !== undefined ? !exp.port_7890_exposed : ps.port_7890_clean !== false;
    const hostsClean = exp.hosts_polluted !== undefined ? !exp.hosts_polluted : ps.hosts_clean !== false;
    const caClean = Array.isArray(exp.custom_root_cas) ? exp.custom_root_cas.length === 0 : ps.custom_root_ca_clean !== false;
    const privEnabled = Number(exp.privacy_enabled_count ?? ps.enabled_count ?? 0);
    const privTotal = Number(exp.privacy_total_count ?? ps.total_count ?? 6);
    const privacyDone = portClean && hostsClean && caClean && privEnabled >= 5;

    const accts = accountsData?.accounts || [];
    const hasActiveAcct = accts.some((a) => isAccountActivated(a));

    const routerSupported = latestRouterSummary?.supported !== false;
    const routerOn = !!(latestRouterSummary && latestRouterSummary.is_system_default);
    const defName = latestRouterSummary?.current_default_name || latestRouterSummary?.current_default_bundle || '原浏览器';
    const fbName = latestRouterSummary?.fallback_browser_name || defName;
    const cloudOn = !!(statusData?.cloud_sync && statusData.cloud_sync.logged_in);
    const step4Done = routerOn || cloudOn;

    const steps = routerSupported
      ? [
          {
            idx: 1,
            done: gateOpen,
            title: '连通静态出口（防封第一步）',
            desc: gateOpen
              ? `已放行并锁定静态出口 ${ip}，所有受护 AI 流量均走隔离通道。`
              : '粘贴一行 socks5:// 代理链接、从老设备云同步恢复，或一键接入本机已有代理软件。',
            actions: gateOpen
              ? `<button type="button" class="btn btn-secondary btn-sm" data-cl-act="wizard">重新配置</button>`
              : `<button type="button" class="btn btn-primary btn-sm" data-cl-act="wizard">打开 30 秒配置向导</button><button type="button" class="btn btn-secondary btn-sm" data-cl-act="cloud">云同步恢复</button>`,
          },
          {
            idx: 2,
            done: routerOn,
            title: '设置智能浏览器路由（Desktop 登录自动进隔离浏览器）',
            desc: routerOn
              ? `已设为默认路由浏览器：AI 登录自动进隔离 Chrome，日常网页无感转交 ${fbName}。`
              : `自动记住当前默认浏览器（${defName}）用于日常上网，仅在登录 Claude Desktop / CLI 时自动弹出隔离 Chrome，一步设好永不串号。`,
            actions: routerOn
              ? `<button type="button" class="btn btn-secondary btn-sm" data-cl-act="network">查看路由设置</button>`
              : `<button type="button" class="btn ${gateOpen ? 'btn-primary' : 'btn-secondary'} btn-sm" data-cl-act="enable-router">一键设为默认路由浏览器</button><button type="button" class="btn btn-ghost btn-sm" data-cl-act="network">路由详情</button>`,
          },
          {
            idx: 3,
            done: privacyDone,
            title: '确认隐私开关与暴露面安全',
            desc: privacyDone
              ? `已确认 7890/hosts/抓包根证书干净，Claude Code 隐私开关已启用 ${privEnabled}/${privTotal} 项。`
              : `建议核查高危端口 7890、/etc/hosts、抓包根证书及隐私开关（当前 ${privEnabled}/${privTotal} 项）。`,
            actions: `<button type="button" class="btn ${gateOpen && routerOn && !privacyDone ? 'btn-primary' : 'btn-secondary'} btn-sm" data-cl-act="security">前往安全体检</button>`,
          },
          {
            idx: 4,
            done: hasActiveAcct,
            title: '登录你的第一个隔离 AI 账号',
            desc: hasActiveAcct
              ? `已检测到已激活的隔离档案（共 ${accts.length} 个），可随时在多账号中心切换或加号。`
              : (routerOn
                  ? '智能浏览器路由已就绪，点击「启动隔离 Desktop」后点登录会自动进隔离 Chrome。'
                  : '请别用日常浏览器裸登 Claude！点下面按钮用带独立 Cookie 与美区时区的隔离环境登录。'),
            actions: routerOn
              ? `<button type="button" class="btn ${gateOpen && !hasActiveAcct ? 'btn-primary' : 'btn-secondary'} btn-sm" data-cl-act="desktop">启动隔离 Desktop</button><button type="button" class="btn btn-secondary btn-sm" data-cl-act="browser">打开隔离浏览器登录</button>`
              : `<button type="button" class="btn ${gateOpen && !hasActiveAcct ? 'btn-primary' : 'btn-secondary'} btn-sm" data-cl-act="browser">打开隔离浏览器登录</button><button type="button" class="btn btn-secondary btn-sm" data-cl-act="desktop">启动隔离 Desktop</button>`,
          },
        ]
      : [
          {
            idx: 1,
            done: gateOpen,
            title: '连通静态出口（防封第一步）',
            desc: gateOpen
              ? `已放行并锁定静态出口 ${ip}，所有受护 AI 流量均走隔离通道。`
              : '粘贴一行 socks5:// 代理链接、从老设备云同步恢复，或一键接入本机已有代理软件。',
            actions: gateOpen
              ? `<button type="button" class="btn btn-secondary btn-sm" data-cl-act="wizard">重新配置</button>`
              : `<button type="button" class="btn btn-primary btn-sm" data-cl-act="wizard">打开 30 秒配置向导</button><button type="button" class="btn btn-secondary btn-sm" data-cl-act="cloud">云同步恢复</button>`,
          },
          {
            idx: 2,
            done: privacyDone,
            title: '确认隐私开关与暴露面安全',
            desc: privacyDone
              ? `已确认 7890/hosts/抓包根证书干净，Claude Code 隐私开关已启用 ${privEnabled}/${privTotal} 项。`
              : `建议核查高危端口 7890、/etc/hosts、抓包根证书及隐私开关（当前 ${privEnabled}/${privTotal} 项）。`,
            actions: `<button type="button" class="btn ${!privacyDone ? 'btn-primary' : 'btn-secondary'} btn-sm" data-cl-act="security">前往安全体检</button>`,
          },
          {
            idx: 3,
            done: hasActiveAcct,
            title: '登录你的第一个隔离 AI 账号',
            desc: hasActiveAcct
              ? `已检测到已激活的隔离档案（共 ${accts.length} 个），可随时在多账号中心切换或加号。`
              : '请别用日常浏览器裸登 Claude！点下面按钮用带独立 Cookie 与美区时区的隔离环境登录。',
            actions: `<button type="button" class="btn ${gateOpen && !hasActiveAcct ? 'btn-primary' : 'btn-secondary'} btn-sm" data-cl-act="browser">打开隔离浏览器登录</button><button type="button" class="btn btn-secondary btn-sm" data-cl-act="desktop">启动隔离 Desktop</button>`,
          },
          {
            idx: 4,
            done: step4Done,
            title: '开启日常顺手护航（可选）',
            desc: step4Done
              ? `已开启${routerOn ? '智能浏览器路由' : ''}${routerOn && cloudOn ? '与' : ''}${cloudOn ? '多机云同步' : ''}，平时点链接与跨设备协作都更省心。`
              : '终端里使用 peaceclaude cli；也可开启多机云同步，跨设备无缝恢复配置。',
            actions: `<button type="button" class="btn btn-secondary btn-sm" data-cl-act="copy-cli">复制 peaceclaude cli</button><button type="button" class="btn btn-secondary btn-sm" data-cl-act="network">智能浏览器路由</button>`,
          },
        ];

    const doneCount = steps.filter((st) => st.done).length;
    const firstPending = steps.find((st) => !st.done)?.idx || 0;
    if ($('guide-checklist-progress')) $('guide-checklist-progress').textContent = `已完成 ${doneCount} / ${steps.length} 步`;
    if ($('guide-checklist-bar')) $('guide-checklist-bar').style.width = `${Math.round((doneCount / steps.length) * 100)}%`;

    if (doneCount === steps.length && !guideChecklistForceExpand) {
      listEl.innerHTML = `<div class="guide-check-compact-bar">
        <span>✓ 新手 ${steps.length} 步已全部完成，静态出口、浏览器路由与隐私防线均已就绪</span>
        <button type="button" class="btn btn-ghost btn-sm" data-cl-act="expand-all">展开复检</button>
      </div>`;
      return;
    }

    const collapseRow = doneCount === steps.length
      ? `<div style="display:flex;justify-content:flex-end;margin-bottom:6px;"><button type="button" class="btn btn-ghost btn-sm" data-cl-act="collapse-all">收起清单</button></div>`
      : '';
    listEl.innerHTML = collapseRow + steps.map((st) => {
      const cls = st.done ? 'is-done' : (st.idx === firstPending ? 'is-current' : 'is-pending');
      const nextTag = !st.done && st.idx === firstPending ? '<span class="status-tag info">当前下一步</span>' : '';
      const badge = st.done ? '✓' : String(st.idx);
      return `<div class="guide-check-step ${cls}">
        <div class="guide-check-left">
          <span class="guide-check-badge">${badge}</span>
          <div class="guide-check-copy">
            <strong>${esc(st.title)} ${nextTag}</strong>
            <p>${esc(st.desc)}</p>
          </div>
        </div>
        <div class="guide-check-actions">${st.actions}</div>
      </div>`;
    }).join('');
  }

  async function parseWizardURI(quiet = false) {
    const raw = ($('wiz-raw-uri')?.value || '').trim();
    if (!raw) {
      if (!quiet) toast('请先粘贴代理链接（如 socks5://user:pass@ip:port 或 ip:port:user:pass）', 'warn');
      return null;
    }
    try {
      const resp = await api('/api/onboarding/parse-uri', { method: 'POST', body: JSON.stringify({ raw_uri: raw }) });
      const p = resp.parsed || {};
      if (p.mode === 'direct-http' || p.mode === 'direct-socks5') {
        if ($('wiz-mode')) $('wiz-mode').value = p.mode;
      }
      if (p.address && $('wiz-addr')) $('wiz-addr').value = p.address;
      if (p.username && $('wiz-user')) $('wiz-user').value = p.username;
      if (p.mode === 'local-proxy') {
        toast(`已识别为本机代理 ${p.address}，可在「3. 本机已有代理扫描」一键接入`, 'ok');
      } else {
        toast(`已自动解析：${p.mode} · ${p.address}${p.has_password ? '（已包含密码，不回显）' : ''}`, 'ok');
      }
      return p;
    } catch (e) {
      if (!quiet) toast('解析失败: ' + e.message, 'err');
      return null;
    }
  }

  function renderWizardResult(elId, resp) {
    const el = $(elId);
    if (!el || !resp) return;
    const p = resp.probe || {};
    const diag = resp.diagnosis || {};
    if (resp.ok) {
      el.className = 'wizard-result ok';
      el.innerHTML = `<div class="wizard-result-head"><strong>${resp.saved ? '✔ 已保存并放行静态出口' : '✔ 连通性测试通过'}</strong><span class="status-tag pass">${esc(String(p.latency_ms || 0))}ms</span></div>
        <div>实测静态 IP：<code class="mono">${esc(p.egress_ip || '—')}</code> · ${esc(p.country || '—')} ${esc(p.city || '')} · 时区 <code class="mono">${esc(p.timezone || '自动')}</code></div>
        ${resp.saved ? '<div class="muted" style="margin-top:4px;">门禁已切换为放行，浏览器 PAC 与隐私护盾正在后台热同步。</div>' : ''}`;
      el.classList.remove('hidden');
      return;
    }
    if (resp.country_mismatch && resp.detected_country) {
      wizardLastDetectedCountry = resp.detected_country;
      el.className = 'wizard-result warn';
      el.innerHTML = `<div class="wizard-result-head"><strong>⚠ 代理已连通，但出口地区为 ${esc(resp.detected_country)}（当前默认仅允许美区）</strong></div>
        <div>实测出口 IP：<code class="mono">${esc(p.egress_ip || '—')}</code> · ${esc(p.country || '')} ${esc(p.city || '')}。如果这是你的合规独享静态 IP，可直接放行该地区并启用。</div>
        <div class="btn-row" style="margin-top:8px;">
          <button type="button" class="btn btn-primary btn-sm" id="btn-wiz-allow-detected">放行 ${esc(resp.detected_country)} 并保存启用</button>
        </div>`;
      el.classList.remove('hidden');
      return;
    }
    el.className = 'wizard-result err';
    el.innerHTML = `<div class="wizard-result-head"><strong>✖ ${esc(diag.title || '连接失败')}</strong></div>
      <div>${esc(diag.summary || p.failure_reason || '请核对地址、协议与账密后重试')}</div>
      ${p.failure_reason ? `<details class="gate-alert-tech"><summary>查看技术细节</summary><code>${esc(p.failure_reason)}</code></details>` : ''}`;
    el.classList.remove('hidden');
  }

  async function runWizardDirectTest(saveIfOk, allowDetectedOverride = false) {
    const rawURI = ($('wiz-raw-uri')?.value || '').trim();
    const payload = {
      raw_uri: rawURI,
      mode: $('wiz-mode')?.value || 'direct-socks5',
      address: ($('wiz-addr')?.value || '').trim(),
      username: ($('wiz-user')?.value || '').trim(),
      password: $('wiz-pass')?.value || '',
      bypass_vpn: !!$('wiz-bypass-vpn')?.checked,
      auto_expected_ip: !!$('wiz-auto-ip')?.checked,
      allow_detected_country: allowDetectedOverride || !!$('wiz-allow-country')?.checked,
      save_if_ok: !!saveIfOk,
    };
    const resp = await api('/api/onboarding/test-upstream', { method: 'POST', body: JSON.stringify(payload) });
    renderWizardResult('wiz-test-result', resp);
    if (resp.saved) {
      if ($('wiz-pass')) $('wiz-pass').value = '';
      if ($('wiz-raw-uri')) $('wiz-raw-uri').value = '';
      await Promise.all([refreshAll(), loadDoctor(), loadGuideOverview(true)]);
      showWizardSuccessPane(resp);
      toast('静态出口已保存并放行，开始安心使用吧', 'ok');
    }
    return resp;
  }

  async function scanWizardLocalProxies(force = false) {
    const listEl = $('wiz-local-list');
    if (!listEl) return;
    listEl.innerHTML = '<p class="muted">正在扫描本机常用代理端口…</p>';
    try {
      const st = await api(`/api/onboarding/state${force ? '?refresh=1' : ''}`);
      latestOnboarding = st;
      const items = st.local_proxies || [];
      if (!items.length) {
        listEl.innerHTML = '<div class="wizard-result">未检测到运行中的本机代理软件（Clash Verge / Surge / V2Ray 等）。建议切换到「<strong>1. 直连静态住宅 IP</strong>」或「<strong>2. 老设备云同步恢复</strong>」。</div>';
        return;
      }
      listEl.innerHTML = items.map((p) => {
        const riskLabel = p.risk === 'high' ? '高危端口' : (p.risk === 'medium' ? '中危默认端口' : '推荐安全端口');
        const tagCls = p.risk === 'high' ? 'fail' : (p.risk === 'medium' ? 'warn' : 'pass');
        return `<div class="wiz-local-row ${esc(p.risk || 'safe')}">
          <div class="wiz-local-meta">
            <div><strong>${esc(p.name)}</strong> <code class="mono">${esc(p.address)}</code> <span class="status-tag ${tagCls}">${riskLabel}</span></div>
            <small>${esc(p.note || '')}</small>
          </div>
          <button type="button" class="btn btn-primary btn-sm" data-wiz-use-local="${esc(p.address)}">一键测试并接入</button>
        </div>`;
      }).join('');
    } catch (e) {
      listEl.innerHTML = `<div class="wizard-result err">扫描失败：${esc(e.message)}</div>`;
    }
  }

  // Gate alert dynamic actions
  $('gate-alert')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-gate-act]');
    if (!btn) return;
    const act = btn.dataset.gateAct;
    if (handleClientGuideAction(act)) return;
    withBtnBusy(btn, '处理中…', async () => {
      await runDoctorFix({ action: act });
    });
  });

  // Welcome Tour & 4-Step Checklist events
  $('btn-open-welcome-tour')?.addEventListener('click', openWelcomeTour);
  $('welcome-modal-close')?.addEventListener('click', () => closeWelcomeTour(true));
  $('btn-welcome-skip')?.addEventListener('click', () => closeWelcomeTour(true));
  $('welcome-tour-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('welcome-tour-modal')) closeWelcomeTour(true);
  });
  $('btn-welcome-start-direct')?.addEventListener('click', () => {
    closeWelcomeTour(true);
    openSetupWizard('direct');
  });
  $('btn-welcome-start-cloud')?.addEventListener('click', () => {
    closeWelcomeTour(true);
    switchTab('cloud');
  });
  document.addEventListener('keydown', (ev) => {
    if (ev.key === 'Escape' && !$('welcome-tour-modal')?.classList.contains('hidden')) {
      closeWelcomeTour(true);
    }
  });
  $('guide-checklist-list')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-cl-act]');
    if (!btn) return;
    const act = btn.dataset.clAct;
    if (act === 'expand-all') { guideChecklistForceExpand = true; renderGuideChecklist(); return; }
    if (act === 'collapse-all') { guideChecklistForceExpand = false; renderGuideChecklist(); return; }
    if (act === 'wizard') { openSetupWizard('direct'); return; }
    if (act === 'cloud') { switchTab('cloud'); return; }
    if (act === 'security') { switchTab('security'); return; }
    if (act === 'network') { switchTab('network'); return; }
    if (act === 'copy-cli') {
      navigator.clipboard?.writeText('peaceclaude cli').then(() => toast('已复制命令：peaceclaude cli', 'ok')).catch(() => toast('请手动复制：peaceclaude cli', 'warn'));
      return;
    }
    if (act === 'browser') {
      if (guardLaunchNeedsSetup('隔离浏览器')) return;
      withBtnBusy(btn, '打开中…', async () => {
        const r = await api('/api/launch/browser', { method: 'POST', body: '{}' });
        const bName = (r.browser || '').split('/').pop() || 'Browser';
        notifyBrowserLaunch(r, `已打开独立隔离浏览器（${bName}${r.pid ? ' · PID ' + r.pid : ''}），请安全登录 claude.ai`);
      });
      return;
    }
    if (act === 'enable-router') {
      withBtnBusy(btn, '切换中…', async () => {
        await enableSmartBrowserRouter({
          onTimeout: () => {
            toast('尚未检测到系统默认浏览器变更；如未看到确认窗，可点「路由详情」→「打开系统设置」手动切换', 'warn');
          },
        });
      });
      return;
    }
    if (act === 'desktop') {
      withBtnBusy(btn, '启动中…', async () => {
        await launchDesktopWithRouterGuard({
          profileName: statusData?.active_profile || 'default',
          body: '{}',
          onSuccess: async (r) => {
            toast(`已启动 ${r.profile} Desktop (PID ${r.pid})`, 'ok');
            loadAccounts(false);
          },
        });
      });
    }
  });
  $('btn-wiz-enable-router')?.addEventListener('click', async () => {
    const btn = $('btn-wiz-enable-router');
    if (btn) btn.disabled = true;
    try {
      await enableSmartBrowserRouter({
        onWaiting: () => {
          if (btn) { btn.textContent = '等待系统确认…'; btn.disabled = true; }
          $('btn-wiz-router-settings')?.classList.remove('hidden');
        },
        onReady: () => {
          renderWizardSuccessRouterCard();
        },
        onTimeout: () => {
          if (btn) { btn.textContent = '一键设为默认路由浏览器'; btn.disabled = false; }
          $('btn-wiz-router-settings')?.classList.remove('hidden');
          toast('尚未检测到默认浏览器变更；可点「打开系统设置」手动选择 PeaceClaude', 'warn');
        },
      });
    } catch (e) {
      if (btn) { btn.textContent = '一键设为默认路由浏览器'; btn.disabled = false; }
      toast('设置默认浏览器失败: ' + e.message, 'err');
    }
  });
  $('btn-wiz-router-settings')?.addEventListener('click', () => withBtnBusy($('btn-wiz-router-settings'), '打开中…', async () => {
    const r = await api('/api/router/default-browser', { method: 'POST', body: JSON.stringify({ action: 'open_settings' }) });
    toast(r.message || '已打开 macOS 系统设置', 'ok');
  }));
  $('drp-modal-close')?.addEventListener('click', closeDesktopRouterPrecheckModal);
  $('desktop-router-precheck-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('desktop-router-precheck-modal')) closeDesktopRouterPrecheckModal();
  });
  document.addEventListener('keydown', (ev) => {
    if (ev.key === 'Escape' && !$('desktop-router-precheck-modal')?.classList.contains('hidden')) {
      closeDesktopRouterPrecheckModal();
    }
  });
  const handleDrpSkipLaunch = async (btnEl) => {
    if ($('drp-dont-ask')?.checked) {
      try { sessionStorage.setItem('peaceclaude_skip_router_precheck', '1'); } catch {}
    }
    const ctx = desktopRouterPrecheckCtx || { body: '{}' };
    closeDesktopRouterPrecheckModal();
    if (btnEl) {
      await withBtnBusy(btnEl, '启动中…', () => performLaunchDesktop(ctx));
    } else {
      await performLaunchDesktop(ctx);
    }
  };
  $('btn-drp-skip')?.addEventListener('click', () => handleDrpSkipLaunch($('btn-drp-skip')));
  $('btn-drp-skip-now')?.addEventListener('click', () => handleDrpSkipLaunch($('btn-drp-skip-now')));
  $('btn-drp-open-settings')?.addEventListener('click', () => withBtnBusy($('btn-drp-open-settings'), '打开中…', async () => {
    const r = await api('/api/router/default-browser', { method: 'POST', body: JSON.stringify({ action: 'open_settings' }) });
    toast(r.message || '已打开 macOS 系统设置', 'ok');
  }));
  $('btn-drp-enable-launch')?.addEventListener('click', async () => {
    const btn = $('btn-drp-enable-launch');
    const ctx = desktopRouterPrecheckCtx || { body: '{}' };
    if (btn) { btn.disabled = true; btn.textContent = '等待系统确认…'; }
    $('drp-waiting')?.classList.remove('hidden');
    try {
      await enableSmartBrowserRouter({
        onWaiting: () => {
          $('drp-waiting')?.classList.remove('hidden');
        },
        onReady: async () => {
          closeDesktopRouterPrecheckModal();
          try {
            await performLaunchDesktop(ctx);
          } catch (e) {
            toast('启动 Desktop 失败: ' + e.message, 'err');
          }
        },
        onTimeout: () => {
          if (btn) { btn.disabled = false; btn.textContent = '一键开启并启动 Desktop（推荐）'; }
          if ($('drp-waiting-title')) $('drp-waiting-title').textContent = '未检测到默认浏览器切换完成';
          if ($('drp-waiting-desc')) $('drp-waiting-desc').textContent = '可点击「没看到弹窗？打开系统设置」手动选择 PeaceClaude，或点击跳过直接启动。';
        },
      });
    } catch (e) {
      if (btn) { btn.disabled = false; btn.textContent = '一键开启并启动 Desktop（推荐）'; }
      $('drp-waiting')?.classList.add('hidden');
      toast('开启智能浏览器路由失败: ' + e.message, 'err');
    }
  });
  $('btn-wiz-next-browser')?.addEventListener('click', () => withBtnBusy($('btn-wiz-next-browser'), '打开中…', async () => {
    const r = await api('/api/launch/browser', { method: 'POST', body: '{}' });
    closeSetupWizard();
    const bName = (r.browser || '').split('/').pop() || 'Browser';
    notifyBrowserLaunch(r, `已打开隔离浏览器（${bName}${r.pid ? ' · PID ' + r.pid : ''}），请登录 claude.ai`);
  }));
  $('btn-wiz-next-desktop')?.addEventListener('click', () => withBtnBusy($('btn-wiz-next-desktop'), '启动中…', async () => {
    await launchDesktopWithRouterGuard({
      profileName: statusData?.active_profile || 'default',
      body: '{}',
      onSuccess: async (r) => {
        closeSetupWizard();
        toast(`已启动隔离 Claude Desktop (${r.profile} · PID ${r.pid})`, 'ok');
        loadAccounts(false);
      },
    });
  }));
  $('btn-wiz-next-done')?.addEventListener('click', () => {
    closeSetupWizard();
    switchTab('guide');
    loadGuideOverview(true);
  });

  // Setup wizard events
  $('btn-open-setup-wizard')?.addEventListener('click', () => openSetupWizard('direct'));
  document.querySelectorAll('[data-open-wizard]').forEach((btn) => {
    btn.addEventListener('click', () => openSetupWizard(btn.dataset.openWizard || 'direct'));
  });
  $('wiz-modal-close')?.addEventListener('click', closeSetupWizard);
  $('btn-wiz-cancel')?.addEventListener('click', closeSetupWizard);
  document.querySelectorAll('[data-wiz-close]').forEach((btn) => btn.addEventListener('click', closeSetupWizard));
  $('setup-wizard-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('setup-wizard-modal')) closeSetupWizard();
  });
  document.addEventListener('keydown', (ev) => {
    if (ev.key === 'Escape' && !$('setup-wizard-modal')?.classList.contains('hidden')) {
      closeSetupWizard();
    }
  });
  $('wizard-tabs')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('[data-wiz-tab]');
    if (btn) switchWizardTab(btn.dataset.wizTab);
  });
  $('btn-wiz-parse')?.addEventListener('click', () => parseWizardURI(false));
  $('wiz-raw-uri')?.addEventListener('change', () => {
    if (($('wiz-raw-uri')?.value || '').trim()) parseWizardURI(true);
  });
  $('btn-wiz-test')?.addEventListener('click', () => withBtnBusy($('btn-wiz-test'), '测试中…', async () => {
    try { await runWizardDirectTest(false, false); } catch (e) { toast('测试失败: ' + e.message, 'err'); }
  }));
  $('btn-wiz-save')?.addEventListener('click', () => withBtnBusy($('btn-wiz-save'), '测试并保存…', async () => {
    try { await runWizardDirectTest(true, false); } catch (e) { toast('保存失败: ' + e.message, 'err'); }
  }));
  $('wiz-test-result')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('#btn-wiz-allow-detected');
    if (!btn) return;
    withBtnBusy(btn, '放行并保存…', async () => {
      try { await runWizardDirectTest(true, true); } catch (e) { toast('保存失败: ' + e.message, 'err'); }
    });
  });
  $('btn-wiz-go-cloud')?.addEventListener('click', () => {
    closeSetupWizard();
    switchTab('cloud');
  });
  $('btn-wiz-scan-local')?.addEventListener('click', () => withBtnBusy($('btn-wiz-scan-local'), '扫描中…', () => scanWizardLocalProxies(true)));
  $('wiz-local-list')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-wiz-use-local]');
    if (!btn) return;
    const addr = btn.dataset.wizUseLocal;
    withBtnBusy(btn, '接入中…', async () => {
      try {
        const resp = await api('/api/onboarding/test-upstream', {
          method: 'POST',
          body: JSON.stringify({
            mode: 'local-proxy',
            address: addr,
            save_if_ok: true,
          }),
        });
        renderWizardResult('wiz-local-result', resp);
        if (resp.saved) {
          await Promise.all([refreshAll(), loadDoctor(), loadGuideOverview(true)]);
          showWizardSuccessPane(resp);
          toast(`已成功接入本机代理 ${addr}`, 'ok');
        }
      } catch (e) {
        toast('接入失败: ' + e.message, 'err');
      }
    });
  });

  // ---- Software Self-Update (Check, Confirm, SHA-256 Verified Apply, Smooth Restart) ----
  let selfUpdateState = null;
  let selfUpdatePollTimer = null;
  let selfUpdateRestarting = false;

  const SU_STAGE_LABELS = {
    checking: '正在检查最新版本…',
    verifying: '正在校验官方 SHA-256 哈希…',
    downloading: '正在下载更新包…',
    installing: '正在解压并自检新版本…',
    refreshing_app: '正在刷新 PeaceClaude.app 版本…',
    restarting: '正在平滑重启安全网关…',
    downloaded: '安装包已就绪，等待手动替换',
    completed: '当前已是最新版本',
    failed: '升级未完成',
  };

  function formatBytesHuman(n) {
    const v = Number(n || 0);
    if (v <= 0) return '0 B';
    if (v < 1024) return `${v} B`;
    if (v < 1024 * 1024) return `${(v / 1024).toFixed(1)} KB`;
    return `${(v / (1024 * 1024)).toFixed(2)} MB`;
  }

  function renderSelfUpdateSummary(sum, fallbackVer) {
    let cachedVer = '';
    try { cachedVer = localStorage.getItem('peaceclaude_last_version') || ''; } catch {}
    const curVer = sum?.current_version || fallbackVer || cachedVer || '';
    const latestVer = sum?.latest_version || '';
    const hasUpdate = !!sum?.update_available;
    const shouldNotify = !!sum?.should_notify;
    const running = !!sum?.running;
    const pct = Number(sum?.percent || 0);

    if ($('sb-update-ver')) $('sb-update-ver').textContent = curVer ? `v${curVer}` : '检测中…';
    const btn = $('sb-update-btn');
    const dot = $('sb-update-dot');
    const lbl = $('sb-update-label');
    const popMeta = $('pop-update-meta');
    if (btn) btn.classList.toggle('has-update', hasUpdate || running);
    if (dot) dot.classList.toggle('hidden', !(hasUpdate && sum?.ignored_version !== latestVer));
    if (running) {
      if (lbl) lbl.textContent = sum?.stage === 'restarting' ? '重启中…' : `更新中 ${pct}%`;
      if (popMeta) popMeta.textContent = '升级中';
    } else if (hasUpdate && latestVer) {
      if (lbl) lbl.textContent = `发现 v${latestVer}`;
      if (popMeta) popMeta.textContent = `v${latestVer}`;
    } else if (latestVer) {
      if (lbl) lbl.textContent = '已是最新';
      if (popMeta) popMeta.textContent = '已是最新';
    } else {
      if (lbl) lbl.textContent = '检查更新';
      if (popMeta) popMeta.textContent = '检测';
    }

    const banner = $('self-update-banner');
    if (banner) {
      const showBanner = shouldNotify && !running && !selfUpdateRestarting && latestVer;
      banner.classList.toggle('hidden', !showBanner);
      if (showBanner && $('self-update-banner-text')) {
        $('self-update-banner-text').textContent = `发现新版本 PeaceClaude v${latestVer}（当前 v${curVer}），确认说明后将经 SHA-256 校验安全升级。`;
      }
    }
  }

  function renderInlineReleaseMd(escapedLine) {
    const tokens = [];
    const stash = (html) => {
      const idx = tokens.push(html) - 1;
      return `\u0000SU${idx}\u0000`;
    };
    let s = escapedLine.replace(/`([^`\n]+)`/g, (_, code) => stash(`<code class="su-md-code">${code}</code>`));
    s = s.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, (_, label, url) => stash(`<a class="su-md-link" href="${url}" target="_blank" rel="noopener noreferrer">${label}</a>`));
    s = s.replace(/(https?:\/\/[^\s<>"')，。；、]+)/g, (url) => stash(`<a class="su-md-link" href="${url}" target="_blank" rel="noopener noreferrer">${url}</a>`));
    s = s.replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>');
    return s.replace(/\u0000SU(\d+)\u0000/g, (_, i) => tokens[Number(i)] || '');
  }

  function renderReleaseHeroTitle(escapedLine) {
    const rendered = renderInlineReleaseMd(escapedLine);
    const tokens = [];
    const protectedText = rendered.replace(/<(a|code)\b[^>]*>[\s\S]*?<\/\1>/g, (m) => {
      const idx = tokens.push(m) - 1;
      return `\u0000HV${idx}\u0000`;
    });
    const withBadge = protectedText.replace(
      /(^|[\s（(—–-])(v\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?)(?=$|[\s）)—–\-:：,，.。])/g,
      '$1<span class="su-md-ver-pill">$2</span>'
    );
    return withBadge.replace(/\u0000HV(\d+)\u0000/g, (_, i) => tokens[Number(i)] || '');
  }

  function renderReleaseItemText(escapedLine) {
    const rendered = renderInlineReleaseMd(escapedLine);
    return rendered.replace(/^<strong>([^<]+)<\/strong>/, '<strong class="su-md-lead">$1</strong>');
  }

  function renderReleaseCodeBlock(lang, lines) {
    let minIndent = Infinity;
    for (const ln of lines) {
      if (!ln.trim()) continue;
      const m = ln.match(/^[ \t]*/);
      const len = m ? m[0].length : 0;
      if (len < minIndent) minIndent = len;
    }
    const strip = Number.isFinite(minIndent) ? minIndent : 0;
    const body = lines.map((ln) => esc(ln.slice(strip))).join('\n');
    const safeLang = String(lang || '').replace(/[^a-zA-Z0-9_+-]/g, '');
    const head = safeLang
      ? `<div class="su-md-codehead"><span class="su-md-lang">${esc(safeLang)}</span></div>`
      : '';
    return `<div class="su-md-codeblock">${head}<pre class="su-md-pre"><code>${body}</code></pre></div>`;
  }

  function renderReleaseNotesMarkdown(rawText) {
    const text = String(rawText || '').replace(/\r\n?/g, '\n').trim();
    if (!text) return '<p class="su-md-p muted">暂无详细更新日志。</p>';
    const lines = text.split('\n');
    const out = [];
    let listTag = '';
    let inSub = false;
    let liOpen = false;
    let lastLiColon = false;
    let inCode = false;
    let codeLang = '';
    let codeLines = [];
    let codeInsideLi = false;
    let quoteLines = [];
    let inDetails = false;
    let hasContent = false;

    const closeSub = () => { if (inSub) { out.push('</ul>'); inSub = false; } };
    const closeLi = () => { closeSub(); if (liOpen) { out.push('</li>'); liOpen = false; lastLiColon = false; } };
    const closeList = () => { closeLi(); if (listTag) { out.push(`</${listTag}>`); listTag = ''; } };
    const flushQuote = () => {
      if (!quoteLines.length) return;
      const html = quoteLines.map((ln) => renderInlineReleaseMd(esc(ln))).join('<br />');
      out.push(`<blockquote class="su-md-quote">${html}</blockquote>`);
      quoteLines = [];
      hasContent = true;
    };
    const flushCode = () => {
      if (!inCode) return;
      out.push(renderReleaseCodeBlock(codeLang, codeLines));
      inCode = false;
      codeLang = '';
      codeLines = [];
      codeInsideLi = false;
      hasContent = true;
    };
    const closeDetails = () => {
      if (!inDetails) return;
      flushQuote();
      closeList();
      out.push('</div></details>');
      inDetails = false;
    };

    for (const rawLine of lines) {
      const line = rawLine.trimEnd();
      const fence = line.match(/^([ \t]*)```([a-zA-Z0-9_+-]*)[ \t]*$/);
      if (fence) {
        if (inCode) {
          flushCode();
        } else {
          flushQuote();
          const indentLen = fence[1].length;
          codeInsideLi = liOpen && (indentLen >= 2 || lastLiColon);
          if (!codeInsideLi) {
            closeList();
          } else {
            closeSub();
          }
          inCode = true;
          codeLang = fence[2] || '';
          codeLines = [];
        }
        continue;
      }
      if (inCode) {
        codeLines.push(rawLine);
        continue;
      }
      if (!line.trim()) {
        flushQuote();
        continue;
      }
      const qm = line.match(/^\s*>\s?(.*)$/);
      if (qm) {
        closeList();
        quoteLines.push(qm[1].trim());
        continue;
      }
      flushQuote();

      if (/^---+$/.test(line.trim())) {
        closeList();
        out.push('<hr class="su-md-hr" />');
        hasContent = true;
        continue;
      }
      const h = line.match(/^(#{2,4})\s+(.*)$/);
      if (h) {
        closeList();
        const lvl = h[1].length;
        const headingText = h[2].trim();
        if (lvl === 2) {
          closeDetails();
          out.push(`<div class="su-md-hero"><span class="su-md-hero-dot" aria-hidden="true"></span><h3 class="su-md-h2">${renderReleaseHeroTitle(esc(headingText))}</h3></div>`);
        } else if (lvl === 3) {
          if (hasContent && /\bEnglish\b/i.test(headingText)) {
            closeDetails();
            out.push(`<details class="su-md-details"><summary class="su-md-summary">${renderInlineReleaseMd(esc(headingText))}</summary><div class="su-md-details-body">`);
            inDetails = true;
          } else {
            out.push(`<h4 class="su-md-h3">${renderInlineReleaseMd(esc(headingText))}</h4>`);
          }
        } else {
          out.push(`<h5 class="su-md-h4">${renderInlineReleaseMd(esc(headingText))}</h5>`);
        }
        hasContent = true;
        continue;
      }
      const subItem = line.match(/^(?:\s{2,}|\t+)[-*]\s+(.*)$/);
      if (subItem && listTag) {
        if (!inSub) { out.push('<ul class="su-md-sublist">'); inSub = true; }
        out.push(`<li>${renderReleaseItemText(esc(subItem[1].trim()))}</li>`);
        lastLiColon = false;
        hasContent = true;
        continue;
      }
      const ulItem = line.match(/^[-*]\s+(.*)$/);
      if (ulItem) {
        if (listTag !== 'ul') {
          closeList();
          out.push('<ul class="su-md-list">');
          listTag = 'ul';
        } else {
          closeLi();
        }
        const content = ulItem[1].trim();
        out.push(`<li>${renderReleaseItemText(esc(content))}`);
        liOpen = true;
        lastLiColon = /[:：]\s*$/.test(content);
        hasContent = true;
        continue;
      }
      const olItem = line.match(/^\d+\.\s+(.*)$/);
      if (olItem) {
        if (listTag !== 'ol') {
          closeList();
          out.push('<ol class="su-md-olist">');
          listTag = 'ol';
        } else {
          closeLi();
        }
        const content = olItem[1].trim();
        out.push(`<li>${renderReleaseItemText(esc(content))}`);
        liOpen = true;
        lastLiColon = /[:：]\s*$/.test(content);
        hasContent = true;
        continue;
      }
      closeList();
      out.push(`<p class="su-md-p">${renderInlineReleaseMd(esc(line.trim()))}</p>`);
      hasContent = true;
    }
    flushCode();
    flushQuote();
    closeList();
    closeDetails();
    return out.join('');
  }

  function compactHomePath(p) {
    const s = String(p || '').trim();
    if (!s) return '—';
    return s.replace(/^\/Users\/[^/]+/, '~').replace(/^\/home\/[^/]+/, '~');
  }

  function renderSelfUpdateModal(st) {
    if (!st) return;
    selfUpdateState = st;
    const curVer = st.current_version || statusData?.version || '0.5.1';
    const latestVer = st.latest_version || curVer;
    const hasUpdate = !!st.update_available;
    const prog = st.progress || {};
    const res = st.last_result || null;
    const isManual = st.install_mode === 'manual_download' || st.install_mode === 'manual_install';
    const isUnsupported = st.install_mode === 'unsupported';
    const isIgnored = hasUpdate && st.ignored_version && st.ignored_version === st.latest_version;
    const isInstalledView = !hasUpdate && !st.last_error;

    const verCard = $('su-version-card');
    if (verCard) verCard.classList.toggle('is-installed', isInstalledView && !prog.running && !selfUpdateRestarting);
    if ($('su-installed-view')) $('su-installed-view').classList.toggle('hidden', !isInstalledView);
    if ($('su-upgrade-view')) $('su-upgrade-view').classList.toggle('hidden', isInstalledView);
    if ($('su-trust-row')) $('su-trust-row').classList.toggle('hidden', isInstalledView);

    if ($('su-installed-ver')) $('su-installed-ver').textContent = `v${curVer}`;
    if ($('su-installed-commit')) {
      const commit = st.current_commit || '';
      $('su-installed-commit').textContent = commit ? commit.slice(0, 7) : '';
      $('su-installed-commit').classList.toggle('hidden', !commit);
    }
    if ($('su-installed-bin')) {
      const rawBin = st.target_binary || '';
      $('su-installed-bin').textContent = compactHomePath(rawBin);
      $('su-installed-bin').title = rawBin;
    }
    if ($('su-installed-pid')) {
      const pid = statusData?.pid;
      $('su-installed-pid').textContent = pid ? `PID ${pid} 运行中` : '运行中';
    }

    if ($('su-cur-ver')) $('su-cur-ver').textContent = `v${curVer}`;
    if ($('su-latest-ver')) $('su-latest-ver').textContent = st.latest_version ? `v${latestVer}` : '暂未获取';
    if ($('su-published-at')) {
      if (st.published_at) {
        $('su-published-at').textContent = `发布于 ${String(st.published_at).replace('T', ' ').replace('Z', ' UTC')}`;
      } else if (st.checked_at && !String(st.checked_at).startsWith('0001-')) {
        $('su-published-at').textContent = `最近检查 ${new Date(st.checked_at).toLocaleString('zh-CN')}`;
      } else {
        $('su-published-at').textContent = '尚未检查';
      }
    }

    const relLink = $('su-release-link');
    if (relLink) {
      const safeURL = (st.release_url && /^https:\/\//.test(st.release_url)) ? st.release_url : '';
      relLink.classList.toggle('hidden', !safeURL);
      if (safeURL) relLink.href = safeURL;
    }

    if ($('su-mode-chip')) {
      $('su-mode-chip').textContent = st.can_auto_install ? '一键自动替换与重启' : (isManual ? '下载校验后手动替换' : '暂不支持当前架构');
    }

    const tag = $('su-status-tag');
    const sub = $('su-subtitle');
    if (prog.running || selfUpdateRestarting) {
      if (tag) { tag.className = 'status-tag info'; tag.textContent = '正在安装'; }
      if (sub) sub.textContent = '请勿关闭电脑，完成后将自动刷新控制台页面。';
    } else if (st.last_error && !hasUpdate) {
      if (tag) { tag.className = 'status-tag warn'; tag.textContent = '检查异常'; }
      if (sub) sub.textContent = st.last_error;
    } else if (hasUpdate) {
      if (tag) { tag.className = 'status-tag info'; tag.textContent = `发现新版 v${latestVer}`; }
      if (sub) sub.textContent = st.can_auto_install
        ? '点击下方确认后，将下载官方安装包、核对 SHA-256 并平滑重启。'
        : '点击下方按钮将自动下载并校验安装包，完成后按指引替换。';
    } else {
      if (tag) { tag.className = 'status-tag pass'; tag.textContent = '✓ 已安装最新版'; }
      if (sub) sub.textContent = `本机已安装并运行 PeaceClaude v${curVer}，当前已是最新官方版本。`;
    }

    if ($('su-notes-label')) {
      $('su-notes-label').textContent = hasUpdate
        ? `v${latestVer} 新版本更新说明`
        : (st.latest_version ? `v${latestVer} 当前已安装版本内容` : '版本更新说明');
    }
    // Render a strictly escaped Markdown subset (no raw HTML injection from remote release body).
    if ($('su-notes-box')) {
      const notesRaw = (st.release_notes && st.release_notes.trim())
        ? st.release_notes.trim()
        : (st.last_error ? `提示：${st.last_error}` : '暂无详细更新日志。');
      $('su-notes-box').innerHTML = renderReleaseNotesMarkdown(notesRaw);
    }

    const progPanel = $('su-progress-panel');
    if (progPanel) {
      const showProg = !!(prog.running || selfUpdateRestarting);
      progPanel.classList.toggle('hidden', !showProg);
      if (showProg) {
        const pct = Math.max(0, Math.min(100, Number(prog.percent || 0)));
        if ($('su-progress-stage')) $('su-progress-stage').textContent = SU_STAGE_LABELS[prog.stage] || '正在安装…';
        if ($('su-progress-pct')) $('su-progress-pct').textContent = `${pct}%`;
        if ($('su-progress-fill')) $('su-progress-fill').style.width = `${pct}%`;
        const byteInfo = prog.total_bytes > 0
          ? `${formatBytesHuman(prog.downloaded_bytes)} / ${formatBytesHuman(prog.total_bytes)}`
          : (prog.message || '');
        if ($('su-progress-msg')) $('su-progress-msg').textContent = byteInfo || prog.message || '';
      }
    }

    const resPanel = $('su-result-panel');
    if (resPanel) {
      const showRes = !prog.running && !selfUpdateRestarting && !!res && (res.downloaded_path || !res.ok || (res.ok && res.upgraded) || (st.manual_hint && hasUpdate));
      resPanel.classList.toggle('hidden', !showRes);
      if (showRes) {
        if ($('su-result-text')) {
          $('su-result-text').textContent = res ? (res.message || res.error || '') : '';
        }
        const pathRow = $('su-result-path-row');
        if (pathRow) {
          pathRow.classList.toggle('hidden', !(res && res.downloaded_path));
          if (res && res.downloaded_path && $('su-result-path')) {
            $('su-result-path').textContent = res.downloaded_path;
            $('su-result-path').title = res.downloaded_path;
          }
        }
        if ($('su-manual-hint')) $('su-manual-hint').textContent = hasUpdate ? (st.manual_hint || '') : '';
      }
    }

    const applyBtn = $('btn-su-apply');
    if (applyBtn) {
      applyBtn.classList.toggle('hidden', !hasUpdate || isUnsupported || prog.running || selfUpdateRestarting);
      applyBtn.textContent = st.can_auto_install ? `安装 v${latestVer}` : `下载并安装 v${latestVer}`;
    }
    const installedBtn = $('btn-su-installed');
    if (installedBtn) {
      const showInstalled = !hasUpdate && !st.last_error && !prog.running && !selfUpdateRestarting;
      installedBtn.classList.toggle('hidden', !showInstalled);
      installedBtn.disabled = true;
      installedBtn.textContent = '✓ 已安装';
    }
    if ($('btn-su-recheck')) $('btn-su-recheck').disabled = !!(prog.running || selfUpdateRestarting);
    if ($('btn-su-snooze')) $('btn-su-snooze').classList.toggle('hidden', !hasUpdate || st.snoozed || prog.running || selfUpdateRestarting);
    if ($('btn-su-ignore')) $('btn-su-ignore').classList.toggle('hidden', !hasUpdate || isIgnored || prog.running || selfUpdateRestarting);
    if ($('btn-su-clear-dismiss')) $('btn-su-clear-dismiss').classList.toggle('hidden', !(isIgnored || st.snoozed) || prog.running || selfUpdateRestarting);

    renderSelfUpdateSummary({
      current_version: curVer,
      latest_version: st.latest_version,
      update_available: hasUpdate,
      should_notify: !!st.should_notify,
      ignored_version: st.ignored_version,
      snoozed: !!st.snoozed,
      running: !!prog.running,
      stage: prog.stage,
      percent: prog.percent,
    }, curVer);
  }

  async function loadSelfUpdate(refresh = false) {
    try {
      const resp = await api(refresh ? '/api/self-update?refresh=1' : '/api/self-update');
      if (resp?.status) renderSelfUpdateModal(resp.status);
      if (refresh && resp && resp.ok === false && resp.error) {
        toast(resp.error, 'warn');
      }
      return resp?.status || null;
    } catch (e) {
      toast('读取更新状态失败: ' + e.message, 'err');
      return null;
    }
  }

  function openSelfUpdateModal(triggerRefresh = false) {
    closeCommandSheet();
    const modal = $('self-update-modal');
    if (modal) modal.classList.remove('hidden');
    loadSelfUpdate(triggerRefresh);
  }

  function closeSelfUpdateModal() {
    const modal = $('self-update-modal');
    if (modal) modal.classList.add('hidden');
  }

  async function dismissSelfUpdate(action) {
    try {
      const targetVer = selfUpdateState?.latest_version || statusData?.self_update?.latest_version || '';
      const resp = await api('/api/self-update/dismiss', {
        method: 'POST',
        body: JSON.stringify({ action, version: targetVer }),
      });
      if (resp?.status) renderSelfUpdateModal(resp.status);
      if (action === 'snooze') toast('已暂停提醒 24 小时，随时可在左下角检查更新', 'ok');
      else if (action === 'ignore') toast(`已忽略 v${targetVer} 更新提醒`, 'ok');
      else toast('已恢复新版本提醒', 'ok');
    } catch (e) {
      toast('操作失败: ' + e.message, 'err');
    }
  }

  function stopSelfUpdatePoll() {
    if (selfUpdatePollTimer) {
      clearInterval(selfUpdatePollTimer);
      selfUpdatePollTimer = null;
    }
  }

  async function waitForUpgradedDaemon(oldPid, targetVer) {
    if (selfUpdateRestarting) return;
    selfUpdateRestarting = true;
    stopSelfUpdatePoll();
    if ($('su-progress-panel')) $('su-progress-panel').classList.remove('hidden');
    if ($('su-progress-stage')) $('su-progress-stage').textContent = '正在平滑重启并等待新版本上线…';
    if ($('su-progress-pct')) $('su-progress-pct').textContent = '100%';
    if ($('su-progress-fill')) $('su-progress-fill').style.width = '100%';
    if ($('su-progress-msg')) $('su-progress-msg').textContent = `正在切换至 v${targetVer}…`;

    const deadline = Date.now() + 28000;
    let upgradedReady = false;
    while (Date.now() < deadline) {
      await sleepMs(450);
      const h = await fetchHealthDirect(1500);
      if (h && h.ok && h.pid && (oldPid === 0 || Number(h.pid) !== oldPid)) {
        try {
          const st = await api('/api/status');
          if (!targetVer || st?.version === targetVer || Number(st?.pid) !== oldPid) {
            upgradedReady = true;
            break;
          }
        } catch {}
      }
    }
    selfUpdateRestarting = false;
    if (upgradedReady) {
      toast(`PeaceClaude v${targetVer} 已安装并上线，正在刷新界面…`, 'ok');
      setTimeout(() => window.location.reload(), 650);
      return;
    }
    toast('安装已触发，但等待网关重启响应超时，请刷新页面或检查 peaceclaude service status', 'warn');
    loadSelfUpdate(false);
  }

  async function startSelfUpdateApply() {
    const applyBtn = $('btn-su-apply');
    if (applyBtn) applyBtn.disabled = true;
    const oldPid = Number(statusData?.pid || 0);
    const targetVer = selfUpdateState?.latest_version || '';
    try {
      const resp = await api('/api/self-update/apply', {
        method: 'POST',
        body: '{}',
      });
      if (resp?.status) renderSelfUpdateModal(resp.status);
      stopSelfUpdatePoll();
      selfUpdatePollTimer = setInterval(async () => {
        try {
          const r = await api('/api/self-update');
          const st = r?.status;
          if (!st) return;
          renderSelfUpdateModal(st);
          const stage = st.progress?.stage || '';
          if (stage === 'restarting') {
            waitForUpgradedDaemon(oldPid, targetVer || st.latest_version);
            return;
          }
          if (!st.progress?.running) {
            stopSelfUpdatePoll();
            if (applyBtn) applyBtn.disabled = false;
            if (st.last_result?.action === 'manual_download' || st.last_result?.action === 'manual_install') {
              toast('安装包已下载并通过 SHA-256 校验，请打开目录按指引完成替换', 'ok');
            } else if (st.last_result?.ok === false) {
              toast(st.last_result?.error || '安装失败', 'err');
            }
          }
        } catch {
          // Connection dropped mid-restart: hand off to reconnect loop.
          if (targetVer) waitForUpgradedDaemon(oldPid, targetVer);
        }
      }, 450);
    } catch (e) {
      if (applyBtn) applyBtn.disabled = false;
      toast('启动安装失败: ' + e.message, 'err');
    }
  }

  $('version-badge')?.addEventListener('click', () => openSelfUpdateModal(false));
  $('sb-update-btn')?.addEventListener('click', () => openSelfUpdateModal(!statusData?.self_update?.checked_at || String(statusData.self_update.checked_at).startsWith('0001-')));
  $('pop-check-self-update')?.addEventListener('click', () => openSelfUpdateModal(true));
  $('btn-self-update-open')?.addEventListener('click', () => openSelfUpdateModal(false));
  $('btn-self-update-snooze')?.addEventListener('click', () => dismissSelfUpdate('snooze'));
  $('btn-self-update-ignore')?.addEventListener('click', () => dismissSelfUpdate('ignore'));
  $('su-modal-close')?.addEventListener('click', closeSelfUpdateModal);
  $('btn-su-done')?.addEventListener('click', closeSelfUpdateModal);
  $('self-update-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('self-update-modal')) closeSelfUpdateModal();
  });
  $('btn-su-recheck')?.addEventListener('click', () => {
    const btn = $('btn-su-recheck');
    withBtnBusy(btn, '检查中…', async () => {
      await loadSelfUpdate(true);
    });
  });
  $('btn-su-snooze')?.addEventListener('click', () => dismissSelfUpdate('snooze'));
  $('btn-su-ignore')?.addEventListener('click', () => dismissSelfUpdate('ignore'));
  $('btn-su-clear-dismiss')?.addEventListener('click', () => dismissSelfUpdate('clear'));
  $('btn-su-apply')?.addEventListener('click', () => startSelfUpdateApply());
  $('btn-su-open-dir')?.addEventListener('click', async () => {
    try {
      await api('/api/self-update/open-updates-dir', { method: 'POST', body: '{}' });
      toast('已打开更新包目录', 'ok');
    } catch (e) {
      toast('打开目录失败: ' + e.message, 'err');
    }
  });

  // ===== 一站式 AI 产品下载与配置中心 =====
  let oneStopCatalog = [];
  let oneStopSelected = new Set(['claude']);
  let oneStopPollTimer = null;
  let oneStopFocusHandler = null;
  let oneStopLastJobStatus = 'idle';
  let oneStopLastJob = null;

  const OS_LAUNCH_META = {
    claude: {
      label: 'Claude',
      desktopLabel: '启动隔离 Claude Desktop',
      webURL: 'https://claude.ai/login',
      webLabel: '隔离浏览器打开 claude.ai',
      hint: '桌面端与隔离浏览器均走当前隔离档案与静态出口',
    },
    codex: {
      label: 'GPT · Codex',
      desktopLabel: '打开 ChatGPT 桌面端',
      webURL: 'https://chatgpt.com/',
      webLabel: '隔离浏览器打开 chatgpt.com',
      hint: '受 openai 域包护航；终端运行 codex 自动走隔离目录与静态出口',
    },
    antigravity: {
      label: 'Antigravity',
      desktopLabel: '打开 Antigravity',
      webURL: '',
      webLabel: '',
      hint: '桌面端由 antigravity 安全域包护航（Google 登录页保持本机直连）',
    },
    cursor: {
      label: 'Cursor',
      desktopLabel: '打开 Cursor',
      webURL: 'https://www.cursor.com/',
      webLabel: '隔离浏览器打开 cursor.com',
      hint: '桌面端受 cursor 安全域包护航，登录与 API 请求自动走静态出口',
    },
  };

  function updateOneStopEntryButtons(products) {
    const items = (products || []).filter((p) => p && p.desktop_install);
    const total = items.length;
    if (!total) return;
    const readyCount = items.filter((p) => p.onestop_ready).length;
    const pendingCount = total - readyCount;
    const allReady = pendingCount === 0;
    const prodBtn = $('btn-open-onestop-products');
    if (prodBtn) {
      prodBtn.classList.toggle('btn-installed-state', allReady);
      prodBtn.classList.toggle('btn-primary', !allReady);
      prodBtn.textContent = allReady
        ? `✓ AI 产品已全部就绪 (${readyCount}/${total})`
        : `⚡ 一站式安装与配置（${pendingCount} 项待配）`;
      prodBtn.title = allReady
        ? '全部 AI 产品已安装并配置完成，无需重复运行；点击可查看状态或快捷启动'
        : `还有 ${pendingCount} 个 AI 产品待安装或补齐配置`;
    }
    const guideBtn = $('btn-open-onestop-guide');
    if (guideBtn) {
      guideBtn.classList.toggle('btn-installed-state', allReady);
      guideBtn.classList.toggle('btn-primary', !allReady);
      guideBtn.textContent = allReady
        ? `✓ AI 产品已全部就绪 (${readyCount}/${total})`
        : `⚡ 一站式配置 AI 产品（${pendingCount} 项待配）`;
      guideBtn.title = allReady
        ? '全部 AI 产品已安装并配置完成，无需重复运行；点击可查看状态或快捷启动'
        : `还有 ${pendingCount} 个 AI 产品待安装或补齐配置`;
    }
  }

  function findOneStopCatalogItem(productId) {
    return oneStopCatalog.find((x) => x.id === productId) || null;
  }

  function inferDesktopInstalledForJob(productId, job) {
    const cat = findOneStopCatalogItem(productId);
    if (cat) return !!cat.desktop_installed;
    if (job && Array.isArray(job.steps)) {
      const deskStep = job.steps.find((s) => s.product === productId && s.kind === 'desktop');
      if (deskStep && (deskStep.status === 'done' || (deskStep.status === 'skipped' && /已检测|已跳过下载/.test(deskStep.detail || '')))) {
        return true;
      }
    }
    return productId === 'claude';
  }

  function buildOneStopLaunchButtonsHTML(productId, job, compact = false) {
    const meta = OS_LAUNCH_META[productId];
    if (!meta) return '';
    const deskInstalled = inferDesktopInstalledForJob(productId, job);
    const btns = [];
    if (deskInstalled && meta.desktopLabel) {
      const cls = productId === 'claude' ? 'btn btn-primary btn-sm' : 'btn btn-secondary btn-sm';
      btns.push(`<button type="button" class="${cls}" data-os-launch-kind="desktop" data-os-launch-product="${esc(productId)}">${esc(meta.desktopLabel)}</button>`);
    }
    if (meta.webURL && meta.webLabel) {
      const cls = (compact || deskInstalled) ? 'btn btn-secondary btn-sm' : 'btn btn-primary btn-sm';
      btns.push(`<button type="button" class="${cls}" data-os-launch-kind="browser" data-os-launch-product="${esc(productId)}">${esc(meta.webLabel)}</button>`);
    }
    return btns.join('');
  }

  async function launchOneStopProduct(productId, kind, triggerBtn) {
    const meta = OS_LAUNCH_META[productId];
    if (!meta) { toast('未知的 AI 产品', 'err'); return; }
    const busyText = kind === 'desktop' ? '启动中…' : '打开中…';
    const run = async () => {
      if (kind === 'desktop') {
        if (productId === 'claude') {
          await launchDesktopWithRouterGuard({
            profileName: statusData?.active_profile || 'default',
            body: '{}',
            onSuccess: async (r) => {
              closeOneStopModal();
              toast(`已启动隔离 Claude Desktop (${r.profile} · PID ${r.pid})`, 'ok');
              loadAccounts(false);
            },
          });
          return;
        }
        const r = await api('/api/onestop/launch', {
          method: 'POST',
          body: JSON.stringify({ product: productId }),
        });
        closeOneStopModal();
        toast(r?.message || `已启动 ${meta.label}`, 'ok');
        return;
      }
      if (!meta.webURL) return;
      const r = await api('/api/launch/browser', {
        method: 'POST',
        body: JSON.stringify({ url: meta.webURL }),
      });
      closeOneStopModal();
      const bName = (r.browser || '').split('/').pop() || 'Browser';
      let hostLabel = meta.webURL;
      try { hostLabel = new URL(meta.webURL).host; } catch {}
      notifyBrowserLaunch(r, `已打开隔离浏览器（${bName}${r.pid ? ' · PID ' + r.pid : ''}），正在访问 ${hostLabel}`);
    };
    if (triggerBtn) await withBtnBusy(triggerBtn, busyText, run);
    else await run();
  }

  function renderOneStopNextActions(job) {
    const box = $('os-next-actions');
    if (!box) return;
    const status = job?.status || 'idle';
    const products = Array.isArray(job?.products) ? job.products : [];
    if (!job || status === 'running' || status === 'canceled' || !products.length) {
      box.classList.add('hidden');
      box.innerHTML = '';
      return;
    }
    const rows = products.map((pid) => {
      const meta = OS_LAUNCH_META[pid] || { label: pid, hint: '' };
      const btns = buildOneStopLaunchButtonsHTML(pid, job, false);
      if (!btns) return '';
      return `
        <div class="os-next-row">
          <div class="os-next-info">
            <strong>${esc(meta.label)}</strong>
            <small>${esc(meta.hint || '')}</small>
          </div>
          <div class="os-next-btns">${btns}</div>
        </div>`;
    }).filter(Boolean).join('');
    if (!rows) {
      box.classList.add('hidden');
      box.innerHTML = '';
      return;
    }
    box.classList.remove('hidden');
    box.innerHTML = `
      <div class="os-next-head">
        <strong>下一步：选择要启动的产品</strong>
        <small>每个按钮对应具体产品；「隔离浏览器」指带静态出口的独立 Chrome（用于网页登录）。</small>
      </div>
      ${rows}`;
  }

  const OS_STEP_ICON = {
    pending: '○',
    running: '◌',
    done: '✓',
    skipped: '—',
    needs_action: '!',
    failed: '✕',
  };
  const OS_JOB_TAG = {
    idle: ['status-tag info', '一站式部署中心'],
    running: ['status-tag info', '正在安装与配置…'],
    done: ['status-tag pass', '✓ 已全部就绪'],
    partial: ['status-tag warn', '部分完成 / 待确认'],
    failed: ['status-tag fail', '执行失败'],
    canceled: ['status-tag warn', '已取消'],
  };

  function stopOneStopPoll() {
    if (oneStopPollTimer) {
      clearInterval(oneStopPollTimer);
      oneStopPollTimer = null;
    }
    if (oneStopFocusHandler) {
      window.removeEventListener('focus', oneStopFocusHandler);
      oneStopFocusHandler = null;
    }
  }

  function renderOneStopCatalog() {
    const grid = $('os-products-grid');
    if (!grid) return;
    if (!oneStopCatalog.length) {
      grid.innerHTML = '<p class="muted">正在检测本机 AI 产品安装与配置状态…</p>';
      return;
    }
    grid.innerHTML = oneStopCatalog.map((item) => {
      const checked = oneStopSelected.has(item.id);
      const deskBadge = item.desktop_installed
        ? `<span class="status-tag pass">桌面端 ${esc(item.desktop_version || '已装')}</span>`
        : (item.desktop_supported
            ? `<span class="status-tag info">桌面端待安装</span>`
            : `<span class="status-tag muted-tag">桌面端不支持当前架构</span>`);
      const cliBadge = item.has_cli
        ? (item.cli_installed
            ? `<span class="status-tag pass">CLI ${esc(item.cli_version || '已装')}</span>`
            : `<span class="status-tag info">CLI 待安装</span>`)
        : '';
      const packBadge = item.pack_enabled
        ? `<span class="status-tag pass">域包已开启</span>`
        : `<span class="status-tag muted-tag">域包未开启</span>`;
      const warn = (!item.desktop_supported && item.desktop_unsupported_reason)
        ? `<div class="os-prod-warn">${esc(item.desktop_unsupported_reason)}</div>`
        : '';
      return `
        <label class="os-prod-card${checked ? ' selected' : ''}${item.ready ? ' is-ready' : ''}" data-os-prod="${esc(item.id)}">
          <div class="os-prod-head">
            <div>
              <strong>${esc(item.name)}</strong>
              <small>${esc(item.subtitle || '')}</small>
            </div>
            <input type="checkbox" class="os-prod-check" data-os-check="${esc(item.id)}"${checked ? ' checked' : ''} />
          </div>
          <div class="os-prod-badges">
            ${deskBadge}${cliBadge}${packBadge}
            ${item.ready ? '<span class="status-tag pass">✓ 已完成 · 无需重复配置</span>' : ''}
          </div>
          ${warn}
        </label>`;
    }).join('');

    const allReady = oneStopCatalog.length > 0 && oneStopCatalog.every((x) => x.ready);
    const selectedItems = oneStopCatalog.filter((x) => oneStopSelected.has(x.id));
    const n = selectedItems.length;
    const needItems = selectedItems.filter((x) => !x.ready);
    const selectedAllReady = n > 0 && needItems.length === 0;

    const banner = $('os-ready-banner');
    if (banner) {
      if (allReady && n === 0) {
        banner.classList.remove('hidden');
        banner.innerHTML = `
          <div class="os-ready-copy">
            <strong>✓ 全部 ${oneStopCatalog.length} 个 AI 产品均已安装并配置完成，无需重复运行</strong>
            <small>直接关闭窗口即可使用；如需快速打开或复检，可勾选下方某个产品。</small>
          </div>`;
      } else if (selectedAllReady) {
        const names = selectedItems.map((x) => x.name).join('、');
        const quickBtns = n === 1 ? buildOneStopLaunchButtonsHTML(selectedItems[0].id, null, true) : '';
        banner.classList.remove('hidden');
        banner.innerHTML = `
          <div class="os-ready-copy">
            <strong>✓ 所选的 ${esc(names)} 已全部安装并配置完成，无需重复点击</strong>
            <small>下方直接启动使用即可；只有怀疑配置被外部改坏时才需要「重新检查配置」。</small>
          </div>
          ${quickBtns ? `<div class="os-ready-actions">${quickBtns}</div>` : ''}`;
      } else {
        banner.classList.add('hidden');
        banner.innerHTML = '';
      }
    }

    const hintEl = $('os-select-hint');
    if (hintEl) {
      if (allReady && n === 0) {
        hintEl.textContent = '已全部就绪，无需重复运行；关闭窗口即可正常使用。';
      } else if (selectedAllReady) {
        hintEl.textContent = '所选产品均已就绪，通常无需再次点击；如确需复检请点右侧次要按钮。';
      } else if (needItems.length > 0 && needItems.length < n) {
        hintEl.textContent = `含 ${needItems.length} 项待安装/补配置，其余 ${n - needItems.length} 项已就绪将自动跳过。`;
      } else {
        hintEl.textContent = '账号登录本身需在最后一步由你在官方隔离窗口内手动完成（绝不代输密码）。';
      }
    }

    const startBtn = $('btn-os-start');
    const cancelBtn = $('btn-os-cancel-select');
    if (startBtn) {
      startBtn.classList.remove('btn-primary', 'btn-secondary', 'btn-installed-state');
      if (n === 0) {
        startBtn.disabled = true;
        if (allReady) {
          startBtn.classList.add('btn-installed-state');
          startBtn.textContent = '✓ 已全部就绪，无需运行';
        } else {
          startBtn.classList.add('btn-secondary');
          startBtn.textContent = '请至少选择 1 个产品';
        }
      } else if (selectedAllReady) {
        startBtn.disabled = false;
        startBtn.classList.add('btn-secondary');
        startBtn.textContent = `重新检查配置（${n} 项已就绪，通常无需点击）`;
      } else {
        startBtn.disabled = false;
        startBtn.classList.add('btn-primary');
        startBtn.textContent = needItems.length < n
          ? `开始一站式安装与配置（${needItems.length} 项待配置）`
          : `开始一站式安装与配置（${n} 项）`;
      }
    }
    if (cancelBtn) {
      cancelBtn.classList.toggle('btn-primary', selectedAllReady || (allReady && n === 0));
      cancelBtn.classList.toggle('btn-secondary', !(selectedAllReady || (allReady && n === 0)));
      cancelBtn.textContent = (selectedAllReady || (allReady && n === 0)) ? '知道了，关闭' : '取消';
    }
  }

  function showOneStopStage(stage) {
    $('os-stage-select')?.classList.toggle('hidden', stage !== 'select');
    $('os-stage-progress')?.classList.toggle('hidden', stage !== 'progress');
  }

  function renderOneStopJob(job) {
    if (!job) return;
    oneStopLastJob = job;
    const status = job.status || 'idle';
    const [tagCls, tagText] = OS_JOB_TAG[status] || OS_JOB_TAG.idle;
    if ($('os-status-tag')) {
      $('os-status-tag').className = tagCls;
      $('os-status-tag').textContent = tagText;
    }
    const pct = Math.max(0, Math.min(100, Number(job.percent || 0)));
    if ($('os-progress-pct')) $('os-progress-pct').textContent = `${pct}%`;
    if ($('os-progress-bar')) $('os-progress-bar').style.width = `${pct}%`;
    if ($('os-current-text')) {
      const doneHeadline = status === 'done'
        ? '✓ 已全部就绪，无需重复配置'
        : (status === 'partial'
            ? '主要步骤已完成，部分项待确认或重试'
            : (status === 'canceled' ? '任务已取消，已完成步骤已保留' : '部分步骤执行失败，可查看日志后重试'));
      $('os-current-text').textContent = status === 'running'
        ? (job.current_step || '正在执行…')
        : doneHeadline;
    }
    if ($('os-summary-text')) {
      if (status === 'done') {
        const base = job.summary ? `${job.summary}。` : '';
        $('os-summary-text').textContent = `${base}「已跳过」代表本机此前已安装或已配置好，后续直接启动使用即可。`;
      } else {
        $('os-summary-text').textContent = job.summary || (status === 'running' ? '请保持应用开启，完成后将自动刷新工作台状态。' : '');
      }
    }

    const listEl = $('os-steps-list');
    if (listEl) {
      const steps = job.steps || [];
      listEl.innerHTML = steps.map((st) => {
        const icon = OS_STEP_ICON[st.status] || '○';
        const dur = st.duration_ms ? `${(st.duration_ms / 1000).toFixed(1)}s` : '';
        const isAlreadyReadySkip = st.status === 'skipped' && /已检测|已跳过下载|已是系统默认/.test(st.detail || '');
        const rightMeta = st.status === 'running'
          ? `<span class="mono">${Math.max(0, Math.min(100, Number(st.percent || 0)))}%</span>`
          : `${isAlreadyReadySkip ? '<span class="os-skip-tag">已就绪跳过</span>' : ''}${dur ? `<span class="mono">${esc(dur)}</span>` : ''}`;
        let actionHTML = '';
        if (st.status === 'needs_action' && st.kind === 'browser_router') {
          actionHTML = `<button type="button" class="btn btn-secondary btn-sm" data-os-step-act="open-router-settings">打开系统设置</button>`;
        } else if (st.action_url && /^https:\/\//.test(st.action_url)) {
          actionHTML = `<a class="link-btn" href="${esc(st.action_url)}" target="_blank" rel="noopener noreferrer">${esc(st.action_label || '打开官方下载页')} ↗</a>`;
        }
        return `
          <div class="os-step-row ${esc(st.status)}">
            <div class="os-step-left">
              <span class="os-step-icon">${icon}</span>
              <div class="os-step-copy">
                <strong>${esc(st.title)}</strong>
                ${st.detail ? `<small>${esc(st.detail)}</small>` : ''}
                ${st.error ? `<small class="os-step-err">${esc(st.error)}</small>` : ''}
              </div>
            </div>
            <div class="os-step-right">
              ${rightMeta}
              ${actionHTML}
            </div>
          </div>`;
      }).join('');
    }

    const logsEl = $('os-logs-box');
    if (logsEl) {
      const logs = job.logs || [];
      logsEl.textContent = logs.map((l) => `[${String(l.timestamp || '').slice(11, 19)}] [${String(l.level || 'info').toUpperCase()}] ${l.message || ''}`).join('\n');
    }

    renderOneStopNextActions(job);

    const running = status === 'running';
    const hasRetry = (job.steps || []).some((s) => s.status === 'failed' || s.status === 'needs_action');
    $('btn-os-abort')?.classList.toggle('hidden', !running);
    $('btn-os-back')?.classList.toggle('hidden', running);
    $('btn-os-retry')?.classList.toggle('hidden', running || !hasRetry);
    $('btn-os-done')?.classList.toggle('hidden', running);

    if (oneStopLastJobStatus === 'running' && !running) {
      Promise.all([
        refreshAll(),
        loadProductsOverview(true),
        loadIntegrations(true),
        loadCLITools(false),
        loadGuideOverview(true),
        loadBrowserRouter(),
        api('/api/onestop/catalog').then((catResp) => {
          if (catResp && Array.isArray(catResp.products)) {
            oneStopCatalog = catResp.products;
            renderOneStopNextActions(oneStopLastJob || job);
          }
        }).catch(() => {}),
      ]).catch(() => {});
      if (status === 'done') toast('所选 AI 产品已全部就绪，可直接启动使用', 'ok');
      else if (status === 'partial') toast('已完成主要步骤，部分项待确认或重试', 'warn');
      else if (status === 'failed') toast('部分安装步骤失败，可查看日志后重试', 'err');
    }
    oneStopLastJobStatus = status;
  }

  function startOneStopPolling() {
    stopOneStopPoll();
    const tick = async () => {
      try {
        const resp = await api('/api/onestop/status');
        if (resp?.job) {
          renderOneStopJob(resp.job);
          if (resp.job.status !== 'running') {
            stopOneStopPoll();
          }
        }
      } catch {}
    };
    oneStopPollTimer = setInterval(tick, 650);
    oneStopFocusHandler = () => { tick(); };
    window.addEventListener('focus', oneStopFocusHandler);
  }

  async function openOneStopModal(preselectProducts = null) {
    closeCommandSheet();
    closeSetupWizard();
    closeWelcomeTour(true);
    const modal = $('onestop-setup-modal');
    if (!modal) return;
    modal.classList.remove('hidden');
    showOneStopStage('select');
    if ($('os-status-tag')) {
      $('os-status-tag').className = 'status-tag info';
      $('os-status-tag').textContent = '一站式部署中心';
    }
    try {
      const resp = await api('/api/onestop/catalog');
      oneStopCatalog = resp.products || [];
      if (resp.job && resp.job.status === 'running') {
        showOneStopStage('progress');
        oneStopLastJobStatus = 'running';
        renderOneStopJob(resp.job);
        startOneStopPolling();
        return;
      }
      if (Array.isArray(preselectProducts) && preselectProducts.length > 0) {
        oneStopSelected = new Set(preselectProducts);
      } else {
        const notReady = oneStopCatalog.filter((x) => !x.ready).map((x) => x.id);
        oneStopSelected = new Set(notReady);
      }
      renderOneStopCatalog();
    } catch (e) {
      toast('读取 AI 产品状态失败: ' + e.message, 'err');
    }
  }

  function closeOneStopModal() {
    stopOneStopPoll();
    $('onestop-setup-modal')?.classList.add('hidden');
  }

  $('btn-open-onestop-guide')?.addEventListener('click', () => openOneStopModal(null));
  $('btn-open-onestop-products')?.addEventListener('click', () => openOneStopModal(null));
  $('btn-wiz-next-onestop')?.addEventListener('click', () => openOneStopModal(['claude']));
  $('os-modal-close')?.addEventListener('click', closeOneStopModal);
  $('btn-os-cancel-select')?.addEventListener('click', closeOneStopModal);
  $('btn-os-done')?.addEventListener('click', closeOneStopModal);
  $('onestop-setup-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('onestop-setup-modal')) closeOneStopModal();
  });
  $('os-products-grid')?.addEventListener('change', (ev) => {
    const chk = ev.target.closest('input[data-os-check]');
    if (!chk) return;
    const id = chk.dataset.osCheck;
    if (chk.checked) oneStopSelected.add(id);
    else oneStopSelected.delete(id);
    renderOneStopCatalog();
  });
  $('btn-os-start')?.addEventListener('click', () => withBtnBusy($('btn-os-start'), '启动中…', async () => {
    const products = Array.from(oneStopSelected);
    if (!products.length) { toast('请至少选择一个 AI 产品', 'warn'); return; }
    const options = {
      install_desktop: !!$('os-opt-desktop')?.checked,
      install_cli: !!$('os-opt-cli')?.checked,
      enable_pack: !!$('os-opt-pack')?.checked,
      setup_isolation: !!$('os-opt-isolation')?.checked,
      apply_privacy: !!$('os-opt-privacy')?.checked,
      enable_browser_router: !!$('os-opt-router')?.checked,
      wire_workbenches: !!$('os-opt-workbenches')?.checked,
    };
    const resp = await api('/api/onestop/start', {
      method: 'POST',
      body: JSON.stringify({ products, options }),
    });
    if (resp?.job) {
      oneStopLastJobStatus = 'running';
      showOneStopStage('progress');
      renderOneStopJob(resp.job);
      startOneStopPolling();
    }
  }));
  $('btn-os-abort')?.addEventListener('click', async () => {
    try {
      const r = await api('/api/onestop/cancel', { method: 'POST', body: '{}' });
      if (r?.job) renderOneStopJob(r.job);
      toast('已请求取消当前任务', 'warn');
    } catch (e) { toast('取消失败: ' + e.message, 'err'); }
  });
  $('btn-os-retry')?.addEventListener('click', () => withBtnBusy($('btn-os-retry'), '重试中…', async () => {
    const r = await api('/api/onestop/retry', { method: 'POST', body: '{}' });
    if (r?.job) {
      oneStopLastJobStatus = 'running';
      renderOneStopJob(r.job);
      startOneStopPolling();
    }
  }));
  $('btn-os-back')?.addEventListener('click', async () => {
    stopOneStopPoll();
    showOneStopStage('select');
    try {
      const resp = await api('/api/onestop/catalog');
      oneStopCatalog = resp.products || [];
      renderOneStopCatalog();
    } catch {}
  });
  $('os-steps-list')?.addEventListener('click', async (ev) => {
    const btn = ev.target.closest('button[data-os-step-act="open-router-settings"]');
    if (!btn) return;
    try {
      const r = await api('/api/router/default-browser', { method: 'POST', body: JSON.stringify({ action: 'open_settings' }) });
      toast(r.message || '已打开 macOS 系统设置', 'ok');
    } catch (e) { toast(e.message, 'err'); }
  });
  const handleOneStopLaunchClick = (ev) => {
    const btn = ev.target.closest('button[data-os-launch-product][data-os-launch-kind]');
    if (!btn) return;
    launchOneStopProduct(btn.dataset.osLaunchProduct, btn.dataset.osLaunchKind, btn);
  };
  $('os-next-actions')?.addEventListener('click', handleOneStopLaunchClick);
  $('os-ready-banner')?.addEventListener('click', handleOneStopLaunchClick);

  // ===== 全局 ⌘K 极速命令面板 =====
  let cmdkActiveIdx = 0;
  let cmdkVisibleItems = [];

  function buildCmdKItems() {
    const items = [];
    // 1. Claude 账号快捷切换
    const accts = accountsData?.accounts || [];
    for (const a of accts) {
      const display = a.display_name || a.name;
      const plan = a.account?.plan_label || '';
      items.push({
        group: '切换 Claude 账号',
        title: `${display}${a.active ? '（当前使用）' : ''}`,
        sub: `@${a.name}${plan ? ' · ' + plan : ''}`,
        keywords: `account switch claude ${a.name} ${display} ${plan}`.toLowerCase(),
        run: async () => {
          userManuallyPickedTab = true;
          selectAccountsProduct('claude');
          switchTab('accounts');
          if (!a.active) {
            await api('/api/profiles/use', { method: 'POST', body: JSON.stringify({ name: a.name }) });
            await Promise.all([refreshAll(), loadAccounts(false), loadProductsOverview(true)]);
            toast(`已切换 Claude 当前使用账号为：${display}`, 'ok');
          }
        },
      });
    }
    // 2. 切换多账号中心 AI 产品视图
    const prods = productsOverviewData?.products || [
      { id: 'claude', name: 'Claude' },
      { id: 'antigravity', name: 'Antigravity' },
      { id: 'codex', name: 'GPT · Codex' },
      { id: 'gemini', name: 'Gemini CLI' },
      { id: 'cursor', name: 'Cursor' },
    ];
    const prodKw = {
      claude: 'claude anthropic desktop code',
      antigravity: 'antigravity agy google',
      codex: 'codex gpt chatgpt openai',
      gemini: 'gemini google cli',
      cursor: 'cursor ide',
    };
    for (const p of prods) {
      items.push({
        group: 'AI 产品账号视图',
        title: `查看 ${p.name} 账号与详情`,
        sub: p.supports_multi_profile === false ? '原生单目录护航' : `当前档案 @${p.active_profile || 'default'}`,
        keywords: `product ai ${p.id} ${p.name} ${prodKw[p.id] || ''}`.toLowerCase(),
        run: async () => {
          userManuallyPickedTab = true;
          selectAccountsProduct(p.id);
          switchTab('accounts');
        },
      });
    }
    // 3. 常用操作与启动
    const actions = [
      { title: '启动 Claude Desktop', sub: '隔离目录与静态出口', kw: 'launch claude desktop start', run: () => $('btn-launch-desktop')?.click() },
      { title: '打开 Claude 隔离浏览器', sub: '独立 Cookie / 时区', kw: 'browser login chrome claude', run: () => $('btn-launch-browser')?.click() },
      { title: '打开 Cursor', sub: '从白名单目录启动', kw: 'launch cursor open', run: () => launchOneStopProduct('cursor', 'desktop', null) },
      { title: '打开 ChatGPT 桌面端', sub: 'GPT · Codex 官方应用', kw: 'launch chatgpt codex gpt open', run: () => launchOneStopProduct('codex', 'desktop', null) },
      { title: '打开 Antigravity', sub: 'Google Antigravity 桌面端', kw: 'launch antigravity agy open', run: () => launchOneStopProduct('antigravity', 'desktop', null) },
      { title: '打开一站式 AI 产品安装与配置', sub: '检测 / 下载 / 校验 / 配置', kw: 'onestop setup install 一站式', run: () => openOneStopModal(null) },
      { title: '重检静态出口 IP', sub: '立即校验出口与延迟', kw: 'recheck egress ip gate', run: () => $('btn-recheck')?.click() },
      { title: '检查软件更新', sub: '查看版本说明或升级', kw: 'update upgrade self-update 更新', run: () => openSelfUpdateModal(true) },
      {
        title: '切换深色 / 浅色外观', sub: '即时切换当前主题', kw: 'theme dark light 浅色 深色 外观',
        run: () => {
          const cur = document.documentElement.getAttribute('data-theme') === 'light' ? 'light' : 'dark';
          appearanceState.theme_mode = cur === 'light' ? 'dark' : 'light';
          applyAppearance();
          saveAppearanceDebounced();
        },
      },
      { title: '紧急熔断 / 恢复', sub: 'Fail-Closed 门禁总闸', kw: 'lock emergency 熔断', run: () => $('btn-lock-toggle')?.click() },
    ];
    for (const a of actions) {
      items.push({ group: '快捷操作', title: a.title, sub: a.sub, keywords: `${a.title} ${a.sub} ${a.kw}`.toLowerCase(), run: a.run });
    }
    // 4. 页面直达
    const pages = [
      ['guide', '总览与引导', 'guide overview 引导 新手'],
      ['accounts', '多账号中心', 'accounts profile 账号'],
      ['integrations', 'AI 产品与工作台', 'integrations workbench orca t3code cli'],
      ['security', '安全检测与分诊', 'security doctor privacy 体检'],
      ['leaks', '泄漏审计', 'leaks audit 拦截'],
      ['capture', '脱敏请求抓包', 'capture packet 抓包'],
      ['cloud', '账号与多机同步', 'cloud sync github 401 同步'],
      ['remote', '远程配对', 'remote mobile qr 手机'],
      ['appearance', '外观工坊', 'appearance theme 主题'],
      ['network', '网络与策略', 'network pac proxy 路由'],
      ['storage', '存储与边界', 'storage path 边界'],
      ['cli', 'CLI 使用指南', 'cli terminal command 命令'],
    ];
    for (const [tab, title, kw] of pages) {
      items.push({
        group: '跳转页面',
        title,
        sub: `#${tab}`,
        keywords: `${title} ${kw}`.toLowerCase(),
        run: () => { userManuallyPickedTab = true; switchTab(tab); },
      });
    }
    return items;
  }

  function renderCmdKList() {
    const listEl = $('cmdk-list');
    if (!listEl) return;
    const q = ($('cmdk-input')?.value || '').trim().toLowerCase();
    const all = buildCmdKItems();
    cmdkVisibleItems = q ? all.filter((it) => it.keywords.includes(q) || it.title.toLowerCase().includes(q) || (it.sub || '').toLowerCase().includes(q)) : all;
    if (cmdkActiveIdx >= cmdkVisibleItems.length) cmdkActiveIdx = Math.max(0, cmdkVisibleItems.length - 1);
    if (!cmdkVisibleItems.length) {
      listEl.innerHTML = '<div class="cmdk-empty muted">没有匹配的账号、产品、页面或操作</div>';
      return;
    }
    let lastGroup = '';
    const html = [];
    cmdkVisibleItems.forEach((it, idx) => {
      if (it.group !== lastGroup) {
        lastGroup = it.group;
        html.push(`<div class="cmdk-group-title">${esc(lastGroup)}</div>`);
      }
      html.push(`<button type="button" class="cmdk-item${idx === cmdkActiveIdx ? ' active' : ''}" data-cmdk-idx="${idx}" role="option" aria-selected="${idx === cmdkActiveIdx ? 'true' : 'false'}">
        <span class="cmdk-item-title">${esc(it.title)}</span>
        <span class="cmdk-item-sub muted">${esc(it.sub || '')}</span>
      </button>`);
    });
    listEl.innerHTML = html.join('');
    listEl.querySelector('.cmdk-item.active')?.scrollIntoView({ block: 'nearest' });
  }

  function openCmdK() {
    closeCommandSheet();
    const modal = $('cmdk-modal');
    if (!modal) return;
    modal.classList.remove('hidden');
    cmdkActiveIdx = 0;
    if ($('cmdk-input')) $('cmdk-input').value = '';
    renderCmdKList();
    requestAnimationFrame(() => $('cmdk-input')?.focus());
  }

  function closeCmdK() {
    $('cmdk-modal')?.classList.add('hidden');
  }

  function toggleCmdK() {
    if ($('cmdk-modal')?.classList.contains('hidden')) openCmdK();
    else closeCmdK();
  }

  async function execCmdKItem(idx) {
    const it = cmdkVisibleItems[idx];
    if (!it) return;
    closeCmdK();
    try { await it.run(); } catch (e) { toast(e.message || '执行失败', 'err'); }
  }

  $('btn-open-cmdk')?.addEventListener('click', openCmdK);
  $('cmdk-close')?.addEventListener('click', closeCmdK);
  $('cmdk-modal')?.addEventListener('click', (ev) => {
    if (ev.target === $('cmdk-modal')) closeCmdK();
  });
  $('cmdk-input')?.addEventListener('input', () => {
    cmdkActiveIdx = 0;
    renderCmdKList();
  });
  $('cmdk-input')?.addEventListener('keydown', (ev) => {
    if (ev.isComposing) return;
    if (ev.key === 'ArrowDown') {
      ev.preventDefault();
      if (cmdkVisibleItems.length) {
        cmdkActiveIdx = (cmdkActiveIdx + 1) % cmdkVisibleItems.length;
        renderCmdKList();
      }
    } else if (ev.key === 'ArrowUp') {
      ev.preventDefault();
      if (cmdkVisibleItems.length) {
        cmdkActiveIdx = (cmdkActiveIdx - 1 + cmdkVisibleItems.length) % cmdkVisibleItems.length;
        renderCmdKList();
      }
    } else if (ev.key === 'Enter') {
      ev.preventDefault();
      execCmdKItem(cmdkActiveIdx);
    }
  });
  $('cmdk-list')?.addEventListener('mousemove', (ev) => {
    const btn = ev.target.closest('button[data-cmdk-idx]');
    if (!btn) return;
    const idx = Number(btn.dataset.cmdkIdx);
    if (!Number.isNaN(idx) && idx !== cmdkActiveIdx) {
      cmdkActiveIdx = idx;
      $('cmdk-list')?.querySelectorAll('.cmdk-item').forEach((el, i) => {
        el.classList.toggle('active', i === cmdkActiveIdx);
        el.setAttribute('aria-selected', i === cmdkActiveIdx ? 'true' : 'false');
      });
    }
  });
  $('cmdk-list')?.addEventListener('click', (ev) => {
    const btn = ev.target.closest('button[data-cmdk-idx]');
    if (!btn) return;
    execCmdKItem(Number(btn.dataset.cmdkIdx));
  });

  // Boot & Theme Hydration
  try {
    const cached = localStorage.getItem('peaceclaude_appearance');
    if (cached) applyAppearance(JSON.parse(cached));
  } catch {}
  if (window.matchMedia) {
    window.matchMedia('(prefers-color-scheme: light)').addEventListener('change', () => {
      if (appearanceState.theme_mode === 'system') applyAppearance();
    });
  }

  api('/api/appearance').then((app) => applyAppearance(app)).catch(() => applyAppearance());

  const initialTab = rawInitialHash || (explicitGuidePref === '1' ? 'accounts' : 'guide');
  switchTab(initialTab);
  refreshAll();
  // 预热账号与产品数据，供 ⌘K 即时切号与全局待办条使用
  loadAccounts(false);
  loadProductsOverview(true);
  setInterval(refreshAll, 5000);
})();
