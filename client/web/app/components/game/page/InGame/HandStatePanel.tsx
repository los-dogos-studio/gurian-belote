import { Trans, useTranslation } from 'react-i18next'
import Panel from '~/components/Panel'
import {
	TeamId,
	PlayerId,
	DeclarationType,
	HandStage,
	getTeamId,
} from '@gurian-belote/lib'
import type { InProgressHandState, Declaration } from '@gurian-belote/lib'
import { useGameState } from '../../GameContext'
import { useTeamName } from '../../player-utils'
import SuitIcon from '../../SuitIcon'

interface DeclarationLabelProps {
	decl: Declaration
}

const CARRE_TYPES = new Set([
	DeclarationType.Carre,
	DeclarationType.NinesCarre,
	DeclarationType.JacksCarre,
])

const DeclarationLabel = ({ decl }: DeclarationLabelProps) => {
	const { t } = useTranslation()
	const declarationName = t(`game.declarations.types.${decl.type}`)

	if (!decl.highestCard) {
		return <>{declarationName}</>
	}

	const rankLabel = t(`game.ranks.${decl.highestCard.rank}`)
	if (CARRE_TYPES.has(decl.type)) {
		return (
			<>
				{t('game.declarations.carreWithRank', {
					declaration: declarationName,
					rank: rankLabel,
				})}
			</>
		)
	}

	return (
		<Trans
			i18nKey="game.declarations.sequenceWithCard"
			values={{
				declaration: declarationName,
				rank: rankLabel,
			}}
			components={{
				suit: (
					<SuitIcon
						suit={decl.highestCard.suit}
						iconClassName="w-3 h-3 ml-0.5 inline-block align-[-0.125em]"
					/>
				),
			}}
		/>
	)
}

interface PlayerDeclarationsProps {
	player: PlayerId
	playerName: string
	decls: Declaration[]
	isLosingTeam: boolean
}

const PlayerDeclarations = ({
	player,
	playerName,
	decls,
	isLosingTeam,
}: PlayerDeclarationsProps) => {
	const { t } = useTranslation()

	return (
		<>
			{decls.map((decl, i) => (
				<li
					key={`${player}-${i}`}
					className={
						isLosingTeam && decl.type !== DeclarationType.Belote
							? 'line-through opacity-50'
							: ''
					}
				>
					{playerName}: <DeclarationLabel decl={decl} />
					<span className="ml-1">
						{t('game.declarations.points', { count: decl.points })}
					</span>
				</li>
			))}
		</>
	)
}

interface TeamDeclarationListProps {
	declarations: Map<PlayerId, Declaration[]>
	players: Map<PlayerId, string>
	isLosingTeam: boolean
}

const TeamDeclarationList = ({
	declarations,
	players,
	isLosingTeam,
}: TeamDeclarationListProps) => {
	const { t } = useTranslation()
	if (declarations.size === 0) return null

	const declarationsArray = Array.from(declarations.entries()).sort()

	return (
		<ul className="text-sm mt-1 opacity-80 list-disc pl-4 space-y-0.5">
			{declarationsArray.map(([player, decls]) => (
				<PlayerDeclarations
					key={player}
					player={player}
					playerName={
						players.get(player) ??
						t('game.playerFallback', { id: player })
					}
					decls={decls}
					isLosingTeam={isLosingTeam}
				/>
			))}
		</ul>
	)
}

interface DeclarerLabelProps {
	declarerName?: string
}

const DeclarerLabel = ({ declarerName }: DeclarerLabelProps) => {
	const { t } = useTranslation()

	return (
		<span
			title={
				declarerName
					? t('game.handState.declarersTooltip', {
							name: declarerName,
						})
					: undefined
			}
			className="shrink-0 text-xs font-semibold px-2 py-0.5 rounded-full bg-amber-500/20 border border-amber-400/50 text-amber-300 whitespace-nowrap"
		>
			{t('game.handState.declarers')}
		</span>
	)
}

interface TeamHandStateProps {
	name: string
	score: number
	declarations: Map<PlayerId, Declaration[]>
	players: Map<PlayerId, string>
	isLosingTeam?: boolean
	isDeclarerTeam?: boolean
	declarerName?: string
}

const TeamHandState = ({
	name,
	score,
	declarations,
	players,
	isLosingTeam = false,
	isDeclarerTeam = false,
	declarerName,
}: TeamHandStateProps) => {
	const { t } = useTranslation()

	return (
		<div>
			<h3 className="font-semibold mb-1 border-b border-white/20 pb-1 flex justify-between items-center gap-2">
				<span>{name}</span>
				{isDeclarerTeam && (
					<DeclarerLabel declarerName={declarerName} />
				)}
			</h3>
			<p className="text-sm">{t('game.handState.points', { score })}</p>
			<TeamDeclarationList
				declarations={declarations}
				players={players}
				isLosingTeam={isLosingTeam}
			/>
		</div>
	)
}

const HandStatePanel = () => {
	const { t } = useTranslation()
	const { gameState } = useGameState()
	const team1Name = useTeamName(TeamId.Team1)
	const team2Name = useTeamName(TeamId.Team2)

	if (!gameState) {
		return null
	}

	if (
		!gameState.gameState.hand ||
		gameState.gameState.hand.state !== HandStage.HandInProgress
	) {
		return null
	}

	const handState = gameState.gameState.hand as InProgressHandState
	const { totals, playerDeclarations, declarationWinner, declarer } =
		handState
	const { players } = gameState.gameState

	const declarerTeam = getTeamId(declarer)
	const declarerName =
		players.get(declarer) ?? t('game.playerFallback', { id: declarer })

	const getDeclarationsForTeam = (
		teamId: TeamId
	): Map<PlayerId, Declaration[]> => {
		const result = new Map<PlayerId, Declaration[]>()
		for (const [playerId, decls] of playerDeclarations.entries()) {
			if (decls.length > 0 && getTeamId(playerId) === teamId) {
				result.set(playerId, decls)
			}
		}
		return result
	}

	return (
		<Panel className="p-6 min-w-64 w-max max-w-sm">
			<h2 className="text-lg font-bold mb-4">
				{t('game.handState.title')}
			</h2>
			<div className="space-y-4">
				<TeamHandState
					name={team1Name}
					score={totals.get(TeamId.Team1) || 0}
					declarations={getDeclarationsForTeam(TeamId.Team1)}
					players={players}
					isLosingTeam={declarationWinner === TeamId.Team2}
					isDeclarerTeam={declarerTeam === TeamId.Team1}
					declarerName={declarerName}
				/>
				<TeamHandState
					name={team2Name}
					score={totals.get(TeamId.Team2) || 0}
					declarations={getDeclarationsForTeam(TeamId.Team2)}
					players={players}
					isLosingTeam={declarationWinner === TeamId.Team1}
					isDeclarerTeam={declarerTeam === TeamId.Team2}
					declarerName={declarerName}
				/>
			</div>
		</Panel>
	)
}

export default HandStatePanel
