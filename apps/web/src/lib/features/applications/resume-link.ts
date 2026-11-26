import { localized, type LocalizedPath } from '#lib/nav.js';
import { resumeUploadHref } from '#lib/features/profile/sections.js';

/**
 * "Unggah CV" from a job (seeker-13): the resumes section of the profile (`#resumes`), with
 * `next` set to the page the seeker came from (an in-app path such as the job page), so the
 * profile can send them back after the upload. The link itself comes from the profile's
 * `resumeUploadHref` (one rule for every "Unggah CV"); this only localizes it.
 */
export function uploadResumeHref(next: string): LocalizedPath {
	return localized(resumeUploadHref(next));
}
