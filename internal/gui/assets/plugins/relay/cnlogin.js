// Domestic login: SMS with captcha, email and password, TOTP, API key.
// Kept out of relayhome.js so the core script budget still holds.
(function () {
  if (!(window.bootPrefs && bootPrefs.product === "X6 启动器（国内版）") && !window.relayFixture) return;

  var mode = "sms";
  var settings = { sms_enabled: true };
  var challenge = null;
  var dots = [];
  var passed = false;
  var verifying = false;
  var countdown = 0;
  var timer = 0;
  var need2fa = false;
  var busy = false;
  var note = "";
  var kept = { phone: "", code: "", email: "", pass: "", key: "", totp: "" };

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
      refresh: "New puzzle", captchaOk: "Human check passed",
      needCaptcha: "Finish the human check first",
      wait: "Please wait…", keyHint: "Use this when you cannot sign in."
    },
    zh: {
      sms: "手机号", email: "邮箱", key: "API Key",
      phone: "手机号", code: "短信验证码", send: "获取验证码",
      mail: "邮箱", password: "密码", totp: "二次验证码",
      paste: "粘贴 API Key", login: "登录",
      captcha: "按提示顺序点击图标",
      refresh: "换一张", captchaOk: "人机验证已通过",
      needCaptcha: "请先完成人机验证",
      wait: "请稍候…", keyHint: "无法登录时可以使用。"
    },
    "zh-TW": {
      sms: "手機號", email: "信箱", key: "API Key",
      phone: "手機號", code: "簡訊驗證碼", send: "取得驗證碼",
      mail: "信箱", password: "密碼", totp: "二次驗證碼",
      paste: "貼上 API Key", login: "登入",
      captcha: "按提示順序點擊圖示",
      refresh: "換一張", captchaOk: "人機驗證已通過",
      needCaptcha: "請先完成人機驗證",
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
    if (window.relayFixture && !window.cnLoginNetwork) return Promise.resolve({});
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

  function field(id, key) {
    var v = kept[key] || "";
    return v ? ' value="' + esc(v) + '"' : "";
  }

  window.cnLoginHTML = function (session, fail) {
    session = session || {};
    if (session.requires2fa || need2fa) {
      return '<div class="rh-cnlogin">'
        + '<label class="rh-field">' + say("totp") + '</label>'
        + '<input class="rh-input" id="cnTotp" inputmode="numeric" maxlength="6" autocomplete="one-time-code"' + field("cnTotp", "totp") + ">"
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
      var sendOff = countdown || !passed;
      body = '<label class="rh-field">' + say("phone") + '</label><input class="rh-input" id="cnPhone" inputmode="tel" maxlength="16"' + field("cnPhone", "phone") + ">"
        + captchaHTML()
        + '<label class="rh-field">' + say("code") + '</label><div class="rh-cnrow"><input class="rh-input" id="cnCode" inputmode="numeric" maxlength="6"' + field("cnCode", "code") + ">"
        + '<button class="rh-go quiet" id="cnSend" type="button"' + (sendOff ? " disabled" : "") + ">" + (countdown ? countdown + "s" : say("send")) + "</button></div>";
    } else if (mode === "email") {
      body = '<label class="rh-field">' + say("mail") + '</label><input class="rh-input" id="cnEmail" type="email" autocomplete="username"' + field("cnEmail", "email") + ">"
        + '<label class="rh-field">' + say("password") + '</label><input class="rh-input" id="cnPass" type="password" autocomplete="current-password">';
    } else {
      body = '<p class="rh-field">' + say("keyHint") + '</p><input class="rh-input" id="cnKey" type="password" autocomplete="off" placeholder="' + esc(say("paste")) + '">';
    }
    var live = note ? '<p class="rh-live" role="status">' + esc(note) + "</p>" : "";
    return '<div class="rh-cnlogin">' + tabs + body + live
      + '<button class="rh-go primary" id="cnGo" type="button"' + (busy ? " disabled" : "") + ">" + (busy ? say("wait") : say("login")) + "</button></div>";
  };

  function marksHTML() {
    var html = "";
    for (var i = 0; i < dots.length; i += 2) {
      html += markHTML(i / 2 + 1, dots[i], dots[i + 1]);
    }
    return html;
  }
  function markHTML(n, x, y) {
    return '<span class="rh-captcha-mark" data-n="' + n + '" style="left:' + (x / 300 * 100) + "%;top:" + (y / 220 * 100) + '%">' + n + "</span>";
  }

  function captchaHTML() {
    if (!challenge) return '<p class="rh-field">' + say("captcha") + "</p>";
    return '<p class="rh-field">' + say("captcha") + '</p><div class="rh-captcha">'
      + '<img id="cnThumb" alt="" draggable="false" src="' + esc(challenge.thumb) + '">'
      + '<div class="rh-captcha-stage" id="cnStage">'
      + '<img id="cnImage" alt="" draggable="false" src="' + esc(challenge.image) + '" width="300" height="220">'
      + marksHTML()
      + "</div>"
      + '<div class="rh-captcha-bar">'
      + '<button class="rh-go quiet" id="cnCaptchaRefresh" type="button">' + say("refresh") + "</button>"
      + (passed ? '<span class="rh-captcha-ok">' + say("captchaOk") + "</span>" : "")
      + "</div></div>";
  }

  window.cnLoginWire = function () {
    document.querySelectorAll('#cnMode input').forEach(function (input) {
      input.onchange = function () { snapshot(); mode = input.value; note = ""; redraw(); };
    });
    wireCaptcha();
    var send = document.getElementById("cnSend");
    if (send) send.onclick = sendCode;
    var go = document.getElementById("cnGo");
    if (go) go.onclick = window.cnStartLogin;
    if (mode === "sms" && !challenge && (!window.relayFixture || window.cnLoginNetwork)) loadChallenge();
    if ((!window.relayFixture || window.cnLoginNetwork) && !settings.loaded) {
      call("x6/settings").then(function (s) {
        settings = s || settings;
        settings.loaded = true;
        snapshot();
        redraw();
      }).catch(function () { settings.loaded = true; });
    }
  };

  function wireCaptcha() {
    var stage = document.getElementById("cnStage");
    var img = document.getElementById("cnImage");
    if (img) {
      img.draggable = false;
      img.ondragstart = function (e) { e.preventDefault(); };
    }
    if (stage) {
      stage.onpointerdown = onCaptchaPointer;
      stage.ondragstart = function (e) { e.preventDefault(); };
    }
    var refresh = document.getElementById("cnCaptchaRefresh");
    if (refresh) refresh.onclick = function () {
      snapshot();
      passed = false;
      challenge = null;
      dots = [];
      note = "";
      loadChallenge();
    };
  }

  window.cnStartLogin = function () {
    if (window.relayFixture && !window.cnLoginNetwork) return;
    if (busy) return;
    snapshot();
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
    snapshot();
    note = (e && e.message) || String(e);
    if (e && e.retryAfter) note += " (" + e.retryAfter + "s)";
    if (e && e.code === "CAPTCHA_REQUIRED") { passed = false; challenge = null; loadChallenge(); }
    redraw();
  }
  function val(id) {
    var el = document.getElementById(id);
    return el ? el.value.trim() : "";
  }
  function snapshot() {
    if (document.getElementById("cnPhone")) kept.phone = val("cnPhone");
    if (document.getElementById("cnCode")) kept.code = val("cnCode");
    if (document.getElementById("cnEmail")) kept.email = val("cnEmail");
    if (document.getElementById("cnPass")) kept.pass = document.getElementById("cnPass").value;
    if (document.getElementById("cnKey")) kept.key = document.getElementById("cnKey").value;
    if (document.getElementById("cnTotp")) kept.totp = val("cnTotp");
  }
  function redraw() {
    snapshot();
    if (typeof window.relayDraw === "function") window.relayDraw();
  }

  function loadChallenge() {
    call("x6/challenge").then(function (ch) {
      challenge = ch;
      dots = [];
      passed = false;
      verifying = false;
      snapshot();
      redraw();
    }).catch(function (e) { note = (e && e.message) || String(e); redraw(); });
  }

  // Map a press on the drawn image back to the puzzle's 300×220 grid.
  // getBoundingClientRect and clientX/clientY are CSS pixels, so Windows
  // DPI and page zoom do not change the ratio.
  function mapPoint(ev, img) {
    var rect = img.getBoundingClientRect();
    if (!(rect.width > 0) || !(rect.height > 0)) return null;
    var x = Math.round((ev.clientX - rect.left) * 300 / rect.width);
    var y = Math.round((ev.clientY - rect.top) * 220 / rect.height);
    if (x < 0) x = 0; else if (x > 300) x = 300;
    if (y < 0) y = 0; else if (y > 220) y = 220;
    return [x, y];
  }

  function paintMarks() {
    var stage = document.getElementById("cnStage");
    if (!stage) return;
    var old = stage.querySelectorAll(".rh-captcha-mark");
    for (var i = 0; i < old.length; i++) old[i].parentNode.removeChild(old[i]);
    stage.insertAdjacentHTML("beforeend", marksHTML());
  }

  // A press, not a click: WebView2 starts a native drag on a bare <img>
  // and then drops the click, even though hover still shows the crosshair.
  function onCaptchaPointer(ev) {
    if (ev.pointerType === "mouse" && ev.button !== 0) return;
    if (passed || verifying || !challenge) return;
    var img = document.getElementById("cnImage");
    if (!img) return;
    ev.preventDefault();
    var pt = mapPoint(ev, img);
    if (!pt) return;
    var n = (challenge && challenge.n) || 3;
    if (dots.length >= n * 2) return;
    dots.push(pt[0], pt[1]);
    paintMarks();
    if (dots.length < n * 2) return;
    verifying = true;
    post("x6/verify", { key: challenge.key, dots: dots.slice() }).then(function () {
      verifying = false;
      passed = true;
      note = "";
      snapshot();
      redraw();
    }).catch(function () {
      verifying = false;
      passed = false;
      note = "";
      challenge = null;
      loadChallenge();
    });
  }

  function sendCode() {
    if (countdown) return;
    snapshot();
    if (!passed) {
      note = say("needCaptcha");
      redraw();
      return;
    }
    note = "";
    post("x6/sms/send", { phone: val("cnPhone") }).then(function (r) {
      countdown = (r && r.countdown) || 60;
      // One x6h cookie sends one SMS. The next send needs a new puzzle.
      passed = false;
      challenge = null;
      tick();
      snapshot();
      redraw();
    }).catch(function (e) {
      if (e && (e.code === "CAPTCHA_REQUIRED" || /人机验证/.test((e && e.message) || ""))) {
        passed = false;
        challenge = null;
        loadChallenge();
      }
      note = (e && e.message) || String(e);
      if (e && e.retryAfter) note += " (" + e.retryAfter + "s)";
      snapshot();
      redraw();
    });
  }
  function tick() {
    clearInterval(timer);
    timer = setInterval(function () {
      countdown--;
      if (countdown <= 0) { countdown = 0; clearInterval(timer); }
      var b = document.getElementById("cnSend");
      if (b) { b.disabled = countdown > 0 || !passed; b.textContent = countdown ? countdown + "s" : say("send"); }
    }, 1000);
  }

  window.cnCaptchaPoint = mapPoint;
})();
