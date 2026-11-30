package main

import (
	"net/http"
	"slices"
)

const emojiNotAvailableMessage = "This emoji is not available"

// reactionEmojis is the whole set, in the order a question shows it.
var reactionEmojis = []string{"👍", "❤️", "😂", "🤔", "👏"}

// addReaction and removeReaction give the change that one browser's reaction
// with the emoji makes. The change reports whether it changed the question.
func addReaction(emoji string) func(*question, string) bool {
	return func(q *question, browserID string) bool {
		if q.reactions[emoji][browserID] {
			return false
		}
		if q.reactions == nil {
			q.reactions = map[string]map[string]bool{}
		}
		if q.reactions[emoji] == nil {
			q.reactions[emoji] = map[string]bool{}
		}
		q.reactions[emoji][browserID] = true
		return true
	}
}

func removeReaction(emoji string) func(*question, string) bool {
	return func(q *question, browserID string) bool {
		had := q.reactions[emoji][browserID]
		delete(q.reactions[emoji], browserID)
		return had
	}
}

// reactionsFor lists every emoji with its count, as one browser sees it.
func (q *question) reactionsFor(browserID string) []reactionResponse {
	reactions := make([]reactionResponse, len(reactionEmojis))
	for i, emoji := range reactionEmojis {
		by := q.reactions[emoji]
		reactions[i] = reactionResponse{Emoji: emoji, Count: len(by), Reacted: by[browserID]}
	}
	return reactions
}

func (a roomAPI) reactToQuestion(w http.ResponseWriter, r *http.Request) {
	a.changeReaction(w, r, addReaction)
}

func (a roomAPI) removeReaction(w http.ResponseWriter, r *http.Request) {
	a.changeReaction(w, r, removeReaction)
}

func (a roomAPI) changeReaction(w http.ResponseWriter, r *http.Request, change func(string) func(*question, string) bool) {
	browserID, ok := readBrowserID(w, r)
	if !ok {
		return
	}
	emoji := r.PathValue("emoji")
	if !slices.Contains(reactionEmojis, emoji) {
		refuse(w, http.StatusBadRequest, emojiNotAvailableMessage)
		return
	}
	a.answerChange(w, r, browserID, change(emoji))
}
