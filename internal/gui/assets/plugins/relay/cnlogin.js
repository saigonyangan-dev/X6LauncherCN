// Domestic login: SMS with captcha, email and password, TOTP, API key.
// Kept out of relayhome.js so the core script budget still holds.
(function () {
  if (!(window.bootPrefs && bootPrefs.product === "X6 启动器（国内版）") && !window.relayFixture) return;

  var mode = "sms";
  var settings = { sms_enabled: true };
  var challenge = null;
  var dots = [];
  var countdown = 0;
  var timer = 0;
  var need2fa = false;
  var busy = false;
  var note = "";

  function lang() {
    var raw = (document.documentElement.lang || (window.bootPrefs && bootPrefs.lang) || "zh").toLowerCase();
    if (raw.indexOf("zh-tw") === 0 || raw.indexOf("zh-hk") === 0) return "zh-TW";
    if (raw.indexOf("zh") === 0) return "zh";
    return "en";
  }
  var T = {
    en: {
      sms: "Phone", email: "Email", key: "API key",
      phone: "Phone number", code: "SMS code", send: "Send code",
      mail: "Email", password: "Password", totp: "Authenticator code",
      paste: "Paste your API key", login: "Log in",
      captcha: "Tap the icons in the order shown",
      wait: "Please wait…", keyHint: "Use this when you cannot sign in."
    },
    zh: {
      sms: "手机号", email: "邮箱", key: "API Key",
      phone: "手机号", code: "短信验证码", send: "获取验证码",
      mail: "邮箱", password: "密码", totp: "二次验证码",
      paste: "粘贴 API Key", login: "登录",
      captcha: "按提示顺序点击图标",
      wait: "请稍候…", keyHint: "无法登录时可以使用。"
    },
    "zh-TW": {
      sms: "手機號", email: "信箱", key: "API Key",
      phone: "手機號", code: "簡訊驗證碼", send: "取得驗證碼",
      mail: "信箱", password: "密碼", totp: "二次驗證碼",
      paste: "貼上 API Key", login: "登入",
      captcha: "按提示順序點擊圖示",
      wait: "請稍候…", keyHint: "無法登入時可以使用。"
    }
  };
  function say(k) { return (T[lang()] || T.en)[k]; }
  function esc(s) {
    return String(s == null ? "" : s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }
  function post(path, body) {
    return call(path, body || {});
  }
  function call(path, body) {
    var opt = { method: body === undefined ? "GET" : "POST", headers: { "Content-Type": "application/json" } };
    if (body !== undefined) opt.body = JSON.stringify(body);
    if (window.relayFixture) return Promise.resolve({});
    return fetch("/api/" + path, opt).then(function (res) {
      return res.text().then(function (text) {
        var data = null;
        try { data = text ? JSON.parse(text) : null; } catch (e) { data = { error: text }; }
        if (!res.ok) {
          var err = new Error((data && data.error) || (res.status + " " + res.statusText));
          err.code = data && data.code;
          err.retryAfter = (data && data.retryAfter) || Number(res.headers.get("Retry-After")) || 0;
          throw err;
        }
        return data;
      });
    });
  }

  window.cnLoginHTML = function (session, fail) {
    session = session || {};
    if (session.requires2fa || need2fa) {
      return '<div class="rh-cnlogin">'
        + '<label class="rh-field">' + say("totp") + '</label>'
        + '<input class="rh-input" id="cnTotp" inputmode="numeric" maxlength="6" autocomplete="one-time-code">'
        + '<button class="rh-go primary" id="cnGo" type="button">' + say("login") + '</button></div>';
    }
    var smsOn = settings.sms_enabled !== false;
    if (!smsOn && mode === "sms") mode = "email";
    var tabs = '<div class="rh-seg" id="cnMode">'
      + (smsOn ? '<label class="' + (mode === "sms" ? "on" : "") + '"><input type="radio" name="cnmode" value="sms"' + (mode === "sms" ? " checked" : "") + ">" + say("sms") + "</label>" : "")
      + '<label class="' + (mode === "email" ? "on" : "") + '"><input type="radio" name="cnmode" value="email"' + (mode === "email" ? " checked" : "") + ">" + say("email") + "</label>"
      + '<label class="' + (mode === "key" ? "on" : "") + '"><input type="radio" name="cnmode" value="key"' + (mode === "key" ? " checked" : "") + ">" + say("key") + "</label>"
      + "</div>";
    var body = "";
    if (mode === "sms") {
      body = '<label class="rh-field">' + say("phone") + '</label><input class="rh-input" id="cnPhone" inputmode="tel" maxlength="16">'
        + captchaHTML()
        + '<label class="rh-field">' + say("code") + '</label><div class="rh-cnrow"><input class="rh-input" id="cnCode" inputmode="numeric" maxlength="6">'
        + '<button class="rh-go quiet" id="cnSend" type="button"' + (countdown ? " disabled" : "") + ">" + (countdown ? countdown + "s" : say("send")) + "</button></div>";
    } else if (mode === "email") {
      body = '<label class="rh-field">' + say("mail") + '</label><input class="rh-input" id="cnEmail" type="email" autocomplete="username">'
        + '<label class="rh-field">' + say("password") + '</label><input class="rh-input" id="cnPass" type="password" autocomplete="current-password">';
    } else {
      body = '<p class="rh-field">' + say("keyHint") + '</p><input class="rh-input" id="cnKey" type="password" autocomplete="off" placeholder="' + esc(say("paste")) + '">';
    }
    var live = note ? '<p class="rh-live" role="status">' + esc(note) + "</p>" : "";
    return '<div class="rh-cnlogin">' + tabs + body + live
      + '<button class="rh-go primary" id="cnGo" type="button"' + (busy ? " disabled" : "") + ">" + (busy ? say("wait") : say("login")) + "</button></div>";
  };

  function captchaHTML() {
    if (!challenge) return '<p class="rh-field">' + say("captcha") + "</p>";
    return '<p class="rh-field">' + say("captcha") + '</p><div class="rh-captcha">'
      + '<img id="cnThumb" alt="" src="' + esc(challenge.thumb) + '">'
      + '<img id="cnImage" alt="" src="' + esc(challenge.image) + '" width="300" height="220"></div>';
  }

  window.cnLoginWire = function () {
    document.querySelectorAll('#cnMode input').forEach(function (input) {
      input.onchange = function () { mode = input.value; note = ""; redraw(); };
    });
    var img = document.getElementById("cnImage");
    if (img) img.onclick = onCaptchaClick;
    var send = document.getElementById("cnSend");
    if (send) send.onclick = sendCode;
    var go = document.getElementById("cnGo");
    if (go) go.onclick = window.cnStartLogin;
    if (mode === "sms" && !challenge && !window.relayFixture) loadChallenge();
    if (!window.relayFixture && !settings.loaded) {
      call("x6/settings").then(function (s) {
        settings = s || settings;
        settings.loaded = true;
        redraw();
      }).catch(function () { settings.loaded = true; });
    }
  };

  window.cnStartLogin = function () {
    if (window.relayFixture) return;
    if (busy) return;
    note = "";
    if (need2fa || (document.getElementById("cnTotp"))) {
      busy = true; redraw();
      call("x6/login/2fa", { code: val("cnTotp") }).then(done).catch(fail);
      return;
    }
    busy = true; redraw();
    var req;
    if (mode === "sms") req = call("x6/sms/login", { phone: val("cnPhone"), code: val("cnCode") });
    else if (mode === "email") req = call("x6/login", { email: val("cnEmail"), password: val("cnPass") });
    else req = call("x6/login", { key: val("cnKey") });
    req.then(done).catch(fail);
  };

  function done(st) {
    busy = false;
    if (st && st.requires2fa) { need2fa = true; redraw(); return; }
    need2fa = false;
    if (typeof window.relayRefresh === "function") window.relayRefresh();
    else location.reload();
  }
  function fail(e) {
    busy = false;
    note = (e && e.message) || String(e);
    if (e && e.retryAfter) note += " (" + e.retryAfter + "s)";
    if (e && e.code === "CAPTCHA_REQUIRED") { challenge = null; loadChallenge(); }
    redraw();
  }
  function val(id) {
    var el = document.getElementById(id);
    return el ? el.value.trim() : "";
  }
  function redraw() {
    if (typeof window.relayDraw === "function") window.relayDraw();
  }

  function loadChallenge() {
    call("x6/challenge").then(function (ch) {
      challenge = ch;
      dots = [];
      redraw();
    }).catch(function (e) { note = (e && e.message) || String(e); redraw(); });
  }

  function onCaptchaClick(ev) {
    var img = ev.currentTarget;
    var rect = img.getBoundingClientRect();
    var x = Math.round((ev.clientX - rect.left) * 300 / rect.width);
    var y = Math.round((ev.clientY - rect.top) * 220 / rect.height);
    dots.push(x, y);
    var n = (challenge && challenge.n) || 3;
    if (dots.length < n * 2) return;
    post("x6/verify", { key: challenge.key, dots: dots }).then(function () {
      note = "";
    }).catch(function () {
      note = "";
      challenge = null;
      loadChallenge();
    });
  }

  function sendCode() {
    if (countdown) return;
    note = "";
    post("x6/sms/send", { phone: val("cnPhone") }).then(function (r) {
      countdown = (r && r.countdown) || 60;
      // One x6h cookie sends one SMS. The next send needs a new puzzle.
      challenge = null;
      tick();
      redraw();
    }).catch(function (e) {
      if (e && (e.code === "CAPTCHA_REQUIRED" || /人机验证/.test((e && e.message) || ""))) {
        challenge = null;
        loadChallenge();
      }
      note = (e && e.message) || String(e);
      if (e && e.retryAfter) note += " (" + e.retryAfter + "s)";
      redraw();
    });
  }
  function tick() {
    clearInterval(timer);
    timer = setInterval(function () {
      countdown--;
      if (countdown <= 0) { countdown = 0; clearInterval(timer); }
      var b = document.getElementById("cnSend");
      if (b) { b.disabled = countdown > 0; b.textContent = countdown ? countdown + "s" : say("send"); }
    }, 1000);
  }
})();
