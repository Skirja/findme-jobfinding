<script lang="ts">
	import InboxIcon from '@lucide/svelte/icons/inbox';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Arch', x: 38, y: 12, size: 88, tone: 'primary' },
		{ shape: 'SemiCircle', x: 108, y: 76, size: 40, tone: 'secondary', idle: true }
	];
	const glyph: Glyph = { icon: InboxIcon, x: 62, y: 36, size: 40, tone: 'primary' };
</script>

<Illustration {pieces} {glyph} {...props} />
