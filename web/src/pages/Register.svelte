<script lang="ts">
	import Button from "../components/button.svelte";
	import SearchField from "../components/searchField.svelte";
	import TextField from "../components/textField.svelte";
	import Title from "../components/title.svelte";
	import { api } from "../lib/api.ts";
	import { navigate } from "../lib/router.svelte";
	import { session } from "../lib/session.svelte";

    // TODO: add more fields that one needs for a user
    let username = $state("");
    let displayname = $state("");
    let password = $state("");
    let error = $state("");
	let registering = $state(false);

    async function register() {
        const name = username.trim();
		if (!name) {
			error = "Enter your username.";
			return;
		}
		error = "";
		registering = true;
		try {
			// The password is not sent yet: the server has no password field.
			session.user = await api.createUser({ username: name, displayName: displayname.trim() });
			navigate("/home");
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			registering = false;
		}
    }
</script>

<div class="justify-items-center">
    <div class="w-100 gap-5 flex-col flex">
        <div class="justify-items-center">
            <Title title="Register account Screen" size=ExtraLarge/>
        </div>
        
        <TextField text="Username: " />
        <SearchField bind:value={username} />

        <TextField text="Display name: " />
        <SearchField bind:value={displayname} />

        <TextField text="Password: " />
        <SearchField type="password" bind:value={password} />

        {#if error}
            <p class="color-crimson">{error}</p>
        {/if}

        <div class="flex flex-col items-center">
            <Button name="Register" onClick={register} disabled={registering}/>
            <button onclick={()=> navigate('/')}>Have an account?</button>
        </div>
    </div>
</div>