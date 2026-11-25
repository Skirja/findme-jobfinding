import { m } from '#lib/paraglide/messages.js';
import type { TierId } from '../tiers';
import type { CompletenessKey } from './missions';

const TIER_LABELS: Record<TierId, () => string> = {
	mulai: m.seeker_dash_tier_mulai,
	berkembang: m.seeker_dash_tier_berkembang,
	siap_melamar: m.seeker_dash_tier_siap_melamar,
	bintang: m.seeker_dash_tier_bintang
};

const TIER_HINTS: Record<TierId, () => string> = {
	mulai: m.seeker_dash_tier_hint_mulai,
	berkembang: m.seeker_dash_tier_hint_berkembang,
	siap_melamar: m.seeker_dash_tier_hint_siap_melamar,
	bintang: m.seeker_dash_tier_hint_bintang
};

const MISSION_LABELS: Record<CompletenessKey, () => string> = {
	full_name: m.seeker_dash_mission_full_name,
	headline: m.seeker_dash_mission_headline,
	bio: m.seeker_dash_mission_bio,
	phone: m.seeker_dash_mission_phone,
	location: m.seeker_dash_mission_location,
	avatar: m.seeker_dash_mission_avatar,
	education: m.seeker_dash_mission_education,
	experience: m.seeker_dash_mission_experience,
	skills: m.seeker_dash_mission_skills,
	resume: m.seeker_dash_mission_resume
};

/** The tier's name in the UI language. */
export function tierLabel(id: TierId): string {
	return TIER_LABELS[id]();
}

/** One sentence on what the tier means; advice only, never a gate (UC-04). */
export function tierHint(id: TierId): string {
	return TIER_HINTS[id]();
}

/** The action that completes an FR-203 component. */
export function missionLabel(key: CompletenessKey): string {
	return MISSION_LABELS[key]();
}
