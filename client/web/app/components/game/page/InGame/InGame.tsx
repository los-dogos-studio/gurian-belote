import { useTranslation } from 'react-i18next'
import { useGameState } from '../../GameContext'
import Scoreboard from '../../Scoreboard'
import PlayerPanel from '../../PlayerPanel'
import { HandStage, InProgressHandState, TeamId } from '@gurian-belote/lib'
import { getTablePlayers, useTeamName } from '../../player-utils'
import PlayerIcon from './PlayerIcon'
import TrumpDisplay from './TrumpDisplay'
import PlayArea from './PlayArea'
import HandStatePanel from './HandStatePanel'
import LastTrick from './LastTrick'

export const InGame = () => {
	const { t } = useTranslation()
	const { gameState } = useGameState()
	const team1Name = useTeamName(TeamId.Team1)
	const team2Name = useTeamName(TeamId.Team2)

	if (!gameState) {
		return <div className="text-white">{t('common.waitingForGame')}</div>
	}

	const {
		left: leftPlayerId,
		top: topPlayerId,
		right: rightPlayerId,
	} = getTablePlayers(gameState.playerId)

	const leftPlayerName =
		gameState.gameState.players.get(leftPlayerId) ??
		t('game.playerFallback', { id: leftPlayerId })
	const topPlayerName =
		gameState.gameState.players.get(topPlayerId) ??
		t('game.playerFallback', { id: topPlayerId })
	const rightPlayerName =
		gameState.gameState.players.get(rightPlayerId) ??
		t('game.playerFallback', { id: rightPlayerId })

	const currentPlayerId = gameState.gameState.hand?.getCurrentTurn()
	const currentPlayerOutline =
		'outline outline-1 outline-[#F3E5AB] shadow-[0_0_6px_rgba(243,229,171,0.6)]'

	const scores = [
		{
			name: team1Name,
			score: gameState.gameState.scores.get(TeamId.Team1) ?? -1,
		},
		{
			name: team2Name,
			score: gameState.gameState.scores.get(TeamId.Team2) ?? -1,
		},
	]

	return (
		<div className="h-full w-full relative gap-4 p-4 text-white">
			<div className="absolute top-2 left-2 p-3 z-10">
				{gameState.gameState.hand &&
					gameState.gameState.hand.state ===
						HandStage.HandInProgress && <HandStatePanel />}
			</div>

			<div className="absolute top-2 right-2 p-3 flex gap-4 z-10">
				{gameState.gameState.hand &&
					gameState.gameState.hand.state ===
						HandStage.HandInProgress && (
						<TrumpDisplay
							suit={
								(
									gameState.gameState
										.hand as InProgressHandState
								).trump
							}
						/>
					)}
				<Scoreboard scores={scores} className="h-min" />
			</div>

			<div className="absolute top-1/2 left-2 transform -translate-y-1/2 p-3">
				<PlayerIcon
					label={leftPlayerName}
					className={
						currentPlayerId === leftPlayerId
							? currentPlayerOutline
							: ''
					}
				/>
			</div>

			<div className="absolute top-2 left-1/2 transform -translate-x-1/2 p-3">
				<PlayerIcon
					label={topPlayerName}
					className={
						currentPlayerId === topPlayerId
							? currentPlayerOutline
							: ''
					}
				/>
			</div>

			<div className="absolute top-1/2 right-2 transform -translate-y-1/2 p-3">
				<PlayerIcon
					label={rightPlayerName}
					className={
						currentPlayerId === rightPlayerId
							? currentPlayerOutline
							: ''
					}
				/>
			</div>

			<div className="absolute bottom-2 left-1/2 transform -translate-x-1/2 p-3">
				<PlayerPanel
					className={
						currentPlayerId === gameState.playerId
							? currentPlayerOutline
							: ''
					}
				/>
			</div>

			<div className="inline-block absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-60 h-80">
				<PlayArea />
			</div>

			<div className="absolute bottom-2 left-2 p-3">
				<LastTrick />
			</div>
		</div>
	)
}

export default InGame
