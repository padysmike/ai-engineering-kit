export function questionItem(question) {
  const item = document.createElement("li");
  item.dataset.testid = "question";
  const text = document.createElement("p");
  text.dataset.testid = "question-text";
  text.className = "question-text";
  text.textContent = question.text;
  item.append(text);
  return item;
}
