import { Link, useForm } from '@inertiajs/react';
import * as React from 'react';

import { SeoHead } from '@/components/SeoHead';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useTranslations } from '@/hooks/use-translations';
import { PublicLayout } from '@/layouts/PublicLayout';

interface ResetPasswordProps {
    email?: string;
}

export default function ResetPassword({ email = '' }: ResetPasswordProps) {
    const { t } = useTranslations();
    const { data, setData, post, processing, errors, reset } = useForm({
        email,
        code: '',
        password: '',
        password_confirmation: '',
    });

    function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
        e.preventDefault();
        post('/reset-password', {
            onFinish: () => reset('password', 'password_confirmation'),
        });
    }

    return (
        <PublicLayout>
            <SeoHead title={t.auth.resetPasswordTitle} path="/reset-password" />
            <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-12 sm:px-6">
                <Card>
                    <CardHeader>
                        <CardTitle className="text-xl">{t.auth.resetPasswordTitle}</CardTitle>
                        <CardDescription>{t.auth.resetPasswordDescription}</CardDescription>
                    </CardHeader>
                    <form onSubmit={handleSubmit}>
                        <CardContent className="space-y-4">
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

                            <div className="space-y-2">
                                <Label htmlFor="code">{t.auth.resetCode}</Label>
                                <Input
                                    id="code"
                                    type="text"
                                    inputMode="numeric"
                                    maxLength={6}
                                    placeholder={t.auth.resetCodePlaceholder}
                                    value={data.code}
                                    onChange={(e) => setData('code', e.target.value)}
                                    autoFocus
                                    aria-invalid={Boolean(errors.code)}
                                    required
                                />
                                {errors.code && <p className="text-destructive text-sm">{errors.code}</p>}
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
                                    required
                                />
                                {errors.password && <p className="text-destructive text-sm">{errors.password}</p>}
                            </div>

                            <div className="space-y-2">
                                <Label htmlFor="password_confirmation">{t.auth.passwordConfirmation}</Label>
                                <Input
                                    id="password_confirmation"
                                    type="password"
                                    value={data.password_confirmation}
                                    onChange={(e) => setData('password_confirmation', e.target.value)}
                                    autoComplete="new-password"
                                    aria-invalid={Boolean(errors.password_confirmation)}
                                    required
                                />
                                {errors.password_confirmation && (
                                    <p className="text-destructive text-sm">{errors.password_confirmation}</p>
                                )}
                            </div>
                        </CardContent>
                        <CardFooter className="mt-6 flex flex-col gap-4">
                            <Button type="submit" className="w-full" disabled={processing}>
                                {processing ? t.auth.resettingPassword : t.auth.resetPasswordButton}
                            </Button>
                            <div className="flex items-center justify-between text-sm">
                                <Link
                                    href="/forgot-password"
                                    className="text-muted-foreground hover:text-foreground underline-offset-4 hover:underline"
                                >
                                    {t.auth.resendCode}
                                </Link>
                                <Link
                                    href="/login"
                                    className="text-muted-foreground hover:text-foreground underline-offset-4 hover:underline"
                                >
                                    {t.auth.backToLogin}
                                </Link>
                            </div>
                        </CardFooter>
                    </form>
                </Card>
            </div>
        </PublicLayout>
    );
}
