<script lang="ts">
	import { page } from '$app/state';
	import AssessmentRunner from '#lib/features/assessments/AssessmentRunner.svelte';
</script>

{#key page.params.id}
	<AssessmentRunner assessmentId={page.params.id ?? ''} />
{/key}
