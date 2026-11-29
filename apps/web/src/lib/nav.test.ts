import { describe, expect, it } from 'vitest';
import {
	RAIL_STORAGE_KEY,
	barItemsFor,
	claimedByRole,
	fabFor,
	isCurrent,
	loadRailPreference,
	moreGroupsFor,
	navFor,
	roleArea,
	saveRailPreference,
	type NavItem,
	type Role
} from './nav';

// TC-UX-201 (U2, UI-04/05/06, design §B.2): the role navigation model. Every role gets the
// groups of the §B.2 table, every link is a real SvelteKit route, labels exist in id and en,
// the current item is found by the longest matching prefix, and no label starts with "Masuk"
// (e2e selectors use `getByRole('button', { name: 'Masuk' })`).

const ROLES: Role[] = ['seeker', 'employer', 'campus', 'admin'];

/** Every parameterless page route as an app path: `(group)` segments removed. */
const ROUTES = new Set(
	Object.keys(import.meta.glob('/src/routes/**/+page.svelte')).map((file) => {
		const path = file
			.replace(/^\/src\/routes/, '')
			.replace(/\/\+page\.svelte$/, '')
			.split('/')
			.filter((s) => s !== '' && !/^\(.+\)$/.test(s))
			.join('/');
		return `/${path}`;
	})
);

type Localized = (inputs?: object, options?: { locale?: 'id' | 'en' }) => string;
function text(fn: () => string, locale: 'id' | 'en'): string {
	return (fn as unknown as Localized)({}, { locale });
}

function items(role: Role): NavItem[] {
	return navFor(role).flatMap((g) => g.items);
}

const ids = (list: { id: string }[]) => list.map((i) => i.id);

