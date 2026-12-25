// boot.js loads the Go WebAssembly runtime and starts the app. It is plain
// script, not a module, so it works from any relative path. If the module
// cannot be fetched or instantiated it replaces the mount container with a
// readable message instead of leaving a blank page.
(function () {
  "use strict";

  var app = document.querySelector("[data-gust-root]") || document.getElementById("app");

  function text(value) {
    return value && value.message ? value.message : String(value);
  }

  function errorScreen(title, detail, hint) {
    if (!app) return;
    while (app.firstChild) app.removeChild(app.firstChild);

    var box = document.createElement("div");
    box.className = "boot-screen boot-error";
    box.setAttribute("role", "alert");

    var mark = document.createElement("span");
    mark.className = "boot-wind";
    mark.setAttribute("aria-hidden", "true");
    for (var i = 0; i < 3; i++) mark.appendChild(document.createElement("span"));

    var heading = document.createElement("h1");
    heading.textContent = title;

    var message = document.createElement("p");
    message.textContent = detail;

    box.appendChild(mark);
    box.appendChild(heading);
    box.appendChild(message);

    if (hint) {
      var hintNode = document.createElement("p");
      hintNode.className = "boot-hint";
      hintNode.textContent = hint;
      box.appendChild(hintNode);
    }
    app.appendChild(box);
  }

  function fetchWasm() {
    return fetch("main.wasm").then(function (response) {
      if (!response.ok) {
        throw new Error("main.wasm returned HTTP " + response.status + ".");
      }
      return response;
    });
  }

  async function instantiate(go) {
    if (typeof WebAssembly.instantiateStreaming === "function") {
      try {
        var streamed = await fetchWasm();
        var type = (streamed.headers.get("content-type") || "").toLowerCase();
        if (type.indexOf("application/wasm") !== -1) {
          var result = await WebAssembly.instantiateStreaming(streamed, go.importObject);
          return result.instance;
        }
      } catch (err) {
        // A wrong MIME type or a streaming refusal is fine: retry from bytes.
        console.warn("Gust: streaming instantiation failed, retrying from bytes.", err);
      }
    }
    var response = await fetchWasm();
    var bytes = await response.arrayBuffer();
    var compiled = await WebAssembly.instantiate(bytes, go.importObject);
    return compiled.instance;
  }

  async function boot() {
    if (!app) {
      throw new Error("The page is missing a Gust mount container.");
    }
    if (typeof WebAssembly !== "object") {
      throw new Error("This browser does not support WebAssembly.");
    }
    if (typeof Go !== "function") {
      throw new Error("wasm_exec.js did not load, so the Go runtime is unavailable.");
    }

    var go = new Go();
    var instance = await instantiate(go);
    go.run(instance).then(function (code) {
      if (code !== 0) {
        errorScreen(
          "The app stopped",
          "The Go program exited with code " + code + ".",
          "Open the browser console for the panic."
        );
      }
    }).catch(function (err) {
      console.error("Gust: the Go program failed.", err);
      errorScreen(
        "The app hit a snag",
        text(err),
        "See the browser console for details. The last good build may still be served."
      );
    });
  }

  boot().catch(function (err) {
    console.error("Gust: boot failed.", err);
    errorScreen(
      "The app didn't start",
      text(err),
      "Serve this folder with gust dev, or run gust build and serve the output directory."
    );
  });
})();
