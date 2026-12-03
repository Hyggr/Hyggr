// The interface every built-in plugin implements. A plugin is a kind of chat
// message, like a wheel to spin, offered in every event's + menu. See
// registry.ts for the list.
//
// People can respond to a plugin's message with follow-up events, e.g.
// claiming an item on a bring-list (set followUps): MessageProps.send sends one, and
// message.custom.related lists them (lib/relations.ts). Anyone can send any
// event, so a plugin works out its state from the whole list, by rules that
// give the same result on every phone (e.g. "the first claim wins").

import type Plus from '@iconify-svelte/akar-icons/plus';
import type { Component } from 'svelte';
import type { Participant } from '../lib/api.ts';
import type {
	ChatMessage,
	DetailsChanges,
	EventRoom,
	ReportErrors
} from '../lib/eventRoom.svelte.ts';

/** What the + menu gives a plugin's sheet for creating its message. */
export interface CreateProps {
	roomId: string;
	/** Called as the message is sent, so the chat can scroll down to it. */
	onSend: () => void;
}

/** The sheet a plugin opens from the + menu. It must export open(). */
export type CreateSheet = Component<CreateProps, { open: () => void }>;

/** What a plugin's message may read about its event. */
export type PluginEvent = Readonly<
	Pick<EventRoom, 'details' | 'myUserId' | 'organizers'> & {
		/** Everyone taking part. */
		participants: Participant[];
	}
>;

/** What the chat gives a plugin's message. */
export interface MessageProps {
	roomId: string;
	message: ChatMessage;
	/** The event: its details and who takes part. */
	event: PluginEvent;
	/**
	 * Changes the event's details, e.g. its date. Only given to people who may
	 * change them. Errors are shown on the event page, and the promise then rejects.
	 */
	setDetails?: (changes: DetailsChanges) => Promise<void>;
	reportErrors: ReportErrors;
	/**
	 * Sends a follow-up to this message. Its type must be the plugin's msgtype
	 * and an action, e.g. "hyggr.bringlist.claim". Not given while the message
	 * isn't on the server yet. Errors are shown on the
	 * event page, and the promise then rejects.
	 */
	send?: (type: string, content: Record<string, unknown>) => Promise<void>;
	/**
	 * Whether something with this localTs (ChatMessage.localTs or
	 * RelatedEvent.localTs) arrived while the chat was open, rather than being
	 * there already or loaded from older messages. E.g. a wheel spins only then.
	 */
	arrivedLive: (localTs: number) => boolean;
}

export interface Plugin {
	/** e.g. "wheel". Also the start of its event types: hyggr.wheel, and hyggr.wheel.* for follow-ups. */
	id: string;
	/** Shown in the + menu, e.g. "Spin the wheel". */
	name: string;
	/** Any akar icon, shown in the + menu. */
	icon: typeof Plus;
	/** The msgtype of its chat messages, e.g. "hyggr.wheel". */
	msgtype: string;
	/** Opened from the + menu to create a message. */
	Create: CreateSheet;
	/** Shows one of its messages in the chat, in place of the text bubble. */
	Message: Component<MessageProps>;
	/**
	 * Whether people respond to its messages with follow-ups. Only then are
	 * they collected into message.custom.related (fetched per message).
	 */
	followUps?: boolean;
	/**
	 * Follow-up types that also show as a row of their own in the chat, with
	 * what the sender did, e.g. { "hyggr.wheel.spin": "spun the wheel" } for
	 * "Alfred spun the wheel". Tapping it shows the message it follows up.
	 */
	notices?: Record<string, string>;
}
