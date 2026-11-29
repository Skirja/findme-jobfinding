import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import { experienceLevelLabel } from './labels';

// TC-UX-702 (U7 audit re-run, seeker-13): the experience levels of the job preferences use the
// app's wording for those levels, the one the job pages use, so the Indonesian settings form never
// shows the English "Entry level".
describe('TC-UX-702 experience level labels', () => {
	it('TC-UX-702 the preferences name the levels like the job pages, in Indonesian', () => {
		expect(getLocale()).toBe('id');
		expect(experienceLevelLabel('entry_level')).toBe(m.jobs_level_entry());
		expect(experienceLevelLabel('entry_level')).not.toBe('Entry level');
		expect(experienceLevelLabel('internship')).toBe(m.jobs_level_internship());
	});
});
