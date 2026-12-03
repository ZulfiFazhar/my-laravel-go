export type Locale = 'en' | 'id';

export type UserRole = 'admin' | 'editor' | 'user';

export type PostStatus = 'draft' | 'published';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    role: UserRole;
}

export interface UserRecord {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    role: UserRole;
    created_at: string;
    updated_at: string;
}

export interface Post {
    id: number;
    user_id: number;
    title: string;
    slug: string;
    excerpt: string | null;
    content: string;
    status: PostStatus;
    meta_title: string | null;
    meta_description: string | null;
    published_at: string | null;
    created_at: string;
    updated_at: string;
    user?: AuthUser | null;
}

export interface DashboardStats {
    published_posts: number;
    draft_posts: number;
    total_posts: number;
    users_count?: number;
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
