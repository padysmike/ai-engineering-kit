const CONFIRM_TEXT = "Mark as answered? This cannot be undone. Its votes and reactions will be frozen.";

function createButton(testId, text) {
  const button = document.createElement("button");
  button.type = "button";
  button.dataset.testid = testId;
  button.textContent = text;
  return button;
}

function createRowElements(id) {
  const container = document.createElement("div");
  container.className = "presenter-actions";
  const opener = createButton("answer-button", "Mark as answered");
  const panel = document.createElement("div");
  panel.dataset.testid = "answer-confirm";
  panel.setAttribute("role", "group");
  panel.hidden = true;
  const asked = document.createElement("p");
  asked.id = `answer-question-${id}`;
  asked.textContent = CONFIRM_TEXT;
  panel.setAttribute("aria-labelledby", asked.id);
  const confirm = createButton("answer-confirm-button", "Confirm");
  const cancel = createButton("answer-cancel-button", "Cancel");
  panel.append(asked, confirm, cancel);
  container.append(opener, panel);
  return { container, opener, panel, confirm, cancel };
}

// Whether a room shows that the question with an id is answered. A question that
// is gone has nothing left to show.
const showsAnswered = (id) => (room) => room.questions.every((each) => each.id !== id || each.answered);

// The presenter's Mark as answered control. The returned function builds the one
// of a question. send marks the question with an id, and action holds the rest of
// what confirmations.add takes.
export function createAnswering({ confirmations, send, action }) {
  return function createAnswerRow(id) {
    const elements = createRowElements(id);
    const confirmation = confirmations.add(elements, {
      ...action,
      send: () => send(id),
      hasResult: showsAnswered(id),
    });
    return { element: elements.container, confirmation };
  };
}
