/* PxPal 收藏 · 本地界面逻辑（无第三方依赖） */
// dsh-skip-func-length: 前端保持零构建单文件，整个应用为一个 IIFE；按注释分区维护，暂不拆分构建链。
(function () {
  'use strict';

  var PRICE_RE = /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$/;

  // 兜底的可选值/标签（/api/meta 加载成功后会被 PxPal 的 meta 覆盖）
  var META = {
    localCurrency: 'CNY',
    currencies: ['CNY', 'USD', 'JPY', 'EUR', 'GBP', 'HKD'],
    platforms: [
      { value: 'PS5', label: 'PS5' }, { value: 'PS4', label: 'PS4' }, { value: 'PS3', label: 'PS3' },
      { value: 'PS_VITA', label: 'PS Vita' }, { value: 'PSP', label: 'PSP' }, { value: 'PS2', label: 'PS2' },
      { value: 'PS1', label: 'PlayStation' }, { value: 'PS_VR', label: 'PS VR' }, { value: 'PS_VR2', label: 'PS VR2' },
      { value: 'NINTENDO_SWITCH_2', label: 'Nintendo Switch 2' }, { value: 'NINTENDO_SWITCH', label: 'Nintendo Switch' },
      { value: 'XBOX_SERIES', label: 'Xbox Series X|S' }, { value: 'XBOX_ONE', label: 'Xbox One' }, { value: 'XBOX_360', label: 'Xbox 360' }, { value: 'XBOX', label: 'Xbox' }
    ],
    editions: [
      { value: 'STANDARD', label: '标准版' }, { value: 'DELUXE', label: '豪华版' }, { value: 'ULTIMATE', label: '终极版' },
      { value: 'COLLECTORS', label: '典藏版' }, { value: 'LIMITED', label: '限量版' }, { value: 'GOTY', label: '年度游戏' },
      { value: 'COMPLETE', label: '完全版' }, { value: 'SPECIAL', label: '特别版' }, { value: 'DAY_ONE', label: '首发版' },
      { value: 'STEELBOOK', label: '铁盒版' }, { value: 'OTHER', label: '其他' }
    ],
    regions: [
      { value: 'PAL', flag: '🇪🇺', label: '欧洲' }, { value: 'NTSC_U', flag: '🇺🇸', label: '北美' },
      { value: 'NTSC_J', flag: '🇯🇵', label: '日本' }, { value: 'NTSC_C', flag: '🇨🇳', label: '中国' },
      { value: 'AUSTRALIA', flag: '🇦🇺', label: '澳大利亚' }, { value: 'BRAZIL', flag: '🇧🇷', label: '巴西' },
      { value: 'ASIA', flag: '🌏', label: '亚洲' }, { value: 'KOREA', flag: '🇰🇷', label: '韩国' },
      { value: 'HONG_KONG', flag: '🇭🇰', label: '香港' }, { value: 'TAIWAN', flag: '🇹🇼', label: '台湾' },
      { value: 'OTHER', flag: '🌍', label: '其他' }
    ],
    ownershipTypes: [
      { value: 'OWNED', label: '拥有' }, { value: 'SHARED', label: '已分享' }, { value: 'SUBSCRIPTION', label: '订阅' },
      { value: 'BORROWED', label: '已借出' }, { value: 'RENTED', label: '已租借' }, { value: 'UNLICENSED', label: '未授权' },
      { value: 'FORMERLY_OWNED', label: '曾经拥有' }, { value: 'OTHER', label: '其他' }
    ],
    acquisitionStates: [{ value: 'NEW', label: '新' }, { value: 'USED', label: '二手' }],
    completeness: [
      { value: 'CIB', label: '盒内齐全' }, { value: 'INCOMPLETE', label: '未完成' },
      { value: 'LOOSE', label: '裸盘' }, { value: 'SEALED', label: '密封' }
    ],
    conditions: [
      { value: 'BRAND_NEW', label: '全新' }, { value: 'MINT', label: '完美' }, { value: 'GOOD', label: '良好' },
      { value: 'ACCEPTABLE', label: '尚可' }, { value: 'POOR', label: '较差' }, { value: 'MISSING', label: '缺失' },
      { value: 'NA', label: '不适用' }
    ],
    acquisitionMethods: [{ value: 'PURCHASE', label: '购买' }, { value: 'GIFT', label: '赠送' }, { value: 'TRADE', label: '交易' }],
    bonusItems: [
      { value: 'SOUNDTRACK', label: '原声 CD' }, { value: 'ARTBOOK', label: '画册 / 设定集' },
      { value: 'REVERSIBLE_COVER', label: '双面封面' }, { value: 'DLC_CODE', label: 'DLC 兑换码' },
      { value: 'POSTER', label: '海报' }, { value: 'POSTCARD', label: '明信片 / 特典卡' },
      { value: 'STICKER', label: '贴纸' }, { value: 'ACRYLIC_STAND', label: '亚克力立牌' },
      { value: 'KEYCHAIN', label: '挂件 / 钥匙扣' }, { value: 'BADGE', label: '徽章 / 吧唧' }, { value: 'OTHER', label: '其他' }
    ]
  };

  var PLATFORM_CLASS = {
    PS5: 'plat-ps5', PS4: 'plat-ps4', PS3: 'plat-ps3', PS2: 'plat-ps2', PS1: 'plat-ps1',
    PS_VITA: 'plat-vita', PSP: 'plat-psp', PS_VR: 'plat-psvr', PS_VR2: 'plat-psvr2',
    NINTENDO_SWITCH_2: 'plat-switch2', NINTENDO_SWITCH: 'plat-switch',
    XBOX_SERIES: 'plat-xbox', XBOX_ONE: 'plat-xbox', XBOX_360: 'plat-xbox', XBOX: 'plat-xbox'
  };

  var state = { records: [], platform: 'all', status: 'all', search: '', sort: 'default', view: 'grid', caseRender: true };

  // 启动加载界面：至少展示一小段时间，避免数据读取过快时闪一下就消失；首屏就绪后淡出并移除。
  var SPLASH_MIN_MS = 650;
  var splashShownAt = Date.now();
  var splashHideTimer = null;
  function hideSplash() {
    var splash = document.getElementById('splash');
    if (!splash) return;
    if (splashHideTimer) clearTimeout(splashHideTimer);
    var wait = Math.max(0, SPLASH_MIN_MS - (Date.now() - splashShownAt));
    splashHideTimer = setTimeout(function () {
      if (!splash.parentNode) return;
      splash.classList.add('is-leaving');
      splash.setAttribute('aria-hidden', 'true');
      setTimeout(function () {
        if (splash.parentNode) splash.parentNode.removeChild(splash);
      }, 360);
    }, wait);
  }
  // 极端情况下（前端脚本异常）也不让加载界面永久挡住操作。
  splashHideTimer = setTimeout(function () {
    splashHideTimer = null;
    hideSplash();
  }, 15000);
  var modalEl = null;

  function $(sel, root) { return (root || document).querySelector(sel); }
  function $$(sel, root) { return Array.prototype.slice.call((root || document).querySelectorAll(sel)); }

  // 主题 / 光盘盒渲染的持久化与各入口状态同步（侧栏快捷按钮、设置界面）。
  function applyTheme(theme) {
    var t = theme === 'dark' ? 'dark' : 'light';
    document.documentElement.dataset.theme = t;
    try { localStorage.setItem('pxpal_theme', t); } catch (e) { /* ignore */ }
    $$('[data-theme-choice]').forEach(function (btn) {
      var active = btn.getAttribute('data-theme-choice') === t;
      btn.classList.toggle('active', active);
      btn.setAttribute('aria-pressed', active ? 'true' : 'false');
    });
  }
  function syncCaseToggle() {
    var on = state.caseRender;
    var caseToggle = $('#case-render-toggle');
    if (caseToggle) {
      caseToggle.setAttribute('aria-pressed', on ? 'true' : 'false');
      var tip = on ? '光盘盒渲染：已开启' : '光盘盒渲染：已关闭';
      caseToggle.title = tip;
      caseToggle.setAttribute('aria-label', tip);
    }
    var sw = $('#settings-case-render');
    if (sw) sw.checked = on;
  }
  function setCaseRender(on) {
    state.caseRender = !!on;
    document.documentElement.dataset.caseRender = state.caseRender ? 'on' : 'off';
    try { localStorage.setItem('pxpal_case_render', state.caseRender ? 'on' : 'off'); } catch (e) { /* ignore */ }
    syncCaseToggle();
  }

  // 连接 PxPal 后刷新侧栏头像（后端已把 PxPal 的 /api/avatar 即 PSN 头像缓存到本地）
  function refreshAvatar() {
    var img = $('#side-avatar-img');
    if (!img) return;
    img.src = '/api/avatar?t=' + Date.now();
  }

  // PxPal 地址保存在 pxpal-config.json（与窗口大小、IGDB 设置同一个文件）；不再使用默认地址。
  async function loadPxPalBaseUrl() {
    var url = '';
    try {
      var cfg = await api('/api/pxpal/config');
      url = (cfg && cfg.baseUrl) || '';
    } catch (e) { /* ignore */ }
    try {
      var old = localStorage.getItem('pxpal_sync_url') || '';
      if (!url && old) {
        url = old;
        try { await api('/api/pxpal/config', { method: 'POST', body: JSON.stringify({ baseUrl: url }) }); } catch (e2) { /* ignore */ }
      }
      localStorage.removeItem('pxpal_sync_url');
      localStorage.removeItem('pxpal_sync_pin');
      localStorage.removeItem('pxpal_sync_remember');
    } catch (e) { /* ignore */ }
    return url;
  }
  async function savePxPalBaseUrl(url) {
    try { await api('/api/pxpal/config', { method: 'POST', body: JSON.stringify({ baseUrl: url }) }); } catch (e) { /* ignore */ }
  }

  // 本次运行期间临时记住 PxPal PIN（不写入磁盘/localStorage，重启后为空）；
  // 输入成功后在后续同步/搜索中复用，遇到 PIN/登录错误时清除。
  var sessionPins = {};
  function pinBaseKey(url) { return String(url || '').trim().replace(/\/+$/, ''); }
  function getSessionPin(url) { return sessionPins[pinBaseKey(url)] || ''; }
  function setSessionPin(url, pin) {
    var k = pinBaseKey(url);
    if (k && pin) sessionPins[k] = String(pin);
  }
  function clearSessionPin(url) {
    var k = pinBaseKey(url);
    if (k) delete sessionPins[k];
  }
  function isPinAuthError(err) {
    var msg = String((err && err.message) || '');
    return !!(err && (err.code === 'auth-expired')) ||
      /PIN 不正确|登录已失效|未授权|重新连接|401/.test(msg);
  }
  // 代理在配置文件中保存为完整 URL（如 socks5://127.0.0.1:1080）；
  // 界面用「协议下拉 + 地址:端口」两项填写。
  function splitProxy(raw) {
    var s = String(raw || '').trim();
    var m = s.match(/^([a-zA-Z][a-zA-Z0-9+.-]*):\/\/(.*)$/);
    if (m) {
      var scheme = m[1].toLowerCase();
      return { type: (scheme === 'socks5' || scheme === 'socks5h') ? 'socks5' : 'http', addr: m[2] };
    }
    return { type: 'socks5', addr: s };
  }
  function composeProxy(type, addr) {
    var s = String(addr || '').trim();
    if (!s) return '';
    s = s.replace(/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//, '');
    return (type === 'http' ? 'http://' : 'socks5://') + s;
  }

  // ---------- 工具函数 ----------
  function esc(v) {
    return String(v == null ? '' : v).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }
  function metaList(key) { return Array.isArray(META[key]) ? META[key] : []; }
  function findOption(key, value) {
    var arr = metaList(key);
    for (var i = 0; i < arr.length; i++) {
      if (arr[i] && arr[i].value === value) return arr[i];
    }
    return null;
  }
  function optionLabel(key, value, fallback) {
    var o = findOption(key, value);
    if (o) return o.label || o.value;
    return value || fallback || '';
  }
  function regionText(code) {
    var o = findOption('regions', code);
    if (o) return (o.flag ? o.flag + ' ' : '') + (o.label || o.value);
    return code || '';
  }
  function platformLabel(code) { return optionLabel('platforms', code, code || '未知'); }
  function platformClass(code) { return PLATFORM_CLASS[String(code || '').toUpperCase()] || 'plat-other'; }
  function localCur() { return (META && META.localCurrency) || 'CNY'; }
  function numVal(v) {
    if (v === null || v === undefined || v === '') return null;
    var s = String(v).trim();
    if (!PRICE_RE.test(s)) return null;
    var n = Number(s);
    return isFinite(n) ? n : null;
  }
  function purchaseLocal(rec) {
    var cur = rec.priceCurrency || localCur();
    if (cur === localCur()) return numVal(rec.purchasePrice);
    var lp = numVal(rec.localizedPrice);
    return lp === null ? null : lp;
  }
  function totalCostOf(rec) {
    var p = purchaseLocal(rec);
    if (p === null) return null;
    return p + (numVal(rec.additionalCosts) || 0);
  }
  function soldLocalOf(rec) {
    if (!rec.isSold) return null;
    var cur = rec.soldSelectedCurrency || rec.priceCurrency || localCur();
    if (cur === localCur()) return numVal(rec.soldPrice);
    return numVal(rec.soldLocalizedPrice);
  }
  function netCostOf(rec) {
    var t = totalCostOf(rec);
    if (t === null) return null;
    if (rec.isSold) {
      var s = soldLocalOf(rec);
      if (s !== null) return t - s;
    }
    return t;
  }
  function fmtMoney(n) {
    if (n === null || n === undefined || !isFinite(Number(n))) return '—';
    return '¥' + Number(n).toLocaleString('zh-CN', { maximumFractionDigits: 2 });
  }
  function priceNum(r) { var p = purchaseLocal(r); return p === null ? 0 : p; }
  function displayName(rec) { return rec.customName || rec.gameName || '未命名'; }
  function datePart(s) {
    var t = String(s || '').trim();
    return t.length >= 10 ? t.slice(0, 10) : t;
  }
  function fmtDate(s) {
    var d = datePart(s);
    if (!d) return '—';
    var m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(d);
    if (!m) return d;
    return Number(m[1]) + '年' + Number(m[2]) + '月' + Number(m[3]) + '日';
  }
  function todayStr() {
    var d = new Date();
    var p = function (n) { return String(n).padStart(2, '0'); };
    return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate());
  }
  function initials(name) {
    var s = String(name || '').trim();
    if (!s) return '?';
    var words = s.match(/[\p{L}\p{N}]+/gu) || [];
    if (words.length >= 2) return (Array.from(words[0])[0] + Array.from(words[1])[0]).toUpperCase();
    var one = words[0] || s;
    return Array.from(one).slice(0, 2).join('').toUpperCase();
  }
  function hueOf(s) {
    var h = 0;
    var str = String(s || '');
    for (var i = 0; i < str.length; i++) h = (h * 31 + str.charCodeAt(i)) % 360;
    return h;
  }
  function statusText(rec) {
    return rec.isSold ? '已售出' : (rec.isLentOut ? '已外借' : '在架');
  }
  function listStatusText(rec) {
    if (rec.isSold) return '已售出';
    if (rec.isLentOut) return rec.lentToName ? '借给' + rec.lentToName : '已外借';
    return '在架';
  }
  function listCostText(rec) {
    var a = rec.isSold ? netCostOf(rec) : totalCostOf(rec);
    if (!rec.isSold || a === null) return fmtMoney(a);
    if (a > 0) return '净支出 ' + fmtMoney(a);
    if (a < 0) return '净收益 ' + fmtMoney(-a);
    return '保本';
  }
  // PxPal 实体盘封面渲染：按 PxPal 前端 cover 组件（case-plastic + banner + art）移植。
  // 封面图仍来自记录里的 gameIconUrl，不内置任何游戏封面图片。
  var PXPAL_CASES = {
    PS5: { color: '#0865ED', topRadius: '4.2%', bottomRadius: '4.2%', rim: ['3.2%', '3.2%', '2.2%', '0%'] },
    PS_VR2: { color: '#0865ED', topRadius: '4.2%', bottomRadius: '4.2%', rim: ['3.2%', '3.2%', '2.2%', '0%'] },
    PS4: { color: '#087FCD', topRadius: '4.2%', bottomRadius: '4.2%', rim: ['2.6%', '2.8%', '2.2%', '0%'] },
    PS_VR: { color: '#087FCD', topRadius: '4.2%', bottomRadius: '4.2%', rim: ['2.6%', '2.8%', '2.2%', '0%'] },
    PS_VITA: { color: '#057DD1', topRadius: '4.2%', bottomRadius: '4.2%', rim: ['3.0%', '4.0%', '2.6%', '0%'] },
    NINTENDO_SWITCH_2: { color: '#E70019', topRadius: '5.2%', bottomRadius: '5.2%', rim: ['2.4%', '2.4%', '2.2%', '0%'] },
    NINTENDO_SWITCH: { color: '#BFCFD3', clear: true, topRadius: '5.2%', bottomRadius: '5.2%', rim: ['2.4%', '4.2%', '2.2%', '0%'] },
    PS3: { color: '#C5CED1', clear: true, topRadius: '6.8%', bottomRadius: '2.0%', rim: ['8.2%', '3.6%', '2.2%', '0%'] },
    PSP: { color: '#C5CED1', clear: true, topRadius: '3.6%', bottomRadius: '3.6%', rim: ['2.6%', '4.8%', '2.2%', '0%'] },
    PS1: { color: '#C5CED1', clear: true, topRadius: '1.4%', bottomRadius: '1.4%', rim: ['2.4%', '1.8%', '2.4%', '2.4%'] },
    PS2: { color: '#25262B', topRadius: '2.0%', bottomRadius: '2.0%', rim: ['2.2%', '3.2%', '2.2%', '0%'] },
    XBOX_360: { color: '#7FA52F', topRadius: '2.6%', bottomRadius: '2.6%', rim: ['2.4%', '2.4%', '2.2%', '0%'] },
    XBOX_ONE: { color: '#279448', topRadius: '2.6%', bottomRadius: '2.6%', rim: ['2.4%', '2.4%', '2.2%', '0%'] },
    XBOX_SERIES: { color: '#238239', topRadius: '2.6%', bottomRadius: '2.6%', rim: ['2.4%', '2.4%', '2.2%', '0%'] },
    XBOX: { color: '#65A522', topRadius: '2.6%', bottomRadius: '2.6%', rim: ['2.4%', '2.4%', '2.2%', '0%'] },
    _: { color: '#43464B', topRadius: '3.2%', bottomRadius: '3.2%', rim: ['2.4%', '2.6%', '2.2%', '0%'] }
  };
  var PXPAL_BANNERS = {
    PS5: { bg: 'linear-gradient(90deg,#fff,#fff)', fg: '#111' },
    PS4: { bg: 'linear-gradient(90deg,#0066cc,#66b3ff)', fg: '#fff' },
    PS3: { bg: 'linear-gradient(90deg,#1a1a1a,#4d4d4d)', fg: '#fff' },
    NINTENDO_SWITCH: { bg: 'linear-gradient(180deg,#ef1d25,#de161d)', fg: '#fff', layout: 'corner' },
    NINTENDO_SWITCH_2: { bg: 'linear-gradient(180deg,#ff2027,#df1219)', fg: '#fff', layout: 'wide' },
    XBOX_SERIES: { bg: 'linear-gradient(90deg,#107C10,#52B043)', fg: '#fff', layout: 'corner' },
    XBOX_ONE: { bg: 'linear-gradient(180deg,#2ca83f,#228e34)', fg: '#fff', layout: 'centered' },
    XBOX_360: { bg: 'linear-gradient(90deg,#fff,#fff)', fg: '#111', layout: 'leftRight' },
    XBOX: { bg: 'linear-gradient(90deg,#107C10,#52B043)', fg: '#fff' },
    _: { bg: 'linear-gradient(90deg,#1a1a1a,#4d4d4d)', fg: '#fff' }
  };
  var PLATFORM_LOGOS = {
    PS5: 'plat-ps5.webp', PS4: 'plat-ps4.webp', PS3: 'plat-ps3.webp', PS2: 'plat-ps2.webp', PS1: 'plat-ps1.webp',
    PS_VITA: 'plat-vita.webp', PSP: 'plat-psp.webp', PS_VR: 'plat-psvr.webp', PS_VR2: 'plat-psvr2.webp',
    NINTENDO_SWITCH: 'plat-switch.webp', NINTENDO_SWITCH_2: 'plat-switch2.webp',
    XBOX_SERIES: 'plat-xbox-series.webp', XBOX_ONE: 'plat-xbox-one.webp', XBOX_360: 'plat-xbox-360.webp', XBOX: 'plat-xbox.webp'
  };
  var PLATFORM_BANNER_RIGHT = { XBOX_360: 'plat-xbox-360-right.webp' };
  var COVER_SIZES = {
    PS5: [135, 170], PS4: [135, 170], PS3: [135, 170], PS_VR: [135, 170], PS_VR2: [135, 170],
    XBOX_SERIES: [135, 170], XBOX_ONE: [135, 170], XBOX_360: [135, 170],
    NINTENDO_SWITCH: [105, 170], NINTENDO_SWITCH_2: [105, 170],
    PS_VITA: [105, 135], PSP: [99, 168], PS1: [142, 125], PS2: [135, 191], XBOX: [135, 190],
    _: [135, 170]
  };

  function platformBannerHTML(platform) {
    var p = String(platform || '').toUpperCase();
    var cfg = PXPAL_BANNERS[p] || PXPAL_BANNERS._;
    var logoFile = PLATFORM_LOGOS[p] || '';
    var logo = logoFile
      ? '<img class="plogo' + (p === 'PS5' ? ' invert' : '') + '" src="/' + logoFile + '" alt="" draggable="false" onerror="this.hidden=true">'
      : '';
    var fallback = '<span class="platform-fallback" style="color:' + cfg.fg + '">' + esc(p.replace(/_/g, ' ')) + '</span>';
    var inner = logo + fallback;
    if (cfg.layout === 'corner' || cfg.layout === 'wide') {
      return '<span class="banner ' + cfg.layout + (p === 'NINTENDO_SWITCH_2' ? ' switch2' : '') + '">' +
        '<span class="pblock" style="background:' + cfg.bg + '">' + inner + '</span></span>';
    }
    if (cfg.layout === 'leftRight') {
      var rightFile = PLATFORM_BANNER_RIGHT[p] || '';
      var right = rightFile
        ? '<img class="pright" src="/' + rightFile + '" alt="" draggable="false" onerror="this.hidden=true">'
        : '';
      return '<span class="banner leftRight" style="background:' + cfg.bg + '">' + inner + right + '</span>';
    }
    return '<span class="banner' + (cfg.layout === 'centered' ? ' centered' : '') + '" style="background:' + cfg.bg + '">' + inner + '</span>';
  }

  function coverStageHTML(rec, extraClass) {
    var src = rec.cover || rec.gameIconUrl || '';
    var name = displayName(rec);
    var platform = String(rec.platform || '').trim();
    var p = platform.toUpperCase();
    var thumbOnly = /(^|\s)(gs-cover|picked-cover|sync-cover)(\s|$)/.test(extraClass || '');
    var showBanner = !!(platform && !thumbOnly);
    var cfg = PXPAL_CASES[p] || PXPAL_CASES._;
    var dims = COVER_SIZES[p] || COVER_SIZES._;
    var scale = Math.min(1, 142 / dims[0], 191 / dims[1]);
    var style = 'width:' + (dims[0] * scale / 142 * 100).toFixed(2) + '%;height:' +
      (dims[1] * scale / 191 * 100).toFixed(2) + '%;' +
      '--cover-ratio:' + (dims[0] / dims[1]) + ';' +
      '--case-color:' + cfg.color + ';' +
      '--case-r-top:' + cfg.topRadius + ';' +
      '--case-r-bottom:' + cfg.bottomRadius + ';' +
      '--rim-top:' + cfg.rim[0] + ';' +
      '--rim-right:' + cfg.rim[1] + ';' +
      '--rim-bottom:' + cfg.rim[2] + ';' +
      '--rim-left:' + cfg.rim[3] + ';';
    var classes = 'cover cover-' + p.toLowerCase() + ' case-plastic' + (cfg.clear ? ' case-clear' : '');
    var banner = showBanner ? platformBannerHTML(platform) : '';
    var art = '<span class="art" style="background:linear-gradient(150deg,#3a4a63 0%,rgba(10,13,20,.9) 100%)">' +
      '<span class="initials">' + esc(initials(name)) + '</span>' +
      (src ? '<img src="' + esc(src) + '" alt="' + esc(name) + '" loading="lazy" decoding="async" onerror="this.remove()">' : '') +
      '</span>';
    return '<div class="cover-stage' + (extraClass ? ' ' + extraClass : '') + '">' +
      '<span class="' + classes + '" style="' + style + '">' +
      '<span class="case-insert">' + banner + art + '</span>' +
      '</span></div>';
  }
  function coverHTML(rec, opts) {
    opts = opts || {};
    var src = rec.cover || rec.gameIconUrl || '';
    var cls = opts.cls ? ' ' + opts.cls : '';
    var name = displayName(rec);
    var overlays = '';
    if (opts.overlay) {
      overlays =
        '<span class="plat ' + platformClass(rec.platform) + '">' + esc(platformLabel(rec.platform)) + '</span>' +
        '<span class="cover-price">' + esc(fmtMoney(purchaseLocal(rec))) + '</span>';
    }
    return (
      '<div class="cover' + cls + '">' +
      '<span class="cover-fallback" style="--h:' + hueOf(name) + '">' + esc(initials(name)) + '</span>' +
      (src
        ? '<img class="cover-img" src="' + esc(src) + '" alt="' + esc(name) + '" loading="lazy" decoding="async" onerror="this.remove()">'
        : '') +
      overlays +
      '</div>'
    );
  }
  function findRec(id) {
    for (var i = 0; i < state.records.length; i++) {
      if (state.records[i].id === id) return state.records[i];
    }
    return null;
  }
  function optionsHtml(group, selected) {
    var arr = metaList(group);
    var found = false;
    var html = '';
    arr.forEach(function (o) {
      if (!o) return;
      if (o.value === selected) found = true;
      html += '<option value="' + esc(o.value) + '"' + (o.value === selected ? ' selected' : '') + '>' +
        esc((o.flag ? o.flag + ' ' : '') + (o.label || o.value)) + '</option>';
    });
    if (!found && selected) {
      html = '<option value="' + esc(selected) + '" selected>' + esc(selected) + '</option>' + html;
    }
    return html;
  }
  function stringsOptionsHtml(list, selected) {
    var found = list.indexOf(selected) >= 0;
    var html = '';
    if (!found && selected) html = '<option value="' + esc(selected) + '" selected>' + esc(selected) + '</option>';
    list.forEach(function (c) {
      html += '<option value="' + esc(c) + '"' + (c === selected ? ' selected' : '') + '>' + esc(c) + '</option>';
    });
    return html;
  }
  function platformsOptionsHtml(selected, onlyCodes) {
    var arr;
    if (onlyCodes && onlyCodes.length) {
      arr = onlyCodes.map(function (c) { return { value: c, label: platformLabel(c) }; });
    } else {
      arr = metaList('platforms');
    }
    var found = arr.some(function (o) { return o.value === selected; });
    var html = '';
    if (!found && selected) html = '<option value="' + esc(selected) + '" selected>' + esc(selected) + '</option>';
    arr.forEach(function (o) {
      html += '<option value="' + esc(o.value) + '"' + (o.value === selected ? ' selected' : '') + '>' + esc(o.label || o.value) + '</option>';
    });
    return html;
  }

  async function api(path, options) {
    var opts = Object.assign({}, options || {});
    opts.headers = Object.assign(
      opts.body != null ? { 'Content-Type': 'application/json' } : {},
      opts.headers || {}
    );
    var res;
    try {
      res = await fetch(path, opts);
    } catch (err) {
      throw new Error('无法连接本地服务，程序可能已退出');
    }
    if (res.status === 204) return null;
    var text = await res.text();
    var data = null;
    if (text) {
      try { data = JSON.parse(text); } catch (err) { data = null; }
    }
    if (!res.ok) {
      var apiErr = new Error((data && data.error) || '请求失败（HTTP ' + res.status + '）');
      if (data && data.code) apiErr.code = data.code;
      throw apiErr;
    }
    return data;
  }

  // ---------- Toast ----------
  function toast(message, kind) {
    var root = $('#toast-root');
    if (!root) return;
    var el = document.createElement('div');
    el.className = 'toast' + (kind ? ' ' + kind : '');
    el.textContent = message;
    root.appendChild(el);
    setTimeout(function () {
      el.classList.add('out');
      setTimeout(function () { el.remove(); }, 300);
    }, 2800);
  }

  // ---------- 渲染 ----------
  function platformShort(code) {
    var map = {
      PS5: 'PS5', PS4: 'PS4', PS3: 'PS3', PS2: 'PS2', PS1: 'PS', PS_VITA: 'VITA', PSP: 'PSP',
      PS_VR: 'PS VR', PS_VR2: 'PS VR2', NINTENDO_SWITCH_2: 'SWITCH 2', NINTENDO_SWITCH: 'SWITCH',
      XBOX_SERIES: 'XBOX', XBOX_ONE: 'XBOX ONE', XBOX_360: 'XBOX 360', XBOX: 'XBOX'
    };
    return map[String(code || '').toUpperCase()] || String(platformLabel(code) || code || '?').toUpperCase();
  }

  function renderStats() {
    var recs = state.records;
    var total = 0;
    var counts = { all: recs.length, onshelf: 0, sold: 0, lent: 0 };
    recs.forEach(function (r) {
      var t = totalCostOf(r);
      if (t !== null) total += t;
      if (r.isSold) counts.sold++;
      else if (r.isLentOut) counts.lent++;
      else counts.onshelf++;
    });
    $('#stat-count').textContent = String(counts.all);
    $('#side-count-onshelf').textContent = String(counts.onshelf);
    $('#side-count-sold').textContent = String(counts.sold);
    $('#side-count-lent').textContent = String(counts.lent);
    $('#stat-total').textContent = fmtMoney(total);
    $$('.side-menu-btn').forEach(function (b) {
      b.classList.toggle('active', b.dataset.status === state.status);
    });
  }

  function renderChips() {
    var host = $('#platform-filter');
    var counts = {};
    state.records.forEach(function (r) {
      var p = r.platform || 'UNKNOWN';
      counts[p] = (counts[p] || 0) + 1;
    });
    if (state.platform !== 'all' && !counts[state.platform]) state.platform = 'all';
    var entries = Object.keys(counts).map(function (p) { return [p, counts[p]]; });
    entries.sort(function (a, b) {
      return b[1] - a[1] || platformLabel(a[0]).localeCompare(platformLabel(b[0]), 'zh-Hans-CN');
    });
    host.innerHTML = entries.map(function (entry) {
      var p = entry[0];
      var label = platformLabel(p);
      return '<button type="button" class="platform-tile' + (state.platform === p ? ' active' : '') + '" data-platform="' + esc(p) + '" title="' + esc(label) + '（' + entry[1] + ' 张，再次点击取消筛选）" aria-label="' + esc(label) + '">' +
        '<span class="pt-logo">' + esc(platformShort(p)) + '</span><span class="pt-count">' + entry[1] + '</span></button>';
    }).join('');
  }

  function showEmpty(mode) {
    var el = $('#empty');
    el.hidden = false;
    if (mode === 'noresult') {
      $('#empty-title').textContent = '没有找到匹配的游戏盘';
      $('#empty-text').textContent = '换个关键词，或清除平台筛选再试试。';
      $('#empty-sync').hidden = true;
      $('#empty-add').hidden = true;
      $('#empty-clear').hidden = false;
    } else {
      $('#empty-title').textContent = '还没有收藏';
      $('#empty-text').textContent = '第一次使用？可以从 PxPal 同步现有收藏，也可以手动添加一张游戏盘。';
      $('#empty-sync').hidden = false;
      $('#empty-add').hidden = false;
      $('#empty-clear').hidden = true;
    }
  }
  function hideEmpty() { $('#empty').hidden = true; }

  function visibleRecords() {
    var search = state.search.trim().toLowerCase();
    return state.records.filter(function (r) {
      if (state.platform !== 'all' && (r.platform || '') !== state.platform) return false;
      if (state.status === 'sold' && !r.isSold) return false;
      if (state.status === 'lent' && !r.isLentOut) return false;
      if (state.status === 'onshelf' && (r.isSold || r.isLentOut)) return false;
      if (!search) return true;
      return [r.gameName, r.customName, r.gameId, r.platform, platformLabel(r.platform), r.region, regionText(r.region)].some(function (v) {
        return String(v || '').toLowerCase().indexOf(search) >= 0;
      });
    });
  }

  function renderCollection() {
    var collEl = $('#collection');
    var list = visibleRecords();
    var sorters = {
      // 默认按购入日期倒序：最近购买的排在最前，未填写购入日期的排在最后。
      'default': function (a, b) {
        var da = datePart(a.acquisitionDate);
        var db = datePart(b.acquisitionDate);
        if (!da && !db) return 0;
        if (!da) return 1;
        if (!db) return -1;
        return db.localeCompare(da);
      },
      'name-asc': function (a, b) { return String(displayName(a)).localeCompare(String(displayName(b)), 'zh-Hans-CN'); },
      'name-desc': function (a, b) { return String(displayName(b)).localeCompare(String(displayName(a)), 'zh-Hans-CN'); },
      'price-desc': function (a, b) { return priceNum(b) - priceNum(a); },
      'price-asc': function (a, b) { return priceNum(a) - priceNum(b); }
    };
    if (sorters[state.sort]) list = list.slice().sort(sorters[state.sort]);

    var platforms = {};
    state.records.forEach(function (r) { if (r.platform) platforms[r.platform] = true; });
    $('#hero-sub').textContent = '显示 ' + list.length + ' / ' + state.records.length + ' 张 · ' + Object.keys(platforms).length + ' 个平台';
    collEl.className = 'collection ' + (state.view === 'list' ? 'list' : 'grid');
    if (!list.length) {
      collEl.innerHTML = '';
      showEmpty(state.records.length === 0 ? 'empty' : 'noresult');
      return;
    }
    hideEmpty();
    if (state.view === 'list') {
      collEl.innerHTML = list.map(function (r, i) {
        var nm = displayName(r);
        var sub = platformLabel(r.platform) + (r.region ? ' · ' + regionText(r.region) : '');
        var extraParts = [optionLabel('editions', r.gameEdition), optionLabel('completeness', r.completeness), r.acquisitionDate ? fmtDate(r.acquisitionDate) : ''].filter(Boolean);
        return '<article class="list-row" data-id="' + esc(r.id) + '" tabindex="0" role="button" style="--i:' + Math.min(i, 24) + '" aria-label="' + esc(nm) + ' 详情">' +
          coverStageHTML(r, 'list-cover') +
          '<div class="list-meta">' +
          '<strong class="list-name" title="' + esc(nm) + '">' + esc(nm) + '</strong>' +
          '<span class="list-sub">' + esc(sub) + '</span>' +
          (extraParts.length ? '<span class="list-sub list-extra">' + esc(extraParts.join(' · ')) + '</span>' : '') +
          '<span class="list-status"><span>' + esc(listStatusText(r)) + '</span><span>' + esc(listCostText(r)) + '</span></span>' +
          '</div>' +
          '</article>';
      }).join('');
    } else {
      collEl.innerHTML = list.map(function (r, i) {
        var nm = displayName(r);
        var sub = platformLabel(r.platform) + (r.region ? ' · ' + regionText(r.region) : '');
        return '<article class="card" data-id="' + esc(r.id) + '" tabindex="0" role="button" style="--i:' + Math.min(i, 28) + '" aria-label="查看 ' + esc(nm) + ' 的详情">' +
          coverStageHTML(r) +
          '<div class="card-meta">' +
          '<strong class="card-name" title="' + esc(nm) + '">' + esc(nm) + '</strong>' +
          '<span class="card-sub">' + esc(sub) + '</span>' +
          '<span class="card-status"><span>' + esc(statusText(r)) + '</span></span>' +
          '</div>' +
          '</article>';
      }).join('');
    }
  }

  function render() {
    renderStats();
    renderChips();
    renderCollection();
  }

  async function reloadRecords() {
    var data = await api('/api/records');
    state.records = data && Array.isArray(data.records) ? data.records : [];
    if (state.platform !== 'all' && !state.records.some(function (r) { return r.platform === state.platform; })) {
      state.platform = 'all';
    }
    render();
  }
  async function reloadMeta() {
    try {
      var m = await api('/api/meta');
      if (m && typeof m === 'object') {
        Object.keys(META).forEach(function (k) { if (m[k] !== undefined) META[k] = m[k]; });
      }
    } catch (e) { /* 使用内置兜底 META */ }
  }

  // ---------- 弹窗 ----------
  function openModal(html, opts) {
    opts = opts || {};
    closeModal();
    var overlay = document.createElement('div');
    overlay.className = 'overlay';
    overlay.innerHTML = '<div class="modal ' + (opts.size || '') + '" role="dialog" aria-modal="true" tabindex="-1">' + html + '</div>';
    document.body.appendChild(overlay);
    modalEl = overlay;
    overlay.addEventListener('mousedown', function (e) {
      if (e.target === overlay) closeModal();
    });
    $$('[data-close]', overlay).forEach(function (btn) {
      btn.addEventListener('click', function () { closeModal(); });
    });
    var modal = overlay.querySelector('.modal');
    if (modal) {
      setTimeout(function () { try { modal.focus({ preventScroll: true }); } catch (e) { modal.focus(); } }, 30);
    }
    return overlay;
  }
  function closeModal() {
    if (modalEl) {
      modalEl.remove();
      modalEl = null;
    }
  }

  var CLOSE_ICON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18"/></svg>';

  // ---------- 详情 ----------
  var PX_ICONS = {
    check: '<circle cx="12" cy="12" r="9"/><path d="m8 12 2.6 2.6L16 9"/>',
    cart: '<circle cx="9" cy="20" r="1.5"/><circle cx="18" cy="20" r="1.5"/><path d="M2.5 3.5h3l2.4 11.5h11l2-8H6"/>',
    store: '<path d="M4 9h16v11H4z"/><path d="M3 4h18l1 5H2l1-5Z"/>',
    calendar: '<rect x="3" y="5" width="18" height="16" rx="3"/><path d="M8 3v4M16 3v4M3 10h18"/>',
    yen: '<path d="M7 5l5 6 5-6M12 11v9M8 13h8M8 16h8"/>',
    wallet: '<rect x="3" y="6" width="18" height="14" rx="3"/><path d="M3 10h18M16 15h2"/>',
    tag: '<path d="M20 13 11 4H4v7l9 9 7-7Z"/><circle cx="8" cy="8" r="1.2"/>',
    user: '<circle cx="9" cy="8" r="3.2"/><path d="M2.8 20a6.2 6.2 0 0 1 12.4 0"/><path d="M16.5 7.5h4M18.5 5.5v4"/>',
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 10v7M12 7h.01"/>',
    disc: '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="2.6"/>',
    box: '<path d="M4 7.5 12 3l8 4.5v9L12 21l-8-4.5Z"/><path d="m4 7.5 8 4.5 8-4.5M12 12v9"/>',
    doc: '<path d="M6 3h8l4 4v14H6z"/><path d="M14 3v5h5M9 13h6M9 17h6"/>',
    notes: '<path d="M5 4h14v16H5z"/><path d="M8 9h8M8 13h8M8 17h5"/>'
  };

  function pxIcon(name, color) {
    return '<svg class="px-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"' +
      (color ? ' style="color:' + color + '"' : '') + '>' + (PX_ICONS[name] || PX_ICONS.info) + '</svg>';
  }

  function drow(label, value, iconName) {
    if (value === undefined || value === null || value === '') return '';
    return '<div class="px-info-row">' + pxIcon(iconName || 'info') +
      '<span class="l">' + esc(label) + '</span><span class="v">' + esc(value) + '</span></div>';
  }

  function infoCard(title, body) {
    return '<section><div class="px-section-title">' + esc(title) + '</div><div class="px-card">' + body + '</div></section>';
  }

  function conditionColor(value) {
    switch (String(value || '')) {
      case 'BRAND_NEW':
      case 'MINT': return '#32d74b';
      case 'GOOD': return '#ffd60a';
      case 'ACCEPTABLE': return '#ff9f0a';
      case 'POOR':
      case 'MISSING': return '#ff453a';
      default: return 'var(--muted)';
    }
  }

  function condCol(iconName, label, value) {
    var color = conditionColor(value);
    var text = optionLabel('conditions', value, '—');
    var active = value && value !== 'NA';
    return '<div class="px-cond-col">' + pxIcon(iconName, active ? color : 'var(--muted)') +
      '<span class="px-cond-label">' + esc(label) + '</span>' +
      '<strong class="px-cond-val" style="color:' + (active ? color : 'var(--muted)') + '">' + esc(text) + '</strong>' +
      '<span class="px-cond-bar" style="background:' + (active ? color : 'transparent') + '"></span></div>';
  }

  function closeDetail() {
    var panel = $('#detail-panel');
    if (!panel) return;
    panel.hidden = true;
    panel.innerHTML = '';
  }

  function openDetail(rec) {
    var name = displayName(rec);
    var total = totalCostOf(rec);
    var net = netCostOf(rec);
    var cur = rec.priceCurrency || localCur();

    var chips = '';
    if (rec.gameEdition) chips += '<span class="soft-chip">' + esc(optionLabel('editions', rec.gameEdition)) + '</span>';
    chips += '<span class="plat ' + platformClass(rec.platform) + '">' + esc(platformLabel(rec.platform)) + '</span>';
    if (rec.region) chips += '<span class="soft-chip">' + esc(regionText(rec.region)) + '</span>';
    var statusText = rec.isSold ? '已售出' : (rec.isLentOut ? '已外借' : '在架');
    chips += '<span class="soft-chip' + (rec.isSold ? ' sold' : rec.isLentOut ? ' lent' : '') + '">' + statusText + '</span>';

    var buyRows = '';
    buyRows += drow('所有权', optionLabel('ownershipTypes', rec.ownershipType), 'check');
    buyRows += drow('获取方式', optionLabel('acquisitionMethods', rec.acquisitionMethod), 'cart');
    buyRows += drow('获取来源', rec.acquisitionSource || '—', 'store');
    buyRows += drow('购入日期', fmtDate(rec.acquisitionDate), 'calendar');
    if (cur === localCur()) {
      buyRows += drow('购入价格', fmtMoney(numVal(rec.purchasePrice)), 'yen');
    } else {
      buyRows += drow('购入价格', cur + ' ' + (rec.purchasePrice || '—'), 'yen');
      buyRows += drow('本币价格', fmtMoney(numVal(rec.localizedPrice)), 'yen');
    }
    buyRows += drow('附加费用', fmtMoney(numVal(rec.additionalCosts) || 0), 'wallet');
    buyRows += drow('总成本', fmtMoney(total), 'wallet');
    if (rec.isSold) buyRows += drow('净成本', fmtMoney(net), 'wallet');
    buyRows += drow('游戏 ID', rec.gameId || '—', 'tag');

    var condHeader = '<div class="px-cond-header">' +
      '<span class="px-cond-code">' + esc(rec.completeness || '—') + '</span>' +
      '<span class="px-cond-comp">' + esc(optionLabel('completeness', rec.completeness, '—')) + '</span>' +
      '<span class="px-cond-state">' + esc(optionLabel('acquisitionStates', rec.acquisitionState, '')) + '</span>' +
      '</div>';
    var condGrid = '<div class="px-cond-grid">' +
      condCol('disc', '实体版', rec.discCondition) +
      condCol('box', '外盒', rec.boxCondition) +
      condCol('doc', '说明书', rec.manualCondition) +
      '</div>';

    var sections = [infoCard('购入信息', buyRows), infoCard('成色', condHeader + condGrid)];

    if (rec.isLentOut) {
      var lentRows = drow('借给', rec.lentToName || '—', 'user') + drow('借出日期', fmtDate(rec.lentDate), 'calendar');
      sections.push(infoCard('外借信息', lentRows));
    }
    if (rec.isSold) {
      var sCur = rec.soldSelectedCurrency || localCur();
      var soldRows = '';
      soldRows += drow('售出日期', fmtDate(rec.soldDate), 'calendar');
      if (sCur === localCur()) {
        soldRows += drow('售出价格', fmtMoney(numVal(rec.soldPrice)), 'yen');
      } else {
        soldRows += drow('售出价格', sCur + ' ' + (rec.soldPrice || '—'), 'yen');
        soldRows += drow('本币售出价', fmtMoney(numVal(rec.soldLocalizedPrice)), 'yen');
      }
      soldRows += drow('售给', rec.soldTo, 'user') + drow('售出备注', rec.soldNotes, 'notes');
      sections.push(infoCard('售出信息', soldRows));
    }
    var bonusVals = Array.isArray(rec.bonusItems) ? rec.bonusItems : [];
    if (bonusVals.length || rec.bonusNotes) {
      var bonusHtml = '';
      if (bonusVals.length) {
        bonusHtml += '<div class="bonus-chips">' + bonusVals.map(function (b) {
          return '<span class="soft-chip">' + esc(optionLabel('bonusItems', b)) + '</span>';
        }).join('') + '</div>';
      }
      if (rec.bonusNotes) bonusHtml += '<div class="notes-body">' + esc(rec.bonusNotes) + '</div>';
      sections.push(infoCard('外置特典', bonusHtml));
    }
    if (rec.locationNotes) sections.push(infoCard('存放位置', '<div class="notes-body">' + esc(rec.locationNotes) + '</div>'));
    if (rec.collectorNotes) sections.push(infoCard('收藏备注', '<div class="notes-body">' + esc(rec.collectorNotes) + '</div>'));
    if (rec.acquisitionNotes) sections.push(infoCard('获取备注', '<div class="notes-body">' + esc(rec.acquisitionNotes) + '</div>'));

    var subName = rec.customName && rec.customName !== rec.gameName ? '<div class="detail-orig">' + esc(rec.gameName) + '</div>' : '';
    var stats = '<div class="px-stats">' +
      '<div class="px-stat"><div class="v cost">' + esc(fmtMoney(total)) + '</div><div class="l">总成本</div></div>' +
      '<div class="px-stat-div"></div>' +
      '<div class="px-stat"><div class="v cond">' + esc(optionLabel('conditions', rec.discCondition, '—')) + '</div><div class="l">成色</div></div>' +
      '<div class="px-stat-div"></div>' +
      '<div class="px-stat"><div class="v comp">' + esc(optionLabel('completeness', rec.completeness, '—')) + '</div><div class="l">完整度</div></div>' +
      '</div>';

    var panel = $('#detail-panel');
    if (!panel) return;
    panel.innerHTML =
      '<div class="detail-toolbar">' +
      '<button type="button" class="round-btn" id="detail-back" title="返回" aria-label="返回"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m15 18-6-6 6-6"/></svg></button>' +
      '<span class="panel-caption">详情</span>' +
      '<div class="detail-toolbar-spacer"></div>' +
      '<button type="button" class="round-btn" id="detail-edit" title="编辑" aria-label="编辑"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 20h4L19 9l-4-4L4 16v4Z"/><path d="m13.5 6.5 4 4"/></svg></button>' +
      '<div class="dropdown">' +
      '<button type="button" class="round-btn" id="detail-more" title="更多" aria-label="更多"><svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><circle cx="5" cy="12" r="1.5"/><circle cx="12" cy="12" r="1.5"/><circle cx="19" cy="12" r="1.5"/></svg></button>' +
      '<div class="menu glass" id="detail-menu" hidden>' +
      '<button type="button" id="detail-delete"><b>删除游戏盘</b><span>从本地收藏移除</span></button>' +
      '</div>' +
      '</div>' +
      '</div>' +
      '<div class="detail-scroll">' +
      '<div class="px-detail">' +
      '<div class="px-hero">' +
      '<div class="detail-cover">' + coverStageHTML(rec, 'detail-stage') + '</div>' +
      '<h3 class="px-title">' + esc(name) + '</h3>' + subName +
      '<div class="px-chips">' + chips + '</div>' +
      '</div>' +
      stats +
      '<div class="px-sections">' + sections.join('') + '</div>' +
      '</div>' +
      '</div>';
    panel.hidden = false;
    var scrollEl = $('.detail-scroll', panel);
    if (scrollEl) scrollEl.scrollTop = 0;

    $('#detail-back', panel).addEventListener('click', closeDetail);
    $('#detail-edit', panel).addEventListener('click', function () { closeDetail(); openEdit(rec); });
    var moreBtn = $('#detail-more', panel);
    var menu = $('#detail-menu', panel);
    moreBtn.addEventListener('click', function (e) {
      e.stopPropagation();
      menu.hidden = !menu.hidden;
    });
    $('#detail-delete', panel).addEventListener('click', function () { closeDetail(); openDelete(rec); });
  }

  // ---------- 添加游戏盘：可选搜索游戏库（直连 IGDB / 通过 PxPal） ----------
  async function openAddSearch() {
    var savedUrl = await loadPxPalBaseUrl();
    var savedPin = '';
    var igdbId = '';
    var igdbSecret = '';
    var igdbProxy = '';

    // 直连 IGDB 设置保存在数据目录的 pxpal-config.json（和窗口大小同一个文件）
    try {
      var cfg = await api('/api/igdb/config');
      if (cfg) {
        igdbId = cfg.clientId || '';
        igdbSecret = cfg.clientSecret || '';
        igdbProxy = cfg.proxy || '';
      }
    } catch (eCfg) { /* ignore */ }

    // 迁移旧版本存在 localStorage 的 IGDB 设置（仅当配置文件里还没有 IGDB 设置时）
    try {
      var oldId = localStorage.getItem('pxpal_igdb_id') || '';
      var oldSecret = localStorage.getItem('pxpal_igdb_secret') || '';
      var oldProxy = localStorage.getItem('pxpal_igdb_proxy') || '';
      if (!igdbId && !igdbSecret && !igdbProxy && (oldId || oldSecret || oldProxy)) {
        igdbId = oldId; igdbSecret = oldSecret; igdbProxy = oldProxy;
        await api('/api/igdb/config', { method: 'POST', body: JSON.stringify({ clientId: igdbId, clientSecret: igdbSecret, proxy: igdbProxy }) });
      }
      localStorage.removeItem('pxpal_igdb_id');
      localStorage.removeItem('pxpal_igdb_secret');
      localStorage.removeItem('pxpal_igdb_proxy');
      localStorage.removeItem('pxpal_igdb_remember');
    } catch (eMigrate) { /* ignore */ }
    savedPin = getSessionPin(savedUrl);
    var proxyParts = splitProxy(igdbProxy);
    var proxyType = proxyParts.type;
    var proxyAddr = proxyParts.addr;
    // IGDB 凭据为空且有本次运行记住的 PIN 时，直接默认切到「通过 PxPal」并自动连接
    var initialMode = (savedPin && !(igdbId && igdbSecret)) ? 'pxpal' : 'igdb';
    var overlay = openModal(
      '<div class="modal-head"><h3>搜索游戏库（可选）</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<div class="gs-search-row">' +
      '<div class="search glass"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="10.8" cy="10.8" r="6.6"/><path d="m15.7 15.7 4.3 4.3"/></svg>' +
      '<input id="gs-q" type="text" placeholder="搜索游戏名称，例如：Astro Bot" autocomplete="off" spellcheck="false"><button id="gs-clear" class="clear" type="button" aria-label="清空" hidden>×</button></div>' +
      '<button class="btn primary" id="gs-go" type="button">搜索</button>' +
      '</div>' +
      '<div class="gs-mode" role="tablist" aria-label="游戏库搜索方式">' +
      '<button type="button" class="gs-mode-btn' + (initialMode === 'igdb' ? ' active' : '') + '" data-gs-mode="igdb">直连 IGDB</button>' +
      '<button type="button" class="gs-mode-btn' + (initialMode === 'pxpal' ? ' active' : '') + '" data-gs-mode="pxpal">通过 PxPal</button>' +
      '</div>' +
      '<div id="gs-igdb" class="gs-connect" hidden>' +
      '<p class="form-hint">不经过 PxPal，直接搜索 IGDB 游戏库。需要 Twitch 应用凭据：在 <b>dev.twitch.tv</b> 创建应用后可获得 Client ID 和 Client Secret。</p>' +
      '<div class="row2">' +
      '<div class="field"><label for="gs-igdb-id">IGDB Client ID</label><input class="input" id="gs-igdb-id" autocomplete="off" placeholder="Twitch Client ID" value="' + esc(igdbId) + '"></div>' +
      '<div class="field"><label for="gs-igdb-secret">IGDB Client Secret</label><input class="input" id="gs-igdb-secret" type="password" autocomplete="new-password" placeholder="Twitch Client Secret" value="' + esc(igdbSecret) + '"></div>' +
      '</div>' +
      '<div class="row2">' +
      '<div class="field"><label for="gs-igdb-proxy-type">代理协议</label><select class="input" id="gs-igdb-proxy-type"><option value="socks5"' + (proxyType === 'socks5' ? ' selected' : '') + '>SOCKS5</option><option value="http"' + (proxyType === 'http' ? ' selected' : '') + '>HTTP</option></select></div>' +
      '<div class="field"><label for="gs-igdb-proxy">代理地址和端口</label><input class="input" id="gs-igdb-proxy" autocomplete="off" placeholder="' + (proxyType === 'http' ? '127.0.0.1:7890' : '127.0.0.1:1080') + '" value="' + esc(proxyAddr) + '"></div>' +
      '</div>' +
      '<p class="form-hint" style="margin:-4px 0 2px">大陆网络访问 Twitch / IGDB 失败时填写本地代理：如 v2ray 选 SOCKS5 + 127.0.0.1:1080；留空则使用环境变量 HTTPS_PROXY。</p>' +
      '<p class="form-hint" style="margin:0">IGDB 凭据与代理会保存到本机数据目录的 <code>pxpal-config.json</code>。</p>' +
      '<div class="gs-connect-actions"><button class="btn" id="gs-igdb-test" type="button">测试代理</button><button class="btn primary" id="gs-igdb-btn" type="button">直连 IGDB 并搜索</button></div>' +
      '</div>' +
      '<div id="gs-connect" class="gs-connect" hidden>' +
      '<p class="form-hint">通过 PxPal 搜索游戏库（需要 PxPal 地址和登录 PIN）：</p>' +
      '<div class="row2">' +
      '<div class="field"><label for="gs-url">PxPal 地址</label><input class="input" id="gs-url" placeholder="http://192.168.x.x:8080" value="' + esc(savedUrl) + '"></div>' +
      '<div class="field"><label for="gs-pin">登录 PIN</label><input class="input" id="gs-pin" type="text" inputmode="numeric" maxlength="12" placeholder="PxPal 登录 PIN" value="' + esc(savedPin) + '" autocomplete="off"></div>' +
      '</div>' +
      '<div class="gs-connect-actions"><button class="btn primary" id="gs-connect-btn" type="button">连接 PxPal 并搜索</button></div>' +
      '</div>' +
      '<div id="gs-status" class="gs-status">输入游戏名称搜索；可直连 IGDB、通过 PxPal，或手动填写。</div>' +
      '<div id="gs-results" class="gs-results"></div>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" id="gs-manual">不搜索，手动填写</button>' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '</div>',
      { size: 'narrow' }
    );
    var qInput = $('#gs-q', overlay);
    var clearBtn = $('#gs-clear', overlay);
    var goBtn = $('#gs-go', overlay);
    var igdbEl = $('#gs-igdb', overlay);
    var connectEl = $('#gs-connect', overlay);
    var igdbIdInput = $('#gs-igdb-id', overlay);
    var igdbSecretInput = $('#gs-igdb-secret', overlay);
    var igdbProxyTypeEl = $('#gs-igdb-proxy-type', overlay);
    var igdbProxyInput = $('#gs-igdb-proxy', overlay);
    var igdbBtn = $('#gs-igdb-btn', overlay);
    var igdbTestBtn = $('#gs-igdb-test', overlay);
    var urlInput = $('#gs-url', overlay);
    var pinInput = $('#gs-pin', overlay);
    var connectBtn = $('#gs-connect-btn', overlay);
    var statusEl = $('#gs-status', overlay);
    var resultsEl = $('#gs-results', overlay);
    var games = [];
    var timer = null;
    var lastQ = '';
    var seq = 0;
    var mode = initialMode;
    var pxpalConnected = false;
    var pxpalAutoTried = false;
    var HINT = '输入游戏名称搜索；可直连 IGDB、通过 PxPal，或手动填写。';

    function setStatus(msg, kind) {
      statusEl.textContent = msg || '';
      statusEl.className = 'gs-status' + (kind ? ' ' + kind : '');
    }
    function showPanel(show) {
      igdbEl.hidden = !(show && mode === 'igdb');
      connectEl.hidden = !(show && mode === 'pxpal');
    }
    function igdbCredsFilled() {
      return !!(igdbIdInput.value.trim() && igdbSecretInput.value.trim());
    }
    function renderGames(list, q) {
      games = list;
      if (!list.length) {
        resultsEl.innerHTML = '';
        setStatus('没有找到匹配「' + q + '」的游戏，可以换个关键词，或手动填写。');
        return;
      }
      setStatus('找到 ' + list.length + ' 个结果，点击选择：');
      resultsEl.innerHTML = list.map(function (g, i) {
        var plats = Array.isArray(g.platforms) ? g.platforms.filter(Boolean).slice(0, 3) : [];
        var sub = [g.year, plats.join(' / ')].filter(Boolean).join(' · ');
        return '<button type="button" class="gs-item" data-i="' + i + '">' +
          coverStageHTML({ gameName: g.name || '', cover: g.coverUrl || '' }, 'gs-cover') +
          '<span class="gs-item-main"><span class="gs-item-name">' + esc(g.name || '(未命名)') + '</span><span class="gs-item-sub">' + esc(sub || '暂无平台信息') + '</span></span>' +
          '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9.5 5.5 6.5 6.5-6.5 6.5"/></svg>' +
          '</button>';
      }).join('');
    }
    function setMode(nextMode) {
      mode = nextMode === 'pxpal' ? 'pxpal' : 'igdb';
      $$('.gs-mode-btn', overlay).forEach(function (b) {
        b.classList.toggle('active', b.dataset.gsMode === mode);
      });
      lastQ = '';
      games = [];
      resultsEl.innerHTML = '';
      seq++;
      if (mode === 'pxpal' && pxpalConnected) {
        showPanel(false);
        setStatus('已连接 PxPal 游戏库，输入游戏名称开始搜索。');
      } else {
        showPanel(true);
        if (mode === 'igdb') {
          setStatus('直连 IGDB：请填写 Twitch Client ID / Client Secret；也可以切换到「通过 PxPal」或手动填写。');
        } else {
          setStatus('通过 PxPal 搜索：请填写 PxPal 地址和 PIN 后点击「连接 PxPal 并搜索」；也可以手动填写。');
          if (savedPin && !igdbCredsFilled() && !pxpalAutoTried) {
            pxpalAutoTried = true;
            setTimeout(connectPxPal, 80);
          }
        }
      }
      qInput.focus();
    }
    async function doSearch(force) {
      var q = qInput.value.trim();
      clearBtn.hidden = !q;
      if (!q) {
        games = [];
        resultsEl.innerHTML = '';
        lastQ = '';
        if (force) {
          setStatus('请先输入要搜索的游戏名称，再点击搜索。', 'warn');
          qInput.focus();
        } else {
          setStatus(HINT);
        }
        return;
      }
      if (!force && q === lastQ) return;
      if (mode === 'igdb') {
        var id = igdbIdInput.value.trim();
        var secret = igdbSecretInput.value.trim();
        var proxy = composeProxy(igdbProxyTypeEl.value, igdbProxyInput.value.trim());
        if (!force && (!id || !secret)) return;
        try {
          await api('/api/igdb/config', { method: 'POST', body: JSON.stringify({ clientId: id, clientSecret: secret, proxy: proxy }) });
        } catch (eCfg) { /* 配置保存失败不阻断搜索 */ }
        var mySeq = ++seq;
        setStatus('正在连接 Twitch / IGDB…');
        resultsEl.innerHTML = '';
        try {
          var res = await api('/api/igdb/search', { method: 'POST', body: JSON.stringify({ q: q, clientId: id, clientSecret: secret, proxy: proxy }) });
          if (mySeq !== seq) return;
          lastQ = q;
          showPanel(false);
          renderGames(Array.isArray(res && res.games) ? res.games : [], q);
        } catch (err) {
          if (mySeq !== seq) return;
          lastQ = '';
          games = [];
          resultsEl.innerHTML = '';
          showPanel(true);
          setStatus((err && err.message) || 'IGDB 搜索失败', (err && err.code === 'igdb-not-configured') ? 'warn' : 'error');
        }
        return;
      }
      var mySeq2 = ++seq;
      setStatus('正在搜索…');
      resultsEl.innerHTML = '';
      try {
        var res2 = await api('/api/remote/search?q=' + encodeURIComponent(q));
        if (mySeq2 !== seq) return;
        lastQ = q;
        showPanel(false);
        renderGames(Array.isArray(res2 && res2.games) ? res2.games : [], q);
      } catch (err) {
        if (mySeq2 !== seq) return;
        lastQ = '';
        games = [];
        resultsEl.innerHTML = '';
        if (err && (err.code === 'not-connected' || err.code === 'auth-expired')) {
          if (err.code === 'auth-expired') {
            clearSessionPin(savedUrl);
            if (pinInput) pinInput.value = '';
            pxpalConnected = false;
          }
          showPanel(true);
          setStatus((err.message || '请先连接 PxPal 游戏库'), 'warn');
        } else {
          if (err && err.code === 'network') showPanel(true);
          setStatus((err && err.message) || '搜索失败', 'error');
        }
      }
    }

    qInput.addEventListener('input', function () {
      clearBtn.hidden = !qInput.value;
      clearTimeout(timer);
      timer = setTimeout(function () { doSearch(false); }, 450);
    });
    qInput.addEventListener('keydown', function (e) {
      if (e.key === 'Enter') {
        e.preventDefault();
        clearTimeout(timer);
        doSearch(true);
      }
    });
    clearBtn.addEventListener('click', function () {
      qInput.value = '';
      clearBtn.hidden = true;
      lastQ = '';
      games = [];
      resultsEl.innerHTML = '';
      setStatus(HINT);
      qInput.focus();
    });
    goBtn.addEventListener('click', function () {
      clearTimeout(timer);
      doSearch(true);
    });
    $$('.gs-mode-btn', overlay).forEach(function (btn) {
      btn.addEventListener('click', function () { setMode(btn.dataset.gsMode); });
    });
    igdbProxyTypeEl.addEventListener('change', function () {
      igdbProxyInput.placeholder = igdbProxyTypeEl.value === 'http' ? '127.0.0.1:7890' : '127.0.0.1:1080';
    });
    igdbBtn.addEventListener('click', function () {
      clearTimeout(timer);
      doSearch(true);
    });
    igdbTestBtn.addEventListener('click', async function () {
      clearTimeout(timer);
      var proxy = composeProxy(igdbProxyTypeEl.value, igdbProxyInput.value.trim());
      var id = igdbIdInput.value.trim();
      var secret = igdbSecretInput.value.trim();
      try {
        await api('/api/igdb/config', { method: 'POST', body: JSON.stringify({ clientId: id, clientSecret: secret, proxy: proxy }) });
      } catch (eCfg) { /* 配置保存失败不阻断测试 */ }
      igdbTestBtn.disabled = true;
      setStatus('正在测试代理 / 连接 Twitch 和 IGDB…');
      try {
        var res = await api('/api/igdb/test', { method: 'POST', body: JSON.stringify({ proxy: proxy, clientId: id, clientSecret: secret }) });
        var msg = '连接测试通过：id.twitch.tv（HTTP ' + res.twitchStatus + '）、api.igdb.com（HTTP ' + res.igdbStatus + '）';
        msg += res.authTested ? '；Twitch 授权成功。' : '；未填写完整凭据，仅测试了代理 / 网络连通性。';
        setStatus(msg, 'ok');
      } catch (err) {
        setStatus((err && err.message) || '代理测试失败', 'error');
      }
      igdbTestBtn.disabled = false;
    });
    async function connectPxPal() {
      if (connectBtn.disabled) return;
      clearTimeout(timer);
      var base = urlInput.value.trim();
      var pin = pinInput.value.trim();
      if (!base) { setStatus('请填写 PxPal 地址', 'error'); urlInput.focus(); return; }
      if (!pin) { setStatus('请填写 PxPal 登录 PIN', 'error'); pinInput.focus(); return; }
      connectBtn.disabled = true;
      connectBtn.textContent = '连接中…';
      try {
        await api('/api/remote/login', { method: 'POST', body: JSON.stringify({ baseUrl: base, pin: pin }) });
        setSessionPin(base, pin);
        await savePxPalBaseUrl(base);
        refreshAvatar();
        connectBtn.disabled = false;
        connectBtn.textContent = '连接 PxPal 并搜索';
        pxpalConnected = true;
        showPanel(false);
        var q = qInput.value.trim();
        if (q) await doSearch(true);
        else setStatus('已连接 PxPal 游戏库，输入游戏名称开始搜索。');
      } catch (err) {
        if (isPinAuthError(err)) clearSessionPin(base);
        pxpalConnected = false;
        setStatus((err && err.message) || '连接失败', 'error');
        connectBtn.disabled = false;
        connectBtn.textContent = '连接 PxPal 并搜索';
      }
    }
    connectBtn.addEventListener('click', connectPxPal);
    resultsEl.addEventListener('click', function (e) {
      var btn = e.target.closest('.gs-item');
      if (!btn) return;
      var g = games[parseInt(btn.dataset.i, 10)];
      if (!g) return;
      var pvs = Array.isArray(g.platformValues) ? g.platformValues.filter(Boolean) : [];
      closeModal();
      openEdit(null, {
        gameId: g.id != null ? String(g.id) : '',
        gameName: g.name || '',
        gameIconUrl: g.coverUrl || '',
        platforms: pvs,
        fromSearch: true
      });
    });
    $('#gs-manual', overlay).addEventListener('click', function () {
      closeModal();
      openEdit(null);
    });
    setTimeout(function () { try { qInput.focus({ preventScroll: true }); } catch (e) { qInput.focus(); } }, 60);
    if (initialMode === 'pxpal') {
      setMode('pxpal');
    } else if (igdbId && igdbSecret) {
      showPanel(false);
      setStatus('已记住 IGDB 凭据，输入游戏名称开始搜索；也可以手动填写。');
    } else {
      showPanel(true);
      setStatus('直连 IGDB：请填写 Twitch Client ID / Client Secret；也可以切换到「通过 PxPal」或手动填写。');
    }
  }

  // ---------- 添加 / 编辑（字段参照 PxPal 添加实体盘表单） ----------
  function defaultFormRecord() {
    return {
      gameId: '', gameName: '', gameIconUrl: '', customName: '', platform: '',
      gameEdition: 'STANDARD', ownershipType: 'OWNED', acquisitionState: 'USED', completeness: 'CIB', region: 'HONG_KONG',
      discCondition: 'MINT', boxCondition: 'MINT', manualCondition: 'NA',
      acquisitionMethod: 'PURCHASE', acquisitionSource: '', acquisitionDate: todayStr(),
      priceCurrency: localCur(), purchasePrice: '', localizedPrice: '', additionalCosts: '0',
      isSold: false, soldDate: '', soldPrice: '', soldSelectedCurrency: localCur(), soldLocalizedPrice: '', soldTo: '', soldNotes: '',
      isLentOut: false, lentToName: '', lentDate: '',
      bonusItems: [], bonusNotes: '', collectorNotes: '', acquisitionNotes: '', locationNotes: ''
    };
  }
  function recordForForm(rec) {
    var d = defaultFormRecord();
    if (!rec) return d;
    Object.keys(d).forEach(function (k) {
      if (Object.prototype.hasOwnProperty.call(rec, k) && rec[k] !== undefined && rec[k] !== null) {
        d[k] = rec[k];
      }
    });
    d.bonusItems = Array.isArray(rec.bonusItems) ? rec.bonusItems.slice() : [];
    d.acquisitionDate = datePart(rec.acquisitionDate);
    d.soldDate = datePart(rec.soldDate);
    d.lentDate = datePart(rec.lentDate);
    d.priceCurrency = rec.priceCurrency || localCur();
    d.soldSelectedCurrency = rec.soldSelectedCurrency || rec.priceCurrency || localCur();
    if (rec.additionalCosts === undefined || rec.additionalCosts === null || rec.additionalCosts === '') d.additionalCosts = '0';
    return d;
  }

  function openEdit(rec, prefill) {
    var isNew = !rec;
    prefill = prefill || {};
    var fromSearch = !!(isNew && prefill.fromSearch);
    var gamePlatforms = Array.isArray(prefill.platforms) && prefill.platforms.length ? prefill.platforms.slice() : null;
    var cur;
    if (rec) {
      cur = recordForForm(rec);
    } else {
      cur = defaultFormRecord();
      cur.gameId = prefill.gameId || '';
      cur.gameName = prefill.gameName || '';
      cur.gameIconUrl = prefill.gameIconUrl || '';
      cur.platform = (gamePlatforms && gamePlatforms[0]) || 'PS5';
    }
    var lc = localCur();
    var bonusSet = {};
    (cur.bonusItems || []).forEach(function (b) { bonusSet[b] = true; });

    var pickedHTML = fromSearch
      ? '<div class="game-picked">' + coverStageHTML({ gameName: cur.gameName, cover: cur.gameIconUrl }, 'picked-cover') +
        '<div class="game-picked-main"><div class="game-picked-name">' + esc(cur.gameName) + '</div>' +
        '<div class="game-picked-sub">来自 PxPal 游戏库' + (cur.platform ? ' · ' + esc(platformLabel(cur.platform)) : '') + '</div></div></div>'
      : '';
    var bonusChips = metaList('bonusItems').map(function (o) {
      return '<button type="button" class="bonus-chip' + (bonusSet[o.value] ? ' on' : '') + '" data-bonus="' + esc(o.value) + '">' + esc(o.label || o.value) + '</button>';
    }).join('');

    var overlay = openModal(
      '<div class="modal-head"><h3>' + (isNew ? '添加游戏盘' : '编辑游戏盘') + '</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<form class="form-grid" id="record-form" novalidate autocomplete="off">' +
      pickedHTML +
      '<section class="form-section">' +
      '<div class="form-section-title">基本信息</div>' +
      '<div class="form-grid">' +
      '<div class="field"><label for="f-name">游戏名称<span class="req">*</span></label><input class="input" id="f-name" maxlength="200" placeholder="例如：Astro Bot" value="' + esc(cur.gameName) + '" required></div>' +
      '<div class="field"><label for="f-custom">自定义名称</label><input class="input" id="f-custom" maxlength="200" placeholder="可选；显示在列表与详情标题上" value="' + esc(cur.customName) + '"></div>' +
      '<div class="row2">' +
      '<div class="field"><label for="f-platform">平台<span class="req">*</span></label><select class="input" id="f-platform">' + platformsOptionsHtml(cur.platform, gamePlatforms) + '</select></div>' +
      '<div class="field"><label for="f-edition">版本</label><select class="input" id="f-edition">' + optionsHtml('editions', cur.gameEdition) + '</select></div>' +
      '</div>' +
      '<div class="row2">' +
      '<div class="field"><label for="f-region">地区</label><select class="input" id="f-region">' + optionsHtml('regions', cur.region) + '</select></div>' +
      '<div class="field"><label for="f-ownership">所有权</label><select class="input" id="f-ownership">' + optionsHtml('ownershipTypes', cur.ownershipType) + '</select></div>' +
      '</div>' +
      '<div class="row2">' +
      '<div class="field"><label for="f-acqstate">获取状态</label><select class="input" id="f-acqstate">' + optionsHtml('acquisitionStates', cur.acquisitionState) + '</select></div>' +
      '<div class="field"><label for="f-completeness">完整度</label><select class="input" id="f-completeness">' + optionsHtml('completeness', cur.completeness) + '</select></div>' +
      '</div>' +
      '</div>' +
      '</section>' +
      '<section class="form-section">' +
      '<div class="form-section-title">成色</div>' +
      '<div class="form-grid row3">' +
      '<div class="field"><label for="f-disc">光盘成色</label><select class="input" id="f-disc">' + optionsHtml('conditions', cur.discCondition) + '</select></div>' +
      '<div class="field"><label for="f-box">外盒成色</label><select class="input" id="f-box">' + optionsHtml('conditions', cur.boxCondition) + '</select></div>' +
      '<div class="field"><label for="f-manual">说明书成色</label><select class="input" id="f-manual">' + optionsHtml('conditions', cur.manualCondition) + '</select></div>' +
      '</div>' +
      '</section>' +
      '<section class="form-section">' +
      '<div class="form-section-title">购入信息</div>' +
      '<div class="form-grid">' +
      '<div class="row2">' +
      '<div class="field"><label for="f-method">获取方式</label><select class="input" id="f-method">' + optionsHtml('acquisitionMethods', cur.acquisitionMethod) + '</select></div>' +
      '<div class="field"><label for="f-source">获取来源</label><input class="input" id="f-source" maxlength="120" placeholder="可选，如：PDD、淘宝…" value="' + esc(cur.acquisitionSource) + '"></div>' +
      '</div>' +
      '<div class="field"><label for="f-acqdate">购入日期</label><input class="input" id="f-acqdate" type="date" value="' + esc(datePart(cur.acquisitionDate)) + '"></div>' +
      '<div class="row3">' +
      '<div class="field"><label for="f-price">购入价格<span class="req">*</span></label><input class="input" id="f-price" inputmode="decimal" placeholder="例如：298" value="' + esc(cur.purchasePrice) + '" required></div>' +
      '<div class="field"><label for="f-currency">币种</label><select class="input" id="f-currency">' + stringsOptionsHtml(META.currencies || ['CNY'], cur.priceCurrency) + '</select></div>' +
      '<div class="field" id="f-localized-wrap"><label for="f-localized">本币价格（' + esc(lc) + '）<span class="req">*</span></label><input class="input" id="f-localized" inputmode="decimal" placeholder="非本币时必填" value="' + esc(cur.localizedPrice) + '"></div>' +
      '</div>' +
      '<div class="field"><label for="f-additional">附加费用（' + esc(lc) + '）</label><input class="input" id="f-additional" inputmode="decimal" placeholder="0" value="' + esc(cur.additionalCosts) + '"></div>' +
      '</div>' +
      '</section>' +
      '<section class="form-section">' +
      '<div class="form-section-title">存放位置</div>' +
      '<div class="field"><label for="f-location">位置备注</label><input class="input" id="f-location" maxlength="200" placeholder="可选，如：书柜第二层" value="' + esc(cur.locationNotes) + '"></div>' +
      '</section>' +
      '<section class="form-section">' +
      '<div class="form-section-title">外置特典</div>' +
      '<div class="bonus-picker" id="f-bonus">' + bonusChips + '</div>' +
      '<div class="field"><label for="f-bonusnotes">特典备注</label><input class="input" id="f-bonusnotes" maxlength="300" placeholder="可选" value="' + esc(cur.bonusNotes) + '"></div>' +
      '</section>' +
      '<section class="form-section">' +
      '<label class="check switch-line"><input type="checkbox" id="f-lent"' + (cur.isLentOut ? ' checked' : '') + '> <span>已外借</span></label>' +
      '<div class="form-grid conditional" id="f-lent-box" hidden>' +
      '<div class="row2">' +
      '<div class="field"><label for="f-lentto">借给谁<span class="req">*</span></label><input class="input" id="f-lentto" maxlength="120" placeholder="例如：朋友的名字" value="' + esc(cur.lentToName) + '"></div>' +
      '<div class="field"><label for="f-lentdate">借出日期</label><input class="input" id="f-lentdate" type="date" value="' + esc(datePart(cur.lentDate)) + '"></div>' +
      '</div>' +
      '</div>' +
      '</section>' +
      '<section class="form-section">' +
      '<label class="check switch-line"><input type="checkbox" id="f-sold"' + (cur.isSold ? ' checked' : '') + '> <span>已售出</span></label>' +
      '<div class="form-grid conditional" id="f-sold-box" hidden>' +
      '<div class="row2">' +
      '<div class="field"><label for="f-solddate">售出日期</label><input class="input" id="f-solddate" type="date" value="' + esc(datePart(cur.soldDate)) + '"></div>' +
      '<div class="field"><label for="f-soldto">售给</label><input class="input" id="f-soldto" maxlength="120" placeholder="可选" value="' + esc(cur.soldTo) + '"></div>' +
      '</div>' +
      '<div class="row3">' +
      '<div class="field"><label for="f-soldprice">售出价格</label><input class="input" id="f-soldprice" inputmode="decimal" placeholder="0" value="' + esc(cur.soldPrice) + '"></div>' +
      '<div class="field"><label for="f-soldcurrency">售出币种</label><select class="input" id="f-soldcurrency">' + stringsOptionsHtml(META.currencies || ['CNY'], cur.soldSelectedCurrency) + '</select></div>' +
      '<div class="field" id="f-soldlocalized-wrap"><label for="f-soldlocalized">本币售出价（' + esc(lc) + '）</label><input class="input" id="f-soldlocalized" inputmode="decimal" placeholder="非本币时建议填写" value="' + esc(cur.soldLocalizedPrice) + '"></div>' +
      '</div>' +
      '<div class="field"><label for="f-soldnotes">售出备注</label><input class="input" id="f-soldnotes" maxlength="300" placeholder="可选" value="' + esc(cur.soldNotes) + '"></div>' +
      '</div>' +
      '</section>' +
      '<section class="form-section">' +
      '<div class="form-section-title">备注</div>' +
      '<div class="field"><label for="f-collector">收藏备注</label><textarea class="input textarea" id="f-collector" rows="2" maxlength="1000" placeholder="可选">' + esc(cur.collectorNotes) + '</textarea></div>' +
      '<div class="field"><label for="f-acqnotes">获取备注</label><textarea class="input textarea" id="f-acqnotes" rows="2" maxlength="1000" placeholder="可选">' + esc(cur.acquisitionNotes) + '</textarea></div>' +
      '</section>' +
      '<section class="form-section">' +
      '<div class="form-section-title">其它</div>' +
      '<div class="row2">' +
      '<div class="field"><label for="f-gid">游戏 ID</label><input class="input" id="f-gid" maxlength="64" placeholder="从游戏库选择后带入，可手动补充" value="' + esc(cur.gameId) + '"></div>' +
      '<div class="field"><label for="f-icon">封面地址</label><input class="input" id="f-icon" placeholder="可选，图片 URL（https://…）" value="' + esc(cur.gameIconUrl) + '"></div>' +
      '</div>' +
      '</section>' +
      '<p class="form-hint">带 <span class="req">*</span> 的为新增到 PxPal 的必需数据；购买价格以原币填写，非 ' + esc(lc) + ' 时还需填本币价格。其余字段与 PxPal 添加表单一致，用于本地详情与同步。</p>' +
      '<p class="form-error" id="form-error" role="alert"></p>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="submit" class="btn primary" id="form-save">' + (isNew ? '添加' : '保存') + '</button>' +
      '</div>' +
      '</form>',
      { size: 'medium' }
    );
    var form = $('#record-form', overlay);
    var errEl = $('#form-error', overlay);
    var nameInput = $('#f-name', overlay);
    var currencyEl = $('#f-currency', overlay);
    var soldCurrencyEl = $('#f-soldcurrency', overlay);
    var lentEl = $('#f-lent', overlay);
    var soldEl = $('#f-sold', overlay);
    var bonusBox = $('#f-bonus', overlay);

    function updateMoneyVisibility() {
      $('#f-localized-wrap', overlay).hidden = currencyEl.value === lc;
      $('#f-soldlocalized-wrap', overlay).hidden = soldCurrencyEl.value === lc;
    }
    function updateConditional() {
      $('#f-lent-box', overlay).hidden = !lentEl.checked;
      $('#f-sold-box', overlay).hidden = !soldEl.checked;
      updateMoneyVisibility();
    }
    currencyEl.addEventListener('change', updateMoneyVisibility);
    soldCurrencyEl.addEventListener('change', updateMoneyVisibility);
    lentEl.addEventListener('change', updateConditional);
    soldEl.addEventListener('change', updateConditional);
    bonusBox.addEventListener('click', function (e) {
      var b = e.target.closest('.bonus-chip');
      if (!b) return;
      var v = b.dataset.bonus;
      if (bonusSet[v]) { delete bonusSet[v]; b.classList.remove('on'); }
      else { bonusSet[v] = true; b.classList.add('on'); }
    });
    updateConditional();
    setTimeout(function () { try { nameInput.focus({ preventScroll: true }); } catch (e) { nameInput.focus(); } }, 60);

    form.addEventListener('submit', async function (e) {
      e.preventDefault();
      function val(id) { return $(id, overlay).value.trim(); }
      var currency = currencyEl.value;
      var soldCurrency = soldCurrencyEl.value;
      var isLent = lentEl.checked;
      var isSold = soldEl.checked;
      var payload = {
        gameId: val('#f-gid'),
        gameName: val('#f-name'),
        customName: val('#f-custom'),
        gameIconUrl: val('#f-icon'),
        platform: $('#f-platform', overlay).value,
        gameEdition: $('#f-edition', overlay).value,
        region: $('#f-region', overlay).value,
        ownershipType: $('#f-ownership', overlay).value,
        acquisitionState: $('#f-acqstate', overlay).value,
        completeness: $('#f-completeness', overlay).value,
        discCondition: $('#f-disc', overlay).value,
        boxCondition: $('#f-box', overlay).value,
        manualCondition: $('#f-manual', overlay).value,
        acquisitionMethod: $('#f-method', overlay).value,
        acquisitionSource: val('#f-source'),
        acquisitionDate: val('#f-acqdate'),
        priceCurrency: currency,
        purchasePrice: val('#f-price'),
        localizedPrice: currency === lc ? '' : val('#f-localized'),
        additionalCosts: val('#f-additional') || '0',
        isLentOut: isLent,
        lentToName: isLent ? val('#f-lentto') : '',
        lentDate: isLent ? val('#f-lentdate') : '',
        isSold: isSold,
        soldDate: isSold ? val('#f-solddate') : '',
        soldSelectedCurrency: isSold ? soldCurrency : '',
        soldPrice: isSold ? val('#f-soldprice') : '',
        soldLocalizedPrice: isSold && soldCurrency !== lc ? val('#f-soldlocalized') : '',
        soldTo: isSold ? val('#f-soldto') : '',
        soldNotes: isSold ? val('#f-soldnotes') : '',
        bonusItems: Object.keys(bonusSet).filter(function (k) { return bonusSet[k]; }),
        bonusNotes: val('#f-bonusnotes'),
        collectorNotes: val('#f-collector'),
        acquisitionNotes: val('#f-acqnotes'),
        locationNotes: val('#f-location')
      };
      if (!payload.gameName) { errEl.textContent = '请填写游戏名称'; nameInput.focus(); return; }
      if (!payload.platform) { errEl.textContent = '请选择平台'; return; }
      if (!payload.purchasePrice) { errEl.textContent = '请填写购入价格'; $('#f-price', overlay).focus(); return; }
      if (!PRICE_RE.test(payload.purchasePrice)) { errEl.textContent = '购入价格格式无效，请输入数字（例如 298 或 298.00）'; $('#f-price', overlay).focus(); return; }
      if (currency !== lc) {
        if (!payload.localizedPrice || !PRICE_RE.test(payload.localizedPrice)) {
          errEl.textContent = '非本币购买时，请填写本币价格（' + lc + '）并确保是数字';
          $('#f-localized', overlay).focus();
          return;
        }
      }
      if (payload.additionalCosts && !PRICE_RE.test(payload.additionalCosts)) {
        errEl.textContent = '附加费用格式无效，请输入数字';
        $('#f-additional', overlay).focus();
        return;
      }
      if (isLent && !payload.lentToName) { errEl.textContent = '已外借时请填写借给谁'; $('#f-lentto', overlay).focus(); return; }
      if (isSold) {
        if (payload.soldPrice && !PRICE_RE.test(payload.soldPrice)) { errEl.textContent = '售出价格格式无效，请输入数字'; $('#f-soldprice', overlay).focus(); return; }
        if (soldCurrency !== lc && payload.soldLocalizedPrice && !PRICE_RE.test(payload.soldLocalizedPrice)) { errEl.textContent = '本币售出价格式无效，请输入数字'; $('#f-soldlocalized', overlay).focus(); return; }
      }
      errEl.textContent = '';
      var saveBtn = $('#form-save', overlay);
      saveBtn.disabled = true;
      try {
        if (isNew) {
          await api('/api/records', { method: 'POST', body: JSON.stringify(payload) });
        } else {
          await api('/api/records/' + encodeURIComponent(rec.id), { method: 'PUT', body: JSON.stringify(payload) });
        }
        closeModal();
        await reloadRecords();
        toast(isNew ? '已添加《' + displayName(payload) + '》' : '已保存修改', 'ok');
      } catch (err) {
        errEl.textContent = (err && err.message) || '保存失败';
        saveBtn.disabled = false;
      }
    });
  }

  function openDelete(rec) {
    var nm = displayName(rec);
    var linked = !!rec.pxpalId;
    var detail = linked
      ? '从本软件删除后立即生效且不可撤销。该记录已关联 PxPal：之后执行「从本软件同步到 PxPal」时，会先在预览中列为「删除」，再次确认后才会删除 PxPal 上的原记录。'
      : '删除只影响本软件的本地数据，操作不可撤销。';
    var overlay = openModal(
      '<div class="modal-head"><h3>删除游戏盘</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<p class="confirm-text">确定要删除 <b>《' + esc(nm) + '》</b> 吗？<br>' + detail + '</p>' +
      '<p class="form-error" id="del-error" role="alert"></p>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="button" class="btn danger" id="del-confirm">删除</button>' +
      '</div>',
      { size: 'small' }
    );
    var btn = $('#del-confirm', overlay);
    var errEl = $('#del-error', overlay);
    btn.addEventListener('click', async function () {
      btn.disabled = true;
      errEl.textContent = '';
      try {
        var res = await api('/api/records/' + encodeURIComponent(rec.id), { method: 'DELETE' });
        closeModal();
        await reloadRecords();
        toast(res && res.pendingRemoteDelete
          ? '已从本地删除《' + nm + '》；下次推送预览中确认后会删除 PxPal 上的对应记录'
          : '已删除《' + nm + '》', 'ok');
      } catch (err) {
        errEl.textContent = (err && err.message) || '删除失败';
        btn.disabled = false;
      }
    });
  }

  // ---------- 导入 / 导出 ----------
  function openImportPreview(fileName, recs, text) {
    var preview = recs.slice(0, 6).map(function (r) {
      return (r && (r.gameName || r.displayName || r.customName || r.name)) || '（未命名）';
    });
    var more = recs.length > preview.length ? '<li>… 等共 ' + recs.length + ' 条</li>' : '';
    var overlay = openModal(
      '<div class="modal-head"><h3>导入数据</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<div class="import-file">' +
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M14 3H7.5A2.5 2.5 0 0 0 5 5.5v13A2.5 2.5 0 0 0 7.5 21h9a2.5 2.5 0 0 0 2.5-2.5V8l-5-5Z"/><path d="M14 3v5h5"/></svg>' +
      '<span>' + esc(fileName) + '<br><small>JSON 数据文件</small></span>' +
      '</div>' +
      '<div class="import-summary" style="margin-top:14px"><strong>' + recs.length + '</strong><span>条记录将被导入</span></div>' +
      (preview.length ? '<ul class="import-list">' + preview.map(function (n) { return '<li>' + esc(n) + '</li>'; }).join('') + more + '</ul>' : '') +
      '<div class="import-warn">导入将<b>替换</b>当前的全部 ' + state.records.length + ' 条记录（整体覆盖，不合并）。替换前会自动把当前数据备份到 <code>backups/</code> 目录，可随时找回。</div>' +
      '<p class="form-error" id="imp-error" role="alert"></p>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="button" class="btn primary" id="imp-confirm">确认导入（' + recs.length + ' 条）</button>' +
      '</div>',
      { size: 'narrow' }
    );
    var btn = $('#imp-confirm', overlay);
    var errEl = $('#imp-error', overlay);
    btn.addEventListener('click', async function () {
      btn.disabled = true;
      errEl.textContent = '';
      try {
        var res = await api('/api/import', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: text
        });
        closeModal();
        await reloadRecords();
        toast('导入成功：共 ' + res.count + ' 条记录' + (res.backup ? '（已备份原数据）' : ''), 'ok');
      } catch (err) {
        errEl.textContent = (err && err.message) || '导入失败';
        btn.disabled = false;
      }
    });
  }

  // ---------- 同步到 PxPal ----------
  async function openSyncDialog() {
    var savedUrl = await loadPxPalBaseUrl();
    var savedPin = getSessionPin(savedUrl);
    var overlay = openModal(
      '<div class="modal-head"><h3>与 PxPal 同步</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<form class="form-grid" id="sync-form" novalidate autocomplete="off">' +
      '<p class="form-hint">先连接 PxPal，再选择同步方向：<b>从 PxPal 同步到本软件</b>（拉取新增 / 修改 / 删除）或 <b>从本软件同步到 PxPal</b>（推送新增 / 修改 / 删除）。两个方向都会先显示新增、修改和删除的数量与清单，确认后才会写入。</p>' +
      '<div class="field"><label for="sync-url">PxPal 地址</label>' +
      '<input class="input" id="sync-url" placeholder="http://192.168.x.x:8080" value="' + esc(savedUrl) + '"></div>' +
      '<div class="field"><label for="sync-pin">登录 PIN</label>' +
      '<input class="input" id="sync-pin" type="text" inputmode="numeric" maxlength="12" placeholder="PxPal 登录 PIN" value="' + esc(savedPin) + '" autocomplete="off"></div>' +
      '<p class="form-hint">推送时会把本软件里的完整字段（版本、地区、成色、购入信息、特典、备注等）带到 PxPal：新增的记录会创建，已有记录会按本软件内容更新（修改）；未填写的字段按 PxPal 网页端默认值补齐。</p>' +
      '<p class="form-error" id="sync-error" role="alert"></p>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="submit" class="btn primary" id="sync-preview-btn">连接 PxPal</button>' +
      '</div>' +
      '</form>',
      { size: 'narrow' }
    );
    var form = $('#sync-form', overlay);
    var urlInput = $('#sync-url', overlay);
    var pinInput = $('#sync-pin', overlay);
    var errEl = $('#sync-error', overlay);
    var btn = $('#sync-preview-btn', overlay);
    setTimeout(function () { try { urlInput.focus({ preventScroll: true }); urlInput.select(); } catch (e) { /* ignore */ } }, 60);

    async function doSyncConnect() {
      if (btn.disabled) return;
      var baseUrl = urlInput.value.trim();
      var pin = pinInput.value.trim();
      if (!baseUrl) { errEl.textContent = '请填写 PxPal 地址'; urlInput.focus(); return; }
      if (!pin) { errEl.textContent = '请填写 PxPal 登录 PIN'; pinInput.focus(); return; }
      errEl.textContent = '';
      btn.disabled = true;
      btn.textContent = '连接中…';
      try {
        await api('/api/remote/login', { method: 'POST', body: JSON.stringify({ baseUrl: baseUrl, pin: pin }) });
        setSessionPin(baseUrl, pin);
        await savePxPalBaseUrl(baseUrl);
        refreshAvatar();
        openSyncCenter(baseUrl, pin);
      } catch (err) {
        if (isPinAuthError(err)) clearSessionPin(baseUrl);
        errEl.textContent = (err && err.message) || '连接失败';
        btn.disabled = false;
        btn.textContent = '连接 PxPal';
      }
    }
    form.addEventListener('submit', function (e) { e.preventDefault(); doSyncConnect(); });
    // 本次运行已记住 PIN 且地址匹配时，直接连接，无需再点一次
    if (savedPin) setTimeout(doSyncConnect, 80);
  }

  // ---------- 同步中心（双向：拉取 / 推送） ----------
  function openSyncCenter(baseUrl, pin) {
    var overlay = openModal(
      '<div class="modal-head"><h3>与 PxPal 同步</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<p class="form-hint">已连接：<b>' + esc(baseUrl) + '</b>。请选择同步方向（都会先显示增量预览，确认后才会写入）：</p>' +
      '<div class="sync-mode-list">' +
      '<button type="button" class="sync-mode" id="sync-pull-btn">' +
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 4v11"/><path d="m7.5 11 4.5 4.5L16.5 11"/><path d="M5 20h14"/></svg>' +
      '<span class="sync-mode-text"><b>从 PxPal 同步到本软件</b><span>拉取 PxPal 新增、修改，并在确认后移除 PxPal 已删除的本地记录；本软件独有的记录保留不删除</span></span>' +
      '</button>' +
      '<button type="button" class="sync-mode" id="sync-push-btn">' +
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 20V9"/><path d="m7.5 13 4.5-4.5L16.5 13"/><path d="M5 4h14"/></svg>' +
      '<span class="sync-mode-text"><b>从本软件同步到 PxPal</b><span>写入本地新增、修改，并在确认后删除本地已删除且已关联 PxPal 的记录；不删除 PxPal 上其他记录</span></span>' +
      '</button>' +
      '</div>' +
      '<p class="form-error" id="sync-center-error" role="alert"></p>' +
      '<div class="modal-actions"><button type="button" class="btn" data-close>取消</button></div>',
      { size: 'narrow' }
    );
    var errEl = $('#sync-center-error', overlay);
    var pullBtn = $('#sync-pull-btn', overlay);
    var pushBtn = $('#sync-push-btn', overlay);
    async function go(mode) {
      errEl.textContent = '';
      pullBtn.disabled = true;
      pushBtn.disabled = true;
      try {
        if (mode === 'pull') {
          var res = await api('/api/sync/pull/preview', { method: 'POST', body: JSON.stringify({ baseUrl: baseUrl, pin: pin }) });
          openSyncPullPreview(res);
        } else {
          var res2 = await api('/api/sync/preview', { method: 'POST', body: JSON.stringify({ baseUrl: baseUrl, pin: pin }) });
          openSyncPreview(res2);
        }
      } catch (err) {
        if (isPinAuthError(err)) clearSessionPin(baseUrl);
        errEl.textContent = (err && err.message) || '连接失败';
        pullBtn.disabled = false;
        pushBtn.disabled = false;
      }
    }
    pullBtn.addEventListener('click', function () { go('pull'); });
    pushBtn.addEventListener('click', function () { go('push'); });
  }

  // ---------- 同步预览：逐条列出修改字段，并在数量大时分页渲染 ----------
  var SYNC_PAGE_SIZE = 50;

  function syncChangesHtml(changes) {
    if (!Array.isArray(changes) || !changes.length) return '';
    return '<div class="sync-changes">' + changes.map(function (ch) {
      return '<span class="sync-change"><b>' + esc(ch.label || ch.field || '') + '</b>' +
        '<span class="sync-change-values"><span class="sync-old">' + esc(ch.before) + '</span>' +
        '<span class="sync-arrow">→</span><span class="sync-new">' + esc(ch.after) + '</span></span></span>';
    }).join('') + '</div>';
  }

  function syncActionOf(action) {
    if (action === 'delete') return 'delete';
    if (action === 'update') return 'update';
    return 'add';
  }

  function syncActionRank(action) {
    if (action === 'delete') return 0;
    if (action === 'update') return 1;
    return 2;
  }

  function syncTagHtml(action) {
    var label = action === 'delete' ? '删除' : (action === 'update' ? '修改' : '新增');
    return '<span class="sync-tag ' + action + '">' + label + '</span>';
  }

  function syncCountsText(addCount, updCount, delCount) {
    var parts = ['新增 ' + addCount, '修改 ' + updCount];
    if (delCount) parts.push('删除 ' + delCount);
    return parts.join(' / ');
  }

  function syncRowHtml(it) {
    var rec = it.record || {};
    var action = syncActionOf(it.action);
    var changes = action === 'update' && Array.isArray(it.changes) ? it.changes : [];
    var tag = syncTagHtml(action);
    var note = action === 'delete' && it.note
      ? '<div class="sync-row-note">' + esc(it.note) + '</div>'
      : '';
    var diff = changes.length
      ? '<details class="sync-diff"><summary>查看 ' + changes.length + ' 项字段变更</summary>' + syncChangesHtml(changes) + '</details>'
      : '';
    return '<div class="sync-row pull-row' + (changes.length ? ' has-changes' : '') + '">' + tag + coverStageHTML(rec, 'sync-cover') +
      '<div class="sync-row-main"><div class="sync-row-name">' + esc(displayName(rec)) + '</div>' +
      '<div class="sync-row-sub">' + esc(platformLabel(rec.platform)) + (rec.gameId ? ' · ID ' + esc(rec.gameId) : '') + '</div>' + note + '</div>' +
      '<div class="sync-row-price">' + esc(fmtMoney(purchaseLocal(rec))) + '</div>' + diff + '</div>';
  }

  function syncListSection(items) {
    var addCount = 0, updateCount = 0, deleteCount = 0;
    items.forEach(function (it) {
      var action = syncActionOf(it.action);
      if (action === 'update') updateCount++;
      else if (action === 'delete') deleteCount++;
      else addCount++;
    });
    return '<div class="sync-tools">' +
      '<input class="input sync-search" id="sync-list-search" placeholder="搜索游戏名 / 平台 / 游戏 ID" autocomplete="off">' +
      '<div class="sync-filters" role="group" aria-label="同步记录筛选">' +
      '<button type="button" class="sync-filter active" data-sync-filter="all">全部 <b>' + items.length + '</b></button>' +
      '<button type="button" class="sync-filter" data-sync-filter="update">仅修改 <b>' + updateCount + '</b></button>' +
      '<button type="button" class="sync-filter" data-sync-filter="add">仅新增 <b>' + addCount + '</b></button>' +
      (deleteCount ? '<button type="button" class="sync-filter" data-sync-filter="delete">仅删除 <b>' + deleteCount + '</b></button>' : '') +
      '</div></div>' +
      '<div class="sync-list-info" id="sync-list-info"></div>' +
      '<div class="sync-list" id="sync-list" aria-label="待同步记录列表"></div>' +
      '<button type="button" class="btn sync-more" id="sync-list-more" hidden></button>';
  }

  // 所有记录仍会通过“加载更多 / 搜索 / 筛选”完整可达，但一次最多只渲染 50 条。
  function mountSyncList(overlay, items) {
    var sorted = items.slice().sort(function (a, b) {
      return syncActionRank(syncActionOf(a.action)) - syncActionRank(syncActionOf(b.action));
    });
    var listEl = $('#sync-list', overlay);
    var infoEl = $('#sync-list-info', overlay);
    var moreEl = $('#sync-list-more', overlay);
    var searchEl = $('#sync-list-search', overlay);
    var limit = SYNC_PAGE_SIZE;
    var filter = 'all';
    var query = '';
    function matched() {
      var q = query.trim().toLowerCase();
      return sorted.filter(function (it) {
        if (filter !== 'all' && it.action !== filter) return false;
        if (!q) return true;
        var rec = it.record || {};
        var hay = [displayName(rec), rec.gameName, rec.customName, platformLabel(rec.platform), rec.platform, rec.gameId].join(' ').toLowerCase();
        return hay.indexOf(q) >= 0;
      });
    }
    function render() {
      var rows = matched();
      var shown = rows.slice(0, limit);
      listEl.innerHTML = shown.length ? shown.map(syncRowHtml).join('') : '<div class="sync-empty">没有匹配的记录</div>';
      infoEl.textContent = '匹配 ' + rows.length + ' 条' + (rows.length > shown.length ? '，当前显示前 ' + shown.length + ' 条' : '') +
        (rows.length ? '；列表在固定高度区域内滚动，窗口不会变长，底部按钮始终可见' : '') +
        (sorted.length > SYNC_PAGE_SIZE ? '（每页最多渲染 ' + SYNC_PAGE_SIZE + ' 条，可继续加载或筛选）' : '');
      var remaining = rows.length - shown.length;
      if (remaining > 0) {
        moreEl.hidden = false;
        moreEl.textContent = '再显示 ' + Math.min(SYNC_PAGE_SIZE, remaining) + ' 条（剩余 ' + remaining + ' 条）';
      } else {
        moreEl.hidden = true;
      }
    }
    $$('[data-sync-filter]', overlay).forEach(function (btn) {
      btn.addEventListener('click', function () {
        filter = btn.getAttribute('data-sync-filter') || 'all';
        limit = SYNC_PAGE_SIZE;
        $$('[data-sync-filter]', overlay).forEach(function (b) { b.classList.toggle('active', b === btn); });
        render();
      });
    });
    searchEl.addEventListener('input', function () {
      query = searchEl.value || '';
      limit = SYNC_PAGE_SIZE;
      render();
    });
    moreEl.addEventListener('click', function () {
      limit += SYNC_PAGE_SIZE;
      render();
    });
    render();
  }

  // 从 PxPal 拉取到本软件的增量预览
  function openSyncPullPreview(res) {
    var items = Array.isArray(res.items) ? res.items.map(function (it) {
      var action = syncActionOf(it.action);
      return {
        action: action,
        record: it.record || {},
        changes: it.changes || [],
        note: action === 'delete' ? 'PxPal 上已不存在，确认后从本软件移除' : ''
      };
    }) : [];
    var addCount = res.toAddCount || 0;
    var updCount = res.toUpdateCount || 0;
    var delCount = res.toDeleteCount || 0;
    var keepCount = res.keepLocalCount || 0;
    var total = addCount + updCount + delCount;
    var changeCount = items.reduce(function (n, it) { return n + (it.action === 'update' && it.changes ? it.changes.length : 0); }, 0);
    var applyLabel = '确认拉取（' + syncCountsText(addCount, updCount, delCount) + '）';
    var summary =
      '<div class="sync-summary">' +
      '<div class="sync-stat"><span>本地记录</span><strong>' + res.localCount + '</strong></div>' +
      '<div class="sync-stat"><span>PxPal 现有</span><strong>' + res.remoteCount + '</strong></div>' +
      '<div class="sync-stat accent"><span>本次将变更</span><strong>' + total + '</strong></div>' +
      '</div>';
    var infoText = '将新增：' + addCount + ' 条；将修改本地：' + updCount + ' 条；将从本地移除（PxPal 已删除）：' + delCount + ' 条；本地独有（保留不删除）：' + keepCount + ' 条';
    if (res.pendingRemoteDeleteCount) {
      infoText += '；已在本软件删除、等待推送删除 PxPal 的记录：' + res.pendingRemoteDeleteCount + ' 条（本次不会重新拉回，可在推送预览中确认）';
    }
    if (res.otherServerPendingDeleteCount) {
      infoText += '；另有 ' + res.otherServerPendingDeleteCount + ' 条待删除属于其他 PxPal 地址，本次不处理';
    }
    var info = '<p class="form-hint" style="margin-top:12px">' + infoText +
      (updCount ? '。修改记录逐字段列出「修改前 → 修改后」（共 ' + changeCount + ' 项字段变更）' : '') + '</p>';
    var header = '<div class="modal-head"><h3>同步预览（PxPal → 本软件）</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>';
    if (!items.length) {
      var emptyHint = res.pendingRemoteDeleteCount
        ? '<p class="confirm-text" style="margin-top:12px">没有需要新增、修改或删除的记录。还有 <b>' + res.pendingRemoteDeleteCount + ' 条</b>已在本软件删除的记录等待推送到 PxPal，可关闭后重新选择「从本软件同步到 PxPal」确认。</p>'
        : '<p class="confirm-text" style="margin-top:12px">本地已经与 PxPal 一致：没有需要新增、修改或删除的记录。</p>';
      openModal(header + summary + info + emptyHint +
        '<div class="modal-actions"><button type="button" class="btn primary" data-close>完成</button></div>',
        { size: 'narrow' });
      return;
    }
    var removeWarn = delCount
      ? '；并从本地移除 <b>' + delCount + ' 条</b>（PxPal 上已删除，本地移除不可撤销）'
      : '';
    var overlay = openModal(header +
      '<div class="sync-body">' + summary + info +
      syncListSection(items) +
      '<div class="import-warn">确认后会把这些记录写入本软件：<b>' + addCount + ' 条新增</b>、<b>' + updCount + ' 条修改</b>' + removeWarn +
      '（以 PxPal 数据为准，本地匹配到的记录会被覆盖更新）；本地独有的 ' + keepCount + ' 条记录保留不删除。写入前会自动备份当前本地数据到 <code>backups/</code>。</div>' +
      '<p class="form-error" id="sync-pull-error" role="alert"></p>' +
      '</div>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="button" class="btn primary" id="sync-pull-apply-btn">' + applyLabel + '</button>' +
      '</div>',
      { size: 'narrow sync-modal' }
    );
    mountSyncList(overlay, items);
    var btn = $('#sync-pull-apply-btn', overlay);
    var errEl = $('#sync-pull-error', overlay);
    btn.addEventListener('click', async function () {
      btn.disabled = true;
      btn.textContent = '正在同步…';
      errEl.textContent = '';
      try {
        var res2 = await api('/api/sync/pull/apply', { method: 'POST' });
        closeModal();
        await reloadRecords();
        toast('同步完成：新增 ' + res2.added + ' 条、修改 ' + res2.updated + ' 条' +
          (res2.deleted ? '、删除 ' + res2.deleted + ' 条' : '') +
          '，本地保留 ' + res2.kept + ' 条', 'ok');
      } catch (err) {
        errEl.textContent = (err && err.message) || '同步失败';
        btn.disabled = false;
        btn.textContent = applyLabel;
      }
    });
  }

  function openSyncPreview(res) {
    var addItems = (Array.isArray(res.toAdd) ? res.toAdd : []).map(function (rec) {
      return { action: 'add', record: rec, changes: [] };
    });
    var updateItems = (Array.isArray(res.toUpdate) ? res.toUpdate : []).map(function (it) {
      // 兼容旧接口：toUpdate 之前直接是记录；新接口是 {record, changes}
      if (it && it.record) return { action: 'update', record: it.record, changes: it.changes || [] };
      return { action: 'update', record: it || {}, changes: [] };
    });
    var deleteItems = (Array.isArray(res.toDelete) ? res.toDelete : []).map(function (rec) {
      return {
        action: 'delete',
        record: rec || {},
        changes: [],
        note: '本软件已删除，确认后会从 PxPal 删除这条记录'
      };
    });
    var listItems = updateItems.concat(addItems).concat(deleteItems);
    var changeCount = updateItems.reduce(function (n, it) { return n + (it.changes ? it.changes.length : 0); }, 0);
    var addCount = res.toAddCount || 0;
    var updCount = res.toUpdateCount || 0;
    var delCount = res.toDeleteCount || 0;
    var total = addCount + updCount + delCount;
    var applyLabel = '确认同步（' + syncCountsText(addCount, updCount, delCount) + '）';
    var summary =
      '<div class="sync-summary">' +
      '<div class="sync-stat"><span>本地记录</span><strong>' + res.localCount + '</strong></div>' +
      '<div class="sync-stat"><span>PxPal 现有</span><strong>' + res.remoteCount + '</strong></div>' +
      '<div class="sync-stat accent"><span>本次将变更</span><strong>' + total + '</strong></div>' +
      '</div>';
    var infoText = '将新增到 PxPal：<b>' + addCount + '</b> 条；将修改 PxPal 已有记录：<b>' + updCount + '</b> 条；将从 PxPal 删除（本软件已删除）：<b>' + delCount + '</b> 条' +
      '；已一致（跳过）：' + res.existingCount + ' 条' +
      (res.remoteOnlyCount ? '；PxPal 上多出（本软件没有，不处理）：' + res.remoteOnlyCount + ' 条' : '');
    if (res.deferredDeleteCount) {
      infoText += '；另有 ' + res.deferredDeleteCount + ' 条待删除属于其他 PxPal 地址，本次不处理';
    }
    var info = '<p class="form-hint" style="margin-top:12px">' + infoText +
      (updCount ? '。修改记录逐字段列出「修改前 → 修改后」（共 ' + changeCount + ' 项字段变更）' : '') + '</p>';
    var header = '<div class="modal-head"><h3>同步预览（本软件 → PxPal）</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>';
    if (!total) {
      openModal(header + summary + info +
        '<p class="confirm-text" style="margin-top:12px">本地已经与 PxPal 一致：没有需要新增、修改或删除的记录。本次增量导入为 <b>0 条</b>。</p>' +
        '<div class="modal-actions"><button type="button" class="btn primary" data-close>完成</button></div>',
        { size: 'narrow' });
      return;
    }
    var deleteWarn = delCount
      ? '，并删除 <b>' + delCount + ' 条 PxPal 记录</b>（删除后不可恢复）'
      : '';
    var overlay = openModal(header +
      '<div class="sync-body">' + summary + info +
      syncListSection(listItems) +
      '<div class="import-warn">确认后会把以上 <b>' + addCount + ' 条新增</b>、<b>' + updCount + ' 条修改</b>写入 PxPal' + deleteWarn +
      '：新增记录会创建，已有记录会按本软件里的完整字段更新；PxPal 上其他未被列出的记录不会删除。写入内容取自本软件里的完整字段（未填写的按 PxPal 默认值补齐）。</div>' +
      '<p class="form-error" id="sync-apply-error" role="alert"></p>' +
      '</div>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="button" class="btn primary" id="sync-apply-btn">' + applyLabel + '</button>' +
      '</div>',
      { size: 'narrow sync-modal' }
    );
    mountSyncList(overlay, listItems);
    var btn = $('#sync-apply-btn', overlay);
    var errEl = $('#sync-apply-error', overlay);
    btn.addEventListener('click', async function () {
      btn.disabled = true;
      btn.textContent = '正在同步…';
      errEl.textContent = '';
      try {
        var res2 = await api('/api/sync/apply', { method: 'POST' });
        if (res2.failed && res2.failed.length) {
          openSyncResult(res2);
        } else {
          closeModal();
          toast('同步完成：已新增 ' + res2.added + ' 条、修改 ' + res2.updated + ' 条' +
            (res2.deleted ? '、删除 ' + res2.deleted + ' 条' : '') + '记录', 'ok');
        }
      } catch (err) {
        errEl.textContent = (err && err.message) || '同步失败';
        btn.disabled = false;
        btn.textContent = applyLabel;
      }
    });
  }

  function openSyncResult(res) {
    var failed = res.failed || [];
    var rows = failed.map(function (f) {
      var tag = syncTagHtml(syncActionOf(f.action));
      return '<li>' + tag + ' ' + esc(f.gameName) + '（' + esc(platformLabel(f.platform)) + '）：' + esc(f.error) + '</li>';
    }).join('');
    openModal(
      '<div class="modal-head"><h3>同步结果</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<div class="sync-summary four">' +
      '<div class="sync-stat accent"><span>成功新增</span><strong>' + res.added + '</strong></div>' +
      '<div class="sync-stat accent"><span>成功修改</span><strong>' + res.updated + '</strong></div>' +
      '<div class="sync-stat accent"><span>成功删除</span><strong>' + (res.deleted || 0) + '</strong></div>' +
      '<div class="sync-stat"><span>失败</span><strong>' + failed.length + '</strong></div>' +
      '</div>' +
      '<p class="form-hint" style="margin-top:12px">计划总数：' + res.planned + ' 条</p>' +
      '<div class="import-warn">有 ' + failed.length + ' 条没有同步成功。可以在 PxPal 里确认后，再点“从本软件同步到 PxPal”重新预览（已成功的不会重复处理）。</div>' +
      '<ul class="import-list">' + rows + '</ul>' +
      '<div class="modal-actions"><button type="button" class="btn primary" data-close>完成</button></div>',
      { size: 'narrow' }
    );
  }

  // ---------- AI 修改收藏 ----------
  var AI_PRESETS = {
    deepseek: { label: 'DeepSeek', baseUrl: 'https://api.deepseek.com/v1', model: 'deepseek-chat' },
    openai: { label: 'OpenAI', baseUrl: 'https://api.openai.com/v1', model: 'gpt-4o-mini' },
    openrouter: { label: 'OpenRouter', baseUrl: 'https://openrouter.ai/api/v1', model: 'openai/gpt-4o-mini' },
    siliconflow: { label: '硅基流动', baseUrl: 'https://api.siliconflow.cn/v1', model: 'deepseek-ai/DeepSeek-V3' },
    moonshot: { label: 'Moonshot（Kimi）', baseUrl: 'https://api.moonshot.cn/v1', model: 'moonshot-v1-8k' },
    ollama: { label: 'Ollama（本地）', baseUrl: 'http://127.0.0.1:11434/v1', model: 'qwen2.5:7b' },
    custom: { label: '自定义', baseUrl: '', model: '' }
  };
  var AI_SEARCH_PROVIDERS = {
    bing: 'Bing RSS（免 Key）',
    tavily: 'Tavily（需 API Key）',
    brave: 'Brave Search（需 API Key）',
    searxng: 'SearXNG（填地址）'
  };

  function inferAIProvider(cfg) {
    var p = String((cfg && cfg.provider) || '').toLowerCase();
    if (AI_PRESETS[p]) return p;
    var base = String((cfg && cfg.baseUrl) || '').replace(/\/+$/, '').toLowerCase();
    for (var k in AI_PRESETS) {
      if (k !== 'custom' && AI_PRESETS[k].baseUrl && AI_PRESETS[k].baseUrl.toLowerCase() === base) return k;
    }
    if ((cfg && cfg.baseUrl) || (cfg && cfg.model)) return 'custom';
    return 'deepseek';
  }

  async function openAIDialog() {
    var cfg = { provider: '', baseUrl: '', model: '', hasApiKey: false, configured: false };
    try {
      var loaded = await api('/api/ai/config');
      if (loaded) cfg = Object.assign(cfg, loaded);
    } catch (eCfg) { /* 配置读取失败时仍允许填写 */ }
    var provider = inferAIProvider(cfg);
    var preset = AI_PRESETS[provider] || AI_PRESETS.custom;
    var baseUrl = cfg.baseUrl || (provider === 'custom' ? '' : preset.baseUrl || '');
    var model = cfg.model || (provider === 'custom' ? '' : preset.model || '');
    var visible = visibleRecords();
    var total = state.records.length;
    var preferredScope = (visible.length > 0 && visible.length < total) ? 'visible' : 'all';
    var providerOptions = Object.keys(AI_PRESETS).map(function (k) {
      return '<option value="' + k + '"' + (k === provider ? ' selected' : '') + '>' + esc(AI_PRESETS[k].label) + '</option>';
    }).join('');
    var webSearch = cfg.webSearch !== false;
    var searchProvider = cfg.searchProvider || 'bing';
    if (!AI_SEARCH_PROVIDERS[searchProvider]) searchProvider = 'bing';
    var searchBaseUrl = cfg.searchBaseUrl || '';
    var hasSearchKey = !!cfg.hasSearchApiKey;
    var searchProviderOptions = Object.keys(AI_SEARCH_PROVIDERS).map(function (k) {
      return '<option value="' + k + '"' + (k === searchProvider ? ' selected' : '') + '>' + esc(AI_SEARCH_PROVIDERS[k]) + '</option>';
    }).join('');
    var configuredText = cfg.configured ? '已配置' : '尚未配置';
    var overlay = openModal(
      '<div class="modal-head"><h3>AI 修改收藏</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
      '<p class="form-hint">用自然语言描述要修改哪些游戏和字段；AI 只生成修改建议，确认预览后才会写入。不会直接同步到 PxPal。</p>' +
      '<details class="ai-config" id="ai-config-box">' +
      '<summary>模型配置 <span class="ai-config-status" id="ai-config-status">' + esc(configuredText) + '</span></summary>' +
      '<div class="row2">' +
      '<div class="field"><label for="ai-provider">服务商</label><select class="input" id="ai-provider">' + providerOptions + '</select></div>' +
      '<div class="field"><label for="ai-model">模型</label><input class="input" id="ai-model" autocomplete="off" placeholder="deepseek-chat" value="' + esc(model) + '"></div>' +
      '</div>' +
      '<div class="field"><label for="ai-base">API 地址</label><input class="input" id="ai-base" autocomplete="off" placeholder="https://api.deepseek.com/v1" value="' + esc(baseUrl) + '"></div>' +
      '<div class="field"><label for="ai-key">API Key</label><input class="input" id="ai-key" type="password" autocomplete="new-password" placeholder="' + (cfg.hasApiKey ? '已保存；留空保持不变' : 'API Key（本地 Ollama 可留空）') + '"></div>' +
      '<p class="form-hint" style="margin:0">API Key 只保存在本机 <code>pxpal-config.json</code>，不会回显到页面；只修改模型时可留空保持原 Key；切换服务商或 API 地址后需要重新填写 Key。</p>' +
      (cfg.hasApiKey ? '<label class="check" style="margin-top:8px"><input type="checkbox" id="ai-clear-key"> 清除已保存的 API Key（例如改用本地 Ollama）</label>' : '') +
      '</details>' +
      '<details class="ai-config" id="ai-search-box">' +
      '<summary>联网搜索 <span class="ai-config-status" id="ai-search-status">' + (webSearch ? '已开启' : '已关闭') + '</span></summary>' +
      '<label class="check"><input type="checkbox" id="ai-websearch"' + (webSearch ? ' checked' : '') + '> 启用联网搜索（需要时查询外部资料）</label>' +
      '<div id="ai-search-fields"' + (webSearch ? '' : ' hidden') + '>' +
      '<div class="row2">' +
      '<div class="field"><label for="ai-search-provider">搜索服务</label><select class="input" id="ai-search-provider">' + searchProviderOptions + '</select></div>' +
      '<div class="field" id="ai-search-key-field"><label for="ai-search-key">搜索 API Key</label><input class="input" id="ai-search-key" type="password" autocomplete="new-password" placeholder="' + (hasSearchKey ? '已保存；留空保持不变' : 'Tavily / Brave API Key') + '"></div>' +
      '</div>' +
      '<div class="field" id="ai-search-base-field"><label for="ai-search-base">SearXNG 地址</label><input class="input" id="ai-search-base" autocomplete="off" placeholder="http://127.0.0.1:8888" value="' + esc(searchBaseUrl) + '"></div>' +
      '<p class="form-hint" style="margin:0">Bing RSS 不需要 Key（搜索质量受网络影响）；Tavily / Brave 需要 API Key；SearXNG 需要可访问且开启 JSON 输出的地址。模型判断需要外部资料时才搜索，搜索词会发送到所选搜索服务；搜索结果会作为参考资料，不会自动应用。</p>' +
      '</div>' +
      '</details>' +
      '<div class="field"><label for="ai-scope">修改范围</label><select class="input" id="ai-scope">' +
      '<option value="visible"' + (preferredScope === 'visible' ? ' selected' : '') + (visible.length ? '' : ' disabled') + '>当前显示（' + visible.length + ' 条）</option>' +
      '<option value="all"' + (preferredScope === 'all' ? ' selected' : '') + '>全部收藏（' + total + ' 条）</option>' +
      '</select></div>' +
      '<div class="field"><label for="ai-prompt">修改需求</label><textarea class="input textarea ai-prompt" id="ai-prompt" rows="4" placeholder="例如：把所有 PS5 游戏的外盒成色改为「完美」；把《某某游戏》的购入价格改成 199。"></textarea></div>' +
      '<p class="form-hint">一次最多处理 200 条记录；范围较大时可先用搜索、平台或状态筛选。AI 只能修改已有记录，不能新增或删除；所选记录（含备注）会发送到你配置的模型接口，请使用可信服务商。</p>' +
      '<p class="form-hint" id="ai-autosave-status" style="margin:6px 0 0; min-height:18px"></p>' +
      '<p class="form-error" id="ai-error" role="alert"></p>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" id="ai-save-btn">保存设置</button>' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="button" class="btn primary" id="ai-generate-btn">生成修改预览</button>' +
      '</div>',
      { size: 'medium' }
    );
    var providerEl = $('#ai-provider', overlay);
    var baseEl = $('#ai-base', overlay);
    var modelEl = $('#ai-model', overlay);
    var keyEl = $('#ai-key', overlay);
    var clearKeyEl = $('#ai-clear-key', overlay);
    var scopeEl = $('#ai-scope', overlay);
    var promptEl = $('#ai-prompt', overlay);
    var errEl = $('#ai-error', overlay);
    var btn = $('#ai-generate-btn', overlay);
    var saveBtn = $('#ai-save-btn', overlay);
    var configBox = $('#ai-config-box', overlay);
    var webSearchEl = $('#ai-websearch', overlay);
    var searchFieldsEl = $('#ai-search-fields', overlay);
    var searchStatusEl = $('#ai-search-status', overlay);
    var searchProviderEl = $('#ai-search-provider', overlay);
    var searchKeyEl = $('#ai-search-key', overlay);
    var searchKeyField = $('#ai-search-key-field', overlay);
    var searchBaseEl = $('#ai-search-base', overlay);
    var searchBaseField = $('#ai-search-base-field', overlay);
    var initialSearchProvider = searchProvider;

    function updateSearchUI() {
      var enabled = webSearchEl.checked;
      searchFieldsEl.hidden = !enabled;
      searchStatusEl.textContent = enabled ? '已开启' : '已关闭';
      var sp = searchProviderEl.value;
      searchKeyField.hidden = !(sp === 'tavily' || sp === 'brave');
      searchBaseField.hidden = sp !== 'searxng';
    }
    updateSearchUI();
    webSearchEl.addEventListener('change', function () { updateSearchUI(); autoSaveAISettings(); });
    searchProviderEl.addEventListener('change', function () {
      if (searchProviderEl.value !== initialSearchProvider) {
        searchKeyEl.value = '';
        searchKeyEl.placeholder = '切换搜索服务后请重新填写 API Key';
      } else {
        searchKeyEl.placeholder = hasSearchKey ? '已保存；留空保持不变' : 'Tavily / Brave API Key';
      }
      updateSearchUI();
      autoSaveAISettings();
    });

    function collectAIConfig() {
      return {
        provider: providerEl.value,
        baseUrl: baseEl.value.trim(),
        model: modelEl.value.trim(),
        apiKey: keyEl.value.trim(),
        clearApiKey: !!(clearKeyEl && clearKeyEl.checked),
        webSearch: webSearchEl.checked,
        searchProvider: searchProviderEl.value,
        searchApiKey: searchKeyEl.value.trim(),
        searchBaseUrl: searchBaseEl.value.trim()
      };
    }

    // 保存到本机 pxpal-config.json；生成预览前也会自动调用一次。
    async function saveAISettings() {
      var payload = collectAIConfig();
      var resp = await api('/api/ai/config', { method: 'POST', body: JSON.stringify(payload) });
      cfg.hasApiKey = !!(resp && resp.hasApiKey);
      cfg.hasSearchApiKey = !!(resp && resp.hasSearchApiKey);
      hasSearchKey = cfg.hasSearchApiKey;
      if (clearKeyEl && clearKeyEl.checked) {
        clearKeyEl.checked = false;
        keyEl.value = '';
      }
      keyEl.placeholder = cfg.hasApiKey ? '已保存；留空保持不变' : 'API Key（本地 Ollama 可留空）';
      searchKeyEl.placeholder = hasSearchKey ? '已保存；留空保持不变' : 'Tavily / Brave API Key';
      initialSearchProvider = searchProviderEl.value;
      var statusEl = $('#ai-config-status', overlay);
      if (statusEl && resp) statusEl.textContent = resp.configured ? '已配置' : '尚未配置';
      return resp;
    }

    var autoSaveTimer = null;
    var autoSaveStatusEl = $('#ai-autosave-status', overlay);
    async function autoSaveAISettings() {
      if (btn.disabled || saveBtn.disabled) return;
      try {
        await saveAISettings();
        if (autoSaveStatusEl) autoSaveStatusEl.textContent = '设置已自动保存到 pxpal-config.json';
        errEl.textContent = '';
      } catch (err) {
        if (autoSaveStatusEl) autoSaveStatusEl.textContent = '';
        errEl.textContent = (err && err.message) || '自动保存设置失败';
      }
    }
    function scheduleAutoSave() {
      clearTimeout(autoSaveTimer);
      autoSaveTimer = setTimeout(autoSaveAISettings, 700);
    }

    // API Key 填入后自动保存（防抖），失焦时也立即保存；搜索服务选择和联网开关立即保存。
    [keyEl, searchKeyEl].forEach(function (el) {
      el.addEventListener('input', scheduleAutoSave);
      el.addEventListener('change', autoSaveAISettings);
    });
    searchBaseEl.addEventListener('input', scheduleAutoSave);
    searchBaseEl.addEventListener('change', autoSaveAISettings);

    providerEl.addEventListener('change', function () {
      var p = AI_PRESETS[providerEl.value];
      if (p && providerEl.value !== 'custom') {
        baseEl.value = p.baseUrl;
        modelEl.value = p.model;
      }
    });

    saveBtn.addEventListener('click', async function () {
      if (saveBtn.disabled) return;
      errEl.textContent = '';
      saveBtn.disabled = true;
      saveBtn.textContent = '保存中…';
      try {
        await saveAISettings();
        toast('设置已保存到 pxpal-config.json', 'ok');
      } catch (err) {
        errEl.textContent = (err && err.message) || '保存设置失败';
      }
      saveBtn.disabled = false;
      saveBtn.textContent = '保存设置';
    });

    btn.addEventListener('click', async function () {
      if (btn.disabled) return;
      var baseUrl = baseEl.value.trim();
      var model = modelEl.value.trim();
      var prompt = promptEl.value.trim();
      var webSearch = webSearchEl.checked;
      var searchProvider = searchProviderEl.value;
      var searchKey = searchKeyEl.value.trim();
      var searchBase = searchBaseEl.value.trim();
      if (!baseUrl) { errEl.textContent = '请填写 API 地址'; baseEl.focus(); return; }
      if (!model) { errEl.textContent = '请填写模型名称'; modelEl.focus(); return; }
      if (!prompt) { errEl.textContent = '请填写修改需求'; promptEl.focus(); return; }
      if (webSearch) {
        if ((searchProvider === 'tavily' || searchProvider === 'brave') && !searchKey && !(hasSearchKey && searchProvider === initialSearchProvider)) {
          errEl.textContent = '请填写搜索 API Key'; searchKeyEl.focus(); return;
        }
        if (searchProvider === 'searxng' && !searchBase) {
          errEl.textContent = '请填写 SearXNG 服务地址'; searchBaseEl.focus(); return;
        }
      }
      var recordIds = null;
      if (scopeEl.value === 'visible') {
        recordIds = visibleRecords().map(function (r) { return r.id; });
        if (!recordIds.length) { errEl.textContent = '当前显示范围内没有记录，请调整筛选或选择「全部收藏」'; return; }
      }
      errEl.textContent = '';
      btn.disabled = true;
      btn.textContent = 'AI 正在分析…';
      try {
        await saveAISettings();
        var payload = { prompt: prompt };
        if (recordIds !== null) payload.recordIds = recordIds;
        var res = await api('/api/ai/preview', { method: 'POST', body: JSON.stringify(payload) });
        openAIPreview(res);
      } catch (err) {
        if (err && err.code === 'ai-not-configured') configBox.open = true;
        errEl.textContent = (err && err.message) || 'AI 请求失败';
        btn.disabled = false;
        btn.textContent = '生成修改预览';
      }
    });
    setTimeout(function () { try { promptEl.focus({ preventScroll: true }); } catch (e) { promptEl.focus(); } }, 60);
  }

  // ---------- 设置界面 ----------
  async function openSettingsDialog(initialTab) {
    var aiCfg = { provider: '', baseUrl: '', model: '', hasApiKey: false, configured: false, requiresApiKey: true, webSearch: true, searchProvider: 'bing', searchBaseUrl: '', hasSearchApiKey: false };
    var igdbCfg = { clientId: '', clientSecret: '', proxy: '' };
    var pxpalCfg = { baseUrl: '' };
    var about = { version: '', dataPath: '', configPath: '' };
    try { var loadedAI = await api('/api/ai/config'); if (loadedAI) aiCfg = Object.assign(aiCfg, loadedAI); } catch (e) { /* keep defaults */ }
    try { var loadedIGDB = await api('/api/igdb/config'); if (loadedIGDB) igdbCfg = Object.assign(igdbCfg, loadedIGDB); } catch (e) { /* keep defaults */ }
    try { var loadedPxPal = await api('/api/pxpal/config'); if (loadedPxPal) pxpalCfg = Object.assign(pxpalCfg, loadedPxPal); } catch (e) { /* keep defaults */ }
    try { var loadedAbout = await api('/api/about'); if (loadedAbout) about = Object.assign(about, loadedAbout); } catch (e) { /* keep defaults */ }

    var titles = { appearance: '外观', connections: '连接', ai: 'AI 与搜索', about: '关于' };
    if (!titles[initialTab]) initialTab = 'appearance';
    var aiProvider = inferAIProvider(aiCfg);
    var aiPreset = AI_PRESETS[aiProvider] || AI_PRESETS.custom;
    var aiBase = aiCfg.baseUrl || (aiProvider === 'custom' ? '' : aiPreset.baseUrl || '');
    var aiModel = aiCfg.model || (aiProvider === 'custom' ? '' : aiPreset.model || '');
    var aiWebSearch = aiCfg.webSearch !== false;
    var aiSearchProvider = aiCfg.searchProvider || 'bing';
    if (!AI_SEARCH_PROVIDERS[aiSearchProvider]) aiSearchProvider = 'bing';
    var aiSearchBase = aiCfg.searchBaseUrl || '';
    var aiHasKey = !!aiCfg.hasApiKey;
    var aiHasSearchKey = !!aiCfg.hasSearchApiKey;
    var aiProviderOptions = Object.keys(AI_PRESETS).map(function (k) {
      return '<option value="' + k + '"' + (k === aiProvider ? ' selected' : '') + '>' + esc(AI_PRESETS[k].label) + '</option>';
    }).join('');
    var aiSearchProviderOptions = Object.keys(AI_SEARCH_PROVIDERS).map(function (k) {
      return '<option value="' + k + '"' + (k === aiSearchProvider ? ' selected' : '') + '>' + esc(AI_SEARCH_PROVIDERS[k]) + '</option>';
    }).join('');
    var proxyParts = splitProxy(igdbCfg.proxy || '');
    var currentTheme = document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
    var versionText = about.version ? 'v' + about.version : '';

    var sunIcon = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2.5v2.2M12 19.3v2.2M2.5 12h2.2M19.3 12h2.2M5.3 5.3l1.6 1.6M17.1 17.1l1.6 1.6M18.7 5.3l-1.6 1.6M6.9 17.1l-1.6 1.6"/></svg>';
    var moonIcon = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20.5 14.2A8.6 8.6 0 1 1 9.8 3.5a7 7 0 0 0 10.7 10.7Z"/></svg>';
    var navIcon = {
      appearance: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="8.5"/><path d="M12 3.5a8.5 8.5 0 0 1 6.7 3.1"/><path d="M8.6 14.8c.8 2.1 2.8 3.5 5.1 3.5"/></svg>',
      connections: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 13.8a4 4 0 0 0 5.7 0l2.5-2.5a4 4 0 0 0-5.7-5.7L11 7.1"/><path d="M14 10.2a4 4 0 0 0-5.7 0l-2.5 2.5a4 4 0 0 0 5.7 5.7l1.5-1.5"/></svg>',
      ai: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m12 3 1.9 5.2L19 10l-5.1 1.8L12 17l-1.9-5.2L5 10l5.1-1.8L12 3Z"/><path d="m19 14 .8 2.2L22 17l-2.2.8L19 20l-.8-2.2L16 17l2.2-.8L19 14Z"/></svg>',
      about: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 10v7M12 7h.01"/></svg>'
    };

    var overlay = openModal(
      '<div class="settings-shell">' +
        '<aside class="settings-side">' +
          '<div class="settings-brand">' +
            '<img src="/app-icon.png" alt="">' +
            '<div><b>PxPal 收藏</b><span>本地收藏设置</span></div>' +
          '</div>' +
          '<nav class="settings-nav" role="tablist" aria-label="设置分类">' +
            '<button type="button" role="tab" data-settings-tab="appearance" aria-selected="false">' + navIcon.appearance + '外观</button>' +
            '<button type="button" role="tab" data-settings-tab="connections" aria-selected="false">' + navIcon.connections + '连接</button>' +
            '<button type="button" role="tab" data-settings-tab="ai" aria-selected="false">' + navIcon.ai + 'AI 与搜索</button>' +
            '<button type="button" role="tab" data-settings-tab="about" aria-selected="false">' + navIcon.about + '关于</button>' +
          '</nav>' +
          '<div class="settings-side-foot">' + esc(versionText) + '</div>' +
        '</aside>' +
        '<div class="settings-main">' +
          '<div class="settings-head"><h3 id="settings-title">外观</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>' +
          '<div class="settings-content">' +
            '<section class="settings-panel" data-settings-panel="appearance">' +
              '<p class="settings-lead">调整界面配色与封面展示方式。修改会立即生效，并保存在本机。</p>' +
              '<div class="settings-card">' +
                '<div class="settings-row">' +
                  '<div class="settings-row-copy"><b>主题</b><span>浅色 / 深色，主界面、封面与加载界面都会跟随。</span></div>' +
                  '<div class="settings-theme-options" role="group" aria-label="主题">' +
                    '<button type="button" data-theme-choice="light" class="' + (currentTheme === 'light' ? 'active' : '') + '" aria-pressed="' + (currentTheme === 'light' ? 'true' : 'false') + '">' + sunIcon + '浅色</button>' +
                    '<button type="button" data-theme-choice="dark" class="' + (currentTheme === 'dark' ? 'active' : '') + '" aria-pressed="' + (currentTheme === 'dark' ? 'true' : 'false') + '">' + moonIcon + '深色</button>' +
                  '</div>' +
                '</div>' +
                '<div class="settings-row">' +
                  '<div class="settings-row-copy"><b>光盘盒渲染</b><span>开启时显示 PxPal 风格卡盒；关闭后只显示封面图。</span></div>' +
                  '<label class="settings-switch" title="光盘盒渲染"><input type="checkbox" id="settings-case-render"' + (state.caseRender ? ' checked' : '') + ' aria-label="光盘盒渲染"><span class="settings-switch-track"></span></label>' +
                '</div>' +
              '</div>' +
            '</section>' +
            '<section class="settings-panel" data-settings-panel="connections" hidden>' +
              '<p class="settings-lead">连接信息只保存在本机。PxPal 登录 PIN 只在本次运行中保留，不写入磁盘。</p>' +
              '<div class="settings-card">' +
                '<div class="settings-card-head"><b>PxPal</b><span>用于同步、头像与通过 PxPal 搜索游戏库。</span></div>' +
                '<div class="settings-form">' +
                  '<div class="field"><label for="settings-pxpal-url">PxPal 地址</label><input class="input" id="settings-pxpal-url" autocomplete="off" placeholder="http://192.168.x.x:8080" value="' + esc(pxpalCfg.baseUrl || '') + '"></div>' +
                  '<div class="settings-actions"><button type="button" class="btn primary" id="settings-pxpal-save">保存地址</button></div>' +
                '</div>' +
              '</div>' +
              '<div class="settings-card">' +
                '<div class="settings-card-head"><b>IGDB 直连搜索</b><span>在添加游戏盘搜索游戏库时使用，需要 Twitch 应用凭据。</span></div>' +
                '<div class="settings-form">' +
                  '<div class="row2">' +
                    '<div class="field"><label for="settings-igdb-id">IGDB Client ID</label><input class="input" id="settings-igdb-id" autocomplete="off" placeholder="Twitch Client ID" value="' + esc(igdbCfg.clientId || '') + '"></div>' +
                    '<div class="field"><label for="settings-igdb-secret">IGDB Client Secret</label><input class="input" id="settings-igdb-secret" type="password" autocomplete="new-password" placeholder="Twitch Client Secret" value="' + esc(igdbCfg.clientSecret || '') + '"></div>' +
                  '</div>' +
                  '<div class="row2">' +
                    '<div class="field"><label for="settings-igdb-proxy-type">代理协议</label><select class="input" id="settings-igdb-proxy-type"><option value="socks5"' + (proxyParts.type === 'socks5' ? ' selected' : '') + '>SOCKS5</option><option value="http"' + (proxyParts.type === 'http' ? ' selected' : '') + '>HTTP</option></select></div>' +
                    '<div class="field"><label for="settings-igdb-proxy">代理地址和端口</label><input class="input" id="settings-igdb-proxy" autocomplete="off" placeholder="' + (proxyParts.type === 'http' ? '127.0.0.1:7890' : '127.0.0.1:1080') + '" value="' + esc(proxyParts.addr) + '"></div>' +
                  '</div>' +
                  '<p class="form-hint">大陆网络访问 Twitch / IGDB 失败时可填写本地代理，例如 SOCKS5 + 127.0.0.1:1080；留空使用系统代理。也可以使用环境变量 IGDB_CLIENT_ID / IGDB_CLIENT_SECRET。</p>' +
                  '<p class="settings-status" id="settings-igdb-status" role="status"></p>' +
                  '<div class="settings-actions"><button type="button" class="btn" id="settings-igdb-test">测试连接</button><button type="button" class="btn primary" id="settings-igdb-save">保存配置</button></div>' +
                '</div>' +
              '</div>' +
            '</section>' +
            '<section class="settings-panel" data-settings-panel="ai" hidden>' +
              '<p class="settings-lead">配置「AI 修改收藏」使用的大模型与联网搜索。API Key 只保存在本机，不会回显到页面。</p>' +
              '<div class="settings-card">' +
                '<div class="settings-card-head"><b>模型配置</b><span id="settings-ai-status">' + (aiCfg.configured ? '已配置' : '尚未配置') + '</span></div>' +
                '<div class="settings-form">' +
                  '<div class="row2">' +
                    '<div class="field"><label for="settings-ai-provider">服务商</label><select class="input" id="settings-ai-provider">' + aiProviderOptions + '</select></div>' +
                    '<div class="field"><label for="settings-ai-model">模型</label><input class="input" id="settings-ai-model" autocomplete="off" placeholder="deepseek-chat" value="' + esc(aiModel) + '"></div>' +
                  '</div>' +
                  '<div class="field"><label for="settings-ai-base">API 地址</label><input class="input" id="settings-ai-base" autocomplete="off" placeholder="https://api.deepseek.com/v1" value="' + esc(aiBase) + '"></div>' +
                  '<div class="field"><label for="settings-ai-key">API Key</label><input class="input" id="settings-ai-key" type="password" autocomplete="new-password" placeholder="' + (aiHasKey ? '已保存；留空保持不变' : 'API Key（本地 Ollama 可留空）') + '"></div>' +
                  '<p class="form-hint">API Key 只保存在本机 pxpal-config.json；只修改模型时可留空保持原 Key；切换服务商或 API 地址后需要重新填写 Key。</p>' +
                  (aiHasKey ? '<label class="check" id="settings-ai-clear-key-row"><input type="checkbox" id="settings-ai-clear-key"> 清除已保存的 API Key（例如改用本地 Ollama）</label>' : '') +
                '</div>' +
              '</div>' +
              '<div class="settings-card">' +
                '<div class="settings-card-head"><b>联网搜索</b><span id="settings-ai-search-status">' + (aiWebSearch ? '已开启' : '已关闭') + '</span></div>' +
                '<div class="settings-form">' +
                  '<label class="check"><input type="checkbox" id="settings-ai-websearch"' + (aiWebSearch ? ' checked' : '') + '> 启用联网搜索（需要时查询外部资料）</label>' +
                  '<div id="settings-ai-search-fields"' + (aiWebSearch ? '' : ' hidden') + '>' +
                    '<div class="row2">' +
                      '<div class="field"><label for="settings-ai-search-provider">搜索服务</label><select class="input" id="settings-ai-search-provider">' + aiSearchProviderOptions + '</select></div>' +
                      '<div class="field" id="settings-ai-search-key-field"><label for="settings-ai-search-key">搜索 API Key</label><input class="input" id="settings-ai-search-key" type="password" autocomplete="new-password" placeholder="' + (aiHasSearchKey ? '已保存；留空保持不变' : 'Tavily / Brave API Key') + '"></div>' +
                    '</div>' +
                    '<div class="field" id="settings-ai-search-base-field"><label for="settings-ai-search-base">SearXNG 地址</label><input class="input" id="settings-ai-search-base" autocomplete="off" placeholder="http://127.0.0.1:8888" value="' + esc(aiSearchBase) + '"></div>' +
                    '<p class="form-hint">Bing RSS 不需要 Key；Tavily / Brave 需要 API Key；SearXNG 需要可访问且开启 JSON 输出的地址。</p>' +
                  '</div>' +
                '</div>' +
              '</div>' +
              '<p class="settings-status" id="settings-ai-error" role="status"></p>' +
              '<div class="settings-actions"><button type="button" class="btn primary" id="settings-ai-save">保存 AI 设置</button></div>' +
            '</section>' +
            '<section class="settings-panel" data-settings-panel="about" hidden>' +
              '<p class="settings-lead">PxPal 收藏：本地游戏盘收藏记录与同步工具。</p>' +
              '<div class="settings-card">' +
                '<div class="settings-about">' +
                  '<img src="/app-icon.png" alt="">' +
                  '<div><h4>PxPal 收藏</h4><p>实体游戏盘收藏管理</p><span class="version-chip">' + esc(versionText || '版本未知') + '</span></div>' +
                '</div>' +
                '<div class="settings-row"><div class="settings-row-copy"><b>数据文件</b><span>收藏数据只保存在本机</span></div><span class="settings-meta-value">' + esc(about.dataPath || '—') + '</span></div>' +
                '<div class="settings-row"><div class="settings-row-copy"><b>配置文件</b><span>窗口、连接与 AI 设置</span></div><span class="settings-meta-value">' + esc(about.configPath || '—') + '</span></div>' +
              '</div>' +
              '<p class="settings-note">程序不内置游戏封面图片；封面由记录里的 gameIconUrl 在线加载。所有收藏数据只保存在本机，删除数据文件前请先导出备份。</p>' +
            '</section>' +
          '</div>' +
        '</div>' +
      '</div>',
      { size: 'settings' }
    );

    var titleEl = $('#settings-title', overlay);
    var navButtons = $$('[data-settings-tab]', overlay);
    var panels = $$('[data-settings-panel]', overlay);
    function showSettingsTab(tab) {
      if (!titles[tab]) tab = 'appearance';
      navButtons.forEach(function (btn) {
        var active = btn.getAttribute('data-settings-tab') === tab;
        btn.classList.toggle('active', active);
        btn.setAttribute('aria-selected', active ? 'true' : 'false');
      });
      panels.forEach(function (panel) {
        panel.hidden = panel.getAttribute('data-settings-panel') !== tab;
      });
      if (titleEl) titleEl.textContent = titles[tab];
    }
    navButtons.forEach(function (btn) {
      btn.addEventListener('click', function () { showSettingsTab(btn.getAttribute('data-settings-tab')); });
    });
    showSettingsTab(initialTab);

    // 外观：立即应用并持久化。
    $$('[data-theme-choice]', overlay).forEach(function (btn) {
      btn.addEventListener('click', function () { applyTheme(btn.getAttribute('data-theme-choice')); });
    });
    var settingsCase = $('#settings-case-render', overlay);
    if (settingsCase) {
      settingsCase.checked = !!state.caseRender;
      settingsCase.addEventListener('change', function () { setCaseRender(settingsCase.checked); });
    }
    syncCaseToggle();

    // PxPal 地址。
    var pxpalSave = $('#settings-pxpal-save', overlay);
    var pxpalUrl = $('#settings-pxpal-url', overlay);
    if (pxpalSave && pxpalUrl) {
      pxpalSave.addEventListener('click', async function () {
        if (pxpalSave.disabled) return;
        pxpalSave.disabled = true;
        var oldText = pxpalSave.textContent;
        pxpalSave.textContent = '保存中…';
        try {
          await api('/api/pxpal/config', { method: 'POST', body: JSON.stringify({ baseUrl: pxpalUrl.value.trim() }) });
          toast('PxPal 地址已保存', 'ok');
        } catch (err) {
          toast((err && err.message) || '保存 PxPal 地址失败', 'error');
        }
        pxpalSave.disabled = false;
        pxpalSave.textContent = oldText;
      });
    }

    // IGDB 连接信息。
    var igdbIdEl = $('#settings-igdb-id', overlay);
    var igdbSecretEl = $('#settings-igdb-secret', overlay);
    var igdbProxyTypeEl = $('#settings-igdb-proxy-type', overlay);
    var igdbProxyEl = $('#settings-igdb-proxy', overlay);
    var igdbStatusEl = $('#settings-igdb-status', overlay);
    var igdbSave = $('#settings-igdb-save', overlay);
    var igdbTest = $('#settings-igdb-test', overlay);
    function collectIGDB() {
      return {
        clientId: igdbIdEl ? igdbIdEl.value.trim() : '',
        clientSecret: igdbSecretEl ? igdbSecretEl.value.trim() : '',
        proxy: composeProxy(igdbProxyTypeEl ? igdbProxyTypeEl.value : 'socks5', igdbProxyEl ? igdbProxyEl.value.trim() : '')
      };
    }
    function setIGDBStatus(msg, kind) {
      if (!igdbStatusEl) return;
      igdbStatusEl.textContent = msg || '';
      igdbStatusEl.className = 'settings-status' + (kind ? ' ' + kind : '');
    }
    if (igdbSave) {
      igdbSave.addEventListener('click', async function () {
        if (igdbSave.disabled) return;
        igdbSave.disabled = true;
        var oldText = igdbSave.textContent;
        igdbSave.textContent = '保存中…';
        try {
          await api('/api/igdb/config', { method: 'POST', body: JSON.stringify(collectIGDB()) });
          toast('IGDB 配置已保存', 'ok');
        } catch (err) {
          setIGDBStatus((err && err.message) || '保存 IGDB 配置失败', 'error');
        }
        igdbSave.disabled = false;
        igdbSave.textContent = oldText;
      });
    }
    if (igdbTest) {
      igdbTest.addEventListener('click', async function () {
        if (igdbTest.disabled) return;
        igdbTest.disabled = true;
        setIGDBStatus('正在测试代理 / 连接 Twitch 和 IGDB…', '');
        var payload = collectIGDB();
        try {
          await api('/api/igdb/config', { method: 'POST', body: JSON.stringify(payload) });
          var res = await api('/api/igdb/test', { method: 'POST', body: JSON.stringify(payload) });
          var msg = '连接测试通过：id.twitch.tv（HTTP ' + res.twitchStatus + '）、api.igdb.com（HTTP ' + res.igdbStatus + '）';
          msg += res.authTested ? '；Twitch 授权成功。' : '；未填写完整凭据，仅测试了代理 / 网络连通性。';
          setIGDBStatus(msg, 'ok');
        } catch (err) {
          setIGDBStatus((err && err.message) || '连接测试失败', 'error');
        }
        igdbTest.disabled = false;
      });
    }

    // AI 与联网搜索。
    var aiProviderEl = $('#settings-ai-provider', overlay);
    var aiBaseEl = $('#settings-ai-base', overlay);
    var aiModelEl = $('#settings-ai-model', overlay);
    var aiKeyEl = $('#settings-ai-key', overlay);
    var aiClearEl = $('#settings-ai-clear-key', overlay);
    var aiClearRow = $('#settings-ai-clear-key-row', overlay);
    var aiWebSearchEl = $('#settings-ai-websearch', overlay);
    var aiSearchFieldsEl = $('#settings-ai-search-fields', overlay);
    var aiSearchProviderEl = $('#settings-ai-search-provider', overlay);
    var aiSearchKeyEl = $('#settings-ai-search-key', overlay);
    var aiSearchKeyField = $('#settings-ai-search-key-field', overlay);
    var aiSearchBaseEl = $('#settings-ai-search-base', overlay);
    var aiSearchBaseField = $('#settings-ai-search-base-field', overlay);
    var aiSearchStatusEl = $('#settings-ai-search-status', overlay);
    var aiStatusEl = $('#settings-ai-status', overlay);
    var aiErrorEl = $('#settings-ai-error', overlay);
    var aiSave = $('#settings-ai-save', overlay);
    var initialSearchProvider = aiSearchProvider;
    function updateAISearchFields() {
      if (!aiWebSearchEl || !aiSearchFieldsEl) return;
      var enabled = aiWebSearchEl.checked;
      aiSearchFieldsEl.hidden = !enabled;
      if (aiSearchStatusEl) aiSearchStatusEl.textContent = enabled ? '已开启' : '已关闭';
      if (!aiSearchProviderEl) return;
      var sp = aiSearchProviderEl.value;
      if (aiSearchKeyField) aiSearchKeyField.hidden = !(sp === 'tavily' || sp === 'brave');
      if (aiSearchBaseField) aiSearchBaseField.hidden = sp !== 'searxng';
    }
    function collectAISettings() {
      return {
        provider: aiProviderEl ? aiProviderEl.value : '',
        baseUrl: aiBaseEl ? aiBaseEl.value.trim() : '',
        model: aiModelEl ? aiModelEl.value.trim() : '',
        apiKey: aiKeyEl ? aiKeyEl.value.trim() : '',
        clearApiKey: !!(aiClearEl && aiClearEl.checked),
        webSearch: aiWebSearchEl ? aiWebSearchEl.checked : true,
        searchProvider: aiSearchProviderEl ? aiSearchProviderEl.value : 'bing',
        searchApiKey: aiSearchKeyEl ? aiSearchKeyEl.value.trim() : '',
        searchBaseUrl: aiSearchBaseEl ? aiSearchBaseEl.value.trim() : ''
      };
    }
    updateAISearchFields();
    if (aiProviderEl) {
      aiProviderEl.addEventListener('change', function () {
        var p = AI_PRESETS[aiProviderEl.value];
        if (p && aiProviderEl.value !== 'custom') {
          if (aiBaseEl) aiBaseEl.value = p.baseUrl || '';
          if (aiModelEl) aiModelEl.value = p.model || '';
        }
        if (aiKeyEl) {
          aiKeyEl.value = '';
          aiKeyEl.placeholder = '切换服务商后需重新填写 API Key';
        }
      });
    }
    if (aiWebSearchEl) {
      aiWebSearchEl.addEventListener('change', updateAISearchFields);
    }
    if (aiSearchProviderEl) {
      aiSearchProviderEl.addEventListener('change', function () {
        if (aiSearchProviderEl.value !== initialSearchProvider) {
          if (aiSearchKeyEl) {
            aiSearchKeyEl.value = '';
            aiSearchKeyEl.placeholder = '切换搜索服务后请重新填写 API Key';
          }
        } else if (aiSearchKeyEl) {
          aiSearchKeyEl.placeholder = aiHasSearchKey ? '已保存；留空保持不变' : 'Tavily / Brave API Key';
        }
        updateAISearchFields();
      });
    }
    if (aiSave) {
      aiSave.addEventListener('click', async function () {
        if (aiSave.disabled) return;
        aiSave.disabled = true;
        var oldText = aiSave.textContent;
        aiSave.textContent = '保存中…';
        if (aiErrorEl) { aiErrorEl.textContent = ''; aiErrorEl.className = 'settings-status'; }
        try {
          var resp = await api('/api/ai/config', { method: 'POST', body: JSON.stringify(collectAISettings()) });
          aiHasKey = !!(resp && resp.hasApiKey);
          aiHasSearchKey = !!(resp && resp.hasSearchApiKey);
          if (aiClearEl) { aiClearEl.checked = false; }
          if (aiClearRow) aiClearRow.hidden = !aiHasKey;
          if (aiKeyEl) {
            aiKeyEl.value = '';
            aiKeyEl.placeholder = aiHasKey ? '已保存；留空保持不变' : 'API Key（本地 Ollama 可留空）';
          }
          if (aiSearchKeyEl) {
            aiSearchKeyEl.value = '';
            aiSearchKeyEl.placeholder = aiHasSearchKey ? '已保存；留空保持不变' : 'Tavily / Brave API Key';
          }
          initialSearchProvider = aiSearchProviderEl ? aiSearchProviderEl.value : 'bing';
          if (aiStatusEl) aiStatusEl.textContent = (resp && resp.configured) ? '已配置' : '尚未配置';
          toast('AI 设置已保存', 'ok');
        } catch (err) {
          if (aiErrorEl) { aiErrorEl.textContent = (err && err.message) || '保存 AI 设置失败'; aiErrorEl.className = 'settings-status error'; }
        }
        aiSave.disabled = false;
        aiSave.textContent = oldText;
      });
    }
  }

  function aiSearchBlockHtml(res) {
    var queries = Array.isArray(res.searchQueries) ? res.searchQueries : [];
    var sources = Array.isArray(res.searchSources) ? res.searchSources : [];
    var warning = res.searchWarning || '';
    var out = '';
    if (queries.length) {
      var rows = sources.map(function (src) {
        return '<li><b>' + esc(src.title || '') + '</b><span class="ai-source-url">' + esc(src.url || '') + '</span></li>';
      }).join('');
      out += '<details class="ai-sources"><summary>已联网搜索：' + queries.length + ' 个查询，' + (res.searchResultCount || 0) + ' 条结果</summary>' +
        '<p class="form-hint">查询：' + esc(queries.join('；')) + '</p>' +
        (rows ? '<ul class="ai-source-list">' + rows + '</ul>' : '') + '</details>';
    }
    if (warning) out += '<p class="form-hint ai-search-warning">联网搜索提示：' + esc(warning) + '</p>';
    return out;
  }

  function openAIPreview(res) {
    var items = (Array.isArray(res.items) ? res.items : []).map(function (it) {
      if (it && it.record) return { action: 'update', record: it.record, changes: it.changes || [] };
      return { action: 'update', record: it || {}, changes: [] };
    });
    var updateCount = res.updateCount || items.length;
    var fieldCount = res.fieldChangeCount || 0;
    var summary =
      '<div class="sync-summary">' +
      '<div class="sync-stat"><span>参与记录</span><strong>' + (res.scopeCount || updateCount) + '</strong></div>' +
      '<div class="sync-stat accent"><span>将修改</span><strong>' + updateCount + '</strong></div>' +
      '<div class="sync-stat"><span>字段变更</span><strong>' + fieldCount + '</strong></div>' +
      '</div>';
    var aiSummary = res.summary
      ? '<div class="ai-summary"><b>AI 说明</b>' + esc(res.summary) + '</div>'
      : '';
    var modelHint = res.model ? '<p class="form-hint" style="margin-top:10px">模型：' + esc(res.model) + '</p>' : '';
    var searchBlock = aiSearchBlockHtml(res);
    var header = '<div class="modal-head"><h3>AI 修改预览</h3><button type="button" class="icon-btn sm" data-close aria-label="关闭">' + CLOSE_ICON + '</button></div>';
    if (!items.length) {
      openModal(header + summary + aiSummary + modelHint + searchBlock +
        '<p class="confirm-text" style="margin-top:12px">没有需要修改的记录。</p>' +
        '<div class="modal-actions"><button type="button" class="btn primary" data-close>完成</button></div>',
        { size: 'medium' });
      return;
    }
    var overlay = openModal(header +
      '<div class="sync-body">' + summary + aiSummary + modelHint + searchBlock +
      syncListSection(items) +
      '<div class="import-warn">以上修改由 AI 生成，确认后写入本机收藏数据（写入前自动备份）；不会自动同步到 PxPal，之后可在同步预览中再推送。</div>' +
      '<p class="form-error" id="ai-apply-error" role="alert"></p>' +
      '</div>' +
      '<div class="modal-actions">' +
      '<button type="button" class="btn" data-close>取消</button>' +
      '<button type="button" class="btn primary" id="ai-apply-btn">应用修改（' + updateCount + ' 条）</button>' +
      '</div>',
      { size: 'medium sync-modal' }
    );
    mountSyncList(overlay, items);
    var btn = $('#ai-apply-btn', overlay);
    var errEl = $('#ai-apply-error', overlay);
    btn.addEventListener('click', async function () {
      if (btn.disabled) return;
      btn.disabled = true;
      btn.textContent = '正在应用…';
      errEl.textContent = '';
      try {
        var res2 = await api('/api/ai/apply', { method: 'POST' });
        closeModal();
        await reloadRecords();
        toast('AI 修改完成：已修改 ' + res2.updated + ' 条记录（写入前已自动备份）', 'ok');
      } catch (err) {
        errEl.textContent = (err && err.message) || '应用修改失败';
        btn.textContent = '预览已失效，请重新生成';
      }
    });
  }

  // ---------- 导出 / 导入 ----------
  function stamp() {
    var d = new Date();
    var p = function (n) { return String(n).padStart(2, '0'); };
    return d.getFullYear() + p(d.getMonth() + 1) + p(d.getDate()) + '-' + p(d.getHours()) + p(d.getMinutes()) + p(d.getSeconds());
  }
  async function exportData(format) {
    var menu = $('#export-menu');
    if (menu) menu.hidden = true;
    var exportBtn = $('#btn-export');
    if (exportBtn) exportBtn.setAttribute('aria-expanded', 'false');
    try {
      var res = await fetch('/api/export?format=' + encodeURIComponent(format));
      if (!res.ok) {
        var msg = 'HTTP ' + res.status;
        try {
          var j = await res.json();
          if (j && j.error) msg = j.error;
        } catch (err) { /* ignore */ }
        throw new Error(msg);
      }
      var blob = await res.blob();
      var cd = res.headers.get('content-disposition') || '';
      var m = /filename="?([^";]+)"?/i.exec(cd);
      var name = m && m[1] ? m[1] : 'pxpal-discs-' + stamp() + '.' + format;
      var url = URL.createObjectURL(blob);
      var a = document.createElement('a');
      a.href = url;
      a.download = name;
      a.style.display = 'none';
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(function () { URL.revokeObjectURL(url); }, 4000);
      toast('已导出 ' + format.toUpperCase() + '：' + name, 'ok');
    } catch (err) {
      toast('导出失败：' + ((err && err.message) || '未知错误'), 'error');
    }
  }

  function handleImportFile(file) {
    if (!file) return;
    if (file.size > 64 * 1024 * 1024) {
      toast('文件过大（上限 64MB）', 'error');
      return;
    }
    var reader = new FileReader();
    reader.onerror = function () { toast('读取文件失败', 'error'); };
    reader.onload = function () {
      var text = String(reader.result || '');
      var data;
      try {
        data = JSON.parse(text);
      } catch (err) {
        toast('文件不是有效的 JSON：' + err.message, 'error');
        return;
      }
      var recs = null;
      if (Array.isArray(data)) recs = data;
      else if (data && Array.isArray(data.records)) recs = data.records;
      else if (data && Array.isArray(data.disks)) recs = data.disks;
      if (!recs) {
        toast('没有在文件中找到 records 或 disks 数组', 'error');
        return;
      }
      openImportPreview(file.name, recs, text);
    };
    reader.readAsText(file, 'utf-8');
  }

  // ---------- 事件绑定 ----------
  function syncViewButtons() {
    $$('.view-toggle button').forEach(function (b) {
      b.classList.toggle('active', b.dataset.view === state.view);
    });
  }

  function bindEvents() {
    var searchInput = $('#search');
    var searchClear = $('#search-clear');
    var sortSelect = $('#sort');
    var exportMenu = $('#export-menu');
    var exportBtn = $('#btn-export');
    var fileInput = $('#file-input');

    function closeSidebarOnNarrow() {
      var shell = $('#app-shell');
      if (shell && window.matchMedia && window.matchMedia('(max-width: 900px)').matches) {
        shell.classList.remove('sidebar-open');
      }
    }

    $('#platform-filter').addEventListener('click', function (e) {
      var btn = e.target.closest('button[data-platform]');
      if (!btn) return;
      state.platform = state.platform === btn.dataset.platform ? 'all' : btn.dataset.platform;
      render();
      closeSidebarOnNarrow();
    });

    $('.side-menu').addEventListener('click', function (e) {
      var btn = e.target.closest('button[data-status]');
      if (!btn) return;
      state.status = btn.dataset.status;
      if (state.status === 'all') state.platform = 'all';
      render();
      closeSidebarOnNarrow();
    });

    $('#btn-sidebar').addEventListener('click', function () {
      var shell = $('#app-shell');
      if (!shell) return;
      if (window.matchMedia && window.matchMedia('(max-width: 900px)').matches) {
        shell.classList.toggle('sidebar-open');
      } else {
        shell.classList.toggle('sidebar-collapsed');
      }
    });

    searchInput.addEventListener('input', function () {
      state.search = searchInput.value;
      searchClear.hidden = !searchInput.value;
      renderCollection();
    });
    searchClear.addEventListener('click', function () {
      searchInput.value = '';
      state.search = '';
      searchClear.hidden = true;
      renderCollection();
      searchInput.focus();
    });

    sortSelect.addEventListener('change', function () {
      state.sort = sortSelect.value;
      renderCollection();
    });

    $$('.view-toggle button').forEach(function (btn) {
      btn.addEventListener('click', function () {
        state.view = btn.dataset.view;
        try { localStorage.setItem('pxpal_view', state.view); } catch (e) { /* ignore */ }
        syncViewButtons();
        renderCollection();
      });
    });

    var collEl = $('#collection');
    collEl.addEventListener('click', function (e) {
      var el = e.target.closest('[data-id]');
      if (!el) return;
      var rec = findRec(el.dataset.id);
      if (rec) openDetail(rec);
    });
    collEl.addEventListener('keydown', function (e) {
      if (e.key !== 'Enter' && e.key !== ' ') return;
      var el = e.target.closest('[data-id]');
      if (!el) return;
      e.preventDefault();
      var rec = findRec(el.dataset.id);
      if (rec) openDetail(rec);
    });

    $('#btn-import').addEventListener('click', function () { fileInput.click(); });
    $('#empty-sync').addEventListener('click', openSyncDialog);
    $('#btn-sync').addEventListener('click', openSyncDialog);
    $('#btn-ai').addEventListener('click', openAIDialog);
    $('#btn-add').addEventListener('click', openAddSearch);
    $('#empty-add').addEventListener('click', openAddSearch);
    $('#empty-clear').addEventListener('click', function () {
      state.platform = 'all';
      state.status = 'all';
      state.search = '';
      searchInput.value = '';
      searchClear.hidden = true;
      state.sort = 'default';
      sortSelect.value = 'default';
      render();
    });

    fileInput.addEventListener('change', function () {
      var file = fileInput.files && fileInput.files[0];
      fileInput.value = '';
      handleImportFile(file);
    });

    exportBtn.addEventListener('click', function (e) {
      e.stopPropagation();
      var willShow = exportMenu.hidden;
      exportMenu.hidden = !willShow;
      exportBtn.setAttribute('aria-expanded', String(willShow));
    });
    $$('#export-menu button').forEach(function (b) {
      b.addEventListener('click', function () { exportData(b.dataset.format); });
    });
    document.addEventListener('click', function (e) {
      if (!exportMenu.hidden && !e.target.closest('#export-dropdown')) {
        exportMenu.hidden = true;
        exportBtn.setAttribute('aria-expanded', 'false');
      }
      var detailMenu = $('#detail-menu');
      if (detailMenu && !detailMenu.hidden && !e.target.closest('#detail-panel .dropdown')) {
        detailMenu.hidden = true;
      }
    });

    var settingsBtn = $('#btn-settings');
    if (settingsBtn) settingsBtn.addEventListener('click', function () { openSettingsDialog(); });

    var caseToggle = $('#case-render-toggle');
    if (caseToggle) {
      syncCaseToggle();
      caseToggle.addEventListener('click', function () { setCaseRender(!state.caseRender); });
    }

    window.addEventListener('resize', function () {
      var shell = $('#app-shell');
      if (!shell || !window.matchMedia) return;
      if (window.matchMedia('(max-width: 900px)').matches) shell.classList.remove('sidebar-collapsed');
      else shell.classList.remove('sidebar-open');
    });

    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') {
        if (modalEl) { closeModal(); return; }
        var detailPanel = $('#detail-panel');
        if (detailPanel && !detailPanel.hidden) { closeDetail(); return; }
        if (!exportMenu.hidden) {
          exportMenu.hidden = true;
          exportBtn.setAttribute('aria-expanded', 'false');
        }
        return;
      }
      var typing = e.target && (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA' || e.target.tagName === 'SELECT' || e.target.isContentEditable);
      if ((e.key === '/' || (e.ctrlKey && e.key.toLowerCase() === 'k')) && !typing && !modalEl) {
        e.preventDefault();
        searchInput.focus();
        searchInput.select();
      }
    });
  }

  async function init() {
    try {
      try {
        var v = localStorage.getItem('pxpal_view');
        if (v === 'grid' || v === 'list') state.view = v;
        state.caseRender = localStorage.getItem('pxpal_case_render') !== 'off';
        // 旧版本可能保存过 PIN，启动时统一清除；PIN 不再落盘
        localStorage.removeItem('pxpal_sync_pin');
        localStorage.removeItem('pxpal_sync_remember');
      } catch (e) { /* ignore */ }
      document.documentElement.dataset.caseRender = state.caseRender ? 'on' : 'off';
      syncViewButtons();
      bindEvents();
      // 元数据与收藏列表并行读取，减少一次启动时的串行等待。
      await Promise.all([reloadMeta(), reloadRecords()]);
    } catch (err) {
      var sub = $('#hero-sub');
      if (sub) sub.textContent = '加载失败：' + ((err && err.message) || '未知错误');
      toast('加载数据失败：' + ((err && err.message) || '未知错误'), 'error');
    } finally {
      hideSplash();
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
