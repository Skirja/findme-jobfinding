import { expect, type Locator, type Page } from '@playwright/test';

// The role navigation of the adaptive app shell as the SPEC defines it (U2: design doc §B.2
// table in Indonesian, overridden by ADR-0037 decision 5 where they differ), not as nav.ts
// implements it. Shared by stack/u2-shell.e2e.ts (TC-UX-201..207) and
// stack/nfr-308-reach.e2e.ts (TC-NFR-308).
//
// Labels are matched from their start, so a badge appended to the accessible name ("Pesan,
// 3 belum dibaca") still matches. Where ADR-0037 renamed an item (the role overview is
// "Dasbor", glossary-id), the ADR wins over the design doc table ("Beranda").

export type ShellRole = 'seeker' | 'employer' | 'campus' | 'admin';

export type Destination = {
	/** Accessible name of the navigation item. */
	label: RegExp;
	/** Path (Indonesian locale, so unprefixed) the item opens. */
	path: RegExp;
	/** One of the ≤ 4 bottom bar items on compact; the rest are in the "Lainnya" sheet. */
	bar?: true;
	/**
	 * A public route (`/jobs`) that a signed-in role reaches from its navigation; whether the
	 * role frame stays around it is roleArea()'s choice, so aria-current is checked there
	 * only when the role navigation is still rendered.
	 */
	shared?: true;
};

export type RoleShell = {
	home: string;
	homePath: RegExp;
	/** Rail and bar items in spec order. */
	items: Destination[];
	/** Rail group labels that are not also an item label (those would be ambiguous). */
	groups: string[];
	/** The floating action button, or null when the role has none. */
	fab: { label: RegExp; path: RegExp } | null;
	/** Deeper destinations reached from an item's page with one more click in main. */
	deep: { via: RegExp; label: RegExp; path: RegExp }[];
	/** A page below an item, where the longest prefix must win aria-current. */
	nested: { path: string; current: RegExp };
};

