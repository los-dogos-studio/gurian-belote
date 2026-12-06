import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { LuLayers } from 'react-icons/lu'
import { HandStage, type InProgressHandState } from '@gurian-belote/lib'
import { useGameState } from '../../GameContext'
import { mapTrickToPositions } from '../../player-utils'
import Trick from './Trick'
import Button from '~/components/Button'

const LastTrickPopup = () => {
	const { gameState } = useGameState()

	if (!gameState) return null

	const lastTrick = gameState.gameState.lastTrick
	if (!lastTrick) return null

	return (
		<div
			className="absolute bottom-full left-0 mb-2 rounded-xl
				bg-black/70 backdrop-blur-sm border border-white/10 p-2
				w-[190px] h-[240px] overflow-hidden z-20"
		>
			<div className="absolute w-60 h-80 top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 scale-[0.65] origin-center">
				<Trick
					{...mapTrickToPositions(lastTrick, gameState.playerId)}
				/>
			</div>
		</div>
	)
}

const LastTrick = () => {
	const { t } = useTranslation()
	const [open, setOpen] = useState(false)
	const { gameState } = useGameState()

	const hand = gameState?.gameState.hand
	const canShowLastTrick =
		Boolean(gameState?.gameState.lastTrick) &&
		hand?.state === HandStage.HandInProgress &&
		(hand as InProgressHandState).trickNumber > 1

	if (!canShowLastTrick && open) {
		setOpen(false)
	}

	if (!canShowLastTrick) return null

	return (
		<div className="relative">
			<Button
				onClick={() => setOpen((prev) => !prev)}
				variant="secondary"
				className="w-auto px-2.5 py-1.5 text-xs flex items-center gap-1.5"
			>
				<LuLayers className="w-4 h-4" />
				<span>{t('game.lastTrick.button')}</span>
			</Button>

			{open && <LastTrickPopup />}
		</div>
	)
}

export default LastTrick
