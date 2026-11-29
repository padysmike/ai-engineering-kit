import { getHealth, openRoom } from "../api.js";
import { byTestId, clearError, showError } from "../dom.js";

async function showServiceStatus(isCurrent) {
  try {
    const { status } = await getHealth();
    byTestId("service-status").textContent = status;
  } catch (error) {
    byTestId("service-status").textContent = "unavailable";
    if (isCurrent()) showError(error.message);
  }
}

async function openNewRoom(context) {
  const button = byTestId("open-room-button");
  const label = button.textContent;
  const isCurrent = context.watchVisit();
  button.disabled = true;
  button.textContent = "Opening…";
  try {
    const { code, presenterKey } = await openRoom();
    context.device.keepPresenterKey(code, presenterKey);
    if (!isCurrent()) return;
    clearError();
    context.goToRoom(code);
  } catch (error) {
    if (isCurrent()) showError(error.message);
  } finally {
    button.disabled = false;
    button.textContent = label;
  }
}

export function createHome(context) {
  document.getElementById("join-form").addEventListener("submit", (event) => {
    event.preventDefault();
    const code = byTestId("code-input").value.trim();
    if (code) context.goToRoom(code);
    else byTestId("code-input").focus();
  });
  byTestId("open-room-button").addEventListener("click", () => openNewRoom(context));

  return {
    show({ focusCode }) {
      if (focusCode) byTestId("code-input").focus();
      showServiceStatus(context.watchVisit());
    },
  };
}
