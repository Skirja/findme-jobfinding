<script lang="ts">
	import LockIcon from '@lucide/svelte/icons/lock';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Arch', x: 36, y: 12, size: 92, tone: 'neutral' },
		{ shape: 'Circle', x: 116, y: 74, size: 30, tone: 'error', idle: true }
	];
	const glyph: Glyph = { icon: LockIcon, x: 62, y: 38, size: 40, tone: 'neutral' };
</script>

<Illustration {pieces} {glyph} {...props} />
