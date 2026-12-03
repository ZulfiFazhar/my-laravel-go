import { Link, useForm } from '@inertiajs/react';
import { ExternalLink } from 'lucide-react';
import * as React from 'react';

import { SeoHead } from '@/components/SeoHead';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Separator } from '@/components/ui/separator';
import { Textarea } from '@/components/ui/textarea';
import { useTranslations } from '@/hooks/use-translations';
import { DashboardLayout } from '@/layouts/DashboardLayout';
import { slugify } from '@/lib/utils';
import type { Post, PostStatus } from '@/types';

interface PostsEditProps {
    post: Post;
}

export default function PostsEdit({ post }: PostsEditProps) {
    const { t } = useTranslations();
    const { data, setData, patch, processing, errors } = useForm({
        title: post.title,
        slug: post.slug,
        excerpt: post.excerpt ?? '',
        content: post.content,
        status: post.status,
        meta_title: post.meta_title ?? '',
        meta_description: post.meta_description ?? '',
    });

    function handleAutoSlug() {
        setData('slug', slugify(data.title));
    }

    function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
        e.preventDefault();
        patch(`/dashboard/posts/${post.id}`);
    }

    return (
        <DashboardLayout title={t.posts.editTitle}>
            <SeoHead title={t.posts.editTitle} path={`/dashboard/posts/${post.id}/edit`} />
            <div className="mx-auto max-w-3xl space-y-6">
                <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="text-2xl font-bold tracking-tight">{t.posts.editTitle}</h2>
                        <p className="text-muted-foreground text-sm">{t.posts.editDescription}</p>
                    </div>
                    {post.status === 'published' && (
                        <Button variant="outline" size="sm" asChild>
                            <Link href={`/blog/${post.slug}`}>
                                <ExternalLink className="size-4" />
                                {t.posts.viewLive}
                            </Link>
                        </Button>
                    )}
                </div>

                <Card>
                    <form onSubmit={handleSubmit}>
                        <CardHeader>
                            <CardTitle>{post.title}</CardTitle>
                            <CardDescription>/{post.slug}</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-6">
                            <div className="space-y-4">
                                <div className="space-y-2">
                                    <Label htmlFor="title">{t.posts.titleLabel}</Label>
                                    <Input
                                        id="title"
                                        type="text"
                                        value={data.title}
                                        onChange={(e) => setData('title', e.target.value)}
                                        aria-invalid={Boolean(errors.title)}
                                        required
                                    />
                                    {errors.title && <p className="text-destructive text-sm">{errors.title}</p>}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="slug">{t.posts.slugLabel}</Label>
                                    <div className="flex gap-2">
                                        <Input
                                            id="slug"
                                            type="text"
                                            value={data.slug}
                                            onChange={(e) => setData('slug', e.target.value)}
                                            aria-invalid={Boolean(errors.slug)}
                                        />
                                        <Button type="button" variant="outline" onClick={handleAutoSlug}>
                                            {t.posts.autoSlug}
                                        </Button>
                                    </div>
                                    <p className="text-muted-foreground text-xs">{t.posts.slugHint}</p>
                                    {errors.slug && <p className="text-destructive text-sm">{errors.slug}</p>}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="status">{t.posts.statusLabel}</Label>
                                    <Select
                                        value={data.status}
                                        onValueChange={(value) => setData('status', value as PostStatus)}
                                    >
                                        <SelectTrigger id="status" className="w-full sm:w-56">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="draft">{t.posts.statusDraft}</SelectItem>
                                            <SelectItem value="published">{t.posts.statusPublished}</SelectItem>
                                        </SelectContent>
                                    </Select>
                                    {errors.status && <p className="text-destructive text-sm">{errors.status}</p>}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="excerpt">{t.posts.excerptLabel}</Label>
                                    <Textarea
                                        id="excerpt"
                                        rows={2}
                                        value={data.excerpt}
                                        onChange={(e) => setData('excerpt', e.target.value)}
                                        aria-invalid={Boolean(errors.excerpt)}
                                    />
                                    <p className="text-muted-foreground text-xs">{t.posts.excerptHint}</p>
                                    {errors.excerpt && <p className="text-destructive text-sm">{errors.excerpt}</p>}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="content">{t.posts.contentLabel}</Label>
                                    <Textarea
                                        id="content"
                                        rows={10}
                                        value={data.content}
                                        onChange={(e) => setData('content', e.target.value)}
                                        aria-invalid={Boolean(errors.content)}
                                        required
                                    />
                                    {errors.content && <p className="text-destructive text-sm">{errors.content}</p>}
                                </div>
                            </div>

                            <Separator />

                            <div className="space-y-4">
                                <div>
                                    <h3 className="text-sm font-medium">{t.posts.seoSection}</h3>
                                    <p className="text-muted-foreground text-xs">{t.posts.seoDescription}</p>
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="meta_title">{t.posts.metaTitleLabel}</Label>
                                    <Input
                                        id="meta_title"
                                        type="text"
                                        value={data.meta_title}
                                        onChange={(e) => setData('meta_title', e.target.value)}
                                        aria-invalid={Boolean(errors.meta_title)}
                                    />
                                    {errors.meta_title && (
                                        <p className="text-destructive text-sm">{errors.meta_title}</p>
                                    )}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="meta_description">{t.posts.metaDescriptionLabel}</Label>
                                    <Textarea
                                        id="meta_description"
                                        rows={3}
                                        value={data.meta_description}
                                        onChange={(e) => setData('meta_description', e.target.value)}
                                        aria-invalid={Boolean(errors.meta_description)}
                                    />
                                    {errors.meta_description && (
                                        <p className="text-destructive text-sm">{errors.meta_description}</p>
                                    )}
                                </div>
                            </div>
                        </CardContent>
                        <CardFooter className="mt-6 flex items-center justify-end gap-3">
                            <Button variant="outline" asChild>
                                <Link href="/dashboard/posts">{t.common.cancel}</Link>
                            </Button>
                            <Button type="submit" disabled={processing}>
                                {processing ? t.posts.updating : t.posts.updateButton}
                            </Button>
                        </CardFooter>
                    </form>
                </Card>
            </div>
        </DashboardLayout>
    );
}
