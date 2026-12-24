<script lang="ts">
  interface Props {
    label: string;
    unit?: string;
    display: string;
    min?: number;
    max: number;
    step?: number;
    value: number;
  }

  let { label, unit, display, min = 0, max, step = 1, value = $bindable() }: Props = $props();
</script>

<label class="slider block">
  <span class="flex justify-between">
    <span>{label}{#if unit} <small>{unit}</small>{/if}</span>
    <b>{display}</b>
  </span>
  <input type="range" {min} {max} {step} bind:value aria-valuetext={display}
    style:--fill={((value - min) / (max - min)) * 100 + '%'} />
</label>
