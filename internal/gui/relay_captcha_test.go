package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The SMS captcha image is hit-testable (hover shows the crosshair) but a
// press has to record a numbered mark. WebView2 starts a native drag on a
// bare <img> and then drops the click, so the handler listens for pointerdown
// and the image is not draggable.
func TestRelayCaptchaBindings(t *testing.T) {
	js, err := os.ReadFile("assets/plugins/relay/cnlogin.js")
	if err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile("assets/relayhome.css")
	if err != nil {
		t.Fatal(err)
	}
	s, c := string(js), string(css)
	for _, need := range []string{
		`draggable="false"`,
		`stage.onpointerdown = onCaptchaPointer`,
		`* 300 / rect.width`,
		`* 220 / rect.height`,
		`rh-captcha-mark`,
		`post("x6/verify"`,
		`id="cnCaptchaRefresh"`,
	} {
		if !strings.Contains(s, need) {
			t.Errorf("cnlogin.js is missing %s", need)
		}
	}
	if strings.Contains(s, "img.onclick = onCaptchaClick") {
		t.Fatal("captcha still listens for click on the image, which WebView2 drops after a native image drag")
	}
	if !strings.Contains(c, "cursor: crosshair") {
		t.Fatal("the captcha image lost its crosshair cursor")
	}
	if !strings.Contains(c, "-webkit-user-drag: none") {
		t.Fatal("the captcha image can still start a native drag")
	}
	if !strings.Contains(c, ".rh-cnlogin .rh-live") {
		t.Fatal("the captcha hint still sits on the SMS code field")
	}
	if !strings.Contains(c, "pointer-events: none") || !strings.Contains(c, ".rh-captcha-mark") {
		t.Fatal("captcha marks are missing or can steal the next press")
	}
}

// A press on the puzzle places marks 1..n, maps the point onto 300×220 even
// when the image is drawn smaller, posts those dots, and then enables 获取验证码.
// The image is not draggable. Run at 100%, 125% and 150% like the other
// relay click tests, since Windows display scale changes CSS pixels.
func TestRelayCaptchaClicksAtEachScale(t *testing.T) {
	chrome := findChrome(t)
	login, err := filepath.Abs("assets/plugins/relay/cnlogin.js")
	if err != nil {
		t.Fatal(err)
	}
	home, err := filepath.Abs("assets/relayhome.js")
	if err != nil {
		t.Fatal(err)
	}
	css, err := filepath.Abs("assets/relayhome.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []string{"1", "1.25", "1.5"} {
		t.Run(scale, func(t *testing.T) {
			html := relayCaptchaPage(login, home, css)
			got := chromeDom(t, chrome, html, "--force-device-scale-factor="+scale, "--virtual-time-budget=4000", "--dump-dom")
			if got != "OK" {
				t.Fatal(got)
			}
		})
	}
}

