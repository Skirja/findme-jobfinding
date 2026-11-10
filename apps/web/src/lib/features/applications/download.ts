import { fetchResumeUrl } from './queries';

/** The URL the browser may open: only an absolute http(s) URL from the server. */
export function safeHttpUrl(raw: string): string | null {
	try {
		const u = new URL(raw);
		return u.protocol === 'https:' || u.protocol === 'http:' ? u.href : null;
	} catch {
		return null;
	}
}

/**
 * Opens an application's resume copy in a new tab. The API path needs the bearer token, so
 * the presigned URL is fetched first; the tab is opened inside the click (before the await) so
 * popup blockers allow it, then pointed at the URL. Rejects when the URL could not be fetched;
 * the empty tab is closed then.
 */
export async function openResume(applicationId: string): Promise<void> {
	const tab = window.open('', '_blank');
	try {
		const url = safeHttpUrl(await fetchResumeUrl(applicationId));
		if (!url) throw new Error('unexpected resume url');
		if (tab) {
			tab.opener = null;
			tab.location.href = url;
		} else {
			window.location.assign(url);
		}
	} catch (err) {
		tab?.close();
		throw err;
	}
}
