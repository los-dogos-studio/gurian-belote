import { GameProvider } from './GameContext'
import GamePageDispatcher from './GamePageDispatcher'
import Background from '../Background'
import BottomRightOverlay from '../BottomRightOverlay'
import LanguageSelector from '../LanguageSelector'

export const BeloteApp = () => {
	return (
		<GameProvider>
			<Background>
				<GamePageDispatcher />
				<BottomRightOverlay>
					<LanguageSelector />
				</BottomRightOverlay>
			</Background>
		</GameProvider>
	)
}

export default BeloteApp
