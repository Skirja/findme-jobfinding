<script lang="ts">
	import FileTextIcon from '@lucide/svelte/icons/file-text';
	import UploadIcon from '@lucide/svelte/icons/upload';
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import type { ResolvedPathname } from '$app/types';
	import { ConfirmAction, focusAndReveal } from '#lib/components/patterns/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { parseErrorMessage, profileErrorMessage } from './errors';
	import { toastAction } from './actions';
	import { fileProblemMessage } from './files';
	import {
		createDeleteResume,
		createResumeUpload,
		createResumesQuery,
		createRetryParse,
		createSetPrimaryResume
	} from './queries';
	import SectionCard from './SectionCard.svelte';
	import SectionEmpty from './SectionEmpty.svelte';
	import UploadProgress from './UploadProgress.svelte';
	import { acceptOf, checkFile } from './upload';
	import type { Resume } from './types';

	/**
	 * The seeker's CVs (FR-208, FR-209). `next` is the page to return to after an upload (from
	 * `?next`, already checked by `safeNext`): an "Unggah CV" link elsewhere brings the seeker
	 * here and back (seeker-13).
	 */
	let { next = null }: { next?: string | null } = $props();

	const resumes = createResumesQuery();
	const upload = createResumeUpload();
	const primary = createSetPrimaryResume();
	const retry = createRetryParse();
	const remove = createDeleteResume();

	let progress = $state<number | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	let deleting = $state<Resume | null>(null);
	let deleteOpen = $state(false);
	const list = $derived(resumes.data ?? []);
	const fmt = $derived(
		new Intl.DateTimeFormat(getLocale() === 'en' ? 'en-GB' : 'id-ID', { dateStyle: 'medium' })
	);
	const deleteWarning = $derived.by(() => {
		if (!deleting?.is_primary) return m.profile_resume_delete_body();
		return list.length > 1 ? m.profile_resume_delete_primary() : m.profile_resume_delete_only();
	});

	async function picked(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		event.currentTarget.value = '';
		if (!file) return;
		const problem = checkFile('resume', file);
		if (problem) {
			toast.error(fileProblemMessage('resume', problem));
			return;
		}
		progress = 0;
		let uploaded = false;
		try {
			await upload.mutateAsync({
				file,
				primary: false,
				onProgress: (f) => (progress = Math.round(f * 100))
			});
			toast.success(m.profile_resume_done());
			uploaded = true;
		} catch (err) {
			toast.error(profileErrorMessage(err));
		} finally {
			progress = null;
		}
		// Back to the page that asked for a CV, for example the job being applied to.
		if (uploaded && next) await goto(next as ResolvedPathname);
	}

	/** The CV whose name takes focus once the one being deleted is gone. */
	let neighbour: string | undefined;

	/** The file link of a CV in the list, or null when it is not shown. */
	function linkOf(id: string | undefined): HTMLElement | null {
		if (!id) return null;
		return document.querySelector<HTMLElement>(`[data-resume-id="${CSS.escape(id)}"] a`);
	}

	function askDelete(resume: Resume) {
		const at = list.findIndex((r) => r.id === resume.id);
		neighbour = list[at + 1]?.id ?? list[at - 1]?.id;
		deleting = resume;
		deleteOpen = true;
	}

	/** After a delete: the next CV (or the one before), or the section heading once none is left. */
	function afterDelete(): HTMLElement | null {
		return linkOf(neighbour) ?? document.querySelector<HTMLElement>('#resumes h2');
	}

	/** "Jadikan utama" goes away once the CV is primary: focus stays on that CV's name. */
	async function makePrimary(id: string) {
		await run(() => primary.mutateAsync(id), m.profile_saved());
		await tick();
		if (document.activeElement === document.body) focusAndReveal(linkOf(id));
	}

	async function confirmDelete() {
		if (!deleting) return;
		await remove.mutateAsync(deleting.id);
		toast.success(m.profile_deleted());
	}

	const run = toastAction;
</script>

