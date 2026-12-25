// Client of the gust dev server: shows build errors and reloads on changes.
(function () {
  "use strict";

  var ID = "__gust-error-overlay";
  var CSS =
    "#" + ID + "{position:fixed;top:0;left:0;right:0;bottom:0;z-index:2147483647;" +
    "box-sizing:border-box;margin:0;padding:24px;overflow:auto;" +
    "background:rgba(24,24,28,0.97);color:#f2f2f2;" +
    "font:13px/1.5 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;}" +
    "#" + ID + " pre{margin:0;white-space:pre-wrap;word-break:break-word;}" +
    "#" + ID + ".building{top:auto;left:auto;right:16px;bottom:16px;padding:8px 12px;" +
    "border-radius:6px;background:rgba(24,24,28,0.85);}";

  function overlay(text, building) {
    if (!document.getElementById(ID + "-style")) {
      var style = document.createElement("style");
      style.id = ID + "-style";
      style.textContent = CSS;
      (document.head || document.documentElement).appendChild(style);
    }
    var el = document.getElementById(ID);
    if (!el) {
      el = document.createElement("div");
      el.id = ID;
      el.appendChild(document.createElement("pre"));
      (document.body || document.documentElement).appendChild(el);
    }
    el.className = building ? "building" : "";
    el.firstChild.textContent = text;
  }

  function handle(raw) {
    var msg;
    try {
      msg = JSON.parse(raw);
    } catch (e) {
      return;
    }
    if (!msg || typeof msg.kind !== "string") {
      return;
    }
    switch (msg.kind) {
      case "building":
        overlay("Rebuilding\u2026", true);
        break;
      case "error":
        overlay(msg.message || "Build failed.", false);
        break;
      case "reload":
        var el = document.getElementById(ID);
        if (el && el.parentNode) {
          el.parentNode.removeChild(el);
        }
        location.reload();
        break;
    }
  }

  function connect() {
    var source = new EventSource("/__gust/events");
    source.onmessage = function (e) {
      handle(e.data);
    };
    // The browser reconnects by itself after a drop. It only gives up on a
    // fatal response, in which case the stream is recreated.
    source.onerror = function () {
      if (source.readyState === EventSource.CLOSED) {
        setTimeout(connect, 1000);
      }
    };
  }

  connect();
})();
