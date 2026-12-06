import { GameStage } from '@gurian-belote/lib'
import { useTranslation } from 'react-i18next'
import { useGameState } from './GameContext'
import GameOver from './page/GameOver'
import InGame from './page/InGame'
import Lobby from './page/Lobby'
import TeamSelection from './page/TeamSelection'

export const GamePageDispatcher = () => {
	const { t } = useTranslation()
	const { gameState } = useGameState()

	if (!gameState || !gameState.gameState) {
		return <Lobby />
	}

	switch (gameState.gameState.gameState) {
		case GameStage.GameReady:
			return <TeamSelection />
		case GameStage.GameInProgress:
			return <InGame />
		case GameStage.GameFinished:
			return <GameOver />
		default:
			return <div>{t('common.unknownGameStage')}</div>
	}
}

export default GamePageDispatcher
