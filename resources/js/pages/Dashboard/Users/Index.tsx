import { router, usePage } from '@inertiajs/react';

import { SeoHead } from '@/components/SeoHead';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { useTranslations } from '@/hooks/use-translations';
import { DashboardLayout } from '@/layouts/DashboardLayout';
import { formatDate } from '@/lib/utils';
import type { SharedProps, UserRecord, UserRole } from '@/types';

interface UsersIndexProps {
    users: UserRecord[];
}

const AVAILABLE_ROLES: UserRole[] = ['admin', 'editor', 'user'];

export default function UsersIndex({ users }: UsersIndexProps) {
    const { auth } = usePage<SharedProps>().props;
    const { locale, t } = useTranslations();

    function handleRoleChange(userId: number, role: UserRole) {
        router.patch(
            `/dashboard/users/${userId}`,
            { role },
            {
                preserveScroll: true,
            },
        );
    }

    return (
        <DashboardLayout title={t.users.title}>
            <SeoHead title={t.users.title} path="/dashboard/users" />
            <div className="space-y-6">
                <div>
                    <h2 className="text-2xl font-bold tracking-tight">{t.users.title}</h2>
                    <p className="text-muted-foreground text-sm">{t.users.description}</p>
                </div>

                <Card>
                    <CardContent className="p-0">
                        {users.length === 0 ? (
                            <div className="text-muted-foreground p-8 text-center text-sm">{t.users.empty}</div>
                        ) : (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>{t.users.columnName}</TableHead>
                                        <TableHead>{t.users.columnEmail}</TableHead>
                                        <TableHead>{t.users.columnRole}</TableHead>
                                        <TableHead>{t.users.columnJoined}</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {users.map((user) => {
                                        const isSelf = auth.user?.id === user.id;
                                        return (
                                            <TableRow key={user.id}>
                                                <TableCell className="font-medium">
                                                    <div className="flex items-center gap-2">
                                                        <span>{user.name}</span>
                                                        {isSelf && <Badge variant="outline">{t.common.you}</Badge>}
                                                    </div>
                                                </TableCell>
                                                <TableCell className="text-muted-foreground">{user.email}</TableCell>
                                                <TableCell>
                                                    <Select
                                                        value={user.role}
                                                        disabled={isSelf}
                                                        onValueChange={(value) =>
                                                            handleRoleChange(user.id, value as UserRole)
                                                        }
                                                    >
                                                        <SelectTrigger className="w-36" size="sm">
                                                            <SelectValue />
                                                        </SelectTrigger>
                                                        <SelectContent>
                                                            {AVAILABLE_ROLES.map((role) => (
                                                                <SelectItem key={role} value={role}>
                                                                    {t.roles[role]}
                                                                </SelectItem>
                                                            ))}
                                                        </SelectContent>
                                                    </Select>
                                                </TableCell>
                                                <TableCell className="text-muted-foreground">
                                                    {formatDate(user.created_at, locale)}
                                                </TableCell>
                                            </TableRow>
                                        );
                                    })}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                </Card>
            </div>
        </DashboardLayout>
    );
}
