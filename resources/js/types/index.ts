export type Locale = 'en' | 'id';

export type UserRole = 'admin' | 'editor' | 'user';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    role: UserRole;
}

export interface SharedProps {
    [key: string]: unknown;
    name: string;
    appUrl: string;
    status?: string | null;
    locale: Locale;
    auth: {
        user: AuthUser | null;
    };
}
