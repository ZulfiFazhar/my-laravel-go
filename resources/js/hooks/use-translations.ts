import { router, usePage } from '@inertiajs/react';

import { en, type Translations } from '@/locales/en';
import { id } from '@/locales/id';
import type { Locale, SharedProps } from '@/types';

const dictionaries: Record<Locale, Translations> = {
    en,
    id,
};

export function useTranslations() {
    const { locale } = usePage<SharedProps>().props;
    const activeLocale: Locale = locale === 'id' ? 'id' : 'en';
    const t = dictionaries[activeLocale];

    function switchLocale(nextLocale: Locale) {
        if (nextLocale === activeLocale) {
            return;
        }
        router.post('/locale', { locale: nextLocale }, { preserveScroll: true });
    }

    return {
        locale: activeLocale,
        t,
        switchLocale,
    };
}
