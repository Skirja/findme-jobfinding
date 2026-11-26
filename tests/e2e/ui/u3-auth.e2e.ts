import { expect, test, type Page, type Route } from '@playwright/test';

// U3 auth (UI-12, design doc §B.15 with the §Z corrections, audit H-03, auth-comms-04/-05/-16).
// It runs against the static build with no backend: the Auth calls are answered here with the
// envelopes of API §4, and every other API call answers 404. The copy is the Indonesian text
// of the spec.

const PASSWORD = 'SecurePass123!';
const USER = {
	id: '0192a3b4-0000-7000-8000-000000000001',
	email: 'budi.santoso@example.test',
	role: 'seeker',
	email_verified: false
};

function json(route: Route, status: number, body: unknown, headers: Record<string, string> = {}) {
	return route.fulfill({
		status,
		contentType: 'application/json',
		headers,
		body: JSON.stringify(body)
	});
}

function failure(route: Route, status: number, code: string) {
	return json(route, status, {
		success: false,
		message: code,
		error: { code }
	});
}

/** A signed-out visitor: no refresh cookie, nothing else answers. */
async function mockAuth(page: Page) {
	await page.route('**/api/v1/**', (route) => failure(route, 404, 'NOT_FOUND'));
	await page.route('**/api/v1/auth/refresh', (route) => failure(route, 401, 'UNAUTHENTICATED'));
	await page.route('**/api/v1/auth/login', (route) =>
		json(route, 200, {
			success: true,
			message: 'Login successful',
			data: {
				user: { ...USER, email_verified: true },
				access_token: 'e2e-access'
			}
		})
	);
	await page.route('**/api/v1/auth/register', (route) =>
		json(route, 201, {
			success: true,
			message: 'Account created successfully',
			data: { user: USER, access_token: 'e2e-access' }
		})
	);
}

async function open(page: Page, path: string) {
	await mockAuth(page);
	await page.goto(path);
	// The theme toggle is disabled until the app has hydrated (TC-UI-1203).
	await expect(page.getByRole('button', { name: 'Ganti tema' })).toBeEnabled();
}

