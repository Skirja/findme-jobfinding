<script lang="ts">
	import BookmarkIcon from '@lucide/svelte/icons/bookmark';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Clover4Leaf', x: 36, y: 14, size: 92, tone: 'tertiary' },
		{ shape: 'Circle', x: 116, y: 12, size: 28, tone: 'primary', idle: true },
		{ shape: 'Sunny', x: 16, y: 80, size: 24, tone: 'secondary' }
	];
	const glyph: Glyph = { icon: BookmarkIcon, x: 62, y: 40, size: 40, tone: 'tertiary' };
</script>

<Illustration {pieces} {glyph} {...props} />
