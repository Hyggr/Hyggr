<script lang="ts">
	import Pin from '@iconify-svelte/akar-icons/pin';
	import { formatTime } from '../lib/format.ts';
	import type { ChatMessage } from '../lib/eventRoom.svelte.ts';

	let {
		message,
		showSender = false,
		onRetry,
		onTogglePin
	}: {
		message: ChatMessage;
		/** Show the name above the bubble (the first of a run from one person). */
		showSender?: boolean;
		/** Called when a message that failed to send is tapped. */
		onRetry?: () => void;
		/** Given when you may pin: long-pressing the message then offers to pin or unpin it. */
		onTogglePin?: () => void;
	} = $props();

	const hasMenu = $derived(!!onTogglePin && message.state === 'sent');

	let menuOpen = $state(false);
	let menu = $state<HTMLElement>();

	// Long press: hold still for LONG_PRESS ms. Moving (scrolling) cancels it.
	const LONG_PRESS = 500;
	const MOVE_TOLERANCE = 10;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let start = { x: 0, y: 0 };

	function onPointerDown(e: PointerEvent) {
		// Mouse users open the menu with a right click (contextmenu below).
		if (!hasMenu || e.pointerType === 'mouse') return;
		start = { x: e.clientX, y: e.clientY };
		clearTimeout(timer);
		timer = setTimeout(openMenu, LONG_PRESS);
	}

	function onPointerMove(e: PointerEvent) {
		if (timer && Math.hypot(e.clientX - start.x, e.clientY - start.y) > MOVE_TOLERANCE)
			cancelPress();
	}

	function cancelPress() {
		clearTimeout(timer);
		timer = undefined;
	}

	// Right click, the keyboard menu key, and long press on Android.
	function onContextMenu(e: MouseEvent) {
		if (!hasMenu) return;
		e.preventDefault();
		openMenu();
	}

	function openMenu() {
		cancelPress();
		menuOpen = true;
		navigator.vibrate?.(10);
	}

	function closeMenu() {
		menuOpen = false;
	}

	// Close when tapping anywhere else or pressing Escape.
	$effect(() => {
		if (!menuOpen) return;
		menu?.querySelector('button')?.focus();
		const onDown = (e: PointerEvent) => {
			if (!menu?.contains(e.target as Node)) closeMenu();
		};
		const onKey = (e: KeyboardEvent) => e.key === 'Escape' && closeMenu();
		// Wait a tick so the press that opened the menu doesn't close it.
		const t = setTimeout(() => document.addEventListener('pointerdown', onDown));
		document.addEventListener('keydown', onKey);
		return () => {
			clearTimeout(t);
			document.removeEventListener('pointerdown', onDown);
			document.removeEventListener('keydown', onKey);
		};
	});

	function togglePin() {
		closeMenu();
		onTogglePin?.();
	}
</script>

<li class={'relative flex flex-col ' + (message.own ? 'items-end' : 'items-start')}>
	{#if showSender && !message.own}
		<span class="mt-3 mb-1 font-bold">{message.senderName}</span>
	{/if}
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<p
		title={formatTime(message.ts)}
		tabindex={hasMenu ? 0 : undefined}
		aria-haspopup={hasMenu ? 'menu' : undefined}
		onpointerdown={onPointerDown}
		onpointermove={onPointerMove}
		onpointerup={cancelPress}
		onpointercancel={cancelPress}
		onpointerleave={cancelPress}
		oncontextmenu={onContextMenu}
		class={'max-w-[80%] rounded-lg px-4 py-2 font-semibold break-words whitespace-pre-line transition-transform ' +
			(message.own
				? 'bg-accent-primary text-on-accent'
				: 'border border-default bg-canvas text-primary') +
			(message.state === 'sending' ? ' opacity-60' : '') +
			// Keep the browser's own long-press callout and text selection out of the way.
			(hasMenu ? ' select-none [-webkit-touch-callout:none]' : '') +
			(menuOpen ? ' scale-[1.02] outline-2 outline-accent-primary' : '')}
	>
		{message.body}
	</p>
	{#if message.pinned}
		<span class="mt-1 flex items-center gap-1 text-xs text-secondary">
			<Pin class="h-3 w-3" aria-hidden="true" />
			Pinned
		</span>
	{/if}
	{#if menuOpen}
		<div
			bind:this={menu}
			role="menu"
			aria-label="Message options"
			class={'absolute top-full z-10 mt-1 flex min-w-40 flex-col overflow-hidden rounded-xl border border-default bg-surface py-1 shadow-lg ' +
				(message.own ? 'right-0' : 'left-0')}
		>
			<button
				type="button"
				role="menuitem"
				onclick={togglePin}
				class="flex items-center gap-3 px-4 py-2 text-left font-semibold hover:bg-subtle focus:bg-subtle focus:outline-none"
			>
				<Pin class="h-4 w-4 shrink-0" aria-hidden="true" />
				{message.pinned ? 'Unpin message' : 'Pin message'}
			</button>
		</div>
	{/if}
	{#if message.state === 'failed'}
		<button type="button" onclick={onRetry} class="mt-1 text-xs text-cant-go underline">
			Not sent. Tap to retry
		</button>
	{/if}
</li>
