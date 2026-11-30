export function createQuestionItem(id) {
  const item = document.createElement("li");
  item.dataset.testid = "question";
  item.dataset.questionId = id;
  const text = document.createElement("p");
  text.dataset.testid = "question-text";
  text.className = "question-text";
  const vote = document.createElement("button");
  vote.type = "button";
  vote.dataset.testid = "vote-button";
  vote.className = "vote";
  const count = document.createElement("span");
  count.dataset.testid = "vote-count";
  vote.append("Upvote ", count);
  item.append(text, vote);
  return { item, text, vote, count };
}

export function fillQuestionItem({ text, vote, count }, question) {
  text.textContent = question.text;
  count.textContent = question.votes;
  vote.setAttribute("aria-pressed", String(question.voted));
  vote.setAttribute("aria-label", `Upvote, ${question.votes} ${question.votes === 1 ? "vote" : "votes"}`);
}
