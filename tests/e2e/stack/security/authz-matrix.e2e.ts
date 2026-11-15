import { expect } from '@playwright/test';
import {
	ACCOUNTS,
	ROLES,
	call,
	errorCode,
	login,
	operations,
	type Operation,
	type Role,
	test
} from './api';

// Q2 security gate (ADR-0034): the authorization matrix. Every operation of the bundled
// contract × every role:
// - anonymous: every operation that needs a credential answers 401 (NFR-204);
// - a role the operation does not allow answers 403 ROLE_NOT_ALLOWED (NFR-205), before any
//   resource lookup or plan/membership rule (those answer other codes, so a missing role
//   check cannot hide behind them);
// - a role it allows is never refused for its role (no 401, no 403 ROLE_NOT_ALLOWED), checked
//   with reads only so the shared stack keeps its data.
// Own/other resource checks (IDOR) live in idor.e2e.ts. The table is the API.md §3 index; a
// contract operation missing from it fails the test, so a new endpoint must be classified.

type Access = 'public' | 'optional' | 'any' | Role[];

const S: Role[] = ['seeker'];
const E: Role[] = ['employer'];
const C: Role[] = ['campus'];
const A: Role[] = ['admin'];
const EC: Role[] = ['employer', 'campus'];
const SE: Role[] = ['seeker', 'employer'];
const SEC: Role[] = ['seeker', 'employer', 'campus'];

