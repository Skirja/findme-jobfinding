<script lang="ts">
	import BriefcaseIcon from '@lucide/svelte/icons/briefcase';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Cookie12Sided', x: 36, y: 14, size: 92, tone: 'primary' },
		{ shape: 'Pill', x: 112, y: 8, size: 34, tone: 'tertiary', idle: true },
		{ shape: 'Sunny', x: 14, y: 74, size: 30, tone: 'secondary' }
	];
	const glyph: Glyph = { icon: BriefcaseIcon, x: 62, y: 40, size: 40, tone: 'primary' };
</script>

<Illustration {pieces} {glyph} {...props} />
