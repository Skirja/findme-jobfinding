<script lang="ts">
	import ServerCrashIcon from '@lucide/svelte/icons/server-crash';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Cookie4Sided', x: 36, y: 14, size: 92, tone: 'error' },
		{ shape: 'Pill', x: 114, y: 74, size: 36, tone: 'neutral', idle: true }
	];
	const glyph: Glyph = { icon: ServerCrashIcon, x: 62, y: 40, size: 40, tone: 'error' };
</script>

<Illustration {pieces} {glyph} {...props} />
