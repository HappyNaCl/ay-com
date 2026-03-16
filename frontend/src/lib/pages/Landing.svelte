<script lang="ts">
  import DarkLogo from "../assets/logo/dark.png";
  import LightLogo from "../assets/logo/light.png";
  import GoogleLogo from "../assets/GoogleLogo.png";
  import { getThemeState } from "../context/theme-state.svelte";
  import Separator from "../components/ui/separator.svelte";
  import { Link } from "svelte-routing";
  import { isUnauth } from "../utils/auth";

  isUnauth();

  const themeState = getThemeState();
  let currentLogo = $state(DarkLogo);
  $effect(() => {
    if (themeState.isDarkTheme) {
      currentLogo = LightLogo;
    } else {
      currentLogo = DarkLogo;
    }
  });
</script>

<main class="landing-page">
  <div>
    <img class="landing-logo" src={currentLogo} alt="logo" />
  </div>
  <div class="landing-page-content">
    <p class="tagline">
      Welcome to AY — the everything app.<br />
      Join conversations, explore trends, and connect with your world.
    </p>
    <div class="content-container">
      <h1>Join today.</h1>
      <button type="button" class="google-button">
        <img src={GoogleLogo} alt="" />
        Login with Google
      </button>
      <Separator text="OR" />
      <Link class="register-button" to="/auth/register">Create Account</Link>
      <footer>&copy; 2024 X Corp. All rights reserved.</footer>

      <Link class="login-button" to="/auth/login">Login</Link>
    </div>
  </div>
</main>

<style>
  .landing-page {
    position: absolute;
    display: flex;
    flex-direction: row;
    align-items: center;
    justify-content: center;
    text-align: center;
    height: 100%;
    width: 100%;
    overflow: hidden;
    top: 0;
    left: 0;
  }

  .content-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 1rem;
    width: 100%;
    padding: 0 4rem;
  }

  .landing-page-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 3rem;
  }

  .landing-logo {
    width: 30rem;
    height: auto;
    margin-bottom: 2rem;
  }

  .tagline {
    font-size: 1.2rem;
    color: var(--light);
    margin-bottom: 2rem;
    max-width: 500px;
    line-height: 1.5;
  }

  .google-button {
    font-size: 1.2rem;
    background-color: #fff;
    border-radius: 24px;
    border: 1px solid #f0f0f0;
    padding: 0.5rem 0;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 2rem;
    width: 100%;
    margin: 0 auto;
  }

  .google-button:hover {
    cursor: pointer;
    background-color: #f0f0f0;
  }

  .google-button > img {
    max-width: 2rem;
  }

  footer {
    font-size: 0.875rem;
    color: #555;
  }

  @media (max-width: 768px) {
    .landing-page {
      flex-direction: column;
      justify-content: flex-start;
      padding: 1rem;
    }

    .content-container {
      padding: 0 1rem;
    }

    .landing-logo {
      width: 20rem;
    }

    .tagline {
      font-size: 1rem;
    }

    .google-button {
      width: 80%;
    }
  }

  @media (max-width: 480px) {
    .landing-logo {
      width: 15rem;
    }
  }
</style>
