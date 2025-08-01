<script lang="ts">
	import { onMount } from 'svelte';
	import {
		type UserSettings,
		type ProviderInfo,
		type UpdateSettingsRequest
	} from '$lib/api/settings';
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import Modal from '$lib/components/ui/Modal.svelte';
	import { settingsStore } from '$lib/stores/settings';

	let settings: UserSettings | null = null;
	let providers: ProviderInfo[] = [];
	let loading = true;
	let saving = false;
	let testing = false;
	let error = '';
	let successMessage = '';

	// Save button gating
	$: saveDisabled = computeSaveDisabled();

	// subscribe to settings store
	const unsubs = [
		settingsStore.settings.subscribe((s) => {
			settings = s;
			if (s) {
				formData = {
					llm_providers: { ...s.llm_providers },
					default_provider: s.default_provider || formData.default_provider,
					default_model: s.default_model || '',
					ollama_base_url: s.ollama_base_url
				};
			}
		}),
		settingsStore.providers.subscribe((p) => {
			providers = p || [];
		}),
		settingsStore.testResults.subscribe((t) => {
			testResults = t;
		}),
		settingsStore.loading.subscribe((l) => {
			loading = l;
			if (!l) saving = false;
		}),
		settingsStore.error.subscribe((e) => {
			error = e || '';
		})
	];

	// Form state
	let formData: UpdateSettingsRequest = {
		llm_providers: {},
		default_provider: 'ollama',
		default_model: '',
		ollama_base_url: 'http://localhost:11434'
	};

	// UI state
	let activeTab = 'providers';
	let showApiKeyModal = false;
	let currentProvider = '';
	let testResults: Record<string, { available: boolean; models: string[]; error?: string }> = {};

	onMount(() => {
		settingsStore.load();
		return () => {
			unsubs.forEach((u) => u());
		};
	});

	async function handleSave() {
		try {
			saving = true;
			error = '';
			successMessage = '';

			settings = await settingsStore.save(formData);
			successMessage = 'Settings saved successfully!';

			// align formData with saved server state
			if (settings) {
				formData = {
					llm_providers: { ...settings.llm_providers },
					default_provider: settings.default_provider,
					default_model: settings.default_model,
					ollama_base_url: settings.ollama_base_url
				};
			}

			// Re-test providers to update availability
			await settingsStore.load();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to save settings';
		} finally {
			saving = false;
		}
	}

	async function handleTestProvider(providerName: string) {
		try {
			testing = true;
			// simple refresh by reloading provider tests
			await settingsStore.load();
		} finally {
			testing = false;
		}
	}

	function openApiKeyModal(providerName: string) {
		currentProvider = providerName;
		showApiKeyModal = true;
	}

	function closeApiKeyModal() {
		showApiKeyModal = false;
		currentProvider = '';
	}

	function setApiKey(apiKey: string) {
		formData.llm_providers = {
			...formData.llm_providers,
			[currentProvider]: apiKey
		};
		closeApiKeyModal();
	}

	function removeProvider(providerName: string) {
		const { [providerName]: removed, ...rest } = formData.llm_providers;
		formData.llm_providers = rest;
	}

	function getProviderStatus(
		providerName: string
	): 'available' | 'configured' | 'needs-config' | 'unavailable' {
		const result = testResults[providerName];
		const hasApiKey = formData.llm_providers[providerName];

		if (!result) return 'unavailable';
		if (result.available && result.models.length > 0) return 'available';
		if (hasApiKey) return 'configured';
		return 'needs-config';
	}

	function computeSaveDisabled(): boolean {
		// require default provider
		if (!formData.default_provider) return true;

		// provider specific credential
		if (formData.default_provider === 'ollama') {
			if (!formData.ollama_base_url || formData.ollama_base_url.trim() === '') return true;
		} else {
			const key = formData.llm_providers?.[formData.default_provider];
			if (!key || key.trim() === '') return true;
		}

		// require default model to be chosen and available
		if (!formData.default_model || formData.default_model.trim() === '') return true;
		const current = testResults[formData.default_provider];
		if (!current || !current.available) return true;
		if (!current.models || !current.models.includes(formData.default_model)) return true;

		return false;
	}

	function getStatusColor(status: string): string {
		switch (status) {
			case 'available':
				return 'text-green-600';
			case 'configured':
				return 'text-blue-600';
			case 'needs-config':
				return 'text-yellow-600';
			case 'unavailable':
				return 'text-red-600';
			default:
				return 'text-gray-600';
		}
	}

	function getStatusText(status: string): string {
		switch (status) {
			case 'available':
				return 'Ready';
			case 'configured':
				return 'Configured';
			case 'needs-config':
				return 'Needs API Key';
			case 'unavailable':
				return 'Unavailable';
			default:
				return 'Unknown';
		}
	}

	$: availableModels =
		formData.default_provider && testResults[formData.default_provider]
			? testResults[formData.default_provider].models || []
			: [];
