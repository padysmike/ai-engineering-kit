import { byTestId } from "../dom.js";

const HOSTS_OF_THIS_COMPUTER = new Set(["localhost", "127.0.0.1", "[::1]"]);

// The presenter's QR code. imageUrl gives the address of a room's image.
export function createQrPanel({ imageUrl }) {
  const toggle = byTestId("qr-toggle");
  const panel = byTestId("qr-panel");
  const failed = byTestId("qr-error");
  let open = true;
  let shownCode = null;
  let image = null;

  function showOpen() {
    panel.hidden = !open;
    toggle.setAttribute("aria-expanded", String(open));
    toggle.textContent = open ? "Hide QR code" : "Show QR code";
  }

  function createImage(code) {
    const element = document.createElement("img");
    element.dataset.testid = "qr-code";
    element.alt = `QR code to join room ${code}`;
    element.addEventListener("error", () => {
      element.hidden = true;
      failed.hidden = false;
    });
    element.src = imageUrl(code);
    return element;
  }

  function removeImage() {
    image?.remove();
    image = null;
    shownCode = null;
    failed.hidden = true;
  }

  // Loads the image once for a room, however often the room is shown again. Only
  // the presenter's page ever has the element.
  function loadImage(code) {
    if (code === shownCode) return;
    removeImage();
    shownCode = code;
    image = createImage(code);
    failed.before(image);
  }

  function hide() {
    toggle.hidden = true;
    panel.hidden = true;
  }

  // On a narrow screen the panel is above the list, so someone who has scrolled
  // down would not see it open. The header stays at the top and would cover it.
  function bringIntoView() {
    const hiddenPart = panel.getBoundingClientRect().top - toggle.parentElement.getBoundingClientRect().bottom;
    if (hiddenPart < 0) window.scrollBy(0, hiddenPart);
  }

  toggle.addEventListener("click", () => {
    open = !open;
    showOpen();
    if (open) bringIntoView();
  });

  return {
    showFor(room, isPresenter) {
      if (!isPresenter) {
        removeImage();
        hide();
        return;
      }
      toggle.hidden = false;
      showOpen();
      loadImage(room.code);
      byTestId("qr-room-code").textContent = room.code;
      byTestId("local-address-warning").hidden = !HOSTS_OF_THIS_COMPUTER.has(new URL(room.joinUrl).hostname);
    },
    reset() {
      open = true;
      removeImage();
      hide();
    },
  };
}
