import { Link, router, usePage } from '@inertiajs/react';
import { ExternalLink, FileText, LayoutDashboard, LogOut, Menu, User, Users } from 'lucide-react';
import * as React from 'react';

import { LanguageSwitcher } from '@/components/LanguageSwitcher';
import { ThemeSwitcher } from '@/components/ThemeSwitcher';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Separator } from '@/components/ui/separator';
import { useTranslations } from '@/hooks/use-translations';
import { cn } from '@/lib/utils';
import type { SharedProps, UserRole } from '@/types';

interface DashboardLayoutProps {
    title?: string;
    children: React.ReactNode;
}

interface NavItem {
    href: string;
    label: string;
    icon: React.ComponentType<{ className?: string }>;
    roles: UserRole[];
    exact?: boolean;
}

function getInitials(name: string): string {
    return name
        .split(' ')
        .filter(Boolean)
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase() ?? '')
        .join('');
}

export function DashboardLayout({ title, children }: DashboardLayoutProps) {
    const page = usePage<SharedProps>();
    const { name, auth, status } = page.props;
    const currentUrl = page.url;
    const { t } = useTranslations();
    const [mobileOpen, setMobileOpen] = React.useState(false);

    const appName = name || t.common.appName;
    const user = auth.user;

    const navItems: NavItem[] = [
        {
            href: '/dashboard',
            label: t.nav.overview,
            icon: LayoutDashboard,
            roles: ['admin', 'editor'],
            exact: true,
        },
        {
            href: '/dashboard/posts',
            label: t.nav.posts,
            icon: FileText,
            roles: ['admin', 'editor'],
        },
        {
            href: '/dashboard/users',
            label: t.nav.users,
            icon: Users,
            roles: ['admin'],
        },
        {
            href: '/profile',
            label: t.nav.profile,
            icon: User,
            roles: ['admin', 'editor', 'user'],
        },
    ];

    const visibleNavItems = navItems.filter((item) => (user ? item.roles.includes(user.role) : false));

    function isActive(item: NavItem): boolean {
        const cleanUrl = currentUrl.split('?')[0] ?? currentUrl;
        if (item.exact) {
            return cleanUrl === item.href;
        }
        return cleanUrl === item.href || cleanUrl.startsWith(`${item.href}/`);
    }

    function handleLogout() {
        router.post('/logout');
    }

    const sidebarContent = (onNavigate?: () => void) => (
        <div className="flex h-full flex-col">
            <div className="flex h-16 items-center justify-between px-4">
                <Link href="/dashboard" className="text-base font-semibold tracking-tight" onClick={onNavigate}>
                    {appName}
                </Link>
                <Link
                    href="/"
                    className="text-muted-foreground hover:text-foreground inline-flex items-center gap-1 text-xs"
                    title={t.nav.backToSite}
                >
                    <ExternalLink className="size-3.5" />
                </Link>
            </div>

            <Separator />

            <nav className="flex-1 space-y-1 p-3" aria-label={t.nav.navigation}>
                {visibleNavItems.map((item) => {
                    const Icon = item.icon;
                    const active = isActive(item);
                    return (
                        <Link
                            key={item.href}
                            href={item.href}
                            onClick={onNavigate}
                            className={cn(
                                'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                                active
                                    ? 'bg-sidebar-accent text-sidebar-accent-foreground'
                                    : 'text-sidebar-foreground/75 hover:bg-sidebar-accent/60 hover:text-sidebar-accent-foreground',
                            )}
                        >
                            <Icon className="size-4 shrink-0" />
                            <span>{item.label}</span>
                        </Link>
                    );
                })}
            </nav>

            <Separator />

            <div className="space-y-3 p-3">
                {user && (
                    <div className="flex items-center gap-3 px-1">
                        <Avatar className="size-8">
                            <AvatarFallback>{getInitials(user.name)}</AvatarFallback>
                        </Avatar>
                        <div className="min-w-0 flex-1">
                            <p className="truncate text-sm font-medium">{user.name}</p>
                            <p className="text-muted-foreground truncate text-xs">{user.email}</p>
                        </div>
                        <Badge variant="secondary" className="capitalize">
                            {t.roles[user.role]}
                        </Badge>
                    </div>
                )}

                <div className="flex items-center justify-between gap-2">
                    <LanguageSwitcher />
                    <ThemeSwitcher />
                    <Button
                        variant="ghost"
                        size="sm"
                        className="text-muted-foreground hover:text-foreground"
                        onClick={handleLogout}
                    >
                        <LogOut className="size-4" />
                        {t.common.logout}
                    </Button>
                </div>
            </div>
        </div>
    );

    return (
        <div className="bg-background text-foreground flex min-h-screen">
            <aside className="bg-sidebar text-sidebar-foreground border-sidebar-border hidden w-64 shrink-0 border-r md:flex md:flex-col">
                {sidebarContent()}
            </aside>

            <div className="flex min-w-0 flex-1 flex-col">
                <header className="border-border bg-background flex h-16 items-center justify-between border-b px-4 sm:px-6">
                    <div className="flex items-center gap-3">
                        <Dialog open={mobileOpen} onOpenChange={setMobileOpen}>
                            <DialogTrigger asChild>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    className="md:hidden"
                                    aria-label={t.common.openMenu}
                                >
                                    <Menu className="size-5" />
                                </Button>
                            </DialogTrigger>
                            <DialogContent
                                showCloseButton={true}
                                className="bg-sidebar text-sidebar-foreground top-0 left-0 h-full max-w-64 translate-x-0 translate-y-0 rounded-none border-r p-0 sm:max-w-64"
                            >
                                <DialogHeader className="sr-only">
                                    <DialogTitle>{t.nav.navigation}</DialogTitle>
                                </DialogHeader>
                                {sidebarContent(() => setMobileOpen(false))}
                            </DialogContent>
                        </Dialog>

                        {title && <h1 className="text-lg font-semibold tracking-tight">{title}</h1>}
                    </div>

                    <div className="flex items-center gap-2 md:hidden">
                        <LanguageSwitcher />
                        <ThemeSwitcher />
                    </div>
                </header>

                <main className="flex-1 p-4 sm:p-6">
                    {status && (
                        <Alert className="mb-6">
                            <AlertDescription>{status}</AlertDescription>
                        </Alert>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}
