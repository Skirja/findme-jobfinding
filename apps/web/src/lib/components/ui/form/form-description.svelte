<script lang="ts">
	import * as FormPrimitive from 'formsnap';
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithoutChild } from '#lib/utils.js';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: WithoutChild<FormPrimitive.DescriptionProps> = $props();
</script>

<FormPrimitive.Description
	bind:ref
	data-slot="form-description"
	class={cn('text-body-sm text-on-surface-variant', className)}
	{...restProps}
/>