</script>

<div class="min-h-screen bg-gray-50 py-8">
	<div class="mx-auto max-w-4xl px-4">
		<div class="overflow-hidden rounded-lg bg-white shadow-lg">
			<!-- Header -->
			<div class="bg-gradient-to-r from-blue-600 to-purple-600 px-6 py-8 text-white">
				<h1 class="text-3xl font-bold">Context PM Setup</h1>
				<p class="mt-2 text-blue-100">Configure your LLM providers and preferences</p>
			</div>

			{#if loading}
				<div class="p-8 text-center">
					<div class="mx-auto h-12 w-12 animate-spin rounded-full border-b-2 border-blue-600"></div>
					<p class="mt-4 text-gray-600">Loading settings...</p>
				</div>
			{:else}
				<!-- Tab Navigation -->
				<div class="border-b border-gray-200">
					<nav class="flex space-x-8 px-6">
						<button
							class="border-b-2 px-1 py-4 text-sm font-medium transition-colors duration-200 {activeTab ===
							'providers'
								? 'border-blue-500 text-blue-600'
								: 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'}"
							on:click={() => (activeTab = 'providers')}
						>
							LLM Providers
						</button>
						<button
							class="border-b-2 px-1 py-4 text-sm font-medium transition-colors duration-200 {activeTab ===
							'preferences'
								? 'border-blue-500 text-blue-600'
								: 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'}"
							on:click={() => (activeTab = 'preferences')}
						>
							Preferences
						</button>
					</nav>
				</div>

				<!-- Tab Content -->
				<div class="p-6">
					{#if error}
						<div class="mb-4 rounded-md border border-red-200 bg-red-50 p-4">
							<div class="flex">
								<div class="flex-shrink-0">
									<span class="text-red-500">⚠</span>
								</div>
								<div class="ml-3">
									<p class="text-sm text-red-700">{error}</p>
								</div>
							</div>
						</div>
					{/if}

					{#if successMessage}
						<div class="mb-4 rounded-md border border-green-200 bg-green-50 p-4">
							<div class="flex">
								<div class="flex-shrink-0">
									<span class="text-green-500">✓</span>
								</div>
								<div class="ml-3">
									<p class="text-sm text-green-700">{successMessage}</p>
								</div>
							</div>
						</div>
					{/if}

					<!-- Providers Tab -->
					{#if activeTab === 'providers'}
						<div class="space-y-6">
							<div>
								<h2 class="mb-4 text-lg font-medium text-gray-900">Available Providers</h2>
								<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
									{#each providers as provider}
										{@const status = getProviderStatus(provider.name)}
										{@const result = testResults[provider.name]}
										<div
											class="rounded-lg border border-gray-200 p-4 transition-shadow hover:shadow-md"
										>
											<div class="mb-2 flex items-center justify-between">
												<h3 class="font-medium capitalize text-gray-900">{provider.name}</h3>
												<span class="text-sm {getStatusColor(status)}">{getStatusText(status)}</span
												>
											</div>

											{#if provider.name === 'ollama'}
												<div class="space-y-2">
													<Input
														label="Base URL"
														bind:value={formData.ollama_base_url}
														placeholder="http://localhost:11434"
														customClass="text-sm"
													/>
												</div>
											{:else if provider.requires_api_key}
												<div class="space-y-2">
													{#if formData.llm_providers[provider.name]}
														<div class="flex items-center space-x-2">
															<span class="text-sm text-gray-600">API Key configured</span>
															<button
																class="text-xs text-blue-600 hover:text-blue-800"
																on:click={() => openApiKeyModal(provider.name)}
															>
																Change
															</button>
															<button
																class="text-xs text-red-600 hover:text-red-800"
																on:click={() => removeProvider(provider.name)}
															>
																Remove
															</button>
														</div>
													{:else}
														<Button
															variant="outline"
															size="sm"
															on:click={() => openApiKeyModal(provider.name)}
														>
															Add API Key
														</Button>
													{/if}
												</div>
											{/if}

											{#if result && result.models.length > 0}
												<div class="mt-2">
													<p class="text-xs text-gray-600">
														Models: {result.models.slice(0, 3).join(', ')}{result.models.length > 3
															? '...'
															: ''}
													</p>
												</div>
											{/if}

											{#if result && result.error}
												<div class="mt-2 text-xs text-red-600">{result.error}</div>
											{/if}

											<div class="mt-3 flex space-x-2">
												<Button
													variant="outline"
													size="sm"
													disabled={testing}
													on:click={() => handleTestProvider(provider.name)}
												>
													{testing ? 'Testing...' : 'Refresh'}
												</Button>
											</div>
										</div>
									{/each}
								</div>
							</div>
						</div>
					{/if}

					<!-- Preferences Tab -->
					{#if activeTab === 'preferences'}
						<div class="space-y-6">
							<div>
								<h2 class="mb-4 text-lg font-medium text-gray-900">Default Settings</h2>
								<div class="grid gap-4 sm:grid-cols-2">
									<div>
										<label
											for="default-provider"
											class="mb-1 block text-sm font-medium text-gray-700"
										>
											Default Provider
										</label>
										<select
											id="default-provider"
											bind:value={formData.default_provider}
											class="w-full rounded-md border border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-blue-500"
											on:change={() => {
												// reset model when provider changes to avoid invalid selection
												formData.default_model = '';
											}}
										>
											{#each providers.filter((p) => getProviderStatus(p.name) === 'available' || getProviderStatus(p.name) === 'configured') as provider}
												<option value={provider.name}>{provider.name}</option>
											{/each}
										</select>
									</div>

									<div>
										<label for="default-model" class="mb-1 block text-sm font-medium text-gray-700">
											Default Model
										</label>
										<select
											id="default-model"
											bind:value={formData.default_model}
											class="w-full rounded-md border border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-blue-500"
											disabled={availableModels.length === 0}
										>
											{#each availableModels as model}
												<option value={model}>{model}</option>
											{/each}
											{#if availableModels.length === 0}
												<option value="">No models available</option>
											{/if}
										</select>
									</div>
								</div>
							</div>
						</div>
					{/if}

					<!-- Save Button -->
					<div class="mt-8 flex justify-end">
						<!-- <Button disabled={saving || saveDisabled} on:click={handleSave}>
							{saving ? 'Saving...' : saveDisabled ? 'Complete required fields' : 'Save Settings'}
						</Button> -->
					</div>
				</div>
			{/if}
		</div>
	</div>
</div>

<!-- API Key Modal -->
<!-- <Modal bind:show={showApiKeyModal} title="Configure {currentProvider}">
	<div class="space-y-4">
		<p class="text-sm text-gray-600">
			Enter your API key for {currentProvider}. This will be stored securely and only used for
			making requests to the provider.
		</p>

		<form
			on:submit|preventDefault={(e) => {
				const formEl = e.currentTarget as HTMLFormElement;
				const data = new FormData(formEl);
				const apiKey = data.get('apiKey');
				if (typeof apiKey === 'string') setApiKey(apiKey);
			}}
		>
			<Input
				name="apiKey"
				type="password"
				label="API Key"
				placeholder="Enter your API key"
				required
			/>

			<div class="mt-4 flex justify-end space-x-2">
				<Button variant="outline" on:click={closeApiKeyModal}>Cancel</Button>
				<Button type="submit">Save API Key</Button>
			</div>
		</form>
	</div>
</Modal> -->

<style>
	/* Custom styles if needed */
</style>
