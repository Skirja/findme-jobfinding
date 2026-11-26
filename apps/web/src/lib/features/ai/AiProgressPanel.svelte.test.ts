import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import AiProgressPanel from './AiProgressPanel.svelte';

// AI progress panel (U4, design §C U4, audit seeker-14, T13): while an AI request runs, the page
// shows a LoadingIndicator, the title of the work, the current stage in text (announced through a
// polite live region) and "Tahap n dari N", and says the history stays open meanwhile.

const stages = ['Membaca isi CV…', 'Memeriksa kata kunci…', 'Menyusun saran…'];

describe('AiProgressPanel', () => {
	it('shows a loading indicator named after the work', async () => {
		const screen = await render(AiProgressPanel, { title: 'Menganalisis CV-mu', stages });
		const panel = screen.getByTestId('ai-progress');
		await expect.element(panel).toBeVisible();
		await expect
			.element(panel.getByRole('progressbar', { name: 'Menganalisis CV-mu' }))
			.toBeVisible();
		await expect.element(panel.getByRole('heading', { name: 'Menganalisis CV-mu' })).toBeVisible();
	});

	it('says the current stage in text through a live region', async () => {
		const screen = await render(AiProgressPanel, { title: 'Analisis', stages });
		const stage = screen.getByTestId('ai-progress-stage');
		await expect.element(stage).toHaveTextContent(stages[0]);
		await expect.element(stage).toHaveAttribute('role', 'status');
		await expect
			.element(screen.getByTestId('ai-progress-step'))
			.toHaveTextContent(m.ai_progress_step({ n: 1, total: 3 }));
	});

	it('writes the first stage after its live region exists, so it is announced', async () => {
		// Text inserted in the same task as its live region is not read out (as in Celebration).
		const screen = render(AiProgressPanel, { title: 'Analisis', stages });
		const stage = screen.getByTestId('ai-progress-stage');
		expect(stage.element().getAttribute('role')).toBe('status');
		expect(stage.element().textContent?.trim()).toBe('');
		await expect.element(stage).toHaveTextContent(stages[0]);
	});

	it('marks the current stage in the stage list', async () => {
		const screen = await render(AiProgressPanel, { title: 'Analisis', stages });
		const items = screen.getByTestId('ai-progress-stages').getByRole('listitem');
		await expect.element(items.nth(0)).toHaveAttribute('aria-current', 'step');
		await expect.element(items.nth(1)).not.toHaveAttribute('aria-current');
	});

	it('advances through the stages and stays on the last one', async () => {
		const screen = await render(AiProgressPanel, {
			title: 'Analisis',
			stages,
			schedule: [0, 400, 800]
		});
		const stage = screen.getByTestId('ai-progress-stage');
		await expect.element(stage).toHaveTextContent(stages[1]);
		await expect.element(stage).toHaveTextContent(stages[2]);
		await expect
			.element(screen.getByTestId('ai-progress-step'))
			.toHaveTextContent(m.ai_progress_step({ n: 3, total: 3 }));
		await new Promise((r) => setTimeout(r, 400));
		await expect.element(stage).toHaveTextContent(stages[2]);
	});

	it('tells the user the history stays open while waiting', async () => {
		const screen = await render(AiProgressPanel, { title: 'Analisis', stages });
		await expect.element(screen.getByTestId('ai-progress')).toHaveTextContent(m.ai_progress_note());
	});
});
