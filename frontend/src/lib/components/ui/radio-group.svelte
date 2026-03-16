<script lang="ts">
  type Props = {
    value: number | string;
    options: { value: number | string; label: string }[];
    label?: string;
    horizontal?: boolean;
  };

  let {
    value = $bindable(),
    options,
    label,
    horizontal = false,
  }: Props = $props();
</script>

<fieldset class={"radio-group " + (horizontal ? "row" : "column")}>
  <legend>{label}</legend>
  {#each options as option (option.value)}
    <label class="radio-option">
      <input type="radio" bind:group={value} value={option.value} />
      {option.label}
    </label>
  {/each}
</fieldset>

<style>
  .radio-group {
    border: none;
    padding: 0;
    margin: 0;
    display: flex;
    flex-direction: row;
    gap: 1rem;
    padding: 0.5rem 0;
    height: fit-content;
  }

  .radio-group > legend {
    font-weight: semibold;
    margin-bottom: 0.5rem;
  }

  .radio-option {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    cursor: pointer;
    font-size: 1rem;
  }

  .row {
    flex-direction: row;
  }

  .column {
    flex-direction: column;
  }

  input[type="radio"] {
    accent-color: #0070f3; /* optional: style the radio color */
  }
</style>
