import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type Job = S['Job'];
export type JobCreate = S['JobCreate'];
export type JobUpdate = S['JobUpdate'];
export type MyJob = S['MyJob'];
export type MyJobsMeta = S['MyJobsMeta'];
export type JobStatus = S['JobStatus'];
export type EmploymentType = S['JobEmploymentType'];
export type ExperienceLevel = S['JobExperienceLevel'];
export type Visibility = S['JobVisibility'];
export type JobCategory = S['JobCategory'];
export type PublishEntitlements = S['PublishEntitlements'];
export type MyJobsSort = 'posted_at:desc' | 'application_count:desc';

/** A page of the my-jobs table. */
export interface MyJobPage {
	items: MyJob[];
	meta: MyJobsMeta;
}

/** A skill chosen in the editor: its id and the name to show. */
export interface PickedSkill {
	id: string;
	name: string;
}

/** The dashboard a job page lives in: employers and campuses manage jobs alike (S10). */
export type JobArea = 'employer' | 'campus';
