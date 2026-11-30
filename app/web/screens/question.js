// The test id of each emoji's button, in the order the server lists them.
const REACTION_IDS = new Map([
  ["👍", "reaction-thumbs-up"],
  ["❤️", "reaction-heart"],
  ["😂", "reaction-joy"],
  ["🤔", "reaction-thinking"],
  ["👏", "reaction-clap"],
]);

// A button that shows a label and a count, and whether this browser pressed it.
function createToggleButton(testId, className, label) {
  const button = document.createElement("button");
  button.type = "button";
  button.dataset.testid = testId;
  button.className = className;
  const count = document.createElement("span");
  button.append(`${label} `, count);
  return { button, count };
}

export function createQuestionItem(id) {
  const item = document.createElement("li");
  item.dataset.testid = "question";
  item.className = "question";
  item.dataset.questionId = id;
  // It takes the focus when the control that had it is gone.
  item.tabIndex = -1;
  const text = document.createElement("p");
  text.dataset.testid = "question-text";
  text.className = "question-text";
  const label = document.createElement("p");
  label.dataset.testid = "answered-label";
  label.className = "answered-label";
  label.textContent = "Answered";
  const vote = createToggleButton("vote-button", "vote", "Upvote");
  vote.count.dataset.testid = "vote-count";
  const row = document.createElement("div");
  row.className = "reactions";
  const reactions = new Map();
  for (const [emoji, testId] of REACTION_IDS) {
    const reaction = createToggleButton(testId, "reaction", emoji);
    reaction.count.dataset.testid = `${testId}-count`;
    reactions.set(emoji, reaction);
    row.append(reaction.button);
  }
  item.append(text, label, vote.button, row);
  return { item, text, label, vote, reactions };
}

function fillToggleButton({ button, count }, shownCount, pressed, name) {
  count.textContent = shownCount;
  button.setAttribute("aria-pressed", String(pressed));
  button.setAttribute("aria-label", name);
}

export function fillQuestionItem({ item, text, label, vote, reactions }, question) {
  item.classList.toggle("answered", question.answered);
  text.textContent = question.text;
  label.hidden = !question.answered;
  const votes = `${question.votes} ${question.votes === 1 ? "vote" : "votes"}`;
  fillToggleButton(vote, question.votes, question.voted, `Upvote, ${votes}`);
  for (const { emoji, count, reacted } of question.reactions) {
    fillToggleButton(reactions.get(emoji), count, reacted, `${emoji} reaction, ${count}`);
  }
}
