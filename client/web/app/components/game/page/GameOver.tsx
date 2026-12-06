import { TeamId } from '@gurian-belote/lib'
import { useTranslation } from 'react-i18next'
import { useGameState } from '../GameContext'
import Scoreboard from '../Scoreboard'

export const GameOver = () => {
	const { t } = useTranslation()
	const { gameState } = useGameState()

	const scores = {
		[t('game.teams.team1')]:
			gameState?.gameState.scores.get(TeamId.Team1) ?? 0,
		[t('game.teams.team2')]:
			gameState?.gameState.scores.get(TeamId.Team2) ?? 0,
	}

	return (
		<div className="h-full w-full relative flex flex-col items-center justify-center gap-6 p-4 text-white">
			<h1 className="text-3xl font-bold">{t('game.gameOver.title')}</h1>
			<Scoreboard scores={scores} />
		</div>
	)
}

export default GameOver