func relayCaptchaPage(login, home, css string) string {
	return `<!doctype html>
<html lang="zh" class="win"><head><meta charset="utf-8">
<link rel="stylesheet" href="file://` + css + `">
</head><body class="window">
<script>
window.bootPrefs = { product: "X6 启动器（国内版）", lang: "zh" };
window.relayFixture = {
  version: "v0.1.30-relay",
  session: { loggedIn: false },
  cards: []
};
window.cnLoginNetwork = true;
window.verifyBodies = [];
window.challengeN = 0;
var pixel = "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw==";
window.fetch = function (url, opt) {
  url = String(url);
  function ok(body) {
    return Promise.resolve({
      ok: true, status: 200, statusText: "OK",
      headers: { get: function () { return null; } },
      text: function () { return Promise.resolve(JSON.stringify(body)); }
    });
  }
  if (url.indexOf("/api/x6/settings") >= 0) return ok({ sms_enabled: true });
  if (url.indexOf("/api/x6/challenge") >= 0) {
    window.challengeN++;
    return ok({ key: "k" + window.challengeN, image: pixel, thumb: pixel, n: 3 });
  }
  if (url.indexOf("/api/x6/verify") >= 0) {
    window.verifyBodies.push(JSON.parse(opt.body));
    return ok({ ok: true });
  }
  if (url.indexOf("/api/x6/sms/send") >= 0) return ok({ countdown: 45 });
  return ok({});
};
</script>
<script src="file://` + login + `"></script>
<script src="file://` + home + `"></script>
<script>
var lines = [];
function fail(s) { lines.push(s); }
function press(el, x, y) {
  var r = el.getBoundingClientRect();
  el.dispatchEvent(new PointerEvent("pointerdown", {
    bubbles: true, cancelable: true, button: 0, pointerType: "mouse",
    clientX: r.left + x, clientY: r.top + y
  }));
}
function waitFor(pred, ms) {
  var t0 = Date.now();
  return new Promise(function (resolve) {
    (function tick() {
      if (pred()) return resolve(true);
      if (Date.now() - t0 > ms) return resolve(false);
      setTimeout(tick, 20);
    })();
  });
}
waitFor(function () { return document.getElementById("cnImage"); }, 1500).then(function (ready) {
  if (!ready) {
    fail("captcha image did not appear");
    document.body.insertAdjacentHTML("beforeend", "<pre id=out>" + lines.join("\n") + "</pre>");
    return;
  }
  return new Promise(function (resolve) { setTimeout(resolve, 80); });
}).then(function () {
  if (lines.length) return;
  var img = document.getElementById("cnImage");
  var stage = document.getElementById("cnStage");
  var send = document.getElementById("cnSend");
  if (!img || !stage) { fail("captcha stage missing after settings"); return; }
  if (img.draggable) fail("captcha image is still draggable");
  if (getComputedStyle(img).cursor !== "crosshair" && getComputedStyle(stage).cursor !== "crosshair") {
    fail("captcha cursor is " + getComputedStyle(img).cursor);
  }
  var drag = new Event("dragstart", { bubbles: true, cancelable: true });
  img.dispatchEvent(drag);
  if (!drag.defaultPrevented) fail("dragstart was not prevented");
  if (!send || !send.disabled) fail("获取验证码 was enabled before the puzzle");
  send.onclick();
  var live = document.querySelector(".rh-cnlogin .rh-live");
  var code = document.getElementById("cnCode");
  if (!live) fail("captcha hint was not shown");
  else if (live.textContent.indexOf("人机验证") < 0) fail("hint text " + live.textContent);
  else if (code) {
    var gap = live.getBoundingClientRect().top - code.getBoundingClientRect().bottom;
    if (gap < 8) fail("hint overlaps the SMS field, gap " + gap);
  }
  img = document.getElementById("cnImage");
  stage = document.getElementById("cnStage");
  document.getElementById("cnPhone").value = "13800138000";

  // Drawn at 300×220: a press 60,44 from the image origin is that point.
  img.style.width = "300px";
  img.style.height = "220px";
  press(stage, 60, 44);
  var marks = stage.querySelectorAll(".rh-captcha-mark");
  if (marks.length !== 1 || marks[0].textContent !== "1") fail("first mark missing: " + stage.innerHTML);
  if (document.getElementById("cnPhone").value !== "13800138000") fail("phone was wiped after a mark");

  // Drawn at half size: a press at the centre maps to 150,110.
  img.style.width = "150px";
  img.style.height = "110px";
  stage.style.width = "150px";
  press(stage, 75, 55);
  marks = stage.querySelectorAll(".rh-captcha-mark");
  if (marks.length !== 2 || marks[1].textContent !== "2") fail("second mark missing");

  press(stage, 30, 20);
  return waitFor(function () { return window.verifyBodies.length === 1 && document.getElementById("cnSend") && !document.getElementById("cnSend").disabled; }, 1500).then(function (done) {
    if (!done) fail("verify did not finish: " + JSON.stringify(window.verifyBodies) + " send=" + (document.getElementById("cnSend") && document.getElementById("cnSend").disabled));
    var body = window.verifyBodies[0] || {};
    var dots = body.dots || [];
    if (body.key !== "k1") fail("verify key " + body.key);
    if (dots.length !== 6) fail("dots " + JSON.stringify(dots));
    // First press was on the 300×220 box; later presses were on the half-size box.
    if (dots[0] !== 60 || dots[1] !== 44) fail("first point " + dots[0] + "," + dots[1]);
    if (dots[2] !== 150 || dots[3] !== 110) fail("scaled centre " + dots[2] + "," + dots[3]);
    if (dots[4] !== 60 || dots[5] !== 40) fail("scaled third " + dots[4] + "," + dots[5]);
    send = document.getElementById("cnSend");
    if (!send || send.disabled) fail("获取验证码 stayed disabled after verify");
    if ((document.getElementById("cnPhone") || {}).value !== "13800138000") fail("phone lost after verify");
    document.getElementById("cnCaptchaRefresh").click();
    return waitFor(function () {
      return window.challengeN >= 2 && document.getElementById("cnImage") && document.querySelectorAll(".rh-captcha-mark").length === 0;
    }, 1500);
  }).then(function (reloaded) {
    if (window.challengeN < 2) fail("refresh did not load a new puzzle");
    if (document.querySelectorAll(".rh-captcha-mark").length) fail("refresh left old marks");
    document.body.insertAdjacentHTML("beforeend", "<pre id=out>" + (lines.length ? lines.join("\n") : "OK") + "</pre>");
  });
});
</script>
</body></html>`
}
