import { Link, usePage } from '@inertiajs/react';
import { FileCheck2, FilePenLine, FileText, Plus, Users } from 'lucide-react';

import { SeoHead } from '@/components/SeoHead';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { useTranslations } from '@/hooks/use-translations';
import { DashboardLayout } from '@/layouts/DashboardLayout';
import type { DashboardStats, SharedProps } from '@/types';

interface DashboardIndexProps {
    stats: DashboardStats;
}

export default function DashboardIndex({ stats }: DashboardIndexProps) {
    const { auth } = usePage<SharedProps>().props;
    const { t } = useTranslations();

    const showUsersCard = typeof stats.users_count === 'number';

    return (
        <DashboardLayout title={t.dashboard.title}>
            <SeoHead title={t.dashboard.title} path="/dashboard" />
            <div className="space-y-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="text-2xl font-bold tracking-tight">
                            {t.dashboard.welcomePrefix} {auth.user?.name}
                        </h2>
                        <p className="text-muted-foreground text-sm">{t.dashboard.subtitle}</p>
                    </div>
                    <Button asChild>
                        <Link href="/dashboard/posts/create">
                            <Plus className="size-4" />
                            {t.dashboard.newPost}
                        </Link>
                    </Button>
                </div>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <Card>
                        <CardHeader className="flex flex-row items-center justify-between pb-2">
                            <CardTitle className="text-muted-foreground text-sm font-medium">
                                {t.dashboard.totalPosts}
                            </CardTitle>
                            <FileText className="text-muted-foreground size-4" />
                        </CardHeader>
                        <CardContent>
                            <p className="text-3xl font-bold">{stats.total_posts}</p>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader className="flex flex-row items-center justify-between pb-2">
                            <CardTitle className="text-muted-foreground text-sm font-medium">
                                {t.dashboard.publishedPosts}
                            </CardTitle>
                            <FileCheck2 className="text-muted-foreground size-4" />
                        </CardHeader>
                        <CardContent>
                            <p className="text-3xl font-bold">{stats.published_posts}</p>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader className="flex flex-row items-center justify-between pb-2">
                            <CardTitle className="text-muted-foreground text-sm font-medium">
                                {t.dashboard.draftPosts}
                            </CardTitle>
                            <FilePenLine className="text-muted-foreground size-4" />
                        </CardHeader>
                        <CardContent>
                            <p className="text-3xl font-bold">{stats.draft_posts}</p>
                        </CardContent>
                    </Card>

                    {showUsersCard && (
                        <Card>
                            <CardHeader className="flex flex-row items-center justify-between pb-2">
                                <CardTitle className="text-muted-foreground text-sm font-medium">
                                    {t.dashboard.totalUsers}
                                </CardTitle>
                                <Users className="text-muted-foreground size-4" />
                            </CardHeader>
                            <CardContent>
                                <p className="text-3xl font-bold">{stats.users_count}</p>
                            </CardContent>
                        </Card>
                    )}
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle className="text-base">{t.dashboard.quickActions}</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-wrap gap-3">
                        <Button asChild>
                            <Link href="/dashboard/posts/create">
                                <Plus className="size-4" />
                                {t.dashboard.newPost}
                            </Link>
                        </Button>
                        <Button variant="outline" asChild>
                            <Link href="/dashboard/posts">{t.dashboard.managePosts}</Link>
                        </Button>
                        {showUsersCard && (
                            <Button variant="outline" asChild>
                                <Link href="/dashboard/users">{t.dashboard.manageUsers}</Link>
                            </Button>
                        )}
                    </CardContent>
                </Card>
            </div>
        </DashboardLayout>
    );
}
