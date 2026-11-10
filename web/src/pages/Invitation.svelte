<script lang="ts">
	import Button from '../components/button.svelte';
	import TextField from '../components/textField.svelte';
	import Title from '../components/title.svelte';
</script>

<div class="flex flex-col items-center">
	<div class="flex w-200 flex-col items-center gap-4">
		<TextField text="Alfred has invited you to" />
		<Title title="Alfred's Birthday Party" size="ExtraLarge" />
		<img src="../static/rush_hour_2.jpg" alt="Party" class="rounded-2xl" />
		<TextField text="Sat, 31th October  at 18.30" symbol="clock-1.svg" />
		<TextField text="A.C. Meyers Vænge 15" symbol="Map-pin-icon.svg" />
		<TextField
			text="Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat."
		/>
		<Button name="Join Event" onClick={() => {}} />
	</div>
</div>
