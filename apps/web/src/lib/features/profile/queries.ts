import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api, isApiError } from '#lib/api/index.js';
import { shouldRetry } from '#lib/api/query.js';
import type { paths } from '#lib/api/schema.js';
import type {
	Education,
	Experience,
	Portfolio,
	Profile,
	ProfileUpdate,
	PublicProfile,
	Resume,
	Skill,
	SkillLevel,
	UserSkill,
	VideoCv
} from './types';
import { uploadToStorage } from './upload';

type Body<T> = T extends { requestBody?: { content: { 'application/json': infer B } } } ? B : never;

export type EducationBody = Body<paths['/users/profile/educations']['post']>;
export type EducationPatch = Body<paths['/users/profile/educations/{id}']['patch']>;
export type ExperienceBody = Body<paths['/users/profile/experiences']['post']>;
export type ExperiencePatch = Body<paths['/users/profile/experiences/{id}']['patch']>;
export type PortfolioBody = Body<paths['/users/profile/portfolios']['post']>;
export type PortfolioPatch = Body<paths['/users/profile/portfolios/{id}']['patch']>;

export const profileKeys = {
	all: ['profile'] as const,
	me: ['profile', 'me'] as const,
	educations: ['profile', 'educations'] as const,
	experiences: ['profile', 'experiences'] as const,
	portfolios: ['profile', 'portfolios'] as const,
	skills: ['profile', 'skills'] as const,
	resumes: ['profile', 'resumes'] as const,
	videos: ['profile', 'videos'] as const,
	master: (q: string) => ['skills', 'search', q] as const,
	seeker: (id: string) => ['profile', 'seeker', id] as const
};

/** How often the resume list is polled while a parse is pending (async parse, API §5.8). */
export const PARSE_POLL_MS = 2000;

/**
 * Responses carry presigned file URLs valid for 5 minutes (TDD §5.5); queries that show
 * them refetch before they expire and when the window regains focus.
 */
export const URL_REFRESH_MS = 4 * 60_000;

/**
 * Retry policy of every own-profile query: the profile is created from
 * findme.user.registered.v1 just after sign-up, so PROFILE_NOT_FOUND right after registering
 * (for the profile and its lists alike) is retried for a few seconds.
 */
export const profileRetry = {
	retry: (count: number, err: unknown) =>
		isApiError(err) && err.code === 'PROFILE_NOT_FOUND' ? count < 5 : shouldRetry(count, err),
	retryDelay: 1000
};

/** `GET /users/profile` (FR-201, FR-203). */
export async function fetchProfile(): Promise<Profile> {
	const { data } = await api.GET('/users/profile');
	if (!data) throw new Error('empty profile response');
	return data.data;
}

/** The query options of the own profile, shared by the pages and the language sync. */
export const profileQueryOptions = {
	queryKey: profileKeys.me,
	queryFn: fetchProfile,
	...profileRetry
};

export function createProfileQuery() {
	return createQuery(() => ({
		...profileQueryOptions,
		refetchInterval: URL_REFRESH_MS,
		refetchOnWindowFocus: true
	}));
}

/** `PATCH /users/profile` (FR-213, FR-214, FR-1202). */
export function createUpdateProfile() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (body: ProfileUpdate): Promise<Profile> => {
			const { data } = await api.PATCH('/users/profile', { body });
			if (!data) throw new Error('empty profile response');
			return data.data;
		},
		onSuccess: (p) => client.setQueryData(profileKeys.me, p)
	}));
}

/** Avatar: presign → upload → confirm (FR-202). */
export function createAvatarUpload() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: { file: File; onProgress?: (f: number) => void }) => {
			const key = await uploadToStorage('avatar', v.file, v.onProgress);
			await api.POST('/users/profile/avatar', { body: { object_key: key } });
		},
		onSettled: () => client.invalidateQueries({ queryKey: profileKeys.me })
	}));
}

/** A list of the own profile; withUrls lists carry presigned URLs that expire. */
function listQuery<T>(key: readonly string[], fetchList: () => Promise<T[]>, withUrls = false) {
	return createQuery(() => ({
		queryKey: key,
		queryFn: fetchList,
		...profileRetry,
		...(withUrls ? { refetchInterval: URL_REFRESH_MS, refetchOnWindowFocus: true } : {})
	}));
}