describe('TC-UX-201 navigation model per role', () => {
	it('TC-UX-201 the route table is read from src/routes', () => {
		expect(ROUTES.has('/seeker')).toBe(true);
		expect(ROUTES.has('/messages')).toBe(true);
		expect(ROUTES.has('/employer/jobs/new')).toBe(true);
	});

	for (const role of ROLES) {
		it(`TC-UX-201 ${role}: every href is an existing route and ids are unique`, () => {
			const all = items(role);
			expect(all.length).toBeGreaterThan(0);
			for (const item of all)
				expect(ROUTES, `${role}:${item.id} ${item.href}`).toContain(item.href);
			expect(new Set(ids(all)).size).toBe(all.length);
			expect(new Set(all.map((i) => i.href)).size).toBe(all.length);
			const fab = fabFor(role);
			if (fab) expect(ROUTES).toContain(fab.href);
		});

		it(`TC-UX-201 ${role}: labels exist in id and en, short labels sit inside them, none starts with "Masuk"`, () => {
			for (const group of navFor(role)) {
				expect(group.items.length).toBeGreaterThan(0);
				if (group.label) {
					expect(text(group.label, 'id')).not.toBe('');
					expect(text(group.label, 'en')).not.toBe('');
				}
				for (const item of group.items) {
					for (const locale of ['id', 'en'] as const) {
						const label = text(item.label, locale);
						expect(label.trim(), `${role}:${item.id}:${locale}`).not.toBe('');
						expect(label).not.toMatch(/^masuk/i);
						expect(label).not.toMatch(/^shell_|^admin_/);
						if (item.short) {
							// WCAG 2.5.3: the visible short label is part of the accessible name.
							expect(label.toLowerCase(), `${role}:${item.id}:${locale}`).toContain(
								text(item.short, locale).toLowerCase()
							);
						}
					}
				}
			}
			const fab = fabFor(role);
			if (fab) {
				expect(text(fab.label, 'id')).not.toMatch(/^masuk/i);
				expect(text(fab.label, 'en')).not.toBe('');
			}
		});

		it(`TC-UX-201 ${role}: the bottom bar holds at most 4 items and "Lainnya" holds the rest`, () => {
			const bar = barItemsFor(role);
			expect(bar.length).toBeGreaterThan(0);
			expect(bar.length).toBeLessThanOrEqual(4);
			const rest = moreGroupsFor(role).flatMap((g) => g.items);
			expect(new Set([...ids(bar), ...ids(rest)])).toEqual(new Set(ids(items(role))));
			expect(ids(rest).some((id) => ids(bar).includes(id))).toBe(false);
			for (const g of moreGroupsFor(role)) expect(g.items.length).toBeGreaterThan(0);
		});
	}

	it('TC-UX-201 the §B.2 groups and bottom bars per role', () => {
		const groupIds = (role: Role) => ids(navFor(role));
		expect(groupIds('seeker')).toEqual(['main', 'grow', 'account']);
		expect(groupIds('employer')).toEqual(['main', 'business', 'organization']);
		expect(groupIds('campus')).toEqual(['main', 'organization']);
		expect(groupIds('admin')).toEqual([
			'overview',
			'moderation',
			'users',
			'content',
			'business',
			'system'
		]);
		const barHrefs = (role: Role) => barItemsFor(role).map((i) => i.href);
		expect(barHrefs('seeker')).toEqual(['/seeker', '/jobs', '/seeker/applications', '/messages']);
		expect(barHrefs('employer')).toEqual([
			'/employer',
			'/employer/jobs',
			'/employer/applicants',
			'/messages'
		]);
		expect(barHrefs('campus')).toEqual([
			'/campus',
			'/campus/students',
			'/campus/jobs',
			'/campus/organization'
		]);
		expect(barHrefs('admin')).toEqual([
			'/admin/dashboard',
			'/admin/reports',
			'/admin/jobs',
			'/admin/users'
		]);
		expect(moreGroupsFor('campus')).toEqual([]);
	});

	it('TC-UX-201 badges come only from the messages and notifications counts', () => {
		const badged = (role: Role) =>
			items(role)
				.filter((i) => i.badge)
				.map((i) => [i.href, i.badge]);
		expect(badged('seeker')).toEqual([
			['/messages', 'messages'],
			['/notifications', 'notifications']
		]);
		expect(badged('employer')).toEqual([['/messages', 'messages']]);
		expect(badged('campus')).toEqual([]);
		expect(badged('admin')).toEqual([]);
	});

	it('TC-UX-201 FAB per role: employer "Buat lowongan", campus "Posting magang", none otherwise', () => {
		const employer = fabFor('employer');
		expect(employer?.href).toBe('/employer/jobs/new');
		expect(employer && text(employer.label, 'id')).toBe('Buat lowongan');
		const campus = fabFor('campus');
		expect(campus?.href).toBe('/campus/jobs/new');
		expect(campus && text(campus.label, 'id')).toBe('Posting magang');
		expect(fabFor('seeker')).toBeNull();
		expect(fabFor('admin')).toBeNull();
	});

	it('TC-UX-201 every role overview is "Dasbor" / "Dashboard" (ADR-0037 decision 5, glossary-id)', () => {
		for (const role of ROLES) {
			const home = items(role)[0];
			expect(text(home.label, 'id'), role).toBe('Dasbor');
			expect(text(home.label, 'en'), role).toBe('Dashboard');
		}
	});

	it('TC-UX-201 seeker "Tersimpan" holds the saved searches (no item of their own)', () => {
		const saved = items('seeker').filter((i) => i.href.startsWith('/seeker/saved'));
		expect(saved.map((i) => i.href)).toEqual(['/seeker/saved']);
		expect(text(saved[0].label, 'id')).toBe('Tersimpan');
	});

	it('TC-UX-201 the admin rail follows the ADR-0037 table and keeps "Ulasan perusahaan"', () => {
		const group = (id: string) => navFor('admin').find((g) => g.id === id)?.items ?? [];
		const labels = (id: string, locale: 'id' | 'en') => group(id).map((i) => text(i.label, locale));
		expect(labels('moderation', 'id')).toEqual([
			'Laporan',
			'Lowongan',
			'Ulasan perusahaan',
			'Organisasi'
		]);
		expect(labels('moderation', 'en')).toEqual([
			'Reports',
			'Jobs',
			'Company reviews',
			'Organizations'
		]);
		expect(group('business').map((i) => i.href)).toEqual([
			'/admin/billing',
			'/admin/billing/plans',
			'/admin/billing/transactions'
		]);
		expect(labels('business', 'id')).toEqual(['Langganan', 'Paket', 'Transaksi']);
		expect(labels('business', 'en')).toEqual(['Subscriptions', 'Plans', 'Transactions']);
	});

	it('TC-UX-201 short labels never use "Tagihan" alone, which glossary-id keeps for an invoice', () => {
		for (const role of ROLES) {
			for (const item of items(role)) {
				const shown = text(item.short ?? item.label, 'id');
				expect(shown, `${role}:${item.id}`).not.toBe('Tagihan');
			}
		}
	});
});

describe('TC-UX-201 isCurrent: longest matching prefix', () => {
	it('TC-UX-201 matches the item itself and its sub-pages', () => {
		expect(isCurrent('/employer/jobs', '/employer/jobs')).toBe(true);
		expect(isCurrent('/employer/jobs/0190-abc', '/employer/jobs')).toBe(true);
		expect(isCurrent('/employer/jobs/new', '/employer/jobs')).toBe(true);
		expect(isCurrent('/jobs/frontend-intern', '/jobs')).toBe(true);
	});

	it('TC-UX-201 a shorter item does not light up when a longer item matches', () => {
		expect(isCurrent('/employer', '/employer')).toBe(true);
		expect(isCurrent('/employer/jobs', '/employer')).toBe(false);
		expect(isCurrent('/employer/talent/abc', '/employer')).toBe(false);
		expect(isCurrent('/seeker/saved/searches', '/seeker/saved')).toBe(true);
		expect(isCurrent('/seeker/saved', '/seeker/saved')).toBe(true);
		expect(isCurrent('/admin/billing/plans', '/admin/billing/plans')).toBe(true);
		expect(isCurrent('/admin/billing/plans', '/admin/billing')).toBe(false);
		expect(isCurrent('/admin/billing', '/admin/billing')).toBe(true);
	});

	it('TC-UX-201 needs a segment boundary and ignores the locale prefix', () => {
		expect(isCurrent('/employerx', '/employer')).toBe(false);
		expect(isCurrent('/jobsearch', '/jobs')).toBe(false);
		expect(isCurrent('/en/employer/jobs', '/employer/jobs')).toBe(true);
		expect(isCurrent('/en/employer/jobs', '/employer')).toBe(false);
		expect(isCurrent('/en/messages/abc', '/messages')).toBe(true);
	});

	it('TC-UX-201 the campus applicant pages belong to "Lowongan magang", not to the dashboard', () => {
		const current = (path: string) => ids(items('campus').filter((i) => isCurrent(path, i.href)));
		expect(current('/campus/applicants/0190-job')).toEqual(['jobs']);
		expect(current('/campus/applicants/0190-job/0190-user')).toEqual(['jobs']);
		expect(current('/en/campus/applicants/0190-job')).toEqual(['jobs']);
		expect(current('/campus/applicantsx')).toEqual(['home']);
	});

	it('TC-UX-201 exactly one item of a role is current on each of its pages', () => {
		for (const role of ROLES) {
			for (const item of items(role)) {
				const current = items(role).filter((i) => isCurrent(item.href, i.href));
				expect(ids(current), `${role} at ${item.href}`).toEqual([item.id]);
			}
		}
	});
});

