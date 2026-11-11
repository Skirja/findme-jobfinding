<script lang="ts">
	import FileTextIcon from '@lucide/svelte/icons/file-text';
	import { toast } from 'svelte-sonner';
	import { page as appPage } from '$app/state';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import Pager from '#lib/features/billing/Pager.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import OrganizationPrompt from '#lib/features/organization/OrganizationPrompt.svelte';
	import { isNoOrganization } from '#lib/features/organization/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { decisionErrorMessage } from './errors';
	import { STATUSES, statusLabel, statusVariant } from './labels';
	import { createCampusStudentsQuery, createDecideAffiliation, evidenceURL } from './queries';
	import RejectForm from './RejectForm.svelte';
	import type { AffiliationStatus, CampusStudent } from './types';

	/**
	 * The campus's student affiliations (FR-801, FR-803): the verification queue (pending, oldest
	 * first) and the verified and rejected students, searchable by name or student number. A
	 * pending request is verified or rejected with a reason; the evidence opens in a new tab.
	 */
	type Tab = AffiliationStatus | 'all';
	const TABS: Tab[] = [...STATUSES, 'all'];
	const initial = appPage.url.searchParams.get('status');
	let status = $state<Tab>(TABS.includes(initial as Tab) ? (initial as Tab) : 'pending');
	let typed = $state('');
	let q = $state('');
	let page = $state(1);
	let timer: ReturnType<typeof setTimeout> | undefined;
	const students = createCampusStudentsQuery(() => ({ status, q, page }));
	const decide = createDecideAffiliation();
	const locale = getLocale();

	let verifying = $state<CampusStudent | null>(null);
	let rejecting = $state<CampusStudent | null>(null);
	let dialogError = $state<string | null>(null);

	function onSearch() {
		clearTimeout(timer);
		timer = setTimeout(() => {
			q = typed;
			page = 1;
		}, 300);
	}

	function setTab(t: Tab) {
		status = t;
		page = 1;
	}

	function tabLabel(t: Tab): string {
		return t === 'all' ? m.campus_tab_all() : statusLabel(t);
	}

	async function openEvidence(s: CampusStudent) {
		// Open the tab within the click, so the browser does not block it as a pop-up; the
		// signed URL arrives afterwards. Without a tab the app stays where it is.
		const tab = window.open('', '_blank');
		if (!tab) {
			toast.error(m.campus_err_popup());
			return;
		}
		tab.opener = null;
		try {
			tab.location.href = await evidenceURL(s.id);
		} catch (err) {
			tab.close();
			toast.error(decisionErrorMessage(err));
		}
	}

	async function confirmVerify() {
		if (!verifying) return;
		dialogError = null;
		try {
			await decide.mutateAsync({ id: verifying.id, decision: 'verify' });
			toast.success(m.campus_verified_toast({ name: verifying.full_name }));
			verifying = null;
		} catch (err) {
			dialogError = decisionErrorMessage(err);
		}
	}

	async function reject(reason: string) {
		if (!rejecting) return;
		await decide.mutateAsync({ id: rejecting.id, decision: 'reject', reason });
		toast.success(m.campus_rejected_toast({ name: rejecting.full_name }));
		rejecting = null;
	}

	const totalPages = $derived(students.data?.meta.total_pages ?? 0);
	const noOrganization = $derived(students.isError && isNoOrganization(students.error));
</script>