const MATRIX: Record<string, Access> = {
	// Auth
	register: 'public',
	login: 'public',
	refresh: 'public',
	logout: 'any',
	getMe: 'any',
	verifyEmail: 'public',
	resendVerification: 'any',
	forgotPassword: 'public',
	resetPassword: 'public',
	changePassword: 'any',
	oauthStart: 'public',
	oauthCallback: 'public',
	listSessions: 'any',
	revokeAllSessions: 'any',
	revokeSession: 'any',
	getJwks: 'public',
	// User: profile
	getMyProfile: SEC,
	updateMyProfile: SEC,
	createAvatarUpload: SEC,
	confirmAvatar: SEC,
	getSeekerProfile: ['employer', 'campus', 'admin'],
	listEducations: S,
	createEducation: S,
	updateEducation: S,
	deleteEducation: S,
	listExperiences: S,
	createExperience: S,
	updateExperience: S,
	deleteExperience: S,
	searchSkills: 'any',
	listUserSkills: S,
	addUserSkill: S,
	updateUserSkill: S,
	deleteUserSkill: S,
	createResumeUpload: S,
	listResumes: S,
	confirmResume: S,
	deleteResume: S,
	setPrimaryResume: S,
	retryResumeParse: S,
	listPortfolios: S,
	createPortfolio: S,
	updatePortfolio: S,
	deletePortfolio: S,
	createVideoCvUpload: S,
	listVideoCvs: S,
	confirmVideoCv: S,
	deleteVideoCv: S,
	// User: campus affiliations
	createAffiliationEvidenceUpload: S,
	listMyAffiliations: S,
	createAffiliation: S,
	getCampusDashboard: C,
	listCampusStudents: C,
	getAffiliationEvidence: C,
	verifyAffiliation: C,
	rejectAffiliation: C,
	// Job: organizations
	getMyOrganization: EC,
	createOrganization: EC,
	updateMyOrganization: EC,
	createOrganizationLogoUpload: EC,
	confirmOrganizationLogo: EC,
	createOrganizationPhotoUpload: EC,
	confirmOrganizationPhoto: EC,
	deleteOrganizationPhoto: EC,
	updateOrganizationCulture: E,
	updateOrganizationAcademic: C,
	requestOrganizationVerification: EC,
	listOrganizationMembers: EC,
	inviteOrganizationMember: EC,
	removeOrganizationMember: EC,
	listOrganizationInvitations: EC,
	revokeOrganizationInvitation: EC,
	acceptOrganizationInvitation: EC,
	listCampuses: 'public',
	getCampusStats: C,
	getPublicOrganization: 'public',
	listOrganizationReviews: 'public',
	createOrganizationReview: S,
	// Job: postings, applications, saved, talent pool, analytics, SEO
	searchJobs: 'optional',
	createJob: EC,
	listMyJobs: EC,
	getPublishEntitlements: EC,
	getJob: ['employer', 'campus', 'admin'],
	updateJob: EC,
	deleteJob: EC,
	publishJob: EC,
	closeJob: EC,
	duplicateJob: EC,
	applyToJob: S,
	quickApplyToJob: S,
	saveJob: S,
	unsaveJob: S,
	listSavedJobs: S,
	listSavedSearches: S,
	createSavedSearch: S,
	updateSavedSearch: S,
	deleteSavedSearch: S,
	listApplicants: EC,
	listMyApplications: S,
	bulkUpdateApplicationStatus: EC,
	getMyApplication: S,
	getApplicationResume: SEC,
	updateApplicationStatus: EC,
	getListingAnalytics: E,
	getFunnelAnalytics: E,
	getOrganizationAnalytics: E,
	searchTalentPool: E,
	listMyCandidateInvitations: S,
	respondToCandidateInvitation: S,
	inviteCandidate: E,
	listCategories: 'public',
	getPublicJob: 'optional',
	getSitemapIndex: 'public',
	getJobsSitemap: 'public',
	getOrganizationsSitemap: 'public',
	getRobots: 'public',
	// Chat
	createWsTicket: SE,
	connectChatWebSocket: 'public',
	listConversations: SE,
	createConversation: SE,
	getConversation: SE,
	listMessages: SE,
	sendMessage: SE,
	createAttachmentUpload: SE,
	markConversationRead: SE,
	archiveConversation: SE,
	blockConversation: SE,
	getPresence: SE,
	// Payment
	listPlans: 'public',
	getSubscription: E,
	subscribe: E,
	startTrial: E,
	cancelSubscription: E,
	listInvoices: E,
	getInvoice: E,
	getPostCreditPricing: 'public',
	listPostPurchases: E,
	purchasePostCredits: E,
	receiveXenditWebhook: 'public',
	// AI
	analyzeResume: S,
	listResumeAnalyses: S,
	getResumeAnalysis: S,
	createCareerGuide: S,
	listCareerPaths: S,
	getCareerPath: S,
	analyzeSkillGap: S,
	listRecommendations: S,
	dismissRecommendation: S,
	listAssessments: S,
	startAssessment: S,
	submitAssessment: S,
	listBadges: S,
	generateJobDescription: E,
	// Admin
	adminGetDashboard: A,
	adminListUsers: A,
	adminGetUser: A,
	adminDeleteUser: A,
	adminSuspendUser: A,
	adminBanUser: A,
	adminRestoreUser: A,
	adminListPendingOrganizations: A,
	adminVerifyOrganization: A,
	adminRejectOrganization: A,
	adminListJobs: A,
	adminApproveJob: A,
	adminRemoveJob: A,
	adminListCompanyReviews: A,
	adminApproveCompanyReview: A,
	adminRejectCompanyReview: A,
	adminListModerationLogs: A,
	createReport: 'any',
	adminListReports: A,
	adminResolveReport: A,
	adminGetAnalytics: A,
	adminListSubscriptions: A,
	adminListTransactions: A,
	adminListPlans: A,
	adminCreatePlan: A,
	adminUpdatePlan: A,
	adminDeletePlan: A,
	adminListContent: A,
	adminCreateContent: A,
	adminGetContent: A,
	adminUpdateContent: A,
	adminDeleteContent: A,
	adminPublishContent: A,
	listBlogPosts: 'public',
	getBlogPost: 'public',
	getBlogSitemap: 'public',
	// Notification
	listNotifications: 'any',
	markAllNotificationsRead: 'any',
	getNotificationPreferences: 'any',
	updateNotificationPreferences: 'any',
	deleteNotification: 'any',
	markNotificationRead: 'any'
};

/** The refusal of a role the operation does not allow, unless DENIED_STATUS documents another. */
const ROLE_REFUSAL = { status: 403, code: 'ROLE_NOT_ALLOWED' };

