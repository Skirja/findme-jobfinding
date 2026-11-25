<script lang="ts">
	import { Tooltip as TooltipPrimitive } from 'bits-ui';

	// Hover opens a tooltip after 500 ms (keyboard focus opens it at once), so a pointer that
	// lands on an icon button and clicks does not mount the tooltip inside the interaction
	// (INP, TC-NFR-807); moving between triggers within skipDelayDuration stays instant.
	let { delayDuration = 500, ...restProps }: TooltipPrimitive.ProviderProps = $props();
</script>

<TooltipPrimitive.Provider {delayDuration} {...restProps} />
