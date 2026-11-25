<script lang="ts">
	import CompassIcon from '@lucide/svelte/icons/compass';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Gem', x: 36, y: 12, size: 94, tone: 'tertiary' },
		{ shape: 'Cookie4Sided', x: 114, y: 10, size: 34, tone: 'primary', idle: true },
		{ shape: 'Oval', x: 12, y: 78, size: 32, tone: 'secondary' }
	];
	const glyph: Glyph = { icon: CompassIcon, x: 63, y: 39, size: 40, tone: 'tertiary' };
</script>

<Illustration {pieces} {glyph} {...props} />
