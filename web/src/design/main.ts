// Entry point of the design board (design.html): the colors, type and
// components on one page. Dev only; run it with `mise run design`.
import { mount } from 'svelte';
import '@fontsource-variable/fraunces/wght.css';
import '@fontsource-variable/nunito/wght.css';
import '@fontsource-variable/nunito/wght-italic.css';
import '../app.css';
import Board from './Board.svelte';

mount(Board, { target: document.getElementById('app')! });
