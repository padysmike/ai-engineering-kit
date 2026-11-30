import { mayHaveSucceeded } from "../api.js";
import { byTestId, clearError, rememberFocus, showError } from "../dom.js";

const MAX_QUESTION_LENGTH = 280;
const SENT = "Question sent";
const MAYBE_NOT_SENT = "Your question may not have been sent.";
const CHECK_BEFORE_RESENDING = " Check the list before you send it again.";

// send posts a text to the room shown. reload loads that room again and
// resolves once it has been loaded. showPosted sees to it that a posted
// question appears.
export function createPostForm({ context, send, reload, showPosted }) {
  const form = document.getElementById("post-form");
  const input = byTestId("question-input");
  const button = byTestId("post-button");
  const status = byTestId("post-status");
  const replacement = byTestId("form-closed");
  const unsent = document.getElementById("unsent");
  const backHome = byTestId("back-home-button");
  // Where the status and the unsent text stand while the room exists.
  const emptyState = byTestId("empty-state");
  let pending = false;
  let hadFocus = false;
  let isPresenter = false;
  let closed = false;
  let gone = false;
  // The text of the last post whose fate the page cannot know, or null.
  let uncertainText = null;

  // post-status is announced when it changes, and the room is shown again with
  // every update, so it is written only when its text differs.
  function say(text) {
    if (status.textContent !== text) status.textContent = text;
  }

  // A room that is closed or gone replaces the form and keeps what was not
  // sent. While a post is pending, the page does not know yet whether its text
  // was sent.
  function showForm() {
    const replaced = (closed || gone) && !isPresenter;
    form.hidden = isPresenter || closed || gone;
    replacement.hidden = !replaced || gone;
    if (uncertainText !== null) say(replaced ? MAYBE_NOT_SENT : MAYBE_NOT_SENT + CHECK_BEFORE_RESENDING);
    unsent.hidden = !replaced || pending || input.value.trim() === "";
    document.getElementById("unsent-heading").hidden = input.value === uncertainText;
    byTestId("unsent-draft").textContent = input.value;
  }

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
    showPosted();
  }

  // Returns once the form may be used again.
  async function showFailure(error, sentText) {
    showError(error.message);
    if (mayHaveSucceeded(error)) {
      uncertainText = sentText;
      showForm();
      await reload();
    } else if (error.status === 404 || error.status === 409) {
      reload();
    }
  }

  async function submit() {
    const isCurrent = context.watchVisit();
    const restoreFocus = rememberFocus(button);
    const sentText = input.value;
    hadFocus = form.contains(document.activeElement);
    pending = true;
    button.disabled = true;
    status.textContent = "";
    uncertainText = null;
    try {
      await send(sentText);
      if (isCurrent()) showSent(sentText);
    } catch (error) {
      if (isCurrent()) await showFailure(error, sentText);
    }
    if (!isCurrent()) return;
    pending = false;
    button.disabled = false;
    showForm();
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
    // Whether replacing the form would take the focus from it, also while its
    // disabled button has lost the focus for the length of a post.
    holdsFocus() {
      return form.contains(document.activeElement) || (pending && hadFocus && document.activeElement === document.body);
    },
    showFor(view) {
      ({ isPresenter, closed } = view);
      showForm();
    },
    // Not found hides the room, so what was not sent moves there, above the
    // button that leaves and so discards it.
    roomGone() {
      if (!gone) backHome.before(status, unsent);
      gone = true;
      showForm();
    },
    reset() {
      pending = false;
      button.disabled = false;
      input.value = "";
      status.textContent = "";
      uncertainText = null;
      closed = false;
      if (gone) emptyState.before(status, unsent);
      gone = false;
      showLength();
      showForm();
    },
  };
}
