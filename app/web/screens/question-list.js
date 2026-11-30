import { createQuestionItem, fillQuestionItem } from "./question.js";

const buttonsOf = (entry) => [entry.vote, ...entry.reactions.values()].map((toggle) => toggle.button);

const presenterHolds = (entry) => Boolean(entry.answer?.confirmation.holdsFocus());

// The list in the server's order. It keeps each question's elements by id, so an
// update leaves the focus where it is. onVote and onReaction get the question as
// last shown and the button; onReaction also gets the emoji's reaction.
// createAnswerRow builds the presenter's control of one question.
export function createQuestionList({ list, onVote, onReaction, createAnswerRow }) {
  const entries = new Map();
  // Each button with a request under way, and whether it had the focus.
  const busy = new Map();
  let closed = false;

  // The votes and reactions of an answered question and of a closed room are
  // frozen, also after a request has ended.
  function setDisabled(button) {
    button.disabled = closed || busy.has(button) || button.closest(".question").classList.contains("answered");
  }

  // Whether a busy button had the focus, which it lost by being disabled.
  const awaitsFocus = (entry) =>
    document.activeElement === document.body && buttonsOf(entry).some((button) => busy.get(button));

  // Whether the focus is on this question or on its way back to one of its controls.
  const holdsAnyFocus = (entry) =>
    entry.item.contains(document.activeElement) || awaitsFocus(entry) || presenterHolds(entry);

  function add(id) {
    const entry = createQuestionItem(id);
    entry.vote.button.addEventListener("click", () => onVote(entry.question, entry.vote.button));
    for (const [emoji, { button }] of entry.reactions) {
      const shown = () => entry.question.reactions.find((reaction) => reaction.emoji === emoji);
      button.addEventListener("click", () => onReaction(entry.question, shown(), button));
    }
    entries.set(id, entry);
    return entry;
  }

  function removeAnswerRow(entry) {
    if (!entry.answer) return;
    entry.answer.confirmation.remove();
    entry.answer.element.remove();
    entry.answer = null;
  }

  function showAnswerRow(entry, wanted) {
    if (!wanted) {
      removeAnswerRow(entry);
    } else if (!entry.answer) {
      entry.answer = createAnswerRow(entry.question.id);
      entry.item.append(entry.answer.element);
    }
  }

  function removeAllBut(ids) {
    for (const [id, entry] of entries) {
      if (ids.has(id)) continue;
      removeAnswerRow(entry);
      entry.item.remove();
      entries.delete(id);
    }
  }

  // The question that is about to be shown as answered while it has the focus.
  function answeredWithFocus(questions) {
    const found = questions.find((question) => {
      const entry = entries.get(question.id);
      return question.answered && entry && !entry.question.answered && holdsAnyFocus(entry);
    });
    return found && entries.get(found.id);
  }

  function place(question, position, isPresenter) {
    const entry = entries.get(question.id) ?? add(question.id);
    entry.question = question;
    fillQuestionItem(entry, question);
    buttonsOf(entry).forEach(setDisabled);
    showAnswerRow(entry, isPresenter && !question.answered);
    if (list.children[position] !== entry.item) list.insertBefore(entry.item, list.children[position] ?? null);
  }

  // A control of an answered question is gone or disabled for good, so its focus
  // moves to the question. Any other focus stays, though moving an element can
  // drop it.
  function keepFocus(answered, focused) {
    if (answered) answered.item.focus({ preventScroll: true });
    else if (focused !== document.activeElement && list.contains(focused)) focused.focus({ preventScroll: true });
  }

  return {
    update(room, isPresenter) {
      const { questions } = room;
      closed = room.closed;
      const focused = document.activeElement;
      const scrolled = window.scrollY;
      const answered = answeredWithFocus(questions);
      removeAllBut(new Set(questions.map((question) => question.id)));
      questions.forEach((question, position) => place(question, position, isPresenter));
      keepFocus(answered, focused);
      // An update must not move the page under the reader's finger.
      if (window.scrollY !== scrolled) window.scrollTo({ top: scrolled, behavior: "instant" });
    },
    // Whether disabling the vote and reaction buttons would take the focus from
    // one.
    holdsToggleFocus() {
      return [...entries.values()].some(
        (entry) => buttonsOf(entry).includes(document.activeElement) || awaitsFocus(entry),
      );
    },
    holdsPresenterFocus() {
      return [...entries.values()].some(presenterHolds);
    },
    // A busy button stays disabled, also when the list is updated. The others
    // stay usable.
    setBusy(button, isBusy) {
      if (isBusy) busy.set(button, button === document.activeElement);
      else busy.delete(button);
      setDisabled(button);
    },
    // Ids repeat from room to room, so nothing is kept for the next one.
    clear() {
      closed = false;
      busy.clear();
      removeAllBut(new Set());
    },
  };
}
