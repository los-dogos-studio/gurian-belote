import { useTranslation } from 'react-i18next'
import { LuGlobe } from 'react-icons/lu'
import { SUPPORTED_LANGUAGES } from '~/i18n'

export const LanguageSelector = () => {
	const { t, i18n } = useTranslation()

	const resolved = i18n.resolvedLanguage ?? i18n.language
	const currentLanguage =
		SUPPORTED_LANGUAGES.find((l) => l.code === resolved) ??
		SUPPORTED_LANGUAGES.find((l) => resolved?.startsWith(`${l.code}-`)) ??
		SUPPORTED_LANGUAGES[0]

	const currentIndex = SUPPORTED_LANGUAGES.indexOf(currentLanguage)
	const nextLanguage =
		SUPPORTED_LANGUAGES[(currentIndex + 1) % SUPPORTED_LANGUAGES.length]

	const handleToggle = () => {
		if (nextLanguage.code !== currentLanguage.code) {
			void i18n.changeLanguage(nextLanguage.code)
		}
	}

	const label = t('common.languageSelector.label', {
		language: nextLanguage.nativeName,
	})

	return (
		<button
			type="button"
			aria-label={label}
			title={label}
			onClick={handleToggle}
			className="group flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-semibold tracking-wider backdrop-blur-sm border transition-colors duration-200 cursor-pointer focus:outline-none focus-visible:ring-2 focus-visible:ring-yellow-600/40 bg-gray-800/30 border-gray-700/40 text-gray-400 hover:bg-gray-800/70 hover:border-yellow-600/40 hover:text-amber-100"
		>
			<LuGlobe
				className="w-3.5 h-3.5 shrink-0 transition-colors duration-200 text-gray-500 group-hover:text-amber-100/80"
				aria-hidden="true"
			/>
			<span>{currentLanguage.shortLabel}</span>
		</button>
	)
}

export default LanguageSelector
