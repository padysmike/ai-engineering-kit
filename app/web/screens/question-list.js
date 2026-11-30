import { createQuestionItem, fillQuestionItem } from "./question.js";

// The list in the server's order. It keeps each question's elements by id, so an
// update leaves the focus where it is. onVote gets the question as last shown.
export function createQuestionList({ list, onVote }) {
  const entries = new Map();
  let closed = false;

  // The votes of a closed room are frozen, also after a request has ended.
  function setDisabled(entry) {
    entry.vote.disabled = closed || Boolean(entry.busy);
  }

  function add(id) {
    const entry = createQuestionItem(id);
    entry.vote.addEventListener("click", () => onVote(entry.question, entry.vote));
    entries.set(id, entry);
    return entry;
  }

  function removeAllBut(ids) {
    for (const [id, entry] of entries) {
      if (ids.has(id)) continue;
      entry.item.remove();
      entries.delete(id);
    }
  }

  return {
    update(room) {
      const { questions } = room;
      closed = room.closed;
      const focused = document.activeElement;
      const scrolled = window.scrollY;
      removeAllBut(new Set(questions.map((question) => question.id)));
      questions.forEach((question, position) => {
        const entry = entries.get(question.id) ?? add(question.id);
        entry.question = question;
        fillQuestionItem(entry, question);
        setDisabled(entry);
        if (list.children[position] !== entry.item) list.insertBefore(entry.item, list.children[position] ?? null);
      });
      // Moving an element can drop its focus.
      if (focused !== document.activeElement && list.contains(focused)) focused.focus({ preventScroll: true });
      // An update must not move the page under the reader's finger.
      if (window.scrollY !== scrolled) window.scrollTo({ top: scrolled, behavior: "instant" });
    },
    // Whether disabling the buttons would take the focus from one, also while a
    // busy button has lost the focus for the length of a request.
    holdsFocus() {
      if (list.contains(document.activeElement)) return true;
      return document.activeElement === document.body && [...entries.values()].some((entry) => entry.busy && entry.hadFocus);
    },
    // A busy question's button stays disabled, also when the list is updated.
    setBusy(id, busy) {
      const entry = entries.get(id);
      if (!entry) return;
      entry.hadFocus = busy && entry.vote === document.activeElement;
      entry.busy = busy;
      setDisabled(entry);
    },
    // Ids repeat from room to room, so nothing is kept for the next one.
    clear() {
      closed = false;
      removeAllBut(new Set());
    },
  };
}
