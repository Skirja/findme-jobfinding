import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { Invitation, Member, Organization } from './types';

// TC-UX-508 (U5, employer-14, employer-15, employer-16, T4, T7): organization changes that cannot
// be undone ask first. Deleting a photo and revoking an invitation open a confirmation that names
// the object and focuses "Batal"; "Batal" keeps the item, only confirming acts, and focus then
// moves to the next item (or the section heading), never to the page body. Removing a member
// names their email. The role choice explains what HR and Perekrut may do, the owner carries one
// badge, and the logo upload is one tab stop.

vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('#lib/session.svelte.js', () => ({ session: { user: { id: 'u-me' } } }));

const data = $state({
	members: [] as Member[],
	invitations: [] as Invitation[]
});
const deletePhoto = vi.hoisted(() => vi.fn<(id: string) => Promise<unknown>>());
const revoke = vi.hoisted(() => vi.fn<(id: string) => Promise<unknown>>());
const removeMember = vi.hoisted(() => vi.fn<(id: string) => Promise<unknown>>());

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
		createImageUpload: idle,
		createDeletePhoto: () => ({ isPending: false, mutateAsync: deletePhoto }),
		createMembersQuery: () => query(() => data.members),
		createInvitationsQuery: () => query(() => data.invitations),
		createRemoveMember: () => ({ isPending: false, mutateAsync: removeMember }),
		createRevokeInvitation: () => ({ isPending: false, mutateAsync: revoke }),
		createInvite: idle
	};
});

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: PhotoGallery } = await import('./PhotoGallery.svelte');
const { default: MemberList } = await import('./MemberList.svelte');
const { default: InviteForm } = await import('./InviteForm.svelte');
const { default: LogoUpload } = await import('./LogoUpload.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const photo = (id: string) => ({ id, url: `https://cdn.example/${id}.jpg` });

const org = $state({
	value: {
		id: 'org-1',
		type: 'company',
		name: 'PT Maju Jaya',
		slug: 'pt-maju-jaya',
		logo_url: null,
		description: null,
		photos: [photo('p1'), photo('p2'), photo('p3')],
		verification_status: 'unverified',
		my_role: 'owner'
	} as unknown as Organization
});

function setPhotos(ids: string[]) {
	org.value.photos = ids.map(photo);
}

function invitation(id: string, email: string): Invitation {
	return {
		id,
		email,
		role: 'recruiter',
		expires_at: '2026-12-01T00:00:00Z',
		created_at: '2026-11-24T00:00:00Z'
	};
}

const dialog = (title: string) => page.getByRole('dialog', { name: title });
const cancel = () => page.getByRole('button', { name: m.common_cancel(), exact: true });

beforeEach(() => {
	setPhotos(['p1', 'p2', 'p3']);
	data.members = [
		{ id: 'm0', user_id: 'u-owner', role: 'owner', email: null, joined_at: null },
		{
			id: 'm1',
			user_id: 'u-me',
			role: 'hr',
			email: 'saya@majujaya.id',
			joined_at: '2026-11-01T00:00:00Z'
		},
		{
			id: 'm2',
			user_id: 'u-2',
			role: 'recruiter',
			email: 'rekan@majujaya.id',
			joined_at: '2026-11-02T00:00:00Z'
		}
	];
	data.invitations = [invitation('i1', 'satu@contoh.id'), invitation('i2', 'dua@contoh.id')];
	for (const fn of [deletePhoto, revoke, removeMember]) {
		fn.mockReset();
		fn.mockResolvedValue({});
	}
});

describe('TC-UX-508 delete a photo', () => {
	const photoProps = () => ({ organization: org.value, canEdit: true });

	it('TC-UX-508 asks first, names the photo, focuses Batal; Batal keeps it', async () => {
		render(Providers, { props: { component: PhotoGallery, props: photoProps() } });
		const trigger = page.getByRole('button', { name: m.org_photo_delete_n({ n: 2 }) });
		await trigger.click();
		const ask = dialog(m.org_photo_delete_title());
		await expect.element(ask).toBeVisible();
		await expect.element(ask).toHaveTextContent(m.org_photo_alt({ n: 2, name: 'PT Maju Jaya' }));
		await expect.element(ask).toHaveTextContent(m.org_photo_delete_body());
		await expect.element(cancel()).toHaveFocus();
		await cancel().click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(deletePhoto).not.toHaveBeenCalled();
		await expect
			.element(page.getByRole('img', { name: m.org_photo_alt({ n: 2, name: 'PT Maju Jaya' }) }))
			.toBeVisible();
		await expect.element(trigger).toHaveFocus();
	});

	it('TC-UX-508 confirming deletes; focus moves to the next photo, the last one to the heading', async () => {
		deletePhoto.mockImplementation(async (id) => {
			setPhotos(org.value.photos.filter((p) => p.id !== id).map((p) => p.id));
			return {};
		});
		render(Providers, { props: { component: PhotoGallery, props: photoProps() } });
		await page.getByRole('button', { name: m.org_photo_delete_n({ n: 2 }) }).click();
		const ask = dialog(m.org_photo_delete_title());
		await ask.getByRole('button', { name: m.org_photo_delete(), exact: true }).click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(deletePhoto).toHaveBeenCalledWith('p2');
		await expect.poll(() => document.activeElement?.getAttribute('data-photo-id')).toBe('p3');

		setPhotos(['p1']);
		await page.getByRole('button', { name: m.org_photo_delete_n({ n: 1 }) }).click();
		await dialog(m.org_photo_delete_title())
			.getByRole('button', { name: m.org_photo_delete(), exact: true })
			.click();
		await expect
			.element(page.getByRole('heading', { name: m.org_photos_title(), exact: true }))
			.toHaveFocus();
	});
});

describe('TC-UX-508 revoke an invitation', () => {
	const props = () => ({ organization: org.value });

	it('TC-UX-508 asks first, names the email, focuses Batal; Batal keeps it', async () => {
		render(Providers, { props: { component: MemberList, props: props() } });
		const list = page.getByTestId('invitation-list');
		const trigger = list
			.getByRole('listitem')
			.filter({ hasText: 'dua@contoh.id' })
			.getByRole('button', { name: m.org_invitation_revoke() });
		await trigger.click();
		const ask = dialog(m.org_invitation_revoke_title());
		await expect.element(ask).toHaveTextContent('dua@contoh.id');
		await expect.element(ask).toHaveTextContent(m.org_invitation_revoke_body());
		await expect.element(cancel()).toHaveFocus();
		await cancel().click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(revoke).not.toHaveBeenCalled();
		await expect
			.element(list.getByRole('listitem').filter({ hasText: 'dua@contoh.id' }))
			.toBeVisible();
		await expect.element(trigger).toHaveFocus();
	});

	it('TC-UX-508 confirming revokes; focus moves to the next invitation, the last one to the heading', async () => {
		revoke.mockImplementation(async (id) => {
			data.invitations = data.invitations.filter((i) => i.id !== id);
			return {};
		});
		render(Providers, { props: { component: MemberList, props: props() } });
		const list = page.getByTestId('invitation-list');
		await list
			.getByRole('listitem')
			.filter({ hasText: 'satu@contoh.id' })
			.getByRole('button', { name: m.org_invitation_revoke() })
			.click();
		const ask = dialog(m.org_invitation_revoke_title());
		await ask.getByRole('button', { name: m.org_invitation_revoke_confirm(), exact: true }).click();
		await expect.element(ask).not.toBeInTheDocument();
		expect(revoke).toHaveBeenCalledWith('i1');
		await expect
			.element(
				list
					.getByRole('listitem')
					.filter({ hasText: 'dua@contoh.id' })
					.getByRole('button', { name: m.org_invitation_revoke() })
			)
			.toHaveFocus();

		await list.getByRole('button', { name: m.org_invitation_revoke() }).click();
		await dialog(m.org_invitation_revoke_title())
			.getByRole('button', { name: m.org_invitation_revoke_confirm(), exact: true })
			.click();
		await expect
			.element(page.getByRole('heading', { name: m.org_invitations_title() }))
			.toHaveFocus();
	});
});

describe('TC-UX-508 members', () => {
	const props = () => ({ organization: org.value });

	it('TC-UX-508 removing a member names their email; Batal keeps them, confirming removes', async () => {
		render(Providers, { props: { component: MemberList, props: props() } });
		const members = page.getByTestId('member-list');
		await members
			.getByRole('listitem')
			.filter({ hasText: 'rekan@majujaya.id' })
			.getByRole('button', { name: m.org_member_remove() })
			.click();
		const ask = dialog(m.org_member_remove_title());
		await expect.element(ask).toHaveTextContent('rekan@majujaya.id');
		await expect.element(cancel()).toHaveFocus();
		await cancel().click();
		expect(removeMember).not.toHaveBeenCalled();

		await members
			.getByRole('listitem')
			.filter({ hasText: 'rekan@majujaya.id' })
			.getByRole('button', { name: m.org_member_remove() })
			.click();
		await dialog(m.org_member_remove_title())
			.getByRole('button', { name: m.org_member_remove(), exact: true })
			.click();
		expect(removeMember).toHaveBeenCalledWith('m2');
	});

	it('TC-UX-508 the owner carries a single owner badge and cannot be removed', async () => {
		render(Providers, { props: { component: MemberList, props: props() } });
		const owner = page.getByTestId('member-list').getByRole('listitem').first();
		await expect.element(owner).toHaveTextContent(m.org_owner_note());
		const text = owner.element().textContent ?? '';
		expect(text.split(m.org_role_owner()).length - 1).toBe(1);
		await expect
			.element(owner.getByRole('button', { name: m.org_member_remove() }))
			.not.toBeInTheDocument();
	});
});

describe('TC-UX-508 invite roles and the logo upload', () => {
	it('TC-UX-508 the role choice explains what HR and Perekrut may do', async () => {
		render(Providers, {
			props: { component: InviteForm, props: { type: 'company', onDone: () => {} } }
		});
		const role = page.getByLabelText(m.org_field_role());
		await expect.element(role).toBeVisible();
		await expect.element(page.getByText(m.org_role_desc_hr())).toBeVisible();
		await expect.element(page.getByText(m.org_role_desc_recruiter())).toBeVisible();
		const described = (role.element().getAttribute('aria-describedby') ?? '')
			.split(/\s+/)
			.map((id) => document.getElementById(id)?.textContent ?? '')
			.join(' ');
		expect(described).toContain(m.org_role_desc_hr());
	});

	it('TC-UX-508 a campus explains the campus admin and staff roles', async () => {
		render(Providers, {
			props: { component: InviteForm, props: { type: 'campus', onDone: () => {} } }
		});
		await expect.element(page.getByText(m.org_role_desc_campus_admin())).toBeVisible();
		await expect.element(page.getByText(m.org_role_desc_staff())).toBeVisible();
	});

	it('TC-UX-508 the logo upload is one tab stop, the labelled file input', async () => {
		const view = render(LogoUpload, { url: null, name: 'PT Maju Jaya' });
		const input = page.getByLabelText(m.org_logo_change());
		await expect.element(input).toHaveAttribute('type', 'file');
		const stops = [
			...view.container.querySelectorAll<HTMLElement>('a[href], button, input, select, [tabindex]')
		].filter((el) => el.tabIndex >= 0 && !(el as HTMLInputElement).disabled);
		expect(stops).toHaveLength(1);
		await userEvent.tab();
		expect(document.activeElement).toBe(input.element());
	});
});
