function setupGame() {
  const input = document.querySelector("#guess");
  if (!input) return;
  const keyboard = document.querySelector(".keyboard");
  const tiles = document.querySelectorAll(".board-row.active .tile");

  function paint() {
    input.value = Array.from(input.value.toUpperCase().replace(/[^\p{L}]/gu, ""))
      .slice(0, tiles.length).join("");
    tiles.forEach((tile, index) => {
      tile.textContent = Array.from(input.value)[index] || "";
    });
  }

  keyboard.hidden = false;
  input.addEventListener("input", paint);
  keyboard.addEventListener("click", (event) => {
    const button = event.target.closest("[data-key]");
    if (!button) return;
    const key = button.dataset.key;
    if (key === "erase") {
      input.value = Array.from(input.value).slice(0, -1).join("");
    } else if (Array.from(input.value).length < tiles.length) {
      input.value += key;
    }
    paint();
    if (matchMedia("(pointer: fine)").matches) input.focus({ preventScroll: true });
  });
  paint();
}

document.addEventListener("DOMContentLoaded", setupGame);
document.body.addEventListener("htmx:afterSwap", () => {
  setupGame();
  const input = document.querySelector("#guess");
  if (input && matchMedia("(pointer: fine)").matches) input.focus();
});
for (const eventName of ["htmx:sendError", "htmx:responseError"]) {
  document.body.addEventListener(eventName, () => {
    document.querySelector("#game-status").textContent =
      "Não foi possível enviar o palpite. Tente novamente.";
  });
}
