<script lang="ts">
  export let show: boolean = false;
  export let title: string = '';
  export let closeOnBackdrop: boolean = true;

  // Use callback prop instead of deprecated dispatcher
  export let onClose: (() => void) | undefined;

  function close() {
    show = false;
    onClose?.();
  }

  function backdropClick(e: MouseEvent) {
    if (!closeOnBackdrop) return;
    if (e.target === e.currentTarget) {
      close();
    }
  }
</script>

{#if show}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center"
    role="dialog"
    aria-modal="true"
    on:click={backdropClick}
    on:keydown={(e) => {
      if (e.key === 'Escape') close();
    }}
    tabindex="0"
  >
    <div class="absolute inset-0 bg-black/50"></div>

    <div class="relative z-10 w-full max-w-lg rounded-lg bg-white shadow-lg">
      <div class="flex items-center justify-between border-b px-4 py-3">
        <h3 class="text-lg font-semibold">{title}</h3>
        <button
          class="rounded p-1 text-gray-500 hover:bg-gray-100 hover:text-gray-700"
          aria-label="Close"
          on:click={close}
          type="button"
        >
          ✕
        </button>
      </div>

      <div class="p-4">
        <slot />
      </div>
    </div>
  </div>
{/if}

<style>
  .fixed { position: fixed; }
</style>