<script lang="ts">
  let {
    width = '100%',
    height = '14px',
    radius = '4px',
  }: { width?: string; height?: string; radius?: string } = $props()
</script>

<div
  class="skeleton"
  style:width
  style:height
  style:border-radius={radius}
  aria-hidden="true"
></div>

<style>
  .skeleton {
    background: linear-gradient(
      90deg,
      var(--surface-3) 25%,
      color-mix(in srgb, var(--surface-3) 55%, var(--surface)) 37%,
      var(--surface-3) 63%
    );
    background-size: 400% 100%;
    animation: shimmer 1.4s ease infinite;
  }
  @keyframes shimmer {
    from {
      background-position: 100% 50%;
    }
    to {
      background-position: 0 50%;
    }
  }
</style>
