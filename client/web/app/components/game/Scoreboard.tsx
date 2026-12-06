import { useTranslation } from 'react-i18next'
import Panel from '../Panel'

export interface ScoreEntry {
	name: string
	score: number
}

interface ScoreboardProps {
	scores: ScoreEntry[]
	className?: string
}

export const Scoreboard = ({ scores, className = '' }: ScoreboardProps) => {
	const { t } = useTranslation()

	return (
		<Panel className={'p-8 ' + className}>
			<h2 className="text-lg font-bold mb-6">
				{t('game.scoreboard.title')}
			</h2>
			<ul className="space-y-1">
				{scores.map(({ name, score }) => (
					<li key={name} className="flex justify-between">
						<span className="mr-4">{name}</span>
						<span>{score}</span>
					</li>
				))}
			</ul>
		</Panel>
	)
}

export default Scoreboard
