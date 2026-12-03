import { Link, useForm } from '@inertiajs/react';
import * as React from 'react';

import { SeoHead } from '@/components/SeoHead';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useTranslations } from '@/hooks/use-translations';
import { PublicLayout } from '@/layouts/PublicLayout';

export default function ForgotPassword() {
    const { t } = useTranslations();
    const { data, setData, post, processing, errors } = useForm({
        email: '',
    });

    function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
        e.preventDefault();
        post('/forgot-password');
    }

    return (
        <PublicLayout>
            <SeoHead title={t.auth.forgotPasswordTitle} path="/forgot-password" />
            <div className="mx-auto flex max-w-md flex-col justify-center px-4 py-12 sm:px-6">
                <Card>
                    <CardHeader>
                        <CardTitle className="text-xl">{t.auth.forgotPasswordTitle}</CardTitle>
                        <CardDescription>{t.auth.forgotPasswordDescription}</CardDescription>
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
                        </CardContent>
                        <CardFooter className="mt-6 flex flex-col gap-4">
                            <Button type="submit" className="w-full" disabled={processing}>
                                {processing ? t.auth.sendingResetCode : t.auth.sendResetCode}
                            </Button>
                            <Link
                                href="/login"
                                className="text-muted-foreground hover:text-foreground text-center text-sm underline-offset-4 hover:underline"
                            >
                                {t.auth.backToLogin}
                            </Link>
                        </CardFooter>
                    </form>
                </Card>
            </div>
        </PublicLayout>
    );
}
