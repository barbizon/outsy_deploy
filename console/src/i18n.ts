import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import en from './locales/en/translation.json';
import he from './locales/he/translation.json';
import ar from './locales/ar/translation.json';
import ru from './locales/ru/translation.json';
import fr from './locales/fr/translation.json';
import es from './locales/es/translation.json';
import it from './locales/it/translation.json';
import languagesJson from './system/languages.json';

// Use saved languages or defaults from JSON
const savedLanguages = localStorage.getItem('managed_languages');
const LANG_CONFIG = savedLanguages ? JSON.parse(savedLanguages) : languagesJson;

export const LANGUAGES: Record<string, { label: string; dir: 'ltr' | 'rtl'; enabled: boolean }> = LANG_CONFIG;

// Only the actually enabled ones for the UI/switcher
export const ENABLED_LANGUAGES = Object.fromEntries(
  Object.entries(LANGUAGES).filter(([_, cfg]) => cfg.enabled)
);

i18n.use(initReactI18next).init({
  resources: {
    en: { translation: en },
    he: { translation: he },
    ar: { translation: ar },
    ru: { translation: ru },
    fr: { translation: fr },
    es: { translation: es },
    it: { translation: it },
  },
  lng: localStorage.getItem('lang') || 'en',
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
});

export default i18n;