export const SHELL: Record<ShellRole, RoleShell> = {
	seeker: {
		home: '/seeker',
		homePath: /^\/seeker$/,
		items: [
			{ label: /^Dasbor/, path: /^\/seeker$/, bar: true },
			{ label: /^Cari/, path: /^\/jobs$/, bar: true, shared: true },
			{ label: /^Lamaran/, path: /^\/seeker\/applications$/, bar: true },
			{ label: /^Tersimpan/, path: /^\/seeker\/saved$/ },
			{ label: /^Pesan/, path: /^\/messages$/, bar: true },
			{ label: /^Profil/, path: /^\/seeker\/profile$/ },
			{ label: /^Rekomendasi/, path: /^\/seeker\/recommendations$/ },
			{ label: /^Asesmen/, path: /^\/seeker\/assessments$/ },
			{ label: /^Analisis CV/, path: /^\/seeker\/ai\/resume$/ },
			{ label: /^Panduan karier/, path: /^\/seeker\/ai\/career$/ },
			{ label: /^Kampus/, path: /^\/seeker\/campus$/ },
			{ label: /^Notifikasi/, path: /^\/notifications$/ },
			{ label: /^Pengaturan/, path: /^\/(seeker\/settings|account)$/ }
		],
		groups: ['Kembangkan diri'],
		fab: null,
		deep: [
			{ via: /^Tersimpan/, label: /Pencarian tersimpan/, path: /^\/seeker\/saved\/searches$/ }
		],
		nested: { path: '/seeker/saved/searches', current: /^Tersimpan/ }
	},
	employer: {
		home: '/employer',
		homePath: /^\/employer$/,
		items: [
			{ label: /^Dasbor/, path: /^\/employer$/, bar: true },
			{ label: /^Lowongan/, path: /^\/employer\/jobs$/, bar: true },
			{ label: /^Pelamar/, path: /^\/employer\/applicants$/, bar: true },
			{ label: /^Talent pool/, path: /^\/employer\/talent$/ },
			{ label: /^Pesan/, path: /^\/messages$/, bar: true },
			{ label: /^Analitik/, path: /^\/employer\/analytics$/ },
			{ label: /^Tagihan/, path: /^\/employer\/billing$/ },
			{ label: /^Profil & anggota/, path: /^\/employer\/organization$/ }
		],
		groups: ['Bisnis'],
		fab: { label: /^Buat lowongan$/, path: /^\/employer\/jobs\/new$/ },
		deep: [],
		nested: { path: '/employer/jobs/new', current: /^Lowongan/ }
	},
	campus: {
		home: '/campus',
		homePath: /^\/campus$/,
		// ADR-0037 decision 5: no campus "Pelamar" item, because /campus/applicants has no index
		// route; applicants are reached from an internship.
		items: [
			{ label: /^Dasbor/, path: /^\/campus$/, bar: true },
			{ label: /^Mahasiswa/, path: /^\/campus\/students$/, bar: true },
			{ label: /^Lowongan/, path: /^\/campus\/jobs$/, bar: true },
			{ label: /^(Profil )?organisasi/i, path: /^\/campus\/organization$/, bar: true }
		],
		groups: [],
		fab: { label: /^Posting magang$/, path: /^\/campus\/jobs\/new$/ },
		deep: [],
		nested: { path: '/campus/jobs/new', current: /^Lowongan/ }
	},
	admin: {
		home: '/admin/dashboard',
		homePath: /^\/admin\/dashboard$/,
		items: [
			{ label: /^Dasbor/, path: /^\/admin\/dashboard$/, bar: true },
			{ label: /^Analitik/, path: /^\/admin\/analytics$/ },
			{ label: /^Laporan/, path: /^\/admin\/reports$/, bar: true },
			{ label: /^Lowongan/, path: /^\/admin\/jobs$/, bar: true },
			{ label: /^Ulasan/, path: /^\/admin\/reviews$/ },
			{ label: /^Organisasi/, path: /^\/admin\/organizations$/ },
			{ label: /^Pengguna/, path: /^\/admin\/users$/, bar: true },
			{ label: /^(CMS|Konten)/, path: /^\/admin\/cms$/ },
			{ label: /^(Langganan|Tagihan)/, path: /^\/admin\/billing$/ },
			{ label: /^Paket/, path: /^\/admin\/billing\/plans$/ },
			{ label: /^Transaksi/, path: /^\/admin\/billing\/transactions$/ },
			{ label: /^Log/, path: /^\/admin\/logs$/ }
		],
		groups: ['Ikhtisar', 'Moderasi', 'Bisnis', 'Sistem'],
		fab: null,
		deep: [],
		nested: { path: '/admin/billing/plans', current: /^Paket/ }
	}
};

/** The "More" button of the bottom bar. */
export const MORE = /^Lainnya/;

/** Pixel 7, the `mobile` and `journeys-mobile` projects' device (compact window class). */
export const COMPACT = { width: 412, height: 839 };
/** Desktop Chrome, the `stack` project's viewport (large window class, rail expanded). */
export const LARGE = { width: 1280, height: 720 };

/**
 * The role navigation: the rail on ≥ 768 px or the bottom bar on compact. It is the `<nav>`
 * outside main and footer that is neither the public "Main" navigation nor the language
 * switcher (ADR-0037 decision 5: rail `shell_nav_role`, bar `shell_nav_bottom`).
 */
export function roleNav(page: Page): Locator {
	return page
		.locator(
			'nav:not(main nav):not(footer nav):not([aria-label="Utama"]):not([aria-label="Main"])'
		)
		.filter({ hasNot: page.locator('a[hreflang]') });
}

/** The "Lainnya" sheet: a modal dialog. */
export function sheet(page: Page): Locator {
	return page.getByRole('dialog');
}

/** The pathname of the current URL. */
export function pathname(page: Page): string {
	return new URL(page.url()).pathname;
}

/** Waits until the role frame is up: one role navigation is rendered and visible. */
export async function shellReady(page: Page) {
	await expect(roleNav(page)).toHaveCount(1, { timeout: 15_000 });
	await expect(roleNav(page)).toBeVisible();
}

/** The floating action button: a link outside main (it may sit in the rail when extended). */
export function fab(page: Page, label: RegExp): Locator {
	return page.locator('a:not(main a)').and(page.getByRole('link', { name: label }));
}
