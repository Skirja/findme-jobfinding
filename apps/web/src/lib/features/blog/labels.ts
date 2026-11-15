import { m } from '#lib/paraglide/messages.js';
import type { BlogCategory } from './types';

const LABELS: Record<BlogCategory, () => string> = {
	career_tips: m.blog_category_career_tips,
	cv_resume: m.blog_category_cv_resume,
	interview: m.blog_category_interview,
	internship: m.blog_category_internship,
	workplace: m.blog_category_workplace
};

/** A publication timestamp as a long date in the UI language. */
export function formatArticleDate(iso: string, locale: string): string {
	return new Intl.DateTimeFormat(locale === 'en' ? 'en-US' : 'id-ID', {
		dateStyle: 'long'
	}).format(new Date(iso));
}

/** The category's name in the UI language (ADR-0031 §2). */
export function blogCategoryLabel(c: BlogCategory): string {
	return LABELS[c]();
}
