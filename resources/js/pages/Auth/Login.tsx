import { Link, useForm } from '@inertiajs/react';
import * as React from 'react';

import { SeoHead } from '@/components/SeoHead';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useTranslations } from '@/hooks/use-translations';
import { PublicLayout } from '@/layouts/PublicLayout';

export default function Login() {
    const { t } = useTranslations();
    const { data, setData, post, processing, errors, reset } = useForm({
        email: '',
        password: '',
        remember: false,
    });

    function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
        e.preventDefault();
        post('/login', {
            onFinish: () => reset('password'),
        });
    }

    return (
        <PublicLayout>
            <SeoHead title={t.auth.loginTitle} path="/login" />
            <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-12 sm:px-6">
                <Card>
                    <CardHeader>
                        <CardTitle className="text-xl">{t.auth.loginTitle}</CardTitle>
                        <CardDescription>{t.auth.loginDescription}</CardDescription>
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
                                    autoFocus
                                    aria-invalid={Boolean(errors.email)}
                                    required
                                />
                                {errors.email && <p className="text-destructive text-sm">{errors.email}</p>}
                            </div>

                            <div className="space-y-2">
                                <div className="flex items-center justify-between">
                                    <Label htmlFor="password">{t.auth.password}</Label>
                                    <Link
                                        href="/forgot-password"
                                        className="text-muted-foreground hover:text-foreground text-xs underline-offset-4 hover:underline"
                                    >
                                        {t.auth.forgotPasswordLink}
                                    </Link>
                                </div>
                                <Input
                                    id="password"
                                    type="password"
                                    value={data.password}
                                    onChange={(e) => setData('password', e.target.value)}
                                    autoComplete="current-password"
                                    aria-invalid={Boolean(errors.password)}
                                    required
                                />
                                {errors.password && <p className="text-destructive text-sm">{errors.password}</p>}
                            </div>

                            <div className="flex items-center gap-2">
                                <input
                                    id="remember"
                                    type="checkbox"
                                    checked={data.remember}
                                    onChange={(e) => setData('remember', e.target.checked)}
                                    className="border-input text-primary focus:ring-ring size-4 rounded"
                                />
                                <Label htmlFor="remember" className="font-normal">
                                    {t.auth.rememberMe}
                                </Label>
                            </div>
                        </CardContent>
                        <CardFooter className="mt-6 flex flex-col gap-4">
                            <Button type="submit" className="w-full" disabled={processing}>
                                {processing ? t.auth.loggingIn : t.auth.loginButton}
                            </Button>
                            <p className="text-muted-foreground text-center text-sm">
                                {t.auth.noAccount}{' '}
                                <Link
                                    href="/register"
                                    className="text-foreground font-medium underline-offset-4 hover:underline"
                                >
                                    {t.common.register}
                                </Link>
                            </p>
                        </CardFooter>
                    </form>
                </Card>
            </div>
        </PublicLayout>
    );
}
