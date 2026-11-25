<script lang="ts">
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import { cn } from '#lib/components/ui/merge.js';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: DialogPrimitive.DescriptionProps = $props();
</script>

<DialogPrimitive.Description
	bind:ref
	data-slot="dialog-description"
	class={cn(
		'text-body-md text-on-surface-variant *:[a]:text-primary *:[a]:underline *:[a]:underline-offset-3',
		className
	)}
	{...restProps}
/>
