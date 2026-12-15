import { Link, router, usePage } from '@inertiajs/react';
import { LayoutDashboard, LogOut, Menu, User, X } from 'lucide-react';
import * as React from 'react';

import { LanguageSwitcher } from '@/components/LanguageSwitcher';
import { ThemeSwitcher } from '@/components/ThemeSwitcher';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { useTranslations } from '@/hooks/use-translations';
import type { SharedProps } from '@/types';

interface PublicLayoutProps {
    children: React.ReactNode;
}

export function PublicLayout({ children }: PublicLayoutProps) {
    const { name, auth, status } = usePage<SharedProps>().props;
    const { t } = useTranslations();
    const [mobileMenuOpen, setMobileMenuOpen] = React.useState(false);

    const appName = name || t.common.appName;
    const user = auth.user;
    const canAccessDashboard = user?.role === 'admin' || user?.role === 'editor';

    function handleLogout() {
        router.post('/logout');
    }

    return (
        <div className="bg-background text-foreground flex min-h-screen flex-col">
            <header className="border-border bg-background/95 supports-[backdrop-filter]:bg-background/60 sticky top-0 z-40 border-b backdrop-blur">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
                    <div className="flex items-center gap-6">
                        <Link href="/" className="text-lg font-semibold tracking-tight">
                            {appName}
                        </Link>
                        <nav className="hidden items-center gap-4 md:flex">
                            <Link
                                href="/"
                                className="text-muted-foreground hover:text-foreground text-sm font-medium transition-colors"
                            >
                                {t.common.home}
                            </Link>
                        </nav>
                    </div>

                    <div className="hidden items-center gap-2 md:flex">
                        <LanguageSwitcher />
                        <ThemeSwitcher />
                        {user ? (
                            <>
                                {canAccessDashboard && (
                                    <Button variant="ghost" size="sm" asChild>
                                        <Link href="/dashboard">
                                            <LayoutDashboard className="size-4" />
                                            {t.common.dashboard}
                                        </Link>
                                    </Button>
                                )}
                                <Button variant="ghost" size="sm" asChild>
                                    <Link href="/profile">
                                        <User className="size-4" />
                                        {t.common.profile}
                                    </Link>
                                </Button>
                                <Button variant="outline" size="sm" onClick={handleLogout}>
                                    <LogOut className="size-4" />
                                    {t.common.logout}
                                </Button>
                            </>
                        ) : (
                            <>
                                <Button variant="ghost" size="sm" asChild>
                                    <Link href="/login">{t.common.login}</Link>
                                </Button>
                                <Button size="sm" asChild>
                                    <Link href="/register">{t.common.register}</Link>
                                </Button>
                            </>
                        )}
                    </div>

                    <div className="flex items-center gap-2 md:hidden">
                        <LanguageSwitcher />
                        <ThemeSwitcher />
                        <Button
                            variant="ghost"
                            size="icon"
                            aria-label={mobileMenuOpen ? t.common.closeMenu : t.common.openMenu}
                            onClick={() => setMobileMenuOpen((prev) => !prev)}
                        >
                            {mobileMenuOpen ? <X className="size-5" /> : <Menu className="size-5" />}
                        </Button>
                    </div>
                </div>

                {mobileMenuOpen && (
                    <div className="border-border bg-background border-t px-4 py-4 md:hidden">
                        <nav className="flex flex-col gap-2">
                            <Link
                                href="/"
                                className="hover:bg-accent rounded-md px-3 py-2 text-sm font-medium"
                                onClick={() => setMobileMenuOpen(false)}
                            >
                                {t.common.home}
                            </Link>
                            {user ? (
                                <>
                                    {canAccessDashboard && (
                                        <Link
                                            href="/dashboard"
                                            className="hover:bg-accent rounded-md px-3 py-2 text-sm font-medium"
                                            onClick={() => setMobileMenuOpen(false)}
                                        >
                                            {t.common.dashboard}
                                        </Link>
                                    )}
                                    <Link
                                        href="/profile"
                                        className="hover:bg-accent rounded-md px-3 py-2 text-sm font-medium"
                                        onClick={() => setMobileMenuOpen(false)}
                                    >
                                        {t.common.profile}
                                    </Link>
                                    <Button
                                        variant="outline"
                                        size="sm"
                                        className="mt-2 justify-start"
                                        onClick={handleLogout}
                                    >
                                        <LogOut className="size-4" />
                                        {t.common.logout}
                                    </Button>
                                </>
                            ) : (
                                <div className="mt-2 flex flex-col gap-2">
                                    <Button variant="outline" size="sm" asChild>
                                        <Link href="/login" onClick={() => setMobileMenuOpen(false)}>
                                            {t.common.login}
                                        </Link>
                                    </Button>
                                    <Button size="sm" asChild>
                                        <Link href="/register" onClick={() => setMobileMenuOpen(false)}>
                                            {t.common.register}
                                        </Link>
                                    </Button>
                                </div>
                            )}
                        </nav>
                    </div>
                )}
            </header>

            {status && (
                <div className="mx-auto mt-4 w-full max-w-6xl px-4 sm:px-6">
                    <Alert>
                        <AlertDescription>{status}</AlertDescription>
                    </Alert>
                </div>
            )}

            <main className="flex-1">{children}</main>

            <footer className="border-border border-t py-8">
                <div className="text-muted-foreground mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 px-4 text-sm sm:flex-row sm:px-6">
                    <p>
                        &copy; {new Date().getFullYear()} {appName}. {t.common.rightsReserved}
                    </p>
                    <div className="flex items-center gap-4">
                        <Link href="/" className="hover:text-foreground transition-colors">
                            {t.common.home}
                        </Link>
                    </div>
                </div>
            </footer>
        </div>
    );
}
