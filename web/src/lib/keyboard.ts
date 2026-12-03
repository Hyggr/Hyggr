// The on-screen keyboard can cover the bottom of the page instead of making it
// shorter (iOS Safari always does, also for the emoji keyboard). This keeps
// --keyboard-inset (how much of the page it covers) and --visible-height on
// the page, so bottom sheets (the above-keyboard utility in app.css) stay above
// it and their buttons aren't hidden while typing.

const viewport = window.visualViewport;
if (viewport) {
	const root = document.documentElement.style;
	const update = () => {
		// The part of the page under the visible area, as fixed elements measure it.
		const inset = Math.max(0, window.innerHeight - viewport.height - viewport.offsetTop);
		root.setProperty('--keyboard-inset', `${Math.round(inset)}px`);
		root.setProperty('--visible-height', `${viewport.height}px`);
	};
	viewport.addEventListener('resize', update);
	viewport.addEventListener('scroll', update);
	update();
}
