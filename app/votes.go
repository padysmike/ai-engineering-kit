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
	changed, err := a.rooms.changeQuestion(r.PathValue("code"), r.PathValue("questionId"), browserID, change)
	if err != nil {
		refuseRoomError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newQuestionResponse(changed))
}
