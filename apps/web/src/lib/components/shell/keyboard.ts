/** The part of `VisualViewport` the keyboard check reads. */
export type ViewportSize = { height: number; scale: number };

/**
 * Whether an on-screen keyboard covers the lower part of the screen: the visual viewport,
 * measured unzoomed, is much shorter than the layout viewport. A pinch zoom shrinks the visual
 * viewport by its scale only, so a zoomed page without a keyboard is not mistaken for one.
 */
export function keyboardOpen(viewport: ViewportSize, innerHeight: number): boolean {
	return viewport.height * viewport.scale < innerHeight * 0.75;
}
