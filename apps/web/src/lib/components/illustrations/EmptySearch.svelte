<script lang="ts">
	import SearchXIcon from '@lucide/svelte/icons/search-x';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Cookie9Sided', x: 34, y: 14, size: 92, tone: 'secondary' },
		{ shape: 'Oval', x: 110, y: 70, size: 40, tone: 'tertiary', idle: true },
		{ shape: 'Circle', x: 18, y: 18, size: 20, tone: 'primary' }
	];
	const glyph: Glyph = { icon: SearchXIcon, x: 60, y: 40, size: 40, tone: 'secondary' };
</script>

<Illustration {pieces} {glyph} {...props} />
