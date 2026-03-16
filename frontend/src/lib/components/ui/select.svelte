<script lang="ts">
  type Props = {
    options: Array<{ value: string | number; label: string }>;
    value: string | number;
    placeholder?: string;
    id?: string;
    initialValue?: string | number;
  };

  let {
    options,
    value = $bindable(),
    placeholder = "Select a value...",
    id = $bindable(),
    initialValue = $bindable(),
  }: Props = $props();
</script>

<select bind:value {id} class="custom-select">
  <option value={initialValue} disabled>{placeholder}</option>
  {#each options as option (option.value)}
    <option value={option.value}>{option.label}</option>
  {/each}
</select>

<style>
  .custom-select {
    appearance: none;
    background-color: #fafafa;
    border: 2px solid var(--white);
    padding: 0.5rem 2.5rem 0.5rem 0.75rem;
    font-size: 1rem;
    border-radius: 0.5rem;
    color: #333;
    outline: none;
    background-image: url('data:image/svg+xml;charset=UTF-8,<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" fill="gray" viewBox="0 0 20 20"><path d="M7 7l3-3 3 3m0 6l-3 3-3-3"/></svg>');
    background-repeat: no-repeat;
    background-position: right 0.75rem center;
    background-size: 1rem;
    transition:
      border-color 0.3s,
      box-shadow 0.3s;
    width: 100%;
    box-sizing: border-box;
  }

  .custom-select:hover {
    border-color: #888;
  }

  .custom-select:focus {
    border-color: #555;
    box-shadow: 0 0 0 2px rgba(0, 0, 0, 0.1);
  }
</style>
