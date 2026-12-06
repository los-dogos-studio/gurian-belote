import { TeamId } from '@gurian-belote/lib'
import { useTranslation } from 'react-i18next'
import { useGameState } from '../GameContext'
import { useTeamName } from '../player-utils'
import Scoreboard, { type ScoreEntry } from '../Scoreboard'

export const GameOver = () => {
	const { t } = useTranslation()
	const { gameState } = useGameState()
	const team1Name = useTeamName(TeamId.Team1)
	const team2Name = useTeamName(TeamId.Team2)

	const scores: ScoreEntry[] = [
		{
			name: team1Name,
			score: gameState?.gameState.scores.get(TeamId.Team1) ?? 0,
		},
		{
			name: team2Name,
			score: gameState?.gameState.scores.get(TeamId.Team2) ?? 0,
		},
	].sort((a, b) => b.score - a.score)

	return (
		<div className="h-full w-full relative flex flex-col items-center justify-center gap-6 p-4 text-white">
			<h1 className="text-3xl font-bold">{t('game.gameOver.title')}</h1>
			<Scoreboard scores={scores} />
		</div>
	)
}

export default GameOver