describe('TC-UX-201 roleArea: where the authenticated shell applies', () => {
	it('TC-UX-201 the own area, the shared account pages and the role nav targets', () => {
		expect(roleArea('/seeker', 'seeker')).toBe(true);
		expect(roleArea('/en/seeker/profile', 'seeker')).toBe(true);
		expect(roleArea('/messages/abc', 'employer')).toBe(true);
		expect(roleArea('/notifications/preferences', 'campus')).toBe(true);
		expect(roleArea('/account', 'admin')).toBe(true);
		expect(roleArea('/jobs', 'seeker')).toBe(true);
		expect(roleArea('/admin/users/abc', 'admin')).toBe(true);
	});

	it('TC-UX-201 public pages, other roles areas and visitors keep the public shell', () => {
		expect(roleArea('/', 'seeker')).toBe(false);
		expect(roleArea('/en', 'seeker')).toBe(false);
		expect(roleArea('/about', 'employer')).toBe(false);
		expect(roleArea('/jobs', 'employer')).toBe(false);
		expect(roleArea('/employer', 'seeker')).toBe(false);
		expect(roleArea('/seekers', 'seeker')).toBe(false);
		expect(roleArea('/seeker', null)).toBe(false);
		expect(roleArea('/messages', null)).toBe(false);
	});
});

describe('TC-UX-203 claimedByRole: pages whose frame depends on the session', () => {
	it('TC-UX-203 role areas, shared pages and public pages a role navigates to', () => {
		expect(claimedByRole('/jobs')).toBe(true);
		expect(claimedByRole('/en/jobs/frontend-intern')).toBe(true);
		expect(claimedByRole('/messages')).toBe(true);
		expect(claimedByRole('/admin/users')).toBe(true);
	});

	it('TC-UX-203 public and auth pages no role navigates to', () => {
		for (const path of ['/', '/about', '/en/pricing', '/login', '/register', '/blog/abc']) {
			expect(claimedByRole(path), path).toBe(false);
		}
	});
});

describe('TC-UX-203 rail preference storage', () => {
	function memory(): Storage {
		const data = new Map<string, string>();
		return {
			get length() {
				return data.size;
			},
			clear: () => data.clear(),
			getItem: (k) => data.get(k) ?? null,
			key: (i) => [...data.keys()][i] ?? null,
			removeItem: (k) => void data.delete(k),
			setItem: (k, v) => void data.set(k, String(v))
		};
	}

	function throwing(): Storage {
		const fail = () => {
			throw new DOMException('blocked', 'SecurityError');
		};
		return {
			length: 0,
			clear: fail,
			getItem: fail,
			key: fail,
			removeItem: fail,
			setItem: fail
		};
	}

	it('TC-UX-203 saves and loads "expanded" or "collapsed"', () => {
		const store = memory();
		expect(loadRailPreference(() => store)).toBeNull();
		saveRailPreference('collapsed', () => store);
		expect(store.getItem(RAIL_STORAGE_KEY)).toBe('collapsed');
		expect(loadRailPreference(() => store)).toBe('collapsed');
		saveRailPreference('expanded', () => store);
		expect(loadRailPreference(() => store)).toBe('expanded');
	});

	it('TC-UX-203 ignores unknown values', () => {
		const store = memory();
		store.setItem(RAIL_STORAGE_KEY, 'wide');
		expect(loadRailPreference(() => store)).toBeNull();
	});

	it('TC-UX-203 survives a storage that throws or is missing', () => {
		expect(loadRailPreference(() => throwing())).toBeNull();
		expect(() => saveRailPreference('collapsed', () => throwing())).not.toThrow();
		const missing = () => {
			throw new ReferenceError('localStorage is not defined');
		};
		expect(loadRailPreference(missing)).toBeNull();
		expect(() => saveRailPreference('expanded', missing)).not.toThrow();
	});
});
