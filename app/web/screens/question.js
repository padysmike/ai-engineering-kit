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
  const vote = document.createElement("button");
  vote.type = "button";
  vote.dataset.testid = "vote-button";
  vote.className = "vote";
  const count = document.createElement("span");
  count.dataset.testid = "vote-count";
  vote.append("Upvote ", count);
  item.append(text, label, vote);
  return { item, text, label, vote, count };
}

export function fillQuestionItem({ item, text, label, vote, count }, question) {
  item.classList.toggle("answered", question.answered);
  text.textContent = question.text;
  label.hidden = !question.answered;
  count.textContent = question.votes;
  vote.setAttribute("aria-pressed", String(question.voted));
  vote.setAttribute("aria-label", `Upvote, ${question.votes} ${question.votes === 1 ? "vote" : "votes"}`);
}
