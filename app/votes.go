package main

import "net/http"

const questionNotFoundMessage = "This question does not exist"

func (a roomAPI) upvoteQuestion(w http.ResponseWriter, r *http.Request) {
	a.changeVote(w, r, (*question).addVote)
}

func (a roomAPI) takeBackVote(w http.ResponseWriter, r *http.Request) {
	a.changeVote(w, r, (*question).removeVote)
}

func (a roomAPI) changeVote(w http.ResponseWriter, r *http.Request, change func(*question, string) bool) {
	browserID, ok := readBrowserID(w, r)
	if !ok {
		return
	}
	a.answerChange(w, r, browserID, change)
}

// answerChange applies a browser's change to the question the request names and
// answers with the question as that browser then sees it.
func (a roomAPI) answerChange(w http.ResponseWriter, r *http.Request, browserID string, change func(*question, string) bool) {
	changed, err := a.rooms.changeQuestion(r.PathValue("code"), r.PathValue("questionId"), browserID, change)
	if err != nil {
		refuseRoomError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newQuestionResponse(changed))
}
