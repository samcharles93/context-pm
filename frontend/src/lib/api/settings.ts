import { apiClient } from './client';

export interface UserSettings {
	id: string;
	llm_providers: Record<string, string>;
	default_provider: string;
	default_model: string;
	ollama_base_url?: string;
	created_at: string;
	updated_at: string;
}

export interface ProviderInfo {
	name: string;
	is_available: boolean;
	supported_models?: string[];
	requires_api_key: boolean;
	config_fields?: string[];
}

export interface UpdateSettingsRequest {
	llm_providers: Record<string, string>;
	default_provider: string;
	default_model: string;
	ollama_base_url?: string;
}

export interface ProviderTestResult {
	provider: string;
	available: boolean;
	models: string[];
}

export async function getSettings(): Promise<UserSettings> {
	const response = await apiClient.get<UserSettings>('/api/v1/settings');
	if (!response.success) {
		throw new Error(response.error || 'Failed to get settings');
	}
	return response.data!;
}

export async function updateSettings(settings: UpdateSettingsRequest): Promise<UserSettings> {
	const response = await apiClient.put<UserSettings>('/api/v1/settings', settings);
	if (!response.success) {
		throw new Error(response.error || 'Failed to update settings');
	}
	return response.data!;
}

export async function getProviders(): Promise<ProviderInfo[]> {
	const response = await apiClient.get<ProviderInfo[]>('/api/v1/settings/providers');
	if (!response.success) {
		throw new Error(response.error || 'Failed to get providers');
	}
	return response.data!;
}

export async function testProvider(providerName: string): Promise<ProviderTestResult> {
	const response = await apiClient.get<ProviderTestResult>(`/api/v1/settings/providers/${providerName}/test`);
	if (!response.success) {
		throw new Error(response.error || 'Failed to test provider');
	}
	return response.data!;
}

/**
 * Determine if settings are ready for analysis and general app use.
 * Criteria:
 * - default_provider is set
 * - if default_provider is 'ollama': ollama_base_url is provided
 * - if default_provider requires api key: llm_providers[default_provider] exists
 * - default_model is set and included in testResults for the default provider
 */
export function isSettingsReady(
	settings: UserSettings | null | undefined,
	testResults: Record<string, { available: boolean; models: string[] }>
): boolean {
	if (!settings) return false;

	const provider = settings.default_provider;
	if (!provider) return false;

	// Provider-specific credential checks
	if (provider === 'ollama') {
		if (!settings.ollama_base_url || settings.ollama_base_url.trim() === '') return false;
	} else {
		const key = settings.llm_providers?.[provider];
		if (!key || key.trim() === '') return false;
	}

	// Model check
	if (!settings.default_model || settings.default_model.trim() === '') return false;

	const result = testResults[provider];
	if (!result || !result.available) return false;

	// Ensure chosen model is available
	return Array.isArray(result.models) && result.models.includes(settings.default_model);
}