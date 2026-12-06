import { useTranslation } from 'react-i18next'
import { LuPlus } from 'react-icons/lu'
import { TeamId } from '@gurian-belote/lib'
import Button from '~/components/Button'
import ListPanel from '~/components/ListPanel'

interface TeamColumnProps {
	teamId: TeamId
	members: string[]
	onJoin: (teamId: TeamId) => void
}

const JoinButton = ({
	teamId,
	onJoin,
}: {
	teamId: TeamId
	onJoin: (teamId: TeamId) => void
}) => {
	const { t } = useTranslation()

	return (
		<Button onClick={() => onJoin(teamId)} variant="secondary">
			<LuPlus className="inline-block mr-2" />
			{t('teamSelection.join')}
		</Button>
	)
}

const TeamColumn = ({ teamId, members, onJoin }: TeamColumnProps) => {
	const { t } = useTranslation()

	return (
		<ListPanel
			title={
				teamId === TeamId.Team1
					? t('game.teams.team1')
					: t('game.teams.team2')
			}
			items={members}
			footer={<JoinButton teamId={teamId} onJoin={onJoin} />}
			emptyLabel={t('common.noPlayers')}
		/>
	)
}

export default TeamColumn
