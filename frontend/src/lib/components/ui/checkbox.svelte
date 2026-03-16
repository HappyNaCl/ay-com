<script lang="ts">
  type Props = {
    value: boolean;
    label: string;
    id: string;
  };

  let { value = $bindable(), label, id }: Props = $props();
</script>

<div class="checkbox-wrapper">
  <input type="checkbox" {id} />
  <label for={id}>{label}</label>
</div>

<style>
  .checkbox-wrapper {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-family: sans-serif;
  }

  .checkbox-wrapper input[type="checkbox"] {
    appearance: none;
    width: 20px;
    height: 20px;
    border: 2px solid black;
    background-color: white;
    cursor: pointer;
    position: relative;
    transition: all 0.2s ease;
  }

  .checkbox-wrapper input[type="checkbox"]:checked {
    background-color: black;
  }

  .checkbox-wrapper input[type="checkbox"]::after {
    content: "";
    position: absolute;
    left: 6px;
    width: 6px;
    height: 12px;
    border: solid white;
    border-width: 0 2px 2px 0;
    transform: rotate(45deg);
    opacity: 0;
    transition: opacity 0.2s ease;
  }

  .checkbox-wrapper input[type="checkbox"]:checked::after {
    opacity: 1;
  }

  .checkbox-wrapper label {
    cursor: pointer;
    color: var(--white);
    font-size: 1rem;
  }
</style>
