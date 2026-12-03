<script lang="ts">
	import Check from '@iconify-svelte/akar-icons/check';
	import Copy from '@iconify-svelte/akar-icons/copy';
	import Pin from '@iconify-svelte/akar-icons/pin';
	import TrashCan from '@iconify-svelte/akar-icons/trash-can';
	import type { Snippet } from 'svelte';
	import { formatTime } from '../lib/format.ts';
	import type { ChatMessage } from '../lib/eventRoom.svelte.ts';
	import ChatPoll from './chatPoll.svelte';

	let {
		message,
		showSender = false,
		highlighted = false,
		onRetry,
		onTogglePin,
		onDelete,
		onVote,
		onEndPoll,
		onAddAnswer,
		content
	}: {
		message: ChatMessage;
		/** Show the name above the bubble (the first of a run from one person). */
		showSender?: boolean;
		/** Briefly outlined after jumping to it from the pinned messages. */
		highlighted?: boolean;
		/** Called when a message that failed to send is tapped. */
		onRetry?: () => void;
		/** Given when you may pin: the long-press menu then offers to pin or unpin it. */
		onTogglePin?: () => void;
		/** Given when you may delete it: the long-press menu then offers to, after asking. */
		onDelete?: () => void;
		/** For a poll: called with the answer's ID, or null when you take your vote back. */
		onVote?: (answerIds: string[]) => void;
		/** For a poll you started: ends it. */
		onEndPoll?: () => void;
		/** Given to add an answer to a poll you started (poll.canAddAnswer). Rejects if it fails. */
		onAddAnswer?: (text: string) => Promise<void>;
		/** Shown in place of the text bubble, e.g. a plugin's message such as a wheel. */
		content?: Snippet;
	} = $props();

	// Only messages on the server have an event ID to pin.
	const canPin = $derived(!!onTogglePin && message.state === 'sent');

	let menuOpen = $state(false);
	let menu = $state<HTMLElement>();

	// Long press: hold still for LONG_PRESS ms. Moving (scrolling) cancels it.
	const LONG_PRESS = 500;
	const MOVE_TOLERANCE = 10;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let start = { x: 0, y: 0 };

	// A plugin's sheet (a modal <dialog>) sits inside its message in the page,
	// but a press in it isn't a press on the message.
	const inSheet = (e: Event) => !!(e.target as Element | null)?.closest?.('dialog');

	function onPointerDown(e: PointerEvent) {
		// Mouse users open the menu with a right click (contextmenu below).
		if (e.pointerType === 'mouse' || inSheet(e)) return;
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
		if (inSheet(e)) return;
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

	// The menu is position: fixed so the scrolling chat doesn't clip it. It opens
	// below the message, or above it when there isn't room below.
	let bubble = $state<HTMLElement>();
	let menuStyle = $state<string | null>(null);
	const GAP = 4;
	const EDGE = 8;

	function placeMenu() {
		if (!bubble || !menu) return;
		const b = bubble.getBoundingClientRect();
		const h = menu.offsetHeight;
		const below = b.bottom + GAP + h <= window.innerHeight - EDGE;
		const top = below ? b.bottom + GAP : Math.max(EDGE, b.top - GAP - h);
		const side = message.own
			? `right: ${Math.max(EDGE, window.innerWidth - b.right)}px`
			: `left: ${Math.max(EDGE, b.left)}px`;
		menuStyle = `top: ${top}px; ${side}`;
	}

	// Close when tapping anywhere else, pressing Escape, or scrolling.
	$effect(() => {
		if (!menuOpen || !menu) return;
		placeMenu();
		menu.querySelector('button')?.focus({ preventScroll: true });
		const onDown = (e: PointerEvent) => {
			if (!menu?.contains(e.target as Node)) closeMenu();
		};
		const onKey = (e: KeyboardEvent) => e.key === 'Escape' && closeMenu();
		// Wait a tick so the press that opened the menu doesn't close it.
		const t = setTimeout(() => document.addEventListener('pointerdown', onDown));
		document.addEventListener('keydown', onKey);
		document.addEventListener('scroll', closeMenu, true);
		window.addEventListener('resize', closeMenu);
		return () => {
			clearTimeout(t);
			menuStyle = null;
			document.removeEventListener('pointerdown', onDown);
			document.removeEventListener('keydown', onKey);
			document.removeEventListener('scroll', closeMenu, true);
			window.removeEventListener('resize', closeMenu);
		};
	});

	function togglePin() {
		closeMenu();
		onTogglePin?.();
	}

	function remove() {
		closeMenu();
		if (window.confirm('Delete this message for everyone?')) onDelete?.();
	}

	// Shown briefly under the message after copying.
	let copyResult = $state<'copied' | 'failed' | null>(null);
	let copyTimer: ReturnType<typeof setTimeout> | undefined;

	async function copy() {
		closeMenu();
		try {
			await navigator.clipboard.writeText(message.body);
			copyResult = 'copied';
		} catch {
			copyResult = 'failed';
		}
		clearTimeout(copyTimer);
		copyTimer = setTimeout(() => (copyResult = null), 2000);
	}

	$effect(() => () => clearTimeout(copyTimer));
</script>

<li
	data-message-id={message.id}
	class={'flex flex-col ' + (message.own ? 'items-end' : 'items-start')}
>
	{#if showSender && !message.own}
		<span class="mt-3 mb-1 text-label-sm">{message.senderName}</span>
	{/if}
	{#if content}
		<!-- The same long-press menu as a text message, e.g. to pin a wheel's result. -->
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<div
			bind:this={bubble}
			role="group"
			aria-label="Message from {message.senderName}"
			tabindex="0"
			onpointerdown={onPointerDown}
			onpointermove={onPointerMove}
			onpointerup={cancelPress}
			onpointercancel={cancelPress}
			onpointerleave={cancelPress}
			oncontextmenu={onContextMenu}
			class={'w-full rounded-md select-none [-webkit-touch-callout:none]' +
				(menuOpen || highlighted ? ' outline-2 outline-accent-primary' : '')}
		>
			{@render content()}
		</div>
	{:else if message.poll}
		<div class={'w-full rounded-md' + (highlighted ? ' outline-2 outline-accent-primary' : '')}>
			<ChatPoll poll={message.poll} {onVote} {onEndPoll} {onAddAnswer} />
		</div>
	{:else}
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<p
			bind:this={bubble}
			title={formatTime(message.ts)}
			tabindex="0"
			aria-haspopup="menu"
			onpointerdown={onPointerDown}
			onpointermove={onPointerMove}
			onpointerup={cancelPress}
			onpointercancel={cancelPress}
			onpointerleave={cancelPress}
			oncontextmenu={onContextMenu}
			class={'max-w-[80%] rounded-md px-4 py-2 break-words whitespace-pre-line transition-transform ' +
				(message.own
					? 'bg-accent-primary text-on-accent'
					: 'border border-default bg-canvas text-primary') +
				(message.state === 'sending' ? ' opacity-60' : '') +
				// The menu replaces the browser's own long-press callout and text selection.
				' select-none [-webkit-touch-callout:none]' +
				(menuOpen || highlighted ? ' scale-[1.02] outline-2 outline-accent-primary' : '')}
		>
			{message.body}
		</p>
	{/if}
	{#if message.pinned}
		<span class="mt-1 flex items-center gap-1 text-caption text-secondary">
			<Pin class="h-3 w-3" aria-hidden="true" />
			Pinned
		</span>
	{/if}
	{#if copyResult}
		<span role="status" class="mt-1 flex items-center gap-1 text-caption text-secondary">
			{#if copyResult === 'copied'}
				<Check class="h-3 w-3" aria-hidden="true" />
				Copied
			{:else}
				Couldn't copy
			{/if}
		</span>
	{/if}
	{#if menuOpen}
		<div
			bind:this={menu}
			role="menu"
			aria-label="Message options"
			style={menuStyle ?? 'visibility: hidden'}
			class="fixed z-50 flex min-w-40 flex-col overflow-hidden rounded-md border border-default bg-surface shadow-lg"
		>
			{#snippet item(label: string, Icon: typeof Pin, onclick: () => void, danger = false)}
				<button
					type="button"
					role="menuitem"
					{onclick}
					class={[
						'flex items-center gap-3 px-4 py-2.5 text-left text-label hover:bg-subtle focus:bg-subtle focus:outline-none',
						danger && 'text-cant-go'
					]}
				>
					<Icon class="h-4 w-4 shrink-0" aria-hidden="true" />
					{label}
				</button>
			{/snippet}
			{@render item('Copy text', Copy, copy)}
			{#if canPin}
				{@render item(message.pinned ? 'Unpin message' : 'Pin message', Pin, togglePin)}
			{:else if !onTogglePin && message.state === 'sent'}
				<p class="flex items-center gap-3 px-4 py-2.5 text-body-sm text-secondary">
					<Pin class="h-4 w-4 shrink-0" aria-hidden="true" />
					Only organisers can pin messages
				</p>
			{/if}
			{#if onDelete}
				{@render item('Delete message', TrashCan, remove, true)}
			{/if}
		</div>
	{/if}
	{#if message.state === 'failed'}
		<button type="button" onclick={onRetry} class="mt-1 text-caption text-cant-go underline">
			Not sent. Tap to retry
		</button>
	{/if}
</li>
