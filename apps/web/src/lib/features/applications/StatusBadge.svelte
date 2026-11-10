<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { statusLabel, statusVariant } from './status';
	import type { ApplicationStatus } from './types';

	let { status }: { status: ApplicationStatus } = $props();
</script>

<Badge variant={statusVariant(status)} data-testid="application-status" data-status={status}>
	{statusLabel(status)}
</Badge>