{#snippet uploadButton(variant: 'default' | 'outline')}
	<Button {variant} disabled={progress !== null} onclick={() => input?.click()}>
		<UploadIcon aria-hidden="true" />
		{m.profile_resume_upload()}
	</Button>
{/snippet}

<SectionCard id="resumes" title={m.profile_resume_title()} description={m.profile_resume_hint()}>
	{#snippet action()}
		<!-- The visible button opens the picker; the input itself stays out of the tab order. -->
		<input
			bind:this={input}
			type="file"
			tabindex="-1"
			accept={acceptOf('resume')}
			class="sr-only"
			aria-label={m.profile_resume_upload()}
			onchange={picked}
		/>
		{#if list.length > 0}
			{@render uploadButton('outline')}
		{/if}
	{/snippet}
	<div class="flex flex-col gap-3">
		{#if next}
			<p
				class="rounded-shape-sm bg-secondary-container px-3 py-2 text-body-md text-on-secondary-container"
			>
				{m.profile_resume_next_hint()}
			</p>
		{/if}
		{#if progress !== null}
			<UploadProgress value={progress} />
		{/if}
		{#if resumes.isPending}
			<Loading rows={2} />
		{:else if resumes.isError}
			<ErrorState error={resumes.error} retry={() => resumes.refetch()} headingLevel={3} />
		{:else if list.length === 0}
			<SectionEmpty title={m.profile_resume_empty()} description={m.profile_resume_empty_body()}>
				{#snippet action()}
					{@render uploadButton('default')}
				{/snippet}
			</SectionEmpty>
		{:else}
			<ul class="flex flex-col divide-y divide-outline-variant" data-testid="resume-list">
				{#each list as r (r.id)}
					<li class="flex flex-col gap-2 py-3 sm:flex-row sm:items-center" data-resume-id={r.id}>
						<div class="flex min-w-0 flex-1 items-start gap-3">
							<FileTextIcon
								class="mt-0.5 size-5 shrink-0 text-on-surface-variant"
								aria-hidden="true"
							/>
							<div class="min-w-0">
								<a
									href={r.file_url}
									target="_blank"
									rel="external noopener noreferrer"
									class="block truncate font-medium hover:underline">{r.file_name}</a
								>
								<p class="text-body-sm text-on-surface-variant">
									{r.file_type.toUpperCase()} · {r.file_size_kb} KB · {fmt.format(
										new Date(r.uploaded_at)
									)}
								</p>
								<div class="mt-1 flex flex-wrap gap-1" aria-live="polite">
									{#if r.is_primary}
										<Badge>{m.profile_resume_primary()}</Badge>
									{/if}
									{#if r.parse_status === 'pending'}
										<Badge variant="outline">{m.profile_resume_status_pending()}</Badge>
									{:else if r.parse_status === 'parsed'}
										<Badge variant="secondary">{m.profile_resume_status_parsed()}</Badge>
									{:else}
										<Badge variant="destructive">{m.profile_resume_status_failed()}</Badge>
									{/if}
								</div>
								{#if r.parse_status === 'parse_failed'}
									<p class="mt-1 text-body-sm text-destructive">
										{parseErrorMessage(r.parse_error)}
									</p>
								{/if}
							</div>
						</div>
						<div class="flex flex-wrap gap-1">
							{#if !r.is_primary}
								<Button variant="outline" size="sm" onclick={() => makePrimary(r.id)}>
									{m.profile_resume_make_primary()}
								</Button>
							{/if}
							{#if r.parse_status === 'parse_failed'}
								<Button
									variant="outline"
									size="sm"
									onclick={() => run(() => retry.mutateAsync(r.id), m.profile_resume_retrying())}
								>
									{m.profile_resume_retry()}
								</Button>
							{/if}
							<Button
								variant="ghost"
								size="sm"
								aria-label={m.profile_delete_named({ name: r.file_name })}
								onclick={() => askDelete(r)}
							>
								{m.profile_delete()}
							</Button>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</SectionCard>

<ConfirmAction
	bind:open={deleteOpen}
	title={m.profile_resume_delete_title()}
	objectName={deleting?.file_name ?? ''}
	description={deleteWarning}
	confirmLabel={m.profile_resume_delete_confirm()}
	pendingLabel={m.common_deleting()}
	variant="destructive"
	onconfirm={confirmDelete}
	focusAfter={afterDelete}
/>
