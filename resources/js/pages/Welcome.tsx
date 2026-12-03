import { Link } from '@inertiajs/react';
import { ArrowRight, Calendar, User } from 'lucide-react';

import { SeoHead } from '@/components/SeoHead';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { useTranslations } from '@/hooks/use-translations';
import { PublicLayout } from '@/layouts/PublicLayout';
import { formatDate } from '@/lib/utils';
import type { Post } from '@/types';

interface WelcomeProps {
    laravelVersion?: string;
    posts?: Post[];
}

export default function Welcome({ posts = [] }: WelcomeProps) {
    const { locale, t } = useTranslations();

    return (
        <PublicLayout>
            <SeoHead title={t.common.home} description={t.blog.heroSubtitle} path="/" />

            <section className="border-border border-b py-12 sm:py-16">
                <div className="mx-auto max-w-6xl px-4 sm:px-6">
                    <div className="max-w-2xl space-y-3">
                        <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">{t.blog.heroTitle}</h1>
                        <p className="text-muted-foreground text-base sm:text-lg">{t.blog.heroSubtitle}</p>
                    </div>
                </div>
            </section>

            <section className="mx-auto max-w-6xl px-4 py-12 sm:px-6">
                <h2 className="mb-6 text-xl font-semibold tracking-tight">{t.blog.latestPosts}</h2>

                {posts.length === 0 ? (
                    <Card>
                        <CardContent className="text-muted-foreground py-12 text-center text-sm">
                            {t.blog.noPosts}
                        </CardContent>
                    </Card>
                ) : (
                    <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                        {posts.map((post) => (
                            <Card
                                key={post.id}
                                className="flex flex-col justify-between transition-shadow hover:shadow-md"
                            >
                                <CardHeader>
                                    <div className="text-muted-foreground mb-2 flex flex-wrap items-center gap-3 text-xs">
                                        <span className="inline-flex items-center gap-1">
                                            <Calendar className="size-3.5" />
                                            {formatDate(post.published_at ?? post.created_at, locale)}
                                        </span>
                                        {post.user?.name && (
                                            <span className="inline-flex items-center gap-1">
                                                <User className="size-3.5" />
                                                {post.user.name}
                                            </span>
                                        )}
                                    </div>
                                    <CardTitle className="text-lg leading-snug">
                                        <Link
                                            href={`/blog/${post.slug}`}
                                            className="hover:underline underline-offset-4"
                                        >
                                            {post.title}
                                        </Link>
                                    </CardTitle>
                                    {post.excerpt && (
                                        <CardDescription className="line-clamp-3 pt-1">{post.excerpt}</CardDescription>
                                    )}
                                </CardHeader>
                                <CardFooter>
                                    <Link
                                        href={`/blog/${post.slug}`}
                                        className="text-primary inline-flex items-center gap-1.5 text-sm font-medium hover:underline underline-offset-4"
                                    >
                                        {t.blog.readMore}
                                        <ArrowRight className="size-4" />
                                    </Link>
                                </CardFooter>
                            </Card>
                        ))}
                    </div>
                )}
            </section>
        </PublicLayout>
    );
}
