import {
	FreeTrumpSelectionHandState,
	HandStage,
	TableTrumpSelectionHandState,
	type InProgressHandState,
} from '@gurian-belote/lib'
import { useGameState } from '../../GameContext'
import { mapTrickToPositions } from '../../player-utils'
import Trick from './Trick'
import TableTrumpQuery from './TableTrumpQuery'

const PlayArea = () => {
	const { gameState } = useGameState()

	if (!gameState) {
		return <div className="text-white">Waiting for game...</div>
	}

	if (!gameState.gameState.hand) {
		return <div />
	}

	switch (gameState.gameState.hand.state) {
		case HandStage.TableTrumpSelection:
			return TableTrumpQuery(
				(gameState.gameState.hand as TableTrumpSelectionHandState)
					.tableTrumpCard,
				'Accept Table Trump?'
			)
		case HandStage.FreeTrumpSelection:
			return TableTrumpQuery(
				(gameState.gameState.hand as FreeTrumpSelectionHandState)
					.tableTrumpCard,
				'Select Table Trump'
			)

		case HandStage.HandInProgress: {
			const inProgressHand = gameState.gameState
				.hand as InProgressHandState

			return (
				<Trick
					{...mapTrickToPositions(
						inProgressHand.trick,
						gameState.playerId
					)}
				/>
			)
		}

		default:
			return <div />
	}
}

export default PlayArea
