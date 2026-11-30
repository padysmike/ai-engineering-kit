import { mayHaveSucceeded } from "../api.js";
import { byTestId, clearError, showError } from "../dom.js";

// send closes the room shown. reload loads that room again and resolves once it
// has been loaded, and shown resolves once the page shows what an accepted
// action did. keyRefused is called when the server rejects the stored key.
export function createCloseRoom({ context, send, reload, shown, keyRefused }) {
  const section = document.getElementById("close-room");
  const opener = byTestId("close-button");
  const confirmation = byTestId("close-confirm");
  const confirm = byTestId("close-confirm-button");
  const cancel = byTestId("close-cancel-button");
  let pending = false;
  let hadFocus = false;

  function showConfirmation(open) {
    confirmation.hidden = !open;
    opener.hidden = open;
  }

  function setPending(value) {
    pending = value;
    confirm.disabled = value;
    cancel.disabled = value;
  }

  // Returns once the buttons may be used again.
  async function showFailure(error) {
    showError(error.message);
    if (error.status === 403) keyRefused();
    else if (mayHaveSucceeded(error)) await reload();
    else if (error.status === 404 || error.status === 409) reload();
  }

  async function close() {
    const isCurrent = context.watchVisit();
    hadFocus = section.contains(document.activeElement);
    setPending(true);
    try {
      await send();
      if (!isCurrent()) return;
      clearError();
      await shown((room) => room.closed);
    } catch (error) {
      if (!isCurrent()) return;
      await showFailure(error);
    }
    if (!isCurrent()) return;
    setPending(false);
    if (hadFocus && !section.hidden && document.activeElement === document.body) confirm.focus();
  }

  opener.addEventListener("click", () => {
    showConfirmation(true);
    cancel.focus();
  });
  cancel.addEventListener("click", () => {
    showConfirmation(false);
    opener.focus();
  });
  confirm.addEventListener("click", () => {
    if (!pending) close();
  });

  return {
    // Whether showing the room as closed, or without the presenter's controls,
    // would take the focus from these controls.
    holdsFocus() {
      return section.contains(document.activeElement) || (pending && hadFocus && document.activeElement === document.body);
    },
    showFor({ available }) {
      section.hidden = !available;
      if (!available) showConfirmation(false);
    },
    reset() {
      setPending(false);
      hadFocus = false;
      showConfirmation(false);
    },
  };
}
