import { Link } from '@inertiajs/react';
import { ArrowLeft, Calendar, User } from 'lucide-react';

import { SeoHead } from '@/components/SeoHead';
import { Separator } from '@/components/ui/separator';
import { useTranslations } from '@/hooks/use-translations';
import { PublicLayout } from '@/layouts/PublicLayout';
import { formatDate } from '@/lib/utils';
import type { Post } from '@/types';

interface BlogShowProps {
    post: Post;
}

export default function BlogShow({ post }: BlogShowProps) {
    const { locale, t } = useTranslations();
    const seoTitle = post.meta_title || post.title;
    const seoDescription = post.meta_description || post.excerpt || undefined;

    return (
        <PublicLayout>
            <SeoHead
                title={seoTitle}
                description={seoDescription}
                path={`/blog/${post.slug}`}
                type="article"
                article={{
                    publishedTime: post.published_at,
                    modifiedTime: post.updated_at,
                    authorName: post.user?.name,
                }}
            />

            <article className="mx-auto max-w-3xl px-4 py-10 sm:px-6 sm:py-14">
                <Link
                    href="/"
                    className="text-muted-foreground hover:text-foreground mb-8 inline-flex items-center gap-1.5 text-sm font-medium transition-colors"
                >
                    <ArrowLeft className="size-4" />
                    {t.blog.backToBlog}
                </Link>

                <header className="space-y-4">
                    <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">{post.title}</h1>

                    <div className="text-muted-foreground flex flex-wrap items-center gap-4 text-sm">
                        {post.user?.name && (
                            <span className="inline-flex items-center gap-1.5">
                                <User className="size-4" />
                                {t.blog.byAuthor} {post.user.name}
                            </span>
                        )}
                        <span className="inline-flex items-center gap-1.5">
                            <Calendar className="size-4" />
                            <time dateTime={post.published_at ?? post.created_at}>
                                {formatDate(post.published_at ?? post.created_at, locale)}
                            </time>
                        </span>
                    </div>

                    {post.excerpt && <p className="text-muted-foreground text-lg leading-relaxed">{post.excerpt}</p>}
                </header>

                <Separator className="my-8" />

                <div className="text-foreground/90 space-y-5 text-base leading-7 whitespace-pre-line">
                    {post.content}
                </div>
            </article>
        </PublicLayout>
    );
}
