document.querySelectorAll("button[data-cmd]").forEach(function (btn) {
  btn.addEventListener("click", function () {
    navigator.clipboard.writeText(btn.getAttribute("data-cmd")).then(function () {
      var ok = document.getElementById("ok");
      ok.textContent = "copied to clipboard";
      setTimeout(function () { ok.textContent = ""; }, 1500);
    });
  });
});