<svelte:head>
	<title>{m.campus_students_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.campus_students_title()}</h1>
		<p class="text-muted-foreground">{m.campus_students_subtitle()}</p>
	</div>

	{#if noOrganization}
		<OrganizationPrompt area="campus" />
	{:else}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="flex flex-wrap gap-2" role="tablist" aria-label={m.campus_students_title()}>
				{#each TABS as t (t)}
					<Button
						role="tab"
						aria-selected={status === t}
						variant={status === t ? 'default' : 'outline'}
						size="sm"
						class="max-sm:min-h-11"
						onclick={() => setTab(t)}
					>
						{tabLabel(t)}
					</Button>
				{/each}
			</div>
			<Input
				type="search"
				class="max-sm:min-h-11 sm:max-w-xs"
				placeholder={m.campus_students_search()}
				aria-label={m.campus_students_search()}
				maxlength={100}
				bind:value={typed}
				oninput={onSearch}
			/>
		</div>

		{#if students.isPending}
			<Loading rows={4} />
		{:else if students.isError}
			<ErrorState error={students.error} retry={() => students.refetch()} />
		{:else if students.data.items.length === 0}
			<Empty
				title={status === 'pending' && q === ''
					? m.campus_queue_empty_title()
					: m.campus_students_empty_title()}
				description={status === 'pending' && q === ''
					? m.campus_queue_empty_body()
					: m.campus_students_empty_body()}
			/>
		{:else}
			<ul class="flex flex-col divide-y rounded-xl border" data-testid="campus-students">
				{#each students.data.items as s (s.id)}
					<li
						class="flex flex-col gap-3 p-4 md:flex-row md:items-center md:gap-4"
						data-testid="campus-student"
					>
						<div class="flex min-w-0 flex-1 flex-col gap-1">
							<div class="flex flex-wrap items-center gap-2">
								<span class="font-semibold break-words">{s.full_name}</span>
								<Badge variant={statusVariant(s.status)}>{statusLabel(s.status)}</Badge>
							</div>
							<p class="text-sm break-words text-muted-foreground">
								{m.campus_student_number()}: {s.student_number}
								{#if s.academic_email}
									· {s.academic_email}
								{/if}
							</p>
							<p class="text-xs text-muted-foreground">
								{m.campus_requested_at({ date: formatLocalDate(s.created_at, locale) })}
								{#if s.verified_at}
									· {m.campus_decided_at({ date: formatLocalDate(s.verified_at, locale) })}
								{/if}
							</p>
							{#if s.rejection_reason}
								<p class="text-sm break-words">{m.campus_reason()}: {s.rejection_reason}</p>
							{/if}
						</div>
						<div class="flex flex-wrap gap-2">
							{#if s.has_evidence}
								<Button
									variant="outline"
									size="sm"
									class="max-sm:min-h-11"
									onclick={() => openEvidence(s)}
								>
									<FileTextIcon aria-hidden="true" />
									{m.campus_view_evidence()}
								</Button>
							{/if}
							{#if s.status === 'pending'}
								<Button
									size="sm"
									class="max-sm:min-h-11"
									onclick={() => {
										dialogError = null;
										verifying = s;
									}}
								>
									{m.campus_verify()}
								</Button>
								<Button
									variant="destructive"
									size="sm"
									class="max-sm:min-h-11"
									onclick={() => (rejecting = s)}
								>
									{m.campus_reject()}
								</Button>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
			<Pager bind:page total={totalPages} />
		{/if}
	{/if}
</div>

<Dialog.Root
	open={verifying !== null}
	onOpenChange={(open) => {
		if (!open) verifying = null;
	}}
>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{m.campus_verify_title()}</Dialog.Title>
			<Dialog.Description>
				{m.campus_verify_body({
					name: verifying?.full_name ?? '',
					number: verifying?.student_number ?? ''
				})}
			</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={dialogError} />
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (verifying = null)}>{m.campus_cancel()}</Button>
			<Button disabled={decide.isPending} onclick={confirmVerify}>{m.campus_verify()}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root
	open={rejecting !== null}
	onOpenChange={(open) => {
		if (!open) rejecting = null;
	}}
>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{m.campus_reject_title()}</Dialog.Title>
			<Dialog.Description>
				{m.campus_reject_body({ name: rejecting?.full_name ?? '' })}
			</Dialog.Description>
		</Dialog.Header>
		{#if rejecting}
			{#key rejecting.id}
				<RejectForm onCancel={() => (rejecting = null)} onReject={reject} />
			{/key}
		{/if}
	</Dialog.Content>
</Dialog.Root>
