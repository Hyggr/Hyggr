<script lang="ts">
	import Button from "../components/button.svelte";
	import SearchField from "../components/searchField.svelte";
	import TextField from "../components/textField.svelte";
	import Title from "../components/title.svelte";
	import { navigate } from "../lib/router.svelte";
</script>

<div class="justify-items-center">
    <div class="w-100 gap-5 flex-col flex">
        <div class="justify-items-center">
            <Title title="Login Screen" size=ExtraLarge/>
        </div>
        <TextField text="Username: " />
        <SearchField />

        <TextField text="Password: " />
        <SearchField type="password" />

        <div class="flex flex-col items-center">
            <Button name="Login" onClick={() => {}}/>
            <button onclick={()=> navigate('/register')}>Don't have an account?</button>
        </div>
    </div>
</div>