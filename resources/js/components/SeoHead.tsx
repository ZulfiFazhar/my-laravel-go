import { Head, usePage } from '@inertiajs/react';

import type { SharedProps } from '@/types';

export interface SeoArticleMeta {
    publishedTime?: string | null;
    modifiedTime?: string | null;
    authorName?: string | null;
}

export interface SeoHeadProps {
    title?: string;
    description?: string | null;
    canonical?: string | null;
    path?: string | null;
    image?: string | null;
    type?: 'website' | 'article';
    article?: SeoArticleMeta;
}

function joinUrl(base: string, path: string): string {
    const cleanBase = base.replace(/\/+$/, '');
    const cleanPath = path.startsWith('/') ? path : `/${path}`;
    return `${cleanBase}${cleanPath}`;
}

export function SeoHead({ title, description, canonical, path, image, type = 'website', article }: SeoHeadProps) {
    const { name, appUrl } = usePage<SharedProps>().props;
    const siteName = name || 'Laravel Go';
    const pageTitle = title ? `${title} - ${siteName}` : siteName;
    const canonicalUrl = canonical ?? (path && appUrl ? joinUrl(appUrl, path) : null);

    const jsonLd =
        type === 'article' && title
            ? {
                  '@context': 'https://schema.org',
                  '@type': 'Article',
                  headline: title,
                  ...(description ? { description } : {}),
                  ...(canonicalUrl ? { mainEntityOfPage: canonicalUrl } : {}),
                  ...(image ? { image: [image] } : {}),
                  ...(article?.publishedTime ? { datePublished: article.publishedTime } : {}),
                  ...(article?.modifiedTime ? { dateModified: article.modifiedTime } : {}),
                  ...(article?.authorName
                      ? {
                            author: {
                                '@type': 'Person',
                                name: article.authorName,
                            },
                        }
                      : {}),
                  publisher: {
                      '@type': 'Organization',
                      name: siteName,
                  },
              }
            : null;

    return (
        <Head title={pageTitle}>
            {description && <meta name="description" content={description} />}
            {canonicalUrl && <link rel="canonical" href={canonicalUrl} />}

            <meta property="og:site_name" content={siteName} />
            <meta property="og:title" content={pageTitle} />
            <meta property="og:type" content={type} />
            {description && <meta property="og:description" content={description} />}
            {canonicalUrl && <meta property="og:url" content={canonicalUrl} />}
            {image && <meta property="og:image" content={image} />}
            {type === 'article' && article?.publishedTime && (
                <meta property="article:published_time" content={article.publishedTime} />
            )}
            {type === 'article' && article?.modifiedTime && (
                <meta property="article:modified_time" content={article.modifiedTime} />
            )}

            <meta name="twitter:card" content={image ? 'summary_large_image' : 'summary'} />
            <meta name="twitter:title" content={pageTitle} />
            {description && <meta name="twitter:description" content={description} />}
            {image && <meta name="twitter:image" content={image} />}

            {jsonLd && <script type="application/ld+json">{JSON.stringify(jsonLd)}</script>}
        </Head>
    );
}
