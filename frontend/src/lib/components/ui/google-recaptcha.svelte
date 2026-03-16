<script module lang="ts">
  declare global {
    interface Window {
      grecaptcha: {
        execute: (
          siteKey: string,
          options: { action: string },
        ) => Promise<string>;
        ready: (cb: () => void) => void;
      };
    }
  }
</script>

<script>
  import axios from "axios";
  import { getToastState } from "../../context/toast-state.svelte";

  const siteKey = import.meta.env.VITE_CAPTCHA_SITE_KEY;
  const site = `https://www.google.com/recaptcha/api.js?render=${siteKey}`;

  const toastState = getToastState();

  let buttonDisabled = $state(false);

  function onClick(e: MouseEvent) {
    e.preventDefault();
    window.grecaptcha.ready(function () {
      window.grecaptcha
        .execute(siteKey, { action: "submit" })
        .then(async function (token) {
          const formData = new FormData();
          formData.append("token", token);

          try {
            const res = await axios.post(
              `${import.meta.env.VITE_API_URL}/auth/recaptcha`,
              formData,
            );
            if (res.data.success) {
              buttonDisabled = true;
              value = true;
            }
          } catch (error) {
            toastState.add({
              title: "ReCAPTCHA Error",
              type: "error",
              message: "" + error,
            });
          }
        });
    });
  }

  type Props = {
    value: boolean;
  };

  let { value = $bindable() }: Props = $props();
</script>

<svelte:head>
  <script src={site}></script>
</svelte:head>
<button
  disabled={buttonDisabled}
  type="submit"
  class="g-recaptcha recaptcha-button"
  data-sitekey={siteKey}
  data-action="submit"
  onclick={onClick}
>
  <div class="logo-area">
    <img
      src="https://www.gstatic.com/recaptcha/api2/logo_48.png"
      alt="reCAPTCHA logo"
    />
  </div>
  <div class="checkbox-area">
    <div class="fake-checkbox"></div>
    <span class="text">I'm not a robot</span>
  </div>
</button>

<style>
  .recaptcha-button {
    display: inline-flex;
    gap: 2rem;
    align-items: center;
    justify-content: center;
    padding: 0.4rem 1.5rem;
    background-color: #1a73e8;
    color: white;
    font-weight: 600;
    font-size: 1rem;
    border: none;
    border-radius: 8px;
    cursor: pointer;
    transition:
      background-color 0.2s,
      transform 0.1s;
  }

  .recaptcha-button:hover {
    background-color: #1669c1;
  }

  .recaptcha-button:active {
    transform: scale(0.98);
  }

  .recaptcha-button:disabled {
    background-color: #cccccc;
    cursor: not-allowed;
  }
</style>
