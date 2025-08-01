<script lang="ts">
	export let label: string = '';
	export let type: string = 'text';
	export let value: string = '';
	export let placeholder: string = '';
	export let name: string = '';
	export let required: boolean = false;
	export let disabled: boolean = false;
	export let customClass: string = '';
</script>

<div class="form-control {customClass}">
	{#if label}
		<label for={name} class="label">
			<span class="label-text">{label}</span>
		</label>
	{/if}
	<input
		{type}
		{name}
		id={name}
		bind:value
		{placeholder}
		{required}
		{disabled}
		class="input input-bordered w-full {customClass}"
		on:input
		on:change
		on:blur
	/>
</div>

<style>
	.form-control {
		@apply w-full;
	}

	.label {
		@apply pb-1 pl-1 text-sm font-medium text-gray-700;
	}

	.input {
		@apply block rounded-md border border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-blue-500;
	}

	.input-bordered {
		@apply border-gray-300;
	}

	.input:focus {
		@apply ring ring-blue-200 ring-opacity-50;
	}

	.input:disabled {
		@apply cursor-not-allowed bg-gray-100;
	}
</style>
