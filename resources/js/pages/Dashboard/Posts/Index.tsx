import { Link, router } from '@inertiajs/react';
import { ExternalLink, Pencil, Plus, Trash2 } from 'lucide-react';
import * as React from 'react';

import { SeoHead } from '@/components/SeoHead';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { useTranslations } from '@/hooks/use-translations';
import { DashboardLayout } from '@/layouts/DashboardLayout';
import { formatDate } from '@/lib/utils';
import type { Post, PostStatus } from '@/types';

interface PostsIndexProps {
    posts: Post[];
}

type StatusFilter = 'all' | PostStatus;

export default function PostsIndex({ posts }: PostsIndexProps) {
    const { locale, t } = useTranslations();
    const [statusFilter, setStatusFilter] = React.useState<StatusFilter>('all');
    const [postToDelete, setPostToDelete] = React.useState<Post | null>(null);
    const [deleting, setDeleting] = React.useState(false);

    const publishedCount = posts.filter((post) => post.status === 'published').length;
    const draftCount = posts.filter((post) => post.status === 'draft').length;

    const filteredPosts = statusFilter === 'all' ? posts : posts.filter((post) => post.status === statusFilter);

    function handleDeleteConfirm() {
        if (!postToDelete) {
            return;
        }
        setDeleting(true);
        router.delete(`/dashboard/posts/${postToDelete.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeleting(false);
                setPostToDelete(null);
            },
        });
    }

    return (
        <DashboardLayout title={t.posts.title}>
            <SeoHead title={t.posts.title} path="/dashboard/posts" />
            <div className="space-y-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="text-2xl font-bold tracking-tight">{t.posts.title}</h2>
                        <p className="text-muted-foreground text-sm">{t.posts.description}</p>
                    </div>
                    <Button asChild>
                        <Link href="/dashboard/posts/create">
                            <Plus className="size-4" />
                            {t.posts.newPost}
                        </Link>
                    </Button>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <Button
                        variant={statusFilter === 'all' ? 'default' : 'outline'}
                        size="sm"
                        onClick={() => setStatusFilter('all')}
                    >
                        {t.posts.filterAll} ({posts.length})
                    </Button>
                    <Button
                        variant={statusFilter === 'published' ? 'default' : 'outline'}
                        size="sm"
                        onClick={() => setStatusFilter('published')}
                    >
                        {t.posts.filterPublished} ({publishedCount})
                    </Button>
                    <Button
                        variant={statusFilter === 'draft' ? 'default' : 'outline'}
                        size="sm"
                        onClick={() => setStatusFilter('draft')}
                    >
                        {t.posts.filterDraft} ({draftCount})
                    </Button>
                </div>

                <Card>
                    <CardContent className="p-0">
                        {filteredPosts.length === 0 ? (
                            <div className="text-muted-foreground p-8 text-center text-sm">
                                {posts.length === 0 ? t.posts.empty : t.posts.emptyFiltered}
                            </div>
                        ) : (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>{t.posts.columnTitle}</TableHead>
                                        <TableHead>{t.posts.columnStatus}</TableHead>
                                        <TableHead>{t.posts.columnAuthor}</TableHead>
                                        <TableHead>{t.posts.columnUpdated}</TableHead>
                                        <TableHead className="text-right">{t.common.actions}</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {filteredPosts.map((post) => (
                                        <TableRow key={post.id}>
                                            <TableCell className="max-w-xs whitespace-normal">
                                                <div className="font-medium">{post.title}</div>
                                                <div className="text-muted-foreground truncate text-xs">
                                                    /{post.slug}
                                                </div>
                                            </TableCell>
                                            <TableCell>
                                                <Badge variant={post.status === 'published' ? 'default' : 'secondary'}>
                                                    {post.status === 'published'
                                                        ? t.posts.statusPublished
                                                        : t.posts.statusDraft}
                                                </Badge>
                                            </TableCell>
                                            <TableCell className="text-muted-foreground">
                                                {post.user?.name ?? '—'}
                                            </TableCell>
                                            <TableCell className="text-muted-foreground">
                                                {formatDate(post.updated_at, locale)}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <div className="flex items-center justify-end gap-1">
                                                    {post.status === 'published' && (
                                                        <Button
                                                            variant="ghost"
                                                            size="icon"
                                                            asChild
                                                            aria-label={t.posts.viewLive}
                                                        >
                                                            <Link href={`/blog/${post.slug}`}>
                                                                <ExternalLink className="size-4" />
                                                            </Link>
                                                        </Button>
                                                    )}
                                                    <Button
                                                        variant="ghost"
                                                        size="icon"
                                                        asChild
                                                        aria-label={t.common.edit}
                                                    >
                                                        <Link href={`/dashboard/posts/${post.id}/edit`}>
                                                            <Pencil className="size-4" />
                                                        </Link>
                                                    </Button>
                                                    <Button
                                                        variant="ghost"
                                                        size="icon"
                                                        aria-label={t.common.delete}
                                                        onClick={() => setPostToDelete(post)}
                                                    >
                                                        <Trash2 className="text-destructive size-4" />
                                                    </Button>
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                </Card>
            </div>

            <Dialog open={Boolean(postToDelete)} onOpenChange={(open) => !open && setPostToDelete(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t.posts.deleteTitle}</DialogTitle>
                        <DialogDescription>{t.posts.deleteConfirm}</DialogDescription>
                    </DialogHeader>
                    {postToDelete && <p className="text-sm font-medium">{postToDelete.title}</p>}
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setPostToDelete(null)} disabled={deleting}>
                            {t.common.cancel}
                        </Button>
                        <Button variant="destructive" onClick={handleDeleteConfirm} disabled={deleting}>
                            {t.common.delete}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </DashboardLayout>
    );
}
