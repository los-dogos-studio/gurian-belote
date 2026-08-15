import { TeamId } from '@gurian-belote/lib'
import { useGameState } from '../GameContext'
import Scoreboard from '../Scoreboard'

export const GameOver = () => {
	const { gameState } = useGameState()

	const scores = {
		'Team 1': gameState?.gameState.scores.get(TeamId.Team1) ?? 0,
		'Team 2': gameState?.gameState.scores.get(TeamId.Team2) ?? 0,
	}

	return (
		<div className="h-full w-full relative flex flex-col items-center justify-center gap-6 p-4 text-white">
			<h1 className="text-3xl font-bold">Game Over</h1>
			<Scoreboard scores={scores} />
		</div>
	)
}

export default GameOver
