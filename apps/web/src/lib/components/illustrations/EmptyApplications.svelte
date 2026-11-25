<script lang="ts">
	import FileTextIcon from '@lucide/svelte/icons/file-text';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'Puffy', x: 30, y: 10, size: 100, tone: 'primary' },
		{ shape: 'Pentagon', x: 116, y: 72, size: 32, rotate: 12, tone: 'tertiary', idle: true }
	];
	const glyph: Glyph = { icon: FileTextIcon, x: 60, y: 40, size: 40, tone: 'primary' };
</script>

<Illustration {pieces} {glyph} {...props} />
