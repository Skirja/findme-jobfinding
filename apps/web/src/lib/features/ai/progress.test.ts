import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import { STAGE_SCHEDULE, careerStages, resumeStages, stageAt } from './progress';

// AI progress panel (U4, audit seeker-14, T13): a request that can take up to 30 seconds shows
// which stage it is likely in, advancing on a fixed schedule and staying on the last stage until
// the answer arrives (the stages are an estimate; the server reports no progress).

describe('stageAt', () => {
	it('starts at the first stage', () => {
		expect(stageAt(0, [0, 100, 300])).toBe(0);
		expect(stageAt(99, [0, 100, 300])).toBe(0);
	});

	it('moves on when a stage starts', () => {
		expect(stageAt(100, [0, 100, 300])).toBe(1);
		expect(stageAt(299, [0, 100, 300])).toBe(1);
		expect(stageAt(300, [0, 100, 300])).toBe(2);
	});

	it('stays on the last stage however long the request takes', () => {
		expect(stageAt(60_000, [0, 100, 300])).toBe(2);
	});

	it('treats a negative or invalid elapsed time as the start', () => {
		expect(stageAt(-5, [0, 100])).toBe(0);
		expect(stageAt(Number.NaN, [0, 100])).toBe(0);
	});

	it('the default schedule has one start per stage, ascending from zero', () => {
		expect(STAGE_SCHEDULE[0]).toBe(0);
		for (let i = 1; i < STAGE_SCHEDULE.length; i++) {
			expect(STAGE_SCHEDULE[i]).toBeGreaterThan(STAGE_SCHEDULE[i - 1]);
		}
		expect(resumeStages()).toHaveLength(STAGE_SCHEDULE.length);
		expect(careerStages('Frontend Developer')).toHaveLength(STAGE_SCHEDULE.length);
	});
});

describe('stage copy', () => {
	it('names the resume analysis stages', () => {
		expect(resumeStages()).toEqual([
			m.ai_progress_resume_read(),
			m.ai_progress_resume_check(),
			m.ai_progress_resume_write()
		]);
	});

	it('names the target role in the career guide stages', () => {
		const stages = careerStages('Data Analyst');
		expect(stages[1]).toBe(m.ai_progress_career_compare({ role: 'Data Analyst' }));
		expect(stages[1]).toContain('Data Analyst');
	});
});
