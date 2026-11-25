<script lang="ts">
	import BellOffIcon from '@lucide/svelte/icons/bell-off';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Cookie7Sided', x: 36, y: 14, size: 92, tone: 'secondary' },
		{ shape: 'Circle', x: 14, y: 20, size: 26, tone: 'tertiary', idle: true },
		{ shape: 'Pill', x: 118, y: 78, size: 28, rotate: 30, tone: 'primary' }
	];
	const glyph: Glyph = { icon: BellOffIcon, x: 62, y: 40, size: 40, tone: 'secondary' };
</script>

<Illustration {pieces} {glyph} {...props} />
