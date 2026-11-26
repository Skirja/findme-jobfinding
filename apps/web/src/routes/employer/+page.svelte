<script lang="ts">
	import EmployerDashboard from '#lib/features/jobs-manage/dashboard/EmployerDashboard.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.area_employer_title()} | FINDME</title>
</svelte:head>

<EmployerDashboard />
