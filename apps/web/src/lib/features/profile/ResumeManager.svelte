<script lang="ts">
	import FileTextIcon from '@lucide/svelte/icons/file-text';
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { parseErrorMessage, profileErrorMessage } from './errors';
	import { fileProblemMessage } from './files';
	import {
		createDeleteResume,
		createResumeUpload,
		createResumesQuery,
		createRetryParse,
		createSetPrimaryResume
	} from './queries';
	import SectionCard from './SectionCard.svelte';
	import { acceptOf, checkFile } from './upload';

	const resumes = createResumesQuery();
	const upload = createResumeUpload();
	const primary = createSetPrimaryResume();
	const retry = createRetryParse();
	const remove = createDeleteResume();

	let progress = $state<number | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	const fmt = $derived(
		new Intl.DateTimeFormat(getLocale() === 'en' ? 'en-GB' : 'id-ID', { dateStyle: 'medium' })
	);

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
		try {
			await upload.mutateAsync({
				file,
				primary: false,
				onProgress: (f) => (progress = Math.round(f * 100))
			});
			toast.success(m.profile_resume_done());
		} catch (err) {
			toast.error(profileErrorMessage(err));
		} finally {
			progress = null;
		}
	}

	async function run(action: () => Promise<unknown>, done: string) {
		try {
			await action();
			toast.success(done);
		} catch (err) {
			toast.error(profileErrorMessage(err));
		}
	}
</script>

<SectionCard id="resumes" title={m.profile_resume_title()} description={m.profile_resume_hint()}>
	{#snippet action()}
		<input
			bind:this={input}
			type="file"
			accept={acceptOf('resume')}
			class="sr-only"
			aria-label={m.profile_resume_upload()}
			onchange={picked}
		/>
		<Button size="sm" disabled={progress !== null} onclick={() => input?.click()}>
			{m.profile_resume_upload()}
		</Button>
	{/snippet}
	<div class="flex flex-col gap-3">
		{#if progress !== null}
			<Progress value={progress} max={100} aria-label={m.profile_uploading()} />
		{/if}
		{#if resumes.isPending}
			<Loading rows={2} />
		{:else if resumes.isError}
			<ErrorState error={resumes.error} retry={() => resumes.refetch()} />
		{:else if (resumes.data ?? []).length === 0}
			<Empty title={m.profile_resume_empty()} />
		{:else}
			<ul class="flex flex-col divide-y" data-testid="resume-list">
				{#each resumes.data ?? [] as r (r.id)}
					<li class="flex flex-col gap-2 py-3 sm:flex-row sm:items-center">
						<div class="flex min-w-0 flex-1 items-start gap-3">
							<FileTextIcon
								class="mt-0.5 size-5 shrink-0 text-muted-foreground"
								aria-hidden="true"
							/>
							<div class="min-w-0">
								<a
									href={r.file_url}
									target="_blank"
									rel="external noopener noreferrer"
									class="block truncate font-medium hover:underline">{r.file_name}</a
								>
								<p class="text-xs text-muted-foreground">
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
									<p class="mt-1 text-xs text-destructive">{parseErrorMessage(r.parse_error)}</p>
								{/if}
							</div>
						</div>
						<div class="flex flex-wrap gap-1">
							{#if !r.is_primary}
								<Button
									variant="outline"
									size="sm"
									onclick={() => run(() => primary.mutateAsync(r.id), m.profile_saved())}
								>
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
								onclick={() => run(() => remove.mutateAsync(r.id), m.profile_deleted())}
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
