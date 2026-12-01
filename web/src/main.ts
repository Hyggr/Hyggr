// Entry point: puts the App component on the page.
import { mount } from 'svelte';
import App from './App.svelte';
import '@fontsource-variable/fraunces/wght.css';
import '@fontsource-variable/nunito/wght.css';
import '@fontsource-variable/nunito/wght-italic.css';
import './app.css';
import { resume } from './lib/matrix.svelte.ts';

// Signed in on an earlier visit: start syncing with Synapse again. Started
// before the app, so its pages have the client from the start.
resume().catch((e) => console.error("Couldn't resume the Matrix session:", e));

mount(App, { target: document.getElementById('app')! });