/** Invalidates a list and the profile (its completeness changes with the lists). */
function useInvalidate(key: readonly string[]) {
	const client = useQueryClient();
	return () =>
		Promise.all([
			client.invalidateQueries({ queryKey: key }),
			client.invalidateQueries({ queryKey: profileKeys.me })
		]);
}

export function createEducationsQuery() {
	return listQuery(profileKeys.educations, async (): Promise<Education[]> => {
		const { data } = await api.GET('/users/profile/educations');
		return data?.data ?? [];
	});
}

export function createSaveEducation() {
	const invalidate = useInvalidate(profileKeys.educations);
	return createMutation(() => ({
		mutationFn: async (v: { id?: string; body: EducationBody }) => {
			if (v.id) {
				await api.PATCH('/users/profile/educations/{id}', {
					params: { path: { id: v.id } },
					body: v.body
				});
			} else {
				await api.POST('/users/profile/educations', { body: v.body });
			}
		},
		onSuccess: invalidate
	}));
}

export function createDeleteEducation() {
	const invalidate = useInvalidate(profileKeys.educations);
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/users/profile/educations/{id}', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

export function createExperiencesQuery() {
	return listQuery(profileKeys.experiences, async (): Promise<Experience[]> => {
		const { data } = await api.GET('/users/profile/experiences');
		return data?.data ?? [];
	});
}

export function createSaveExperience() {
	const invalidate = useInvalidate(profileKeys.experiences);
	return createMutation(() => ({
		mutationFn: async (v: { id?: string; body: ExperienceBody }) => {
			if (v.id) {
				await api.PATCH('/users/profile/experiences/{id}', {
					params: { path: { id: v.id } },
					body: v.body
				});
			} else {
				await api.POST('/users/profile/experiences', { body: v.body });
			}
		},
		onSuccess: invalidate
	}));
}

export function createDeleteExperience() {
	const invalidate = useInvalidate(profileKeys.experiences);
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/users/profile/experiences/{id}', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

export function createPortfoliosQuery() {
	return listQuery(profileKeys.portfolios, async (): Promise<Portfolio[]> => {
		const { data } = await api.GET('/users/profile/portfolios');
		return data?.data ?? [];
	});
}

export function createSavePortfolio() {
	const invalidate = useInvalidate(profileKeys.portfolios);
	return createMutation(() => ({
		mutationFn: async (v: { id?: string; body: PortfolioBody }) => {
			if (v.id) {
				await api.PATCH('/users/profile/portfolios/{id}', {
					params: { path: { id: v.id } },
					body: v.body
				});
			} else {
				await api.POST('/users/profile/portfolios', { body: v.body });
			}
		},
		onSuccess: invalidate
	}));
}

export function createDeletePortfolio() {
	const invalidate = useInvalidate(profileKeys.portfolios);
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/users/profile/portfolios/{id}', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

/** `GET /users/skills?q=` (FR-206); disabled until something is typed. */
export function createSkillSearch(q: () => string) {
	return createQuery(() => ({
		queryKey: profileKeys.master(q()),
		enabled: q().trim().length > 0,
		staleTime: 60_000,
		queryFn: async (): Promise<Skill[]> => {
			const { data } = await api.GET('/users/skills', {
				params: { query: { q: q().trim(), per_page: 10 } }
			});
			return data?.data ?? [];
		}
	}));
}

export function createUserSkillsQuery() {
	return listQuery(profileKeys.skills, async (): Promise<UserSkill[]> => {
		const { data } = await api.GET('/users/profile/skills');
		return data?.data ?? [];
	});
}

export function createAddSkill() {
	const invalidate = useInvalidate(profileKeys.skills);
	return createMutation(() => ({
		mutationFn: async (v: { skillId: string; level: SkillLevel }) => {
			await api.POST('/users/profile/skills', { body: { skill_id: v.skillId, level: v.level } });
		},
		onSuccess: invalidate
	}));
}

export function createUpdateSkill() {
	const invalidate = useInvalidate(profileKeys.skills);
	return createMutation(() => ({
		mutationFn: async (v: { id: string; level: SkillLevel }) => {
			await api.PATCH('/users/profile/skills/{id}', {
				params: { path: { id: v.id } },
				body: { level: v.level }
			});
		},
		onSettled: invalidate
	}));
}

export function createDeleteSkill() {
	const invalidate = useInvalidate(profileKeys.skills);
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/users/profile/skills/{id}', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

/**
 * True when a resume that was pending before has finished parsing, or when a resume the cached
 * list did not have yet arrives already parsed (a fast parse can finish before any poll saw it
 * pending). Without a cached list (first load) nothing has changed under the other lists.
 */
export function parseFinished(before: Resume[] | undefined, after: Resume[]): boolean {
	if (!before) return false;
	const known = new Map(before.map((r) => [r.id, r.parse_status]));
	return after.some((r) => {
		if (r.parse_status === 'pending') return false;
		const was = known.get(r.id);
		return was === undefined || was === 'pending';
	});
}

/**
 * Resumes; polled while a parse is pending, since parsing runs in the background. When a parse
 * finishes it may have added skills, experiences and educations, so those are refreshed too.
 */
export function createResumesQuery() {
	const client = useQueryClient();
	return createQuery(() => ({
		queryKey: profileKeys.resumes,
		queryFn: async (): Promise<Resume[]> => {
			const before = client.getQueryData<Resume[]>(profileKeys.resumes);
			const { data } = await api.GET('/users/profile/resumes');
			const after = data?.data ?? [];
			if (parseFinished(before, after)) {
				void client.invalidateQueries({
					predicate: (q) => q.queryKey[0] === 'profile' && q.queryKey[1] !== 'resumes'
				});
			}
			return after;
		},
		...profileRetry,
		refetchOnWindowFocus: true,
		refetchInterval: (query: { state: { data?: Resume[] } }) =>
			query.state.data?.some((r) => r.parse_status === 'pending') ? PARSE_POLL_MS : URL_REFRESH_MS
	}));
}

/** A parse can add skills, experiences and educations: refresh those too. */
function useInvalidateResumes() {
	const client = useQueryClient();
	return () => client.invalidateQueries({ queryKey: profileKeys.all });
}

export function createResumeUpload() {
	const invalidate = useInvalidateResumes();
	return createMutation(() => ({
		mutationFn: async (v: { file: File; primary: boolean; onProgress?: (f: number) => void }) => {
			const key = await uploadToStorage('resume', v.file, v.onProgress);
			await api.POST('/users/profile/resumes', {
				body: { object_key: key, is_primary: v.primary }
			});
		},
		onSettled: invalidate
	}));
}

export function createSetPrimaryResume() {
	const invalidate = useInvalidateResumes();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.PATCH('/users/profile/resumes/{id}/primary', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

export function createRetryParse() {
	const invalidate = useInvalidateResumes();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.POST('/users/profile/resumes/{id}/parse', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

export function createDeleteResume() {
	const invalidate = useInvalidateResumes();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/users/profile/resumes/{id}', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

export function createVideosQuery() {
	return listQuery(
		profileKeys.videos,
		async (): Promise<VideoCv[]> => {
			const { data } = await api.GET('/users/profile/video-cvs');
			return data?.data ?? [];
		},
		true
	);
}

export function createVideoUpload() {
	const invalidate = useInvalidate(profileKeys.videos);
	return createMutation(() => ({
		mutationFn: async (v: {
			file: File;
			durationSeconds: number;
			onProgress?: (f: number) => void;
		}) => {
			const key = await uploadToStorage('video', v.file, v.onProgress);
			await api.POST('/users/profile/video-cvs', {
				body: { object_key: key, duration_seconds: v.durationSeconds }
			});
		},
		onSettled: invalidate
	}));
}

export function createDeleteVideo() {
	const invalidate = useInvalidate(profileKeys.videos);
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/users/profile/video-cvs/{id}', { params: { path: { id } } });
		},
		onSettled: invalidate
	}));
}

/** `GET /users/{user_id}` for employer, campus and admin readers (FR-212). */
export function createSeekerProfileQuery(userId: () => string) {
	return createQuery(() => ({
		queryKey: profileKeys.seeker(userId()),
		queryFn: async (): Promise<PublicProfile> => {
			const { data } = await api.GET('/users/{user_id}', {
				params: { path: { user_id: userId() } }
			});
			if (!data) throw new Error('empty profile response');
			return data.data;
		}
	}));
}
