package game

import "maps"

// The methods here change the room in place, so commands call them on a clone.

func (r *Room) enter(phase Phase, deadline int64) {
	r.Public.Phase = phase
	r.Public.PhaseID++
	r.Public.Deadline = deadline
	r.Public.Lock = nil
	r.Public.Result = nil
}

// setCard keeps the author's readable copy the same as the secret one.
func (r *Room) setCard(uid string, card Card) {
	r.Secret.Cards[uid] = card
	r.Cards[uid] = card
}

func (r *Room) allSent() bool {
	for _, p := range r.Public.Players {
		if !p.Sent && !p.Left {
			return false
		}
	}
	return true
}

// finishWriting starts the first turn. Players without an answer get no turn.
func (r *Room) finishWriting(now int64) {
	r.Secret.TurnOrder = nil
	for _, uid := range r.playersInOrder() {
		if r.Secret.Cards[uid].Answer != "" {
			r.Secret.TurnOrder = append(r.Secret.TurnOrder, uid)
		}
	}
	if len(r.Secret.TurnOrder) == 0 {
		r.backToLobby()
		return
	}
	r.startTurn(0, now)
}

func (r *Room) authorAt(index int) string {
	if index >= len(r.Secret.TurnOrder) {
		return ""
	}
	return r.Secret.TurnOrder[index]
}

// startTurn puts one answer in front of everyone, or ends the game if none are left.
func (r *Room) startTurn(index int, now int64) {
	author := r.authorAt(index)
	if author == "" {
		r.enter(Finished, 0)
		r.Public.Turn = nil
		return
	}
	r.enter(Guessing, now+int64(r.Public.Settings.GuessSeconds)*1000)
	card := r.Secret.Cards[author]
	r.Public.Turn = &Turn{
		Index:     index,
		Total:     len(r.Secret.TurnOrder),
		AuthorUID: author,
		Low:       card.Low,
		High:      card.High,
		Answer:    card.Answer,
	}
}

func (r *Room) reveal(guess int, now int64) {
	turn := r.Public.Turn
	target := r.Secret.Cards[turn.AuthorUID].Target
	points := Score(guess, target)
	r.enter(Reveal, now+revealMillis)
	r.Public.GroupScore += points
	r.Public.ScoredTurns++
	r.Public.Result = &Result{
		Target:        target,
		Guess:         guess,
		Points:        points,
		NextAuthorUID: r.authorAt(turn.Index + 1),
	}
}

// backToLobby clears the game, drops anyone who left, and seats anyone who joined while it was running.
func (r *Room) backToLobby() {
	r.enter(Lobby, 0)
	r.Public.Turn = nil
	r.Public.GroupScore = 0
	r.Public.ScoredTurns = 0
	r.Secret = Secret{}
	r.Cards = nil
	maps.DeleteFunc(r.Public.Players, func(_ string, p Player) bool { return p.Left })
	for uid, p := range r.Public.Waiting {
		r.Public.Players[uid] = p
	}
	r.Public.Waiting = nil
	for uid, p := range r.Public.Players {
		p.Sent = false
		r.Public.Players[uid] = p
	}
}

// Score turns the gap between the guess and the arrow into 0 to 10 points.
func Score(guess, target int) int {
	gap := guess - target
	if gap < 0 {
		gap = -gap
	}
	return max(0, 10-gap/3)
}
