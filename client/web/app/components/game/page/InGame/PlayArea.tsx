import { useState, type CSSProperties } from 'react'
import { useTranslation } from 'react-i18next'
import {
	FreeTrumpSelectionHandState,
	HandStage,
	TableTrumpSelectionHandState,
	type InProgressHandState,
} from '@gurian-belote/lib'
import { useGameState } from '../../GameContext'
import {
	type PlayerPosition,
	getPlayerPosition,
	mapTrickToPositions,
} from '../../player-utils'
import Trick from './Trick'
import TableTrumpQuery from './TableTrumpQuery'

const COLLECT_VARS: Record<PlayerPosition, CSSProperties> = {
	left: { '--tx': 'calc(-1 * min(38vw, 280px))' } as CSSProperties,
	right: { '--tx': 'min(38vw, 280px)' } as CSSProperties,
	top: { '--ty': 'calc(-1 * min(38vh, 280px))' } as CSSProperties,
	bottom: { '--ty': 'min(38vh, 280px)' } as CSSProperties,
}

const PlayArea = () => {
	const { t } = useTranslation()
	const { gameState } = useGameState()
	const { hand, handNumber, lastTrick } = gameState?.gameState ?? {}
	const inProgress =
		hand?.state === HandStage.HandInProgress
			? (hand as InProgressHandState)
			: undefined
	const trickKey =
		!lastTrick || handNumber === undefined
			? ''
			: inProgress && inProgress.trickNumber > 1
				? `${handNumber}-${inProgress.trickNumber - 1}`
				: `${handNumber - 1}-8`
	const [prevKey, setPrevKey] = useState(trickKey)
	const [collecting, setCollecting] = useState(false)
	if (trickKey !== prevKey) {
		setPrevKey(trickKey)
		setCollecting(Boolean(trickKey && lastTrick?.winner))
	}

	if (!gameState) {
		return <div className="text-white">{t('common.waitingForGame')}</div>
	}

	if (!gameState.gameState.hand) {
		return <div />
	}

	switch (
		collecting && lastTrick
			? HandStage.HandInProgress
			: gameState.gameState.hand.state
	) {
		case HandStage.TableTrumpSelection:
			return TableTrumpQuery(
				(gameState.gameState.hand as TableTrumpSelectionHandState)
					.tableTrumpCard,
				t('game.trump.acceptPrompt')
			)
		case HandStage.FreeTrumpSelection:
			return TableTrumpQuery(
				(gameState.gameState.hand as FreeTrumpSelectionHandState)
					.tableTrumpCard,
				t('game.trump.selectPrompt')
			)

		case HandStage.HandInProgress: {
			const trick = (collecting && lastTrick) || inProgress!.trick
			const winPos =
				collecting && lastTrick?.winner
					? getPlayerPosition(lastTrick.winner, gameState.playerId)
					: undefined

			return (
				<div
					key={collecting ? trickKey : undefined}
					className={`w-full h-full ${winPos ? 'animate-collect' : ''}`}
					style={winPos ? COLLECT_VARS[winPos] : undefined}
					onAnimationEnd={() => setCollecting(false)}
				>
					<Trick
						{...mapTrickToPositions(trick, gameState.playerId)}
					/>
				</div>
			)
		}

		default:
			return <div />
	}
}

export default PlayArea