/**
 * Documented refusals that are not 403 ROLE_NOT_ALLOWED. The organization type is a property
 * of the caller's organization, not of the role: API.md §6.1 answers `422 invalid_value` when
 * a campus edits company culture or a company edits campus academic metadata. Nothing is
 * written either way.
 */
const DENIED_STATUS: Record<string, { role: Role; status: number; code: string; why: string }[]> = {
	updateOrganizationAcademic: [
		{ role: 'employer', status: 422, code: 'VALIDATION_FAILED', why: 'API.md §6.1 campus only' }
	],
	updateOrganizationCulture: [
		{ role: 'campus', status: 422, code: 'VALIDATION_FAILED', why: 'API.md §6.1 company only' }
	],
	// "Anyone else gets 404 NOT_FOUND" (API.md §6.10): existence of an application is not leaked.
	getApplicationResume: [
		{ role: 'admin', status: 404, code: 'NOT_FOUND', why: 'API.md §6.10 anyone else 404' }
	]
};

/** Bodies the schema alone cannot make semantically valid (domain rules in the service). */
export const BODIES: Record<string, unknown> = {
	analyzeSkillGap: { target_role: 'Backend Developer' }
};

const OPS = operations();
const ALL_IDS = OPS.map((o) => o.id);

test('TC-SEC-205 the matrix classifies every contract operation', () => {
	expect(
		ALL_IDS.filter((id) => !(id in MATRIX)),
		'operations missing from the matrix'
	).toEqual([]);
	expect(
		Object.keys(MATRIX).filter((id) => !ALL_IDS.includes(id)),
		'matrix rows without an operation'
	).toEqual([]);
	for (const op of OPS) {
		const access = MATRIX[op.id];
		const declared = op.security;
		const expected = access === 'public' ? 'public' : access === 'optional' ? 'optional' : 'bearer';
		expect(`${op.id}: ${declared}`).toBe(`${op.id}: ${expected}`);
	}
});

test('TC-SEC-204 every protected operation refuses an anonymous caller with 401', async ({
	request
}) => {
	test.setTimeout(600_000);
	const wrong: string[] = [];
	for (const op of OPS.filter((o) => o.security === 'bearer')) {
		const res = await call(request, op, null);
		const code = await errorCode(res);
		if (res.status() !== 401)
			wrong.push(`${op.id} ${op.method} ${op.path} → ${res.status()} ${code}`);
	}
	expect(wrong).toEqual([]);
});

const roleAccounts: Record<Role, string> = {
	seeker: ACCOUNTS.seeker,
	employer: ACCOUNTS.employerB,
	campus: ACCOUNTS.campus,
	admin: ACCOUNTS.admin
};

function allowed(op: Operation, role: Role): boolean {
	const access = MATRIX[op.id];
	if (access === 'public' || access === 'optional' || access === 'any') return true;
	return access.includes(role);
}

for (const role of ROLES) {
	test(`TC-SEC-205 ${role}: refused by role everywhere it is not allowed, never refused where it is`, async ({
		request
	}) => {
		test.setTimeout(600_000);
		const session = await login(request, roleAccounts[role]);
		const wrong: string[] = [];
		for (const op of OPS.filter((o) => o.security !== 'public')) {
			if (!allowed(op, role)) {
				const res = await call(request, op, session.token, {}, BODIES[op.id]);
				const want = DENIED_STATUS[op.id]?.find((d) => d.role === role) ?? ROLE_REFUSAL;
				const code = await errorCode(res);
				if (res.status() !== want.status || code !== want.code) {
					wrong.push(
						`${op.id} denied → ${res.status()} ${code} (want ${want.status} ${want.code})`
					);
				}
				continue;
			}
			// Allowed: reads only, so the shared data stays as it is.
			if (op.method !== 'get' || op.id === 'connectChatWebSocket') continue;
			const res = await call(request, op, session.token, {}, BODIES[op.id]);
			const code = await errorCode(res);
			if (res.status() === 401 || (res.status() === 403 && code === 'ROLE_NOT_ALLOWED')) {
				wrong.push(`${op.id} allowed → ${res.status()} ${code}`);
			}
		}
		expect(wrong).toEqual([]);
	});
}
