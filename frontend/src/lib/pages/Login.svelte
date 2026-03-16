<script lang="ts">
  import Button from "../components/ui/button.svelte";
  import Card from "../components/ui/card.svelte";
  import Input from "../components/ui/input.svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import GoogleLogo from "../assets/GoogleLogo.png";
  import { Link, navigate } from "svelte-routing";
  import { X } from "lucide-svelte";
  import axios from "axios";
  import api from "../utils/axios";
  import { authStore } from "../stores/authStore";
  import { isUnauth } from "../utils/auth";
  import GoogleRecaptcha from "../components/ui/google-recaptcha.svelte";

  const formData = $state({
    email: "",
    password: "",
    recaptcha: false,
  });

  const formErrors = $state({
    email: false,
    password: false,
  });

  const toastState = getToastState();

  isUnauth();

  async function handleSubmit() {
    if (!formData.email) {
      toastState.add({
        title: "Error",
        message: "email is required",
        type: "error",
      });
      formErrors.email = true;
      return;
    }

    if (!formData.password) {
      toastState.add({
        title: "Error",
        message: "Password is required",
        type: "error",
      });
      formErrors.password = true;
      return;
    }

    if (!formData.recaptcha) {
      toastState.add({
        title: "Error",
        message: "Please verify that you are not a robot",
        type: "error",
      });
      return;
    }

    try {
      const fd = new FormData();
      fd.append("email", formData.email);
      fd.append("password", formData.password);
      const res = await api.post("/auth/login", fd, {
        withCredentials: true,
      });

      if (res.status === 200) {
        const accessToken = res.data.accessToken;

        authStore.setAccessToken(accessToken);
        const me = await api.get("/auth/me", {
          withCredentials: true,
        });

        const user = me.data.data;
        authStore.login(accessToken, user);

        toastState.add({
          title: "Success",
          message: "Login successful",
          type: "success",
        });

        navigate("/home");
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message: error.response?.data?.error || "An unknown error occurred.",
          type: "error",
        });
      }
    }
  }
</script>

<main>
  <Card width={25} height={35}>
    <Link class="close-button" to="/"><X /></Link>
    <div class="form">
      <div class="form-header">
        <span class="form-header-text">Login</span>
      </div>
      <hr class="separator" />
      <div class="form-body">
        <form
          onsubmit={(e) => {
            e.preventDefault();
            handleSubmit();
          }}
        >
          <Input
            bind:value={formData.email}
            bind:error={formErrors.email}
            placeholder="Enter your email"
            label="Email"
            id="email"
          />
          <Input
            bind:value={formData.password}
            bind:error={formErrors.password}
            placeholder="Enter your password"
            label="Password"
            id="password"
            type="password"
          />
          <GoogleRecaptcha bind:value={formData.recaptcha} />
          <button type="button" class="google-button">
            <img src={GoogleLogo} alt="" />
            Login with Google
          </button>
          <Link class="forgot-link" to="/auth/reset-password"
            >Forgot Password?</Link
          >
          <Button className="mt-auto" type="submit">Login</Button>
        </form>
      </div>
    </div>
  </Card>
</main>

<style>
  main {
    display: flex;
    justify-content: center;
    align-items: center;
    overflow-y: hidden;
    min-height: 100dvh;
    min-width: 100%;
    width: fit-content;
    height: fit-content;
    backdrop-filter: blur(0.5rem);
  }

  .form {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 0 2rem;
    gap: 0.5rem;
    height: 100%;
  }

  .form-header {
    display: flex;
    justify-content: center;
    padding: 0.5rem 0;
  }

  .form-header-text {
    font-weight: 800;
    font-size: 2rem;
  }

  .form-body {
    flex-grow: 1;
    width: 100%;
    padding: 2rem 0;
  }

  .form-body > form {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 0.25rem;
    height: 100%;
  }

  .separator {
    border: 1px solid var(--white);
    width: 100%;
  }

  .google-button {
    font-size: 1.2rem;
    background-color: #fff;
    border-radius: 24px;
    border: 4px solid #f0f0f0;
    padding: 1rem 0.5rem;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 2rem;
    margin: auto 0 0 0;
  }

  .google-button:hover {
    cursor: pointer;
    background-color: #f0f0f0;
  }

  .google-button > img {
    max-width: 2rem;
  }
</style>
