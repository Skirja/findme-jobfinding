import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { ApiError } from '#lib/api/errors.js';
import type { LocalizedPath } from '#lib/nav.js';
import { m } from '#lib/paraglide/messages.js';
import CheckEmail from './CheckEmail.svelte';

// TC-UX-309 (U3, audit auth-comms-04, design doc §B.15): after registering, the visitor sees
// where the verification email went (masked), can resend it with a cooldown, and continues to
// where they were going (`next`, else their area).

const EMAIL = 'budi.santoso@example.com';
const JOB = '/jobs/x' as LocalizedPath;
const HOME = '/seeker' as LocalizedPath;
const resendButton = () => page.getByRole('button', { name: m.auth_check_email_resend() });
const waitingButton = (seconds: number) =>
	page.getByRole('button', { name: m.auth_check_email_resend_in({ seconds }) });

describe('TC-UX-309 check your email', () => {
	beforeEach(() => {
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'Date'] });
	});
	afterEach(() => {
		vi.useRealTimers();
	});

	it('TC-UX-309 shows the masked address, never the full one', async () => {
		const screen = render(CheckEmail, {
			email: EMAIL,
			continueHref: JOB,
			resend: vi.fn(async () => {})
		});
		await expect.element(page.getByText('b•••o@example.com')).toBeVisible();
		expect(screen.container.textContent).not.toContain(EMAIL);
	});

	it('TC-UX-309 continues to the next page', async () => {
		render(CheckEmail, { email: EMAIL, continueHref: JOB, resend: vi.fn(async () => {}) });
		await expect
			.element(page.getByRole('link', { name: m.auth_check_email_continue() }))
			.toHaveAttribute('href', '/jobs/x');
	});

	it('TC-UX-309 resending starts a cooldown before the next resend', async () => {
		const resend = vi.fn(async () => {});
		render(CheckEmail, { email: EMAIL, continueHref: HOME, resend, cooldownSeconds: 60 });
		await expect.element(resendButton()).toBeEnabled();

		await resendButton().click();
		expect(resend).toHaveBeenCalledTimes(1);
		await expect.element(page.getByRole('status')).toHaveTextContent(m.auth_check_email_resent());
		await expect.element(waitingButton(60)).toBeDisabled();

		vi.advanceTimersByTime(30_000);
		await expect.element(waitingButton(30)).toBeDisabled();

		vi.advanceTimersByTime(30_000);
		await expect.element(resendButton()).toBeEnabled();
	});

	it('TC-UX-309 a rate limit says why and waits as long as the server asks', async () => {
		const resend = vi.fn(async () => {
			throw new ApiError({
				status: 429,
				code: 'RATE_LIMITED',
				message: 'too many requests',
				retryAfter: 42
			});
		});
		render(CheckEmail, { email: EMAIL, continueHref: HOME, resend });
		await resendButton().click();
		await expect.element(page.getByText(m.auth_err_rate_limited({ seconds: 42 }))).toBeVisible();
		await expect.element(waitingButton(42)).toBeDisabled();
	});
});
