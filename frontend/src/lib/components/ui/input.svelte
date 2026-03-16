<script lang="ts">
  type Props = {
    value: string | number | undefined;
    placeholder?: string;
    type?: string;
    label?: string;
    id: string;
    error?: boolean;
  };

  let {
    value = $bindable(),
    placeholder,
    type = "text",
    label,
    id,
    error = $bindable(),
  }: Props = $props();
</script>

<div>
  <label class="title" class:error for={id}>{label}</label>
  <input {type} {id} bind:value {placeholder} class:error-input={error} />
</div>

<style>
  div {
    display: flex;
    flex-direction: column;
    padding: 0.8rem 0;
    width: 100%;
    gap: 0.25rem;
  }

  input {
    padding: 0.5rem;
    border-radius: 4px;
    border: 2px solid var(--light);
  }

  .title {
    font-size: 1.25rem;
    line-height: 1.25rem;
    color: var(--white);
  }

  .error-input {
    border: 2px solid red;
  }

  input:focus::placeholder {
    color: transparent;
  }

  .error-input::placeholder {
    color: red;
  }

  input:focus {
    outline: none;
    /* border: 2px solid darkslateblue; */
  }

  .error {
    color: red;
  }
</style>
