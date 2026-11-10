<script lang="ts">
	import DownloadIcon from '@lucide/svelte/icons/download';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { openResume } from './download';
	import { appsErrorMessage } from './errors';

	/** Opens the resume copy of an application in a new tab (FR-341). */
	let {
		applicationId,
		fileName,
		size = 'sm'
	}: { applicationId: string; fileName: string; size?: 'sm' | 'default' } = $props();

	let busy = $state(false);

	async function open() {
		busy = true;
		try {
			await openResume(applicationId);
		} catch (err) {
			toast.error(appsErrorMessage(err));
		} finally {
			busy = false;
		}
	}
</script>

<Button
	variant="outline"
	{size}
	disabled={busy}
	onclick={open}
	title={fileName}
	aria-label={m.apps_resume_open({ name: fileName })}
	data-testid="resume-download"
>
	<DownloadIcon aria-hidden="true" />
	{m.apps_resume()}
</Button>
