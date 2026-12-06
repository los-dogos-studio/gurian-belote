package game

import (
	"fmt"
	"maps"
	"slices"
)

type Hand struct {
	State          HandState
	CurrentTrick   *Trick
	TrickNumber    int
	StartingPlayer PlayerId
	Totals         map[TeamId]int
	PlayerCards    map[PlayerId]map[Card]bool

	TableTrumpCard            Card
	TableTrumpSelectionStatus map[PlayerId]bool
	FreeTrumpSelectionStatus  map[PlayerId]bool

	PlayerDeclarations map[PlayerId][]Declaration
	DeclarationWinner  *TeamId

	Trump    Suit
	Declarer PlayerId

	dealer Dealer
}

type Dealer interface {
	DealCard() (Card, error)
}

type HandState string

const (
	TableTrumpSelection HandState = "TableTrumpSelection"
	FreeTrumpSelection  HandState = "FreeTrumpSelection"
	HandInProgress      HandState = "HandInProgress"
	HandFinished        HandState = "HandFinished"
)

func NewHand(startingPlayer PlayerId, dealer Dealer) *Hand {
	tableTrumpCard, err := dealer.DealCard()
	if err != nil {
		panic(err)
	}

	hand := &Hand{
		State:                     TableTrumpSelection,
		CurrentTrick:              nil,
		TrickNumber:               0,
		StartingPlayer:            startingPlayer,
		Totals:                    nil,
		PlayerCards:               makePlayerCards(),
		TableTrumpCard:            tableTrumpCard,
		TableTrumpSelectionStatus: map[PlayerId]bool{},
		FreeTrumpSelectionStatus:  map[PlayerId]bool{},
		PlayerDeclarations:        map[PlayerId][]Declaration{},
		DeclarationWinner:         nil,
		Trump:                     Spades,
		Declarer:                  NoPlayerId,
		dealer:                    dealer,
	}

	hand.Totals = map[TeamId]int{}
	hand.Totals[Team1] = 0
	hand.Totals[Team2] = 0

	if tableTrumpCard.Rank == Jack {
		lastPlayer := hand.getLastPlayer()
		hand.PlayerCards[lastPlayer][tableTrumpCard] = true
		hand.handleTrumpSelected(lastPlayer, tableTrumpCard.Suit)
		return hand
	}

	hand.dealInitialCards()

	return hand
}

func (h *Hand) PlayCard(player PlayerId, card Card, skipDeclarations bool) (*Trick, error) {
	if h.State != HandInProgress {
		return nil, fmt.Errorf("hand is not in progress")
	}

	playerCards := slices.Collect(maps.Keys(h.PlayerCards[player]))

	if err := h.CurrentTrick.PlayCard(player, card, h.PlayerCards[player]); err != nil {
		return nil, err
	}

	if !skipDeclarations {
		if h.TrickNumber == 1 {
			for _, d := range FindPreHandDeclarations(playerCards) {
				h.PlayerDeclarations[player] = append(h.PlayerDeclarations[player], d)
			}
		}

		if card.Suit == h.Trump && (card.Rank == King || card.Rank == Queen) && HasBelote(playerCards, h.Trump) {
			h.PlayerDeclarations[player] = append(h.PlayerDeclarations[player], Belote{})
			h.Totals[player.GetTeam()] += Belote{}.Points()
		}
	}

	if h.CurrentTrick.IsFinished() {
		if h.TrickNumber == 1 {
			h.scorePreHandDeclarations()
		}

		finishedTrick := h.CurrentTrick
		trickResult, err := finishedTrick.GetTrickResult()
		if err != nil {
			panic(err)
		}
		h.handleTrickResult(trickResult)
		return finishedTrick, nil
	}

	return nil, nil
}

func (h *Hand) AcceptTableTrump(player PlayerId, accept bool) error {
	if h.State != TableTrumpSelection {
		return fmt.Errorf("table trump selection is not in progress, current state: %s", h.State)
	}

	if err := h.checkIsTrumpSelectionTurnFor(player, h.TableTrumpSelectionStatus); err != nil {
		return err
	}

	if accept {
		h.PlayerCards[player][h.TableTrumpCard] = true
		h.handleTrumpSelected(player, h.TableTrumpCard.Suit)
		return nil
	}

	h.TableTrumpSelectionStatus[player] = true
	if len(h.TableTrumpSelectionStatus) == NUM_PLAYERS {
		h.State = FreeTrumpSelection
	}

	return nil
}

func (h *Hand) SelectTrump(player PlayerId, suit *Suit) error {
	if h.State != FreeTrumpSelection {
		return fmt.Errorf("free trump selection is not in progress")
	}

	if err := h.checkIsTrumpSelectionTurnFor(player, h.FreeTrumpSelectionStatus); err != nil {
		return err
	}

	if player == h.getLastPlayer() && suit == nil {
		return fmt.Errorf("final player must select a trump suit")
	}

	if suit == nil {
		h.FreeTrumpSelectionStatus[player] = true
		return nil
	}

	if *suit == h.TableTrumpCard.Suit {
		return fmt.Errorf("trump suit cannot be the same as table trump suit")
	}

	h.PlayerCards[player][h.TableTrumpCard] = true
	h.handleTrumpSelected(player, *suit)
	return nil
}

func (h *Hand) GetTrick() *Trick {
	if h.State == HandInProgress {
		// TODO: copy?
		return h.CurrentTrick
	}
	return nil
}

// TODO: copy?
// TODO: hide?
func (h *Hand) GetPlayerCards(player PlayerId) map[Card]bool {
	return h.PlayerCards[player]
}

func (h *Hand) GetTotals() map[TeamId]int {
	return h.Totals
}

