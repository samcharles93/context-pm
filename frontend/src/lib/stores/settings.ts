import { writable } from 'svelte/store';
import {
  getSettings,
  updateSettings,
  getProviders,
  testProvider,
  type UserSettings,
  type ProviderInfo,
  type UpdateSettingsRequest
} from '$lib/api/settings';

interface TestEntry {
  available: boolean;
  models: string[];
  error?: string;
}
interface TestMap {
  [provider: string]: TestEntry;
}

function createSettingsStore() {
  const settings = writable<UserSettings | null>(null);
  const providers = writable<ProviderInfo[] | null>(null);
  const testResults = writable<TestMap>({});
  const loading = writable(false);
  const error = writable<string | null>(null);

  async function load() {
    loading.set(true);
    error.set(null);
    try {
      const [s, p] = await Promise.all([
        getSettings().catch(() => null),
        getProviders()
      ]);
      settings.set(s);
      providers.set(p);

      // Test all providers for richer UX
      const results: TestMap = {};
      for (const prov of p) {
        try {
          const res = await testProvider(prov.name);
          results[prov.name] = { available: res.available, models: res.models };
        } catch (e) {
          results[prov.name] = {
            available: false,
            models: [],
            error: e instanceof Error ? e.message : 'Test failed'
          };
        }
      }
      testResults.set(results);
    } catch (e) {
      error.set(e instanceof Error ? e.message : 'Failed to load settings');
    } finally {
      loading.set(false);
    }
  }

  async function save(update: UpdateSettingsRequest) {
    loading.set(true);
    error.set(null);
    try {
      const s = await updateSettings(update);
      settings.set(s);

      // refresh tests for selected default provider
      if (s.default_provider) {
        try {
          const res = await testProvider(s.default_provider);
          testResults.update((prev) => ({
            ...prev,
            [s.default_provider]: { available: res.available, models: res.models }
          }));
        } catch (e) {
          testResults.update((prev) => ({
            ...prev,
            [s.default_provider]: {
              available: false,
              models: [],
              error: e instanceof Error ? e.message : 'Test failed'
            }
          }));
        }
      }
      return s;
    } catch (e) {
      error.set(e instanceof Error ? e.message : 'Failed to save settings');
      throw e;
    } finally {
      loading.set(false);
    }
  }

  return {
    settings,
    providers,
    testResults,
    loading,
    error,
    load,
    save
  };
}

export const settingsStore = createSettingsStore();