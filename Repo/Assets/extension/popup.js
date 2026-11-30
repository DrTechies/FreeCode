document.querySelectorAll("button[data-cmd]").forEach(function (button) {
  button.addEventListener("click", async function () {
    var status = document.getElementById("ok");
    try {
      await navigator.clipboard.writeText(button.getAttribute("data-cmd"));
      status.textContent = "copied to clipboard";
    } catch (error) {
      status.textContent = "clipboard unavailable — copy command manually";
    }
    window.setTimeout(function () { status.textContent = ""; }, 2200);
  });
});