func (h *Hand) GetState() HandState {
	return h.State
}

func (h *Hand) GetTrump() Suit {
	return h.Trump
}

func (h *Hand) GetDeclarer() PlayerId {
	return h.Declarer
}

func (h *Hand) GetTableTrump() Card {
	return h.TableTrumpCard
}

func (h *Hand) GetCurrentTurn() (PlayerId, error) {
	switch h.State {
	case TableTrumpSelection:
		return h.getCurrentTrumpSelectionTurn(h.TableTrumpSelectionStatus)
	case FreeTrumpSelection:
		return h.getCurrentTrumpSelectionTurn(h.FreeTrumpSelectionStatus)
	case HandInProgress:
		return h.CurrentTrick.GetCurrentTurn()
	case HandFinished:
		return Player1, fmt.Errorf("hand is finished")
	default:
		panic(fmt.Sprintf("unexpected game.HandState: %#v", h.State))
	}
}

func (h *Hand) dealInitialCards() {
	for player := Player1; player <= Player4; player += 1 {
		for len(h.PlayerCards[player]) < NUM_CARDS_BEFORE_TRUMP {
			cardDealt, err := h.dealer.DealCard()
			if err != nil {
				panic(err)
			}
			h.PlayerCards[player][cardDealt] = true
		}
	}
}

func (h *Hand) handleTrickResult(trickResult *TrickResult) {
	h.Totals[trickResult.WinnerPlayer.GetTeam()] += trickResult.Points

	if h.checkEndCondition() {
		h.Totals[trickResult.WinnerPlayer.GetTeam()] += LAST_TRICK_BONUS
		h.applyDeclarerFailureRule()
		h.State = HandFinished
		return
	}

	h.TrickNumber++
	h.CurrentTrick = NewTrick(trickResult.WinnerPlayer, h.Trump)
}

func (h *Hand) applyDeclarerFailureRule() {
	declarerTeam := h.Declarer.GetTeam()
	opponentTeam := declarerTeam.GetOpponentTeam()

	if h.Totals[declarerTeam] <= h.Totals[opponentTeam] {
		h.Totals[opponentTeam] += h.Totals[declarerTeam]
		h.Totals[declarerTeam] = -DECLARER_FAILURE_PENALTY
	}
}

func (h *Hand) checkEndCondition() bool {
	return len(h.PlayerCards[Player1]) == 0
}

func (h *Hand) getCurrentTrumpSelectionTurn(selections map[PlayerId]bool) (PlayerId, error) {
	playerId := h.StartingPlayer
	for i := 0; i < NUM_PLAYERS; i++ {
		if !selections[playerId] {
			return playerId, nil
		}
		playerId = playerId.GetNextPlayerId()
	}
	return Player1, fmt.Errorf("all players have selected")
}

func (h *Hand) checkIsTrumpSelectionTurnFor(player PlayerId, selections map[PlayerId]bool) error {
	if selections[player] {
		return fmt.Errorf("player has already selected")
	}

	currentPlayer, err := h.getCurrentTrumpSelectionTurn(selections)
	if err != nil {
		panic(err)
	}

	if player != currentPlayer {
		return fmt.Errorf("not player's turn")
	}

	return nil
}

func (h *Hand) handleTrumpSelected(declarer PlayerId, trump Suit) {
	h.Declarer = declarer
	h.Trump = trump
	h.State = HandInProgress
	h.TrickNumber = 1
	h.CurrentTrick = NewTrick(h.StartingPlayer, h.Trump)
	h.dealCards()
}

func (h *Hand) dealCards() {
	for player := Player1; player <= Player4; player++ {
		for len(h.PlayerCards[player]) < NUM_CARDS_PER_PLAYER {
			cardDealt, err := h.dealer.DealCard()
			if err != nil {
				panic(err)
			}
			h.PlayerCards[player][cardDealt] = true
		}
	}
}

func makePlayerCards() map[PlayerId]map[Card]bool {
	playerCards := make(map[PlayerId]map[Card]bool, NUM_PLAYERS)
	for player := Player1; player <= Player4; player++ {
		playerCards[player] = make(map[Card]bool, NUM_CARDS_PER_PLAYER)
	}
	return playerCards
}

func (h *Hand) scorePreHandDeclarations() {
	bestByPlayer := map[PlayerId]*PreHandDeclaration{}

	for player, decls := range h.PlayerDeclarations {
		for _, decl := range decls {
			prehand, ok := decl.(PreHandDeclaration)
			if !ok {
				continue
			}
			if best := bestByPlayer[player]; best == nil || CompareDeclarations(prehand, *best, h.Trump) > 0 {
				r := prehand
				bestByPlayer[player] = &r
			}
		}
	}

	var winnerPlayer *PlayerId
	playerId := h.StartingPlayer
	for i := 0; i < NUM_PLAYERS; i++ {
		best := bestByPlayer[playerId]
		if best != nil {
			if winnerPlayer == nil || CompareDeclarations(*best, *bestByPlayer[*winnerPlayer], h.Trump) > 0 {
				p := playerId
				winnerPlayer = &p
			}
		}
		playerId = playerId.GetNextPlayerId()
	}

	var winner *TeamId
	if winnerPlayer != nil {
		t := winnerPlayer.GetTeam()
		winner = &t
	}

	h.DeclarationWinner = winner

	if winner != nil {
		for player, decls := range h.PlayerDeclarations {
			if player.GetTeam() != *winner {
				continue
			}
			for _, decl := range decls {
				if _, ok := decl.(Belote); !ok {
					h.Totals[*winner] += decl.Points()
				}
			}
		}
	}
}

func (h *Hand) getLastPlayer() PlayerId {
	return h.StartingPlayer.GetPreviousPlayerId()
}
