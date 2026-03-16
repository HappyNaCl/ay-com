<script lang="ts">
  type SwitchProps = {
    value: boolean;
    onChange?: (isChecked: boolean) => void;
  };

  let { value = $bindable(), onChange }: SwitchProps = $props();

  function toggle() {
    value = !value;
    onChange?.(value);
  }
</script>

<button
  type="button"
  role="switch"
  aria-checked={value}
  aria-label="Toggle switch"
  class:checked={value}
  onclick={toggle}
  class="switch-container"
>
  <span class="switch-thumb"></span>
</button>

<style>
  :root {
    --dark: #323232;
    --white: #fefefa;
    --black: #000;
    --light: #f5f8fa;
    --border-color: #2f3336;
    --placeholder-color: #71767b;
    --primary-blue: #1d9bf0;
    --primary-blue-hover: #1a8cd8;
    --primary-blue-disabled: #0e4d77;
    --error-red: #ff4d4f;
    --progress-background: #333;
    --media-background: #202327;
    --media-remove-bg: rgba(15, 20, 25, 0.75);
    --media-remove-hover-bg: rgba(26, 36, 45, 0.9);
    --black-hover: rgba(200, 200, 200, 0.1);
    --white-hover: rgba(20, 20, 20, 0.1);
  }

  .switch-container {
    position: relative;
    display: inline-block;
    width: 44px;
    height: 24px;
    background-color: var(--placeholder-color);
    border-radius: 9999px;
    border: none;
    padding: 0;
    cursor: pointer;
    transition: background-color 0.2s ease-in-out;
    flex-shrink: 0;
  }

  .switch-container:hover {
    background-color: var(--dark);
  }

  .switch-container.checked {
    background-color: var(--primary-blue);
  }

  .switch-container.checked:hover {
    background-color: var(--primary-blue-hover);
  }

  .switch-thumb {
    position: absolute;
    top: 2px;
    left: 2px;
    width: 20px;
    height: 20px;
    background-color: var(--white);
    border-radius: 50%;
    transition: transform 0.2s ease-in-out;
  }

  .switch-container.checked .switch-thumb {
    transform: translateX(20px);
  }
</style>