async function fillRegister(page: Page) {
	await page.getByLabel('Nama lengkap').fill('Budi Santoso');
	await page.getByLabel('Email').fill(USER.email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
}

test.describe('TC-UX-302 login keeps next', () => {
	test('TC-UX-302 the register link carries next and login returns to it', async ({ page }) => {
		await open(page, '/login?next=%2Fjobs%2Fx');
		await expect(page.getByRole('main').getByRole('link', { name: 'Daftar' })).toHaveAttribute(
			'href',
			'/register?next=%2Fjobs%2Fx'
		);
		await page.getByLabel('Email').fill(USER.email);
		await page.getByLabel('Kata sandi').fill(PASSWORD);
		await page.getByRole('button', { name: 'Masuk' }).last().click();
		await expect(page).toHaveURL('/jobs/x');
	});

	test('TC-UX-302 an off-site next is ignored', async ({ page }) => {
		await open(page, '/login?next=%2F%2Fevil.example');
		await expect(page.getByRole('main').getByRole('link', { name: 'Daftar' })).toHaveAttribute(
			'href',
			'/register'
		);
		await page.getByLabel('Email').fill(USER.email);
		await page.getByLabel('Kata sandi').fill(PASSWORD);
		await page.getByRole('button', { name: 'Masuk' }).last().click();
		await expect(page).toHaveURL('/seeker');
	});
});

test.describe('TC-UX-303 register keeps role and next', () => {
	test('TC-UX-303 register?role=employer preselects Pemberi kerja', async ({ page }) => {
		await open(page, '/register?role=employer&next=%2Fjobs%2Fx');
		await expect(page.getByRole('radio', { name: /Pemberi kerja/ })).toBeChecked();
		await expect(page.getByRole('radio', { name: /Pencari kerja/ })).not.toBeChecked();
		await expect(page.getByRole('main').getByRole('link', { name: 'Masuk' })).toHaveAttribute(
			'href',
			'/login?role=employer&next=%2Fjobs%2Fx'
		);
	});

	test('TC-UX-303 an unknown role falls back to Pencari kerja', async ({ page }) => {
		await open(page, '/register?role=admin');
		await expect(page.getByRole('radio', { name: /Pencari kerja/ })).toBeChecked();
	});
});

test.describe('TC-UX-308 password field', () => {
	test('TC-UX-308 register shows the toggle and a live checklist', async ({ page }) => {
		await open(page, '/register');
		const field = page.getByLabel('Kata sandi', { exact: true });
		const toggle = page.getByRole('button', { name: 'Tampilkan sandi' });
		await field.fill('abc');
		await expect(field).toHaveAttribute('type', 'password');
		await toggle.click();
		await expect(field).toHaveAttribute('type', 'text');
		await expect(toggle).toHaveAttribute('aria-pressed', 'true');

		const length = page.locator('[data-rule="length"]');
		const symbol = page.locator('[data-rule="symbol"]');
		await expect(length).toHaveAttribute('data-met', 'false');
		await field.fill(PASSWORD);
		await expect(length).toHaveAttribute('data-met', 'true');
		await expect(symbol).toHaveAttribute('data-met', 'true');
	});

	test('TC-UX-308 login has the toggle without the checklist', async ({ page }) => {
		await open(page, '/login');
		await expect(page.getByRole('button', { name: 'Tampilkan sandi' })).toBeVisible();
		await expect(page.locator('[data-rule]')).toHaveCount(0);
	});
});

test.describe('TC-UX-309 check your email and new links', () => {
	test('TC-UX-309 after registering the visitor checks their email, then continues to next', async ({
		page
	}) => {
		await open(page, '/register?next=%2Fjobs%2Fx');
		let resends = 0;
		await page.route('**/api/v1/auth/resend-verification', (route) => {
			resends++;
			return json(route, 200, {
				success: true,
				message: 'Verification email sent'
			});
		});
		await fillRegister(page);
		await page.getByRole('button', { name: 'Buat akun' }).click();

		await expect(page.getByRole('heading', { level: 1, name: 'Cek email kamu' })).toBeVisible();
		await expect(page.getByText('b•••o@example.test')).toBeVisible();
		await expect(page.getByText(USER.email)).toHaveCount(0);

		await page.getByRole('button', { name: 'Kirim ulang email' }).click();
		await expect(page.getByRole('status').filter({ hasText: 'dikirim ulang' })).toBeVisible();
		await expect(page.getByRole('button', { name: /Kirim ulang dalam \d+ detik/ })).toBeDisabled();
		expect(resends).toBe(1);

		await page.getByRole('link', { name: 'Lanjutkan' }).click();
		await expect(page).toHaveURL('/jobs/x');
	});

	test('TC-UX-309 an invalid reset link offers a new one', async ({ page }) => {
		await open(page, '/reset-password?token=expired');
		await page.route('**/api/v1/auth/reset-password', (route) =>
			failure(route, 400, 'TOKEN_INVALID')
		);
		await page.getByLabel('Kata sandi baru', { exact: true }).fill(PASSWORD);
		await page.getByLabel('Ulangi kata sandi baru').fill(PASSWORD);
		await page.getByRole('button', { name: 'Simpan kata sandi baru' }).click();
		await expect(
			page.getByText('Tautan ini tidak valid, kedaluwarsa, atau sudah dipakai.')
		).toBeVisible();
		await expect(page.getByRole('link', { name: 'Minta tautan baru' })).toHaveAttribute(
			'href',
			'/forgot-password'
		);
	});

	test('TC-UX-309 an invalid verification link offers a new one after signing in', async ({
		page
	}) => {
		await mockAuth(page);
		await page.route('**/api/v1/auth/verify-email', (route) =>
			failure(route, 400, 'TOKEN_INVALID')
		);
		await page.goto('/verify-email?token=expired');
		await expect(page.getByRole('heading', { level: 1, name: 'Verifikasi gagal' })).toBeVisible();
		await expect(page.getByRole('link', { name: 'Minta tautan baru' })).toHaveAttribute(
			'href',
			'/login?next=%2Faccount'
		);
	});
});

test.describe('TC-UX-302 next travels between login and register (H-03)', () => {
	const job = '/jobs/contoh-lowongan-magang';

	test('TC-UX-302 register links to login with the same next and role, and back', async ({
		page
	}) => {
		await open(page, `/register?role=employer&next=${encodeURIComponent(job)}`);
		const signIn = page.getByRole('main').getByRole('link', { name: 'Masuk', exact: true });
		await expect(signIn).toHaveAttribute(
			'href',
			`/login?role=employer&next=${encodeURIComponent(job)}`
		);
		await signIn.click();
		const back = page.getByRole('main').getByRole('link', { name: 'Daftar', exact: true });
		await expect(back).toHaveAttribute(
			'href',
			`/register?role=employer&next=${encodeURIComponent(job)}`
		);
		await back.click();
		await expect(page.getByRole('radio', { name: 'Pemberi kerja' })).toBeChecked();
	});

	for (const bad of ['https://evil.example', 'jobs/x', '/\\evil.example']) {
		test(`TC-UX-302 an unsafe next (${bad}) is dropped`, async ({ page }) => {
			await open(page, `/login?next=${encodeURIComponent(bad)}`);
			await expect(
				page.getByRole('main').getByRole('link', { name: 'Daftar', exact: true })
			).toHaveAttribute('href', '/register');
		});
	}

	test('TC-UX-302 the English pages keep next too', async ({ page }) => {
		await mockAuth(page);
		await page.goto(`/en/login?next=${encodeURIComponent(`/en${job}`)}`);
		await expect(
			page.getByRole('main').getByRole('link', { name: 'Sign up', exact: true })
		).toHaveAttribute('href', `/en/register?next=${encodeURIComponent(`/en${job}`)}`);
	});
});

test.describe('TC-UX-303 every self-service role can be preselected', () => {
	for (const { role, label } of [
		{ role: 'seeker', label: 'Pencari kerja' },
		{ role: 'campus', label: 'Kampus' }
	]) {
		test(`TC-UX-303 /register?role=${role} checks "${label}" alone`, async ({ page }) => {
			await open(page, `/register?role=${role}`);
			await expect(page.getByRole('radio', { name: label })).toBeChecked();
			await expect(page.getByRole('radio', { checked: true })).toHaveCount(1);
		});
	}

	test('TC-UX-303 the English page preselects too', async ({ page }) => {
		await mockAuth(page);
		await page.goto('/en/register?role=campus');
		await expect(page.getByRole('radio', { name: 'Campus' })).toBeChecked();
	});

	test('TC-UX-303 the pricing page signs employers up as employers (public-12)', async ({
		page
	}) => {
		await open(page, '/pricing');
		const cta = page.getByRole('main').locator('a[href*="register"]');
		await expect(cta.first()).toBeVisible();
		for (const link of await cta.all()) {
			const url = new URL((await link.getAttribute('href')) ?? '', page.url());
			expect(url.searchParams.get('role')).toBe('employer');
		}
	});
});

test.describe('TC-UX-308 the toggle on every password form', () => {
	test('TC-UX-308 login: one password field by label, plus its toggle', async ({ page }) => {
		await open(page, '/login');
		// The journeys fill the field with `getByLabel('Kata sandi')`: the toggle must not match.
		const input = page.getByLabel('Kata sandi');
		await expect(input).toHaveCount(1);
		await input.fill(PASSWORD);
		await page.getByRole('button', { name: 'Tampilkan sandi' }).click();
		await expect(input).toHaveAttribute('type', 'text');
	});

	test('TC-UX-308 reset password: the new password has a toggle too', async ({ page }) => {
		await open(page, '/reset-password?token=abc123');
		const input = page.getByLabel('Kata sandi baru', { exact: true });
		await expect(input).toHaveCount(1);
		await page.getByRole('main').getByRole('button', { name: 'Tampilkan sandi' }).first().click();
		await expect(input).toHaveAttribute('type', 'text');
	});
});

test.describe('TC-UX-312 auth page semantics', () => {
	test('TC-UX-312 from 1024px the brand panel sits beside the form', async ({ page }) => {
		await page.setViewportSize({ width: 1280, height: 900 });
		await open(page, '/login');
		const brand = page.getByTestId('auth-brand');
		const form = page.getByRole('heading', { level: 1, name: 'Masuk' });
		await expect(brand).toBeVisible();
		const b = await brand.boundingBox();
		const f = await form.boundingBox();
		expect(b && f && b.x + b.width <= f.x).toBe(true);
	});

	test('TC-UX-312 below 1024px the page is one column without the brand panel', async ({
		page
	}) => {
		await page.setViewportSize({ width: 412, height: 900 });
		await open(page, '/login');
		await expect(page.getByRole('heading', { level: 1, name: 'Masuk' })).toBeVisible();
		await expect(page.getByTestId('auth-brand')).toBeHidden();
		const overflow = await page.evaluate(
			() => document.documentElement.scrollWidth - document.documentElement.clientWidth
		);
		expect(overflow).toBeLessThanOrEqual(0);
	});

	test('TC-UX-312 the Terms and Privacy links say they open a new tab (auth-comms-22)', async ({
		page
	}) => {
		await open(page, '/register');
		for (const name of [/^Syarat Layanan/, /^Kebijakan Privasi/]) {
			const link = page.getByRole('main').getByRole('link', { name });
			await expect(link).toHaveAttribute('target', '_blank');
			await expect(link).toHaveAccessibleName(/tab baru/i);
		}
	});

	test('TC-UX-312 server field errors of register are translated and shown on their fields only (auth-comms-03)', async ({
		page
	}) => {
		await open(page, '/register');
		await page.route('**/api/v1/auth/register', (route) =>
			json(route, 422, {
				success: false,
				message: 'validation failed',
				error: { code: 'VALIDATION_FAILED' },
				errors: [
					{ field: 'email', code: 'format', message: 'value is not a valid email' },
					{ field: 'full_name', code: 'maxLength', message: 'value is too long' }
				]
			})
		);
		await fillRegister(page);
		await page.getByRole('button', { name: 'Buat akun' }).click();
		const main = page.getByRole('main');
		await expect(main.getByText('Masukkan alamat email yang valid.')).toBeVisible();
		await expect(main.getByText('Isian ini terlalu panjang.')).toBeVisible();
		await expect(main).not.toContainText('value is not a valid email');
		await expect(main).not.toContainText('value is too long');
		await expect(main).not.toContainText('Terjadi kesalahan');
		await expect(page.getByLabel('Email')).toHaveAttribute('aria-invalid', 'true');
	});

	test('TC-UX-312 a weak password refused by the server is shown on the password field', async ({
		page
	}) => {
		await open(page, '/register');
		await page.route('**/api/v1/auth/register', (route) =>
			json(route, 422, {
				success: false,
				message: 'password needs at least 8 characters',
				error: { code: 'PASSWORD_TOO_WEAK' },
				errors: [
					{ field: 'password', code: 'too_weak', message: 'password does not meet the policy' }
				]
			})
		);
		await fillRegister(page);
		await page.getByRole('button', { name: 'Buat akun' }).click();
		const main = page.getByRole('main');
		await expect(main.getByText('Kata sandi belum memenuhi syarat.')).toHaveCount(1);
		await expect(main).not.toContainText('does not meet the policy');
		await expect(page.getByLabel('Kata sandi', { exact: true })).toHaveAttribute(
			'aria-invalid',
			'true'
		);
	});

	test('TC-UX-312 reset password moves focus to the new heading when the page changes', async ({
		page
	}) => {
		await open(page, '/reset-password?token=expired');
		await page.route('**/api/v1/auth/reset-password', (route) =>
			failure(route, 422, 'TOKEN_INVALID')
		);
		await page.getByLabel('Kata sandi baru', { exact: true }).fill(PASSWORD);
		await page.getByLabel('Ulangi kata sandi baru').fill(PASSWORD);
		await page.getByRole('button', { name: 'Simpan kata sandi baru' }).click();
		await expect(page.getByRole('link', { name: 'Minta tautan baru' })).toBeVisible();
		await expect(page.getByRole('heading', { level: 1 })).toBeFocused();

		await page.goto('/reset-password?token=fresh');
		await expect(page.getByRole('button', { name: 'Ganti tema' })).toBeEnabled();
		await page.route('**/api/v1/auth/reset-password', (route) =>
			json(route, 200, { success: true, message: 'Password reset' })
		);
		await page.getByLabel('Kata sandi baru', { exact: true }).fill(PASSWORD);
		await page.getByLabel('Ulangi kata sandi baru').fill(PASSWORD);
		await page.getByRole('button', { name: 'Simpan kata sandi baru' }).click();
		await expect(
			page.getByRole('heading', { level: 1, name: 'Kata sandi diganti' })
		).toBeFocused();
	});

	test('TC-UX-312 asking for a new verification link moves focus to the heading', async ({
		page
	}) => {
		await mockAuth(page);
		await page.route('**/api/v1/auth/refresh', (route) =>
			json(route, 200, { success: true, data: { access_token: 'e2e-access' } })
		);
		await page.route('**/api/v1/auth/me', (route) => json(route, 200, { success: true, data: USER }));
		await page.route('**/api/v1/auth/verify-email', (route) =>
			failure(route, 422, 'TOKEN_INVALID')
		);
		await page.route('**/api/v1/auth/resend-verification', (route) =>
			json(route, 200, { success: true, message: 'Verification email sent' })
		);
		await page.goto('/verify-email?token=expired');
		await expect(page.getByRole('heading', { level: 1, name: 'Verifikasi gagal' })).toBeVisible();
		await page.getByRole('button', { name: 'Minta tautan baru' }).click();
		await expect(page.getByText('Tautan verifikasi baru sudah dikirim.')).toBeVisible();
		await expect(page.getByRole('heading', { level: 1 })).toBeFocused();
	});
});
