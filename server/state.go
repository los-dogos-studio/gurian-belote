package server

import (
	"github.com/los-dogos-studio/gurian-belote/game"
)

type TrickDump struct {
	PlayedCards    map[game.PlayerId]game.Card `json:"playedCards"`
	StartingPlayer game.PlayerId               `json:"startingPlayer"`
	Winner         *game.PlayerId              `json:"winner,omitempty"`
}

type TrumpSelectionHandDump struct {
	State           game.HandState         `json:"state"`
	TableTrumpCard  game.Card              `json:"tableTrumpCard"`
	SelectionStatus map[game.PlayerId]bool `json:"selectionStatus"`
	StartingPlayer  game.PlayerId          `json:"startingPlayer"`
}

type DeclarationDump struct {
	Type        string     `json:"type"`
	HighestCard *game.Card `json:"highestCard,omitempty"`
	Points      int        `json:"points"`
}

type InProgressHandDump struct {
	State              game.HandState                      `json:"state"`
	Trump              game.Suit                           `json:"trump"`
	Declarer           game.PlayerId                       `json:"declarer"`
	Trick              TrickDump                           `json:"trick"`
	TrickNumber        int                                 `json:"trickNumber"`
	Totals             map[game.TeamId]int                 `json:"totals"`
	PlayerDeclarations map[game.PlayerId][]DeclarationDump `json:"playerDeclarations"`
	DeclarationWinner  *game.TeamId                        `json:"declarationWinner,omitempty"`
}

type StateDump struct {
	RoomId     string                   `json:"roomId"`
	Players    map[game.PlayerId]string `json:"players"`
	Teams      map[game.TeamId][]string `json:"teams"`
	Hand       any                      `json:"hand"`
	HandNumber int                      `json:"handNumber"`
	GameState  game.GameState           `json:"gameState"`
	Scores     map[game.TeamId]int      `json:"scores"`
	LastTrick  *TrickDump               `json:"lastTrick,omitempty"`
}

type UserStateDump struct {
	GameState StateDump     `json:"gameState"`
	UserId    string        `json:"userId"`
	PlayerId  game.PlayerId `json:"playerId"`
	UserCards []game.Card   `json:"userCards"`
}

func (r *Room) dumpState() StateDump {
	return StateDump{
		RoomId:     r.Id,
		Players:    r.dumpPlayersMap(),
		Teams:      r.dumpTeams(),
		Hand:       r.dumpHand(),
		HandNumber: r.game.GetHandNumber(),
		GameState:  r.game.GetState(),
		Scores:     r.dumpScore(),
		LastTrick:  dumpTrick(r.game.GetLastTrick()),
	}
}

func (r *Room) dumpUserState(userId string) (UserStateDump, error) {
	m, ok := r.users[userId]
	if !ok {
		return UserStateDump{}, ErrUserNotInRoom
	}

	return UserStateDump{
		GameState: r.dumpState(),
		UserId:    userId,
		PlayerId:  m.playerId,
		UserCards: r.dumpUserCards(userId),
	}, nil
}

func (r *Room) dumpUserCards(userId string) []game.Card {
	u, ok := r.users[userId]
	if !ok {
		return nil
	}

	hand := r.game.GetHand()
	if hand == nil {
		return nil
	}

	cards := hand.GetPlayerCards(u.playerId)
	result := make([]game.Card, 0, len(cards))
	for card, exists := range cards {
		if exists {
			result = append(result, card)
		}
	}

	return result
}

func (r *Room) dumpPlayersMap() map[game.PlayerId]string {
	players := make(map[game.PlayerId]string)
	for id, u := range r.users {
		players[u.playerId] = id
	}
	return players
}

func (r *Room) dumpTeams() map[game.TeamId][]string {
	if r.users == nil {
		return nil
	}

	teams := make(map[game.TeamId][]string)
	for id, u := range r.users {
		teams[u.team] = append(teams[u.team], id)
	}
	return teams
}

func (r *Room) dumpHand() any {
	hand := r.game.GetHand()
	if hand == nil {
		return nil
	}

	switch hand.GetState() {
	case game.TableTrumpSelection:
		return dumpTrumpSelectionHand(hand, hand.TableTrumpSelectionStatus)
	case game.FreeTrumpSelection:
		return dumpTrumpSelectionHand(hand, hand.FreeTrumpSelectionStatus)
	case game.HandInProgress:
		if h := dumpInProgressHand(hand); h != nil {
			return h
		}
		return nil
	case game.HandFinished:
		return nil
	}
	return nil
}

func (r *Room) dumpScore() map[game.TeamId]int {
	scores := make(map[game.TeamId]int)
	for team, score := range r.game.GetScores() {
		scores[team] = score
	}
	return scores
}

func dumpTrumpSelectionHand(hand *game.Hand, selectionStatus map[game.PlayerId]bool) *TrumpSelectionHandDump {
	return &TrumpSelectionHandDump{
		State:           hand.GetState(),
		TableTrumpCard:  hand.TableTrumpCard,
		SelectionStatus: selectionStatus,
		StartingPlayer:  hand.StartingPlayer,
	}
}

func dumpInProgressHand(hand *game.Hand) *InProgressHandDump {
	trick := hand.GetTrick()
	if trick == nil {
		return nil
	}

	return &InProgressHandDump{
		State:              hand.GetState(),
		Trump:              hand.GetTrump(),
		Declarer:           hand.GetDeclarer(),
		Trick:              *dumpTrick(trick),
		TrickNumber:        hand.TrickNumber,
		Totals:             hand.Totals,
		PlayerDeclarations: dumpPlayerDeclarations(hand.PlayerDeclarations),
		DeclarationWinner:  hand.DeclarationWinner,
	}
}

func dumpPlayerDeclarations(playerDeclarations map[game.PlayerId][]game.Declaration) map[game.PlayerId][]DeclarationDump {
	result := make(map[game.PlayerId][]DeclarationDump, len(playerDeclarations))
	for player, decls := range playerDeclarations {
		dumps := make([]DeclarationDump, 0, len(decls))
		for _, d := range decls {
			dumps = append(dumps, dumpDeclaration(d))
		}
		result[player] = dumps
	}
	return result
}

var preHandDeclarationTypeNames = map[game.PreHandDeclarationType]string{
	game.Tierce:     "Tierce",
	game.Quarte:     "Quarte",
	game.Quinte:     "Quinte",
	game.Carre:      "Carre",
	game.NinesCarre: "NinesCarre",
	game.JacksCarre: "JacksCarre",
}

func dumpDeclaration(d game.Declaration) DeclarationDump {
	switch v := d.(type) {
	case game.PreHandDeclaration:
		card := v.HighestCard
		return DeclarationDump{
			Type:        preHandDeclarationTypeNames[v.Type],
			HighestCard: &card,
			Points:      v.Points(),
		}
	case game.Belote:
		return DeclarationDump{
			Type:   "Belote",
			Points: v.Points(),
		}
	default:
		return DeclarationDump{Type: "Unknown", Points: d.Points()}
	}
}

func dumpTrick(trick *game.Trick) *TrickDump {
	if trick == nil {
		return nil
	}

	var winner *game.PlayerId
	if result, err := trick.GetTrickResult(); err == nil {
		winner = &result.WinnerPlayer
	}

	return &TrickDump{
		PlayedCards:    trick.GetTableCards(),
		StartingPlayer: trick.StartingPlayer,
		Winner:         winner,
	}
}
