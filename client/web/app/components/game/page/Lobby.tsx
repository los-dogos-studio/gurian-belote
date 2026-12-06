import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useGameClient } from '../GameContext'
import Panel from '~/components/Panel'
import InputField from '~/components/InputField'
import Button from '~/components/Button'
import { LuCrown, LuLogIn } from 'react-icons/lu'
import Break from '~/components/Break'

const Title = () => {
	const { t } = useTranslation()

	return (
		<h1 className="text-4xl font-bold text-amber-400/90 text-center mb-8 tracking-wider">
			{t('common.appTitle')}
		</h1>
	)
}

const Lobby = () => {
	const { t } = useTranslation()
	const [userId, setUserId] = useState('')
	const [roomId, setRoomId] = useState('')
	const client = useGameClient()

	const handleJoinRoom = () => {
		client.connect(userId).then(() => {
			client.joinRoom(roomId)
		})
	}

	const handleCreateRoom = () => {
		client.connect(userId).then(() => {
			client.createRoom()
		})
	}

	return (
		<div className="w-full h-full grid place-items-center">
			<Panel className="max-w-md w-full border border-yellow-600/30 rounded-2xl p-8">
				<Title />
				<InputField
					label={t('lobby.playerName.label')}
					placeholder={t('lobby.playerName.placeholder')}
					value={userId}
					onChange={setUserId}
				/>
				<Button
					onClick={handleCreateRoom}
					disabled={!userId}
					className="mb-4"
				>
					<LuCrown className="w-5 h-5 mr-2" />
					{t('lobby.createRoom')}
				</Button>

				<Break label={t('lobby.or')} />

				<InputField
					label={t('lobby.inviteCode.label')}
					placeholder={t('lobby.inviteCode.placeholder')}
					value={roomId}
					onChange={setRoomId}
					disabled={!userId}
				/>
				<Button
					onClick={handleJoinRoom}
					disabled={!userId || !roomId}
					variant="secondary"
					className="mb-4"
				>
					<LuLogIn className="w-5 h-5 mr-2" />
					{t('lobby.joinRoom')}
				</Button>
			</Panel>
		</div>
	)
}

export default Lobby
