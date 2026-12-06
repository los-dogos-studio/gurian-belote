import i18n from 'i18next'
import LanguageDetector from 'i18next-browser-languagedetector'
import { initReactI18next } from 'react-i18next'
import en from './locales/en.json'
import ka from './locales/ka.json'

export interface LanguageOption {
	code: string
	shortLabel: string
	nativeName: string
}

export const SUPPORTED_LANGUAGES: readonly LanguageOption[] = [
	{ code: 'ka', shortLabel: 'KA', nativeName: 'ქართული' },
	{ code: 'en', shortLabel: 'EN', nativeName: 'English' },
]

i18n.on('languageChanged', (lng) => {
	if (typeof document !== 'undefined') {
		const resolved = i18n.resolvedLanguage ?? lng
		if (resolved) {
			document.documentElement.lang = resolved
		}
	}
})

i18n.use(LanguageDetector)
	.use(initReactI18next)
	.init({
		resources: {
			ka: { translation: ka },
			en: { translation: en },
		},
		supportedLngs: SUPPORTED_LANGUAGES.map((l) => l.code),
		load: 'languageOnly',
		fallbackLng: 'ka',
		detection: {
			order: ['querystring', 'localStorage'],
			caches: ['localStorage'],
		},
		interpolation: { escapeValue: false },
	})

export default i18n
