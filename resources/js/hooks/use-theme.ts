import * as React from 'react';

export type Theme = 'light' | 'dark' | 'system';

const STORAGE_KEY = 'theme';
const listeners = new Set<() => void>();

function readTheme(): Theme {
    const stored = localStorage.getItem(STORAGE_KEY);
    return stored === 'light' || stored === 'dark' ? stored : 'system';
}

function applyTheme(theme: Theme) {
    const dark = theme === 'dark' || (theme === 'system' && matchMedia('(prefers-color-scheme: dark)').matches);
    document.documentElement.classList.toggle('dark', dark);
    document.documentElement.style.colorScheme = dark ? 'dark' : 'light';
}

function subscribe(listener: () => void) {
    listeners.add(listener);
    const media = matchMedia('(prefers-color-scheme: dark)');
    const onSystemChange = () => {
        if (readTheme() === 'system') {
            applyTheme('system');
        }
    };
    media.addEventListener('change', onSystemChange);
    window.addEventListener('storage', listener);

    return () => {
        listeners.delete(listener);
        media.removeEventListener('change', onSystemChange);
        window.removeEventListener('storage', listener);
    };
}

export function useTheme() {
    const theme = React.useSyncExternalStore(subscribe, readTheme, () => 'system' as Theme);

    const setTheme = React.useCallback((next: Theme) => {
        if (next === 'system') {
            localStorage.removeItem(STORAGE_KEY);
        } else {
            localStorage.setItem(STORAGE_KEY, next);
        }
        applyTheme(next);
        listeners.forEach((listener) => listener());
    }, []);

    return { theme, setTheme };
}
