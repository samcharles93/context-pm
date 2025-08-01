<script lang="ts">
  export let type: 'button' | 'submit' | 'reset' = 'button';
  export let variant: 'primary' | 'outline' | 'ghost' = 'primary';
  export let size: 'sm' | 'md' | 'lg' = 'md';
  export let disabled: boolean = false;
  export let className: string = '';

  $: base =
    'inline-flex items-center justify-center rounded-md font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2';
  $: sizeCls =
    size === 'sm'
      ? 'px-3 py-1.5 text-sm'
      : size === 'lg'
        ? 'px-5 py-3 text-base'
        : 'px-4 py-2 text-sm';
  $: variantCls =
    variant === 'outline'
      ? 'border border-gray-300 bg-white text-gray-900 hover:bg-gray-50 focus:ring-blue-500'
      : variant === 'ghost'
        ? 'bg-transparent text-gray-700 hover:bg-gray-100 focus:ring-blue-500'
        : 'bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500';
  $: disabledCls = disabled ? 'opacity-50 pointer-events-none' : '';
</script>

<button
  type={type}
  class="{base} {sizeCls} {variantCls} {disabledCls} {className}"
  {disabled}
>
  <slot />
</button>