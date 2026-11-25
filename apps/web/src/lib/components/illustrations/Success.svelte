<script lang="ts">
	import PartyPopperIcon from '@lucide/svelte/icons/party-popper';
	import type { SVGAttributes } from 'svelte/elements';
	import Illustration, { type Glyph, type Piece } from './Illustration.svelte';

	let props: SVGAttributes<SVGSVGElement> = $props();

	const pieces: Piece[] = [
		{ shape: 'SoftBurst', x: 34, y: 12, size: 96, tone: 'success' },
		{ shape: 'Sunny', x: 116, y: 10, size: 30, tone: 'tertiary', idle: true },
		{ shape: 'Circle', x: 16, y: 80, size: 22, tone: 'primary' }
	];
	const glyph: Glyph = { icon: PartyPopperIcon, x: 62, y: 40, size: 40, tone: 'success' };
</script>

<Illustration {pieces} {glyph} {...props} />
