// The predefined icons an event shows when it has no picture. Its key is
// saved in the event's details (EventDetails.icon), so keys must never change.

import Cake from '@iconify-svelte/akar-icons/cake';
import Coffee from '@iconify-svelte/akar-icons/coffee';
import Fire from '@iconify-svelte/akar-icons/fire';
import GameController from '@iconify-svelte/akar-icons/game-controller';
import Home from '@iconify-svelte/akar-icons/home';
import Leaf from '@iconify-svelte/akar-icons/leaf';
import Music from '@iconify-svelte/akar-icons/music';
import PeopleGroup from '@iconify-svelte/akar-icons/people-group';
import Plane from '@iconify-svelte/akar-icons/plane';
import Sparkles from '@iconify-svelte/akar-icons/sparkles';
import Trophy from '@iconify-svelte/akar-icons/trophy';
import Utensils from '@iconify-svelte/akar-icons/utensils';
import Video from '@iconify-svelte/akar-icons/video';
import WineGlass from '@iconify-svelte/akar-icons/wine-glass';

/** Each icon by its key, with a label for screen readers, in the order the picker shows them. */
export const EVENT_ICONS = {
	party: { label: 'Party', icon: Sparkles },
	birthday: { label: 'Birthday', icon: Cake },
	dinner: { label: 'Dinner', icon: Utensils },
	drinks: { label: 'Drinks', icon: WineGlass },
	coffee: { label: 'Coffee', icon: Coffee },
	movie: { label: 'Movie', icon: Video },
	music: { label: 'Music', icon: Music },
	games: { label: 'Games', icon: GameController },
	sport: { label: 'Sport', icon: Trophy },
	outdoors: { label: 'Outdoors', icon: Leaf },
	bonfire: { label: 'Bonfire', icon: Fire },
	travel: { label: 'Travel', icon: Plane },
	home: { label: 'At home', icon: Home },
	meetup: { label: 'Meetup', icon: PeopleGroup }
} as const;

export type EventIcon = keyof typeof EVENT_ICONS;

/** Every event has an icon: this one until another is picked. */
export const DEFAULT_ICON: EventIcon = 'party';

/** The icon for a saved key: the default one for none or one this version doesn't know. */
export function eventIcon(key: string | null | undefined) {
	return EVENT_ICONS[key && Object.hasOwn(EVENT_ICONS, key) ? (key as EventIcon) : DEFAULT_ICON];
}
