import { m } from '#lib/paraglide/messages.js';
import type { InviteRole, MemberRole, OrganizationType, VerificationStatus } from './types';

export function memberRoleLabel(role: MemberRole): string {
	switch (role) {
		case 'owner':
			return m.org_role_owner();
		case 'hr':
			return m.org_role_hr();
		case 'recruiter':
			return m.org_role_recruiter();
		case 'campus_admin':
			return m.org_role_campus_admin();
		default:
			return m.org_role_staff();
	}
}

export function typeLabel(type: OrganizationType): string {
	return type === 'company' ? m.org_type_company() : m.org_type_campus();
}

export function statusLabel(status: VerificationStatus): string {
	switch (status) {
		case 'pending':
			return m.org_status_pending();
		case 'verified':
			return m.org_status_verified();
		case 'rejected':
			return m.org_status_rejected();
		default:
			return m.org_status_unverified();
	}
}

/** Roles a manager can invite for an organization type (FR-226). */
export function inviteRolesFor(type: OrganizationType): InviteRole[] {
	return type === 'company' ? ['hr', 'recruiter'] : ['campus_admin', 'staff'];
}

/** What an invited role may do, shown next to the role choice (employer-16). */
export function roleDescription(role: InviteRole): string {
	switch (role) {
		case 'hr':
			return m.org_role_desc_hr();
		case 'recruiter':
			return m.org_role_desc_recruiter();
		case 'campus_admin':
			return m.org_role_desc_campus_admin();
		default:
			return m.org_role_desc_staff();
	}
}

/** Whether a member role edits the profile and manages members and invitations. */
export function canManage(type: OrganizationType, role: MemberRole): boolean {
	return role === 'owner' || role === (type === 'company' ? 'hr' : 'campus_admin');
}
