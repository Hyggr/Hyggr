<script lang="ts">
	import Button from "../components/button.svelte";
	import SearchField from "../components/searchField.svelte";
	import TextField from "../components/textField.svelte";
	import Title from "../components/title.svelte";
	import { api } from "../lib/api.ts";
	import { navigate } from "../lib/router.svelte";
	import { session } from "../lib/session.svelte.ts";

	let username = $state("");
    let password = $state("");
	let error = $state("");
	let loggingIn = $state(false);

	// Logs in as the user with this username. The password is not checked yet.
	async function login() {
		const name = username.trim();
		if (!name) {
			error = "Enter your username.";
			return;
		}
		error = "";
		loggingIn = true;
		try {
			session.user = await api.user(name);
			navigate("/home");
		} catch (e) {
			const message = e instanceof Error ? e.message : String(e);
			error = message === "user not found" ? `No account named "${name}".` : message;
		} finally {
			loggingIn = false;
		}
	}
</script>

<div class="justify-items-center">
    <div class="w-100 gap-5 flex-col flex">
        <div class="justify-items-center">
            <Title title="Login Screen" size=ExtraLarge/>
        </div>
        <TextField text="Username: " />
        <SearchField bind:value={username} />

        <TextField text="Password: " />
        <SearchField type="password" bind:value={password} />

        {#if error}
            <p class="color-crimson">{error}</p>
        {/if}

        <div class="flex flex-col items-center">
            <Button name="Login" onClick={login} disabled={loggingIn}/>
            <button onclick={()=> navigate('/register')}>Don't have an account?</button>
        </div>
    </div>
</div>
