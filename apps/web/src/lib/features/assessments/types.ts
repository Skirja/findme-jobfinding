import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Assessment = S['Assessment'];
export type AssessmentSkill = S['AssessmentSkill'];
export type AssessmentQuestion = S['AssessmentQuestion'];
export type AssessmentSession = S['AssessmentSession'];
export type AssessmentResult = S['AssessmentResult'];
export type SubmitAssessmentRequest = S['SubmitAssessmentRequest'];
export type Badge = S['Badge'];
export type PublicSkillBadge = S['PublicSkillBadge'];

/** Question id → index of the chosen option. */
export type Answers = Record<string, number>;
