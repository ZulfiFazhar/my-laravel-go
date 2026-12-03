import { useForm, usePage } from '@inertiajs/react';
import * as React from 'react';

import { SeoHead } from '@/components/SeoHead';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';
import { useTranslations } from '@/hooks/use-translations';
import { DashboardLayout } from '@/layouts/DashboardLayout';
import { PublicLayout } from '@/layouts/PublicLayout';
import type { SharedProps } from '@/types';

export default function ProfileEdit() {
    const { auth } = usePage<SharedProps>().props;
    const { t } = useTranslations();
    const canAccessDashboard = auth.user?.role === 'admin' || auth.user?.role === 'editor';

    const { data, setData, patch, processing, errors, reset } = useForm({
        name: auth.user?.name ?? '',
        email: auth.user?.email ?? '',
        current_password: '',
        password: '',
        password_confirmation: '',
    });

    function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
        e.preventDefault();
        patch('/profile', {
            preserveScroll: true,
            onSuccess: () => reset('current_password', 'password', 'password_confirmation'),
        });
    }

    const content = (
        <>
            <SeoHead title={t.profile.title} path="/profile" />
            <div className="mx-auto max-w-2xl space-y-6">
                <div>
                    <h2 className="text-2xl font-bold tracking-tight">{t.profile.title}</h2>
                    <p className="text-muted-foreground text-sm">{t.profile.description}</p>
                </div>

                <Card>
                    <form onSubmit={handleSubmit}>
                        <CardHeader>
                            <CardTitle>{t.profile.accountSection}</CardTitle>
                            <CardDescription>{t.profile.description}</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-6">
                            <div className="space-y-4">
                                <div className="space-y-2">
                                    <Label htmlFor="name">{t.auth.name}</Label>
                                    <Input
                                        id="name"
                                        type="text"
                                        value={data.name}
                                        onChange={(e) => setData('name', e.target.value)}
                                        autoComplete="name"
                                        aria-invalid={Boolean(errors.name)}
                                        required
                                    />
                                    {errors.name && <p className="text-destructive text-sm">{errors.name}</p>}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="email">{t.auth.email}</Label>
                                    <Input
                                        id="email"
                                        type="email"
                                        value={data.email}
                                        onChange={(e) => setData('email', e.target.value)}
                                        autoComplete="email"
                                        aria-invalid={Boolean(errors.email)}
                                        required
                                    />
                                    {errors.email && <p className="text-destructive text-sm">{errors.email}</p>}
                                </div>
                            </div>

                            <Separator />

                            <div className="space-y-4">
                                <div>
                                    <h3 className="text-sm font-medium">{t.profile.passwordSection}</h3>
                                    <p className="text-muted-foreground text-xs">{t.profile.passwordHint}</p>
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="current_password">{t.profile.currentPassword}</Label>
                                    <Input
                                        id="current_password"
                                        type="password"
                                        value={data.current_password}
                                        onChange={(e) => setData('current_password', e.target.value)}
                                        autoComplete="current-password"
                                        aria-invalid={Boolean(errors.current_password)}
                                    />
                                    {errors.current_password && (
                                        <p className="text-destructive text-sm">{errors.current_password}</p>
                                    )}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="password">{t.profile.newPassword}</Label>
                                    <Input
                                        id="password"
                                        type="password"
                                        value={data.password}
                                        onChange={(e) => setData('password', e.target.value)}
                                        autoComplete="new-password"
                                        aria-invalid={Boolean(errors.password)}
                                    />
                                    {errors.password && <p className="text-destructive text-sm">{errors.password}</p>}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="password_confirmation">{t.profile.confirmNewPassword}</Label>
                                    <Input
                                        id="password_confirmation"
                                        type="password"
                                        value={data.password_confirmation}
                                        onChange={(e) => setData('password_confirmation', e.target.value)}
                                        autoComplete="new-password"
                                        aria-invalid={Boolean(errors.password_confirmation)}
                                    />
                                    {errors.password_confirmation && (
                                        <p className="text-destructive text-sm">{errors.password_confirmation}</p>
                                    )}
                                </div>
                            </div>
                        </CardContent>
                        <CardFooter className="mt-6 flex justify-end">
                            <Button type="submit" disabled={processing}>
                                {processing ? t.common.saving : t.profile.saveChanges}
                            </Button>
                        </CardFooter>
                    </form>
                </Card>
            </div>
        </>
    );

    if (canAccessDashboard) {
        return <DashboardLayout title={t.profile.title}>{content}</DashboardLayout>;
    }

    return (
        <PublicLayout>
            <div className="px-4 py-10 sm:px-6">{content}</div>
        </PublicLayout>
    );
}
