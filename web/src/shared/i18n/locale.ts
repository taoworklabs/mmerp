import i18n from 'i18next'

// intlLocale is the regional format numbers, dates and money take in the user's language.
export const intlLocale = () => (i18n.language === 'en' ? 'en-GB' : 'vi-VN')
