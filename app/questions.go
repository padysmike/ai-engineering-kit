package main

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	maxQuestionLength      = 280
	emptyQuestionMessage   = "A question cannot be empty"
	tooLongQuestionMessage = "A question can have at most 280 characters"
)

var reactionEmojis = []string{"👍", "❤️", "😂", "🤔", "👏"}

type question struct {
	id       string
	text     string
	voters   map[string]bool
	answered bool
}

// addVote and removeVote report whether they changed the question.
func (q *question) addVote(browserID string) bool {
	had := q.voters[browserID]
	q.voters[browserID] = true
	return !had
}

func (q *question) removeVote(browserID string) bool {
	had := q.voters[browserID]
	delete(q.voters, browserID)
	return had
}

// questionView is a copy of a question as one browser sees it.
type questionView struct {
	id       string
	text     string
	votes    int
	voted    bool
	answered bool
}

func (q *question) viewFor(browserID string) questionView {
	return questionView{id: q.id, text: q.text, votes: len(q.voters), voted: q.voters[browserID], answered: q.answered}
}

type newQuestionRequest struct {
	Text *string `json:"text"`
}

type reactionResponse struct {
	Emoji   string `json:"emoji"`
	Count   int    `json:"count"`
	Reacted bool   `json:"reacted"`
}

type questionResponse struct {
	ID        string             `json:"id"`
	Text      string             `json:"text"`
	Votes     int                `json:"votes"`
	Voted     bool               `json:"voted"`
	Answered  bool               `json:"answered"`
	Reactions []reactionResponse `json:"reactions"`
}

func newQuestionResponse(q questionView) questionResponse {
	reactions := make([]reactionResponse, len(reactionEmojis))
	for i, emoji := range reactionEmojis {
		reactions[i] = reactionResponse{Emoji: emoji}
	}
	return questionResponse{
		ID: q.id, Text: q.text, Votes: q.votes, Voted: q.voted, Answered: q.answered, Reactions: reactions,
	}
}

func questionResponses(questions []questionView) []questionResponse {
	responses := make([]questionResponse, len(questions))
	for i, each := range questions {
		responses[i] = newQuestionResponse(each)
	}
	return responses
}

func (a roomAPI) postQuestion(w http.ResponseWriter, r *http.Request) {
	text, ok := readQuestionText(w, r)
	if !ok {
		return
	}
	added, err := a.rooms.addQuestion(r.PathValue("code"), text)
	if err != nil {
		refuseRoomError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newQuestionResponse(added))
}

// readQuestionText returns the trimmed text of a new question. It answers the
// refusal itself and returns false when the request holds no acceptable text.
func readQuestionText(w http.ResponseWriter, r *http.Request) (string, bool) {
	var request newQuestionRequest
	if !decodeBody(w, r, &request) {
		return "", false
	}
	if request.Text == nil {
		refuse(w, http.StatusBadRequest, invalidRequestMessage)
		return "", false
	}
	text := strings.TrimSpace(*request.Text)
	if problem := questionTextProblem(text); problem != "" {
		refuse(w, http.StatusBadRequest, problem)
		return "", false
	}
	return text, true
}

func questionTextProblem(text string) string {
	switch {
	case text == "":
		return emptyQuestionMessage
	case utf8.RuneCountInString(text) > maxQuestionLength:
		return tooLongQuestionMessage
	default:
		return ""
	}
}
