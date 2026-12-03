// Entry point: puts the App component on the page.
import { mount } from 'svelte';
import App from './App.svelte';
import '@fontsource-variable/fraunces/wght.css';
import '@fontsource-variable/nunito/wght.css';
import '@fontsource-variable/nunito/wght-italic.css';
import './app.css';
import './lib/keyboard.ts';
import { resume } from './lib/matrix.svelte.ts';

mount(App, { target: document.getElementById('app')! });

// Signed in on an earlier visit: start syncing with Synapse again.
resume().catch((e) => console.error("Couldn't resume the Matrix session:", e));
