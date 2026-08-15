import { getNextPlayerId, type PlayerId, type Trick } from '@gurian-belote/lib'

export enum PlayerPosition {
	Left = 'left',
	Top = 'top',
	Right = 'right',
	Bottom = 'bottom',
}

export function getTablePlayers(selfId: PlayerId) {
	const left = getNextPlayerId(selfId)
	const top = getNextPlayerId(left)
	const right = getNextPlayerId(top)

	return {
		bottom: selfId,
		left,
		top,
		right,
	}
}

export function getPlayerPosition(
	targetPlayerId: PlayerId,
	selfId: PlayerId
): PlayerPosition | undefined {
	const { bottom, left, top, right } = getTablePlayers(selfId)

	switch (targetPlayerId) {
		case bottom:
			return PlayerPosition.Bottom
		case left:
			return PlayerPosition.Left
		case top:
			return PlayerPosition.Top
		case right:
			return PlayerPosition.Right
		default:
			return undefined
	}
}

export function mapTrickToPositions(trick: Trick, selfId: PlayerId) {
	const { bottom, left, top, right } = getTablePlayers(selfId)

	return {
		bottom: trick.playedCards.get(bottom),
		left: trick.playedCards.get(left),
		top: trick.playedCards.get(top),
		right: trick.playedCards.get(right),
		startingPosition: getPlayerPosition(trick.startingPlayer, selfId),
	}
}
