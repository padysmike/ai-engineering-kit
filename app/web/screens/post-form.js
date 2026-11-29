import { mayHaveSucceeded } from "../api.js";
import { byTestId, clearError, rememberFocus, showError } from "../dom.js";

const MAX_QUESTION_LENGTH = 280;
const SENT = "Question sent";
const MAYBE_NOT_SENT = "Your question may not have been sent. Check the list before you send it again.";

// send posts a text to the room shown. reload loads that room again and
// resolves once it has been loaded.
export function createPostForm({ context, send, reload }) {
  const form = document.getElementById("post-form");
  const input = byTestId("question-input");
  const button = byTestId("post-button");
  const status = byTestId("post-status");
  let pending = false;

  // The server counts code points after trimming, and has the last word.
  function showLength() {
    const length = [...input.value.trim()].length;
    const tooLong = length > MAX_QUESTION_LENGTH ? " (too long)" : "";
    byTestId("question-counter").textContent = `${length} / ${MAX_QUESTION_LENGTH}${tooLong}`;
  }

  function showSent(sentText) {
    if (input.value === sentText) input.value = "";
    showLength();
    status.textContent = SENT;
    clearError();
    reload();
  }

  // Returns once the form may be used again.
  async function showFailure(error) {
    showError(error.message);
    if (mayHaveSucceeded(error)) {
      status.textContent = MAYBE_NOT_SENT;
      await reload();
    } else if (error.status === 404 || error.status === 409) {
      reload();
    }
  }

  async function submit() {
    const isCurrent = context.watchVisit();
    const restoreFocus = rememberFocus(button);
    const sentText = input.value;
    pending = true;
    button.disabled = true;
    status.textContent = "";
    try {
      await send(sentText);
      if (isCurrent()) showSent(sentText);
    } catch (error) {
      if (isCurrent()) await showFailure(error);
    }
    if (!isCurrent()) return;
    pending = false;
    button.disabled = false;
    restoreFocus();
  }

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (!pending) submit();
  });
  input.addEventListener("input", () => {
    showLength();
    if (status.textContent === SENT) status.textContent = "";
  });
  input.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" || event.shiftKey || event.isComposing) return;
    event.preventDefault();
    form.requestSubmit();
  });

  return {
    showFor(isPresenter) {
      form.hidden = isPresenter;
    },
    reset() {
      pending = false;
      button.disabled = false;
      input.value = "";
      status.textContent = "";
      showLength();
    },
  };
}
