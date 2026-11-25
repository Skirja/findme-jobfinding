import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { Resume, UserSkill, VideoCv } from './types';

// TC-UX-403 (U4, H-06/seeker-03, T4): deleting a CV, the video CV, a skill or a profile entry asks
// first. The dialog names the object, warns specifically when it is the primary (or only) CV or a
// verified skill, focuses "Batal" first, and "Batal" keeps the item. Only confirming deletes.

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	goto: vi.fn(async () => {})
}));
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return { page: fixture.fakePage, navigating: fixture.fakeNavigating };
});
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const data = $state({
	resumes: [] as Resume[],
	skills: [] as UserSkill[],
	videos: [] as VideoCv[]
});
const removeResume = vi.hoisted(() => vi.fn<(id: string) => Promise<unknown>>(async () => ({})));
const removeSkill = vi.hoisted(() => vi.fn<(id: string) => Promise<unknown>>(async () => ({})));
const removeVideo = vi.hoisted(() => vi.fn<(id: string) => Promise<unknown>>(async () => ({})));
const setPrimary = vi.hoisted(() => vi.fn<(id: string) => Promise<unknown>>(async () => ({})));

vi.mock('./queries', () => {
	const query = (get: () => unknown) => ({
		get data() {
			return get();
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: async () => {}
	});
	const idle = () => ({ isPending: false, mutateAsync: vi.fn(async () => ({})) });
	return {
		createResumesQuery: () => query(() => data.resumes),
		createResumeUpload: idle,
		createSetPrimaryResume: () => ({ isPending: false, mutateAsync: setPrimary }),
		createRetryParse: idle,
		createDeleteResume: () => ({ isPending: false, mutateAsync: removeResume }),
		createUserSkillsQuery: () => query(() => data.skills),
		createAddSkill: idle,
		createUpdateSkill: idle,
		createDeleteSkill: () => ({ isPending: false, mutateAsync: removeSkill }),
		createSkillSearch: () => query(() => []),
		createVideosQuery: () => query(() => data.videos),
		createVideoUpload: idle,
		createDeleteVideo: () => ({ isPending: false, mutateAsync: removeVideo })
	};
});

const { default: ResumeManager } = await import('./ResumeManager.svelte');
const { default: SkillsSection } = await import('./SkillsSection.svelte');
const { default: VideoCvSection } = await import('./VideoCvSection.svelte');
const { default: EntryListHarness } = await import('./EntryListHarness.testing.svelte');
const { default: TooltipHost } = await import('./TooltipHost.testing.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function resume(id: string, name: string, primary: boolean): Resume {
	return {
		id,
		file_name: name,
		file_url: `https://files.example/${name}`,
		file_type: 'pdf',
		file_size_kb: 120,
		is_primary: primary,
		parse_status: 'parsed',
		parse_error: null,
		uploaded_at: '2026-11-01T08:00:00Z'
	} as Resume;
}

function skill(id: string, name: string, verified: boolean): UserSkill {
	return {
		id,
		skill_id: `k-${id}`,
		name,
		category: 'technical',
		level: 'intermediate',
		verified,
		verified_at: verified ? '2026-11-01T08:00:00Z' : null
	} as UserSkill;
}

const dialog = (title: string) => page.getByRole('dialog', { name: title });
const cancel = () => page.getByRole('button', { name: m.common_cancel(), exact: true });

beforeEach(() => {
	removeResume.mockReset();
	removeSkill.mockReset();
	removeVideo.mockReset();
	setPrimary.mockReset();
	removeResume.mockResolvedValue({});
	removeSkill.mockResolvedValue({});
	removeVideo.mockResolvedValue({});
	setPrimary.mockResolvedValue({});
});

describe('TC-UX-403 delete a CV', () => {
	it('TC-UX-403 asks first, names the file, focuses Batal; Batal keeps the CV', async () => {
		data.resumes = [resume('r1', 'cv-utama.pdf', true), resume('r2', 'cv-lama.pdf', false)];
		await render(TooltipHost, { component: ResumeManager });
		await page
			.getByRole('button', { name: m.profile_delete_named({ name: 'cv-lama.pdf' }) })
			.click();
		const ask = dialog(m.profile_resume_delete_title());
		await expect.element(ask).toBeVisible();
		await expect.element(ask).toHaveTextContent('cv-lama.pdf');
		await expect.element(ask).toHaveTextContent(m.profile_resume_delete_body());
		await expect.element(ask).not.toHaveTextContent(m.profile_resume_delete_primary());
		await expect.element(cancel()).toHaveFocus();
		await cancel().click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(removeResume).not.toHaveBeenCalled();
		await expect.element(page.getByTestId('resume-list').getByText('cv-lama.pdf')).toBeVisible();
	});

	it('TC-UX-403 warns specifically about the primary CV and deletes only on confirm', async () => {
		data.resumes = [resume('r1', 'cv-utama.pdf', true), resume('r2', 'cv-lama.pdf', false)];
		await render(TooltipHost, { component: ResumeManager });
		await page
			.getByRole('button', { name: m.profile_delete_named({ name: 'cv-utama.pdf' }) })
			.click();
		const ask = dialog(m.profile_resume_delete_title());
		await expect.element(ask).toHaveTextContent(m.profile_resume_delete_primary());
		expect(removeResume).not.toHaveBeenCalled();
		await ask.getByRole('button', { name: m.profile_resume_delete_confirm(), exact: true }).click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(removeResume).toHaveBeenCalledExactlyOnceWith('r1');
	});

	it('TC-UX-403 warns that the only CV leaves nothing to apply with', async () => {
		data.resumes = [resume('r1', 'cv-satu.pdf', true)];
		await render(TooltipHost, { component: ResumeManager });
		await page
			.getByRole('button', { name: m.profile_delete_named({ name: 'cv-satu.pdf' }) })
			.click();
		await expect
			.element(dialog(m.profile_resume_delete_title()))
			.toHaveTextContent(m.profile_resume_delete_only());
	});
});

describe('TC-UX-403 delete the video CV', () => {
	it('TC-UX-403 asks first; Batal keeps the video, confirming deletes it', async () => {
		data.videos = [
			{
				id: 'v1',
				video_url: 'https://files.example/v1.webm',
				duration_seconds: 42,
				uploaded_at: '2026-11-01T08:00:00Z'
			} as VideoCv
		];
		await render(TooltipHost, { component: VideoCvSection });
		const trigger = page.getByRole('button', { name: new RegExp(`^${m.profile_delete()}\\b`) });
		await trigger.click();
		const ask = dialog(m.profile_video_delete_title());
		await expect.element(ask).toHaveTextContent(m.profile_video_seconds({ seconds: 42 }));
		await expect.element(ask).toHaveTextContent(m.profile_video_delete_body());
		await expect.element(cancel()).toHaveFocus();
		await cancel().click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(removeVideo).not.toHaveBeenCalled();

		await trigger.click();
		await dialog(m.profile_video_delete_title())
			.getByRole('button', { name: m.profile_video_delete_confirm(), exact: true })
			.click();
		await expect.element(dialog(m.profile_video_delete_title())).not.toBeInTheDocument();
		expect(removeVideo).toHaveBeenCalledExactlyOnceWith('v1');
	});
});

describe('TC-UX-403 remove a skill', () => {
	it('TC-UX-403 warns that a verified skill loses its verified mark; Batal keeps it', async () => {
		data.skills = [skill('s1', 'Go', true), skill('s2', 'SQL', false)];
		await render(TooltipHost, { component: SkillsSection });
		await page.getByRole('button', { name: m.profile_skill_remove({ skill: 'Go' }) }).click();
		const ask = dialog(m.profile_skill_delete_title());
		await expect.element(ask).toHaveTextContent('Go');
		await expect.element(ask).toHaveTextContent(m.profile_skill_delete_verified());
		await expect.element(cancel()).toHaveFocus();
		await cancel().click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(removeSkill).not.toHaveBeenCalled();
		await expect.element(page.getByText('Go', { exact: true })).toBeVisible();
	});

	it('TC-UX-403 an unverified skill gets the plain message and goes on confirm', async () => {
		data.skills = [skill('s1', 'Go', true), skill('s2', 'SQL', false)];
		await render(TooltipHost, { component: SkillsSection });
		await page.getByRole('button', { name: m.profile_skill_remove({ skill: 'SQL' }) }).click();
		const ask = dialog(m.profile_skill_delete_title());
		await expect.element(ask).toHaveTextContent(m.profile_skill_delete_body());
		await expect.element(ask).not.toHaveTextContent(m.profile_skill_delete_verified());
		await ask.getByRole('button', { name: m.profile_skill_delete_confirm(), exact: true }).click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(removeSkill).toHaveBeenCalledExactlyOnceWith('s2');
	});
});

describe('TC-UX-403 delete a profile entry', () => {
	it('TC-UX-403 names the entry; Batal keeps it, confirming deletes it', async () => {
		const remove = vi.fn<(id: string) => Promise<unknown>>(async () => ({}));
		await render(EntryListHarness, {
			items: [{ id: 'e1', name: 'Frontend Intern · Tokopedia' }],
			remove
		});
		const trigger = page.getByRole('button', {
			name: m.profile_delete_named({ name: 'Frontend Intern · Tokopedia' })
		});
		await trigger.click();
		const ask = dialog('Hapus pengalaman?');
		await expect.element(ask).toHaveTextContent('Frontend Intern · Tokopedia');
		await expect.element(cancel()).toHaveFocus();
		await cancel().click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(remove).not.toHaveBeenCalled();

		await trigger.click();
		await dialog('Hapus pengalaman?')
			.getByRole('button', { name: m.profile_delete(), exact: true })
			.click();
		await expect.element(dialog('Hapus pengalaman?')).not.toBeInTheDocument();
		expect(remove).toHaveBeenCalledExactlyOnceWith('e1');
	});
});

// U4 (a11y review): a confirmed delete removes the button that opened the dialog, so focus moves
// to the next item (or the one before), and to the section heading once the list is empty; it
// never falls back to the page body.
describe('TC-UX-403 focus after a confirmed delete', () => {
	const video = {
		id: 'v1',
		video_url: 'https://files.example/v1.webm',
		duration_seconds: 42,
		uploaded_at: '2026-11-01T08:00:00Z'
	} as VideoCv;

	async function confirmIn(title: string, confirm: string) {
		await dialog(title).getByRole('button', { name: confirm, exact: true }).click();
		await expect.element(dialog(title)).not.toBeInTheDocument();
	}

	it('TC-UX-403 deleting a CV focuses the next CV, the last one the section heading', async () => {
		data.resumes = [
			resume('r1', 'cv-utama.pdf', true),
			resume('r2', 'cv-lama.pdf', false),
			resume('r3', 'cv-baru.pdf', false)
		];
		removeResume.mockImplementation(async (id) => {
			data.resumes = data.resumes.filter((r) => r.id !== id);
			return {};
		});
		await render(TooltipHost, { component: ResumeManager });
		await page
			.getByRole('button', { name: m.profile_delete_named({ name: 'cv-lama.pdf' }) })
			.click();
		await confirmIn(m.profile_resume_delete_title(), m.profile_resume_delete_confirm());
		await expect.element(page.getByRole('link', { name: 'cv-baru.pdf' })).toHaveFocus();

		data.resumes = [resume('r1', 'cv-utama.pdf', true)];
		await page
			.getByRole('button', { name: m.profile_delete_named({ name: 'cv-utama.pdf' }) })
			.click();
		await confirmIn(m.profile_resume_delete_title(), m.profile_resume_delete_confirm());
		await expect
			.element(page.getByRole('heading', { name: m.profile_resume_title() }))
			.toHaveFocus();
	});

	it('TC-UX-403 making a CV primary keeps focus on that CV', async () => {
		data.resumes = [resume('r1', 'cv-utama.pdf', true), resume('r2', 'cv-lama.pdf', false)];
		setPrimary.mockImplementation(async (id) => {
			data.resumes = data.resumes.map((r) => ({ ...r, is_primary: r.id === id }));
			return {};
		});
		await render(TooltipHost, { component: ResumeManager });
		await page.getByRole('button', { name: m.profile_resume_make_primary() }).click();
		await expect.element(page.getByRole('link', { name: 'cv-lama.pdf' })).toHaveFocus();
	});

	it('TC-UX-403 removing a skill focuses the next skill', async () => {
		data.skills = [skill('s1', 'Go', true), skill('s2', 'SQL', false), skill('s3', 'Rust', false)];
		removeSkill.mockImplementation(async (id) => {
			data.skills = data.skills.filter((s) => s.id !== id);
			return {};
		});
		await render(TooltipHost, { component: SkillsSection });
		await page.getByRole('button', { name: m.profile_skill_remove({ skill: 'SQL' }) }).click();
		await confirmIn(m.profile_skill_delete_title(), m.profile_skill_delete_confirm());
		await expect.poll(() => document.activeElement?.textContent).toContain('Rust');
		expect(document.activeElement).not.toBe(document.body);
	});

	it('TC-UX-403 deleting the video CV focuses the section heading', async () => {
		data.videos = [video];
		removeVideo.mockImplementation(async () => {
			data.videos = [];
			return {};
		});
		await render(TooltipHost, { component: VideoCvSection });
		await page.getByRole('button', { name: new RegExp(`^${m.profile_delete()}\\b`) }).click();
		await confirmIn(m.profile_video_delete_title(), m.profile_video_delete_confirm());
		await expect
			.element(page.getByRole('heading', { name: m.profile_video_title() }))
			.toHaveFocus();
	});

	it('TC-UX-403 deleting an entry focuses the entry before it when it was the last', async () => {
		const items = [
			{ id: 'e1', name: 'Frontend Intern · Tokopedia' },
			{ id: 'e2', name: 'Data Intern · Gojek' }
		];
		const view = await render(EntryListHarness, {
			items,
			remove: async (id: string) => {
				await view.rerender({ items: items.filter((e) => e.id !== id) });
			}
		});
		await page
			.getByRole('button', { name: m.profile_delete_named({ name: 'Data Intern · Gojek' }) })
			.click();
		await confirmIn('Hapus pengalaman?', m.profile_delete());
		await expect
			.poll(() => document.activeElement?.textContent)
			.toContain('Frontend Intern · Tokopedia');
		expect(document.activeElement).not.toBe(document.body);
	});
});

// TC-USER-205 (U4, T3, seeker-23): the add/edit dialog of a profile entry has "Batal", and a
// draft is never dropped silently: closing it with input asks "Buang perubahan?" first.
describe('TC-USER-205 entry dialog draft guard', () => {
	it('TC-USER-205 closing a clean dialog does not ask', async () => {
		await render(EntryListHarness, { items: [], remove: async () => ({}) });
		await page.getByRole('button', { name: 'Tambah pengalaman' }).first().click();
		const edit = page.getByRole('dialog');
		await expect.element(edit).toBeVisible();
		await edit.getByRole('button', { name: 'Batal', exact: true }).click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
	});

	it('TC-USER-205 a draft asks before it is discarded; Batal keeps the input', async () => {
		await render(EntryListHarness, { items: [], remove: async () => ({}) });
		await page.getByRole('button', { name: 'Tambah pengalaman' }).first().click();
		const field = page.getByLabelText('Posisi');
		await field.fill('Data Analyst');
		await userEvent.keyboard('{Escape}');
		const ask = dialog(m.profile_discard_title());
		await expect.element(ask).toBeVisible();
		await expect.element(ask).toHaveTextContent(m.profile_discard_body());
		await expect.element(ask.getByRole('button', { name: m.common_cancel() })).toHaveFocus();
		await ask.getByRole('button', { name: m.common_cancel() }).click();
		await expect.element(ask).not.toBeInTheDocument();
		await expect.element(field).toHaveValue('Data Analyst');

		await page.getByRole('button', { name: 'Batal', exact: true }).click();
		await dialog(m.profile_discard_title())
			.getByRole('button', { name: m.profile_discard_confirm() })
			.click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
	});
});
