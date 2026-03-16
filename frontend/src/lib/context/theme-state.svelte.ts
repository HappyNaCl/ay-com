import { getContext, onDestroy, setContext } from "svelte";

export class ThemeState {
  isDarkTheme = $state(false);

  enableDarkTheme() {
    this.isDarkTheme = true;
    this.persistThemePreference();
  }

  enableLightTheme() {
    this.isDarkTheme = false;
    this.persistThemePreference();
  }

  toggleTheme() {
    this.isDarkTheme = !this.isDarkTheme;
    this.persistThemePreference();
  }

  private persistThemePreference() {
    if (typeof window !== "undefined") {
      localStorage.setItem("theme", this.isDarkTheme ? "dark" : "light");
    }
  }

  initialize() {
    if (typeof window !== "undefined") {
      const storedTheme = localStorage.getItem("theme");

      if (storedTheme) {
        this.isDarkTheme = storedTheme === "dark";
        if (this.isDarkTheme) {
          window.document.body.classList.toggle("dark");
        }
      } else {
        const prefersDark = window.matchMedia(
          "(prefers-color-scheme: dark)"
        ).matches;
        this.isDarkTheme = prefersDark;
        this.persistThemePreference();
      }

      const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
      const handleChange = (e: MediaQueryListEvent) => {
        if (!localStorage.getItem("theme")) {
          this.isDarkTheme = e.matches;
        }
      };

      mediaQuery.addEventListener("change", handleChange);

      onDestroy(() => {
        mediaQuery.removeEventListener("change", handleChange);
      });
    }
  }
}

const THEME_KEY = Symbol("THEME");

export function setThemeState() {
  const themeState = new ThemeState();
  themeState.initialize();
  return setContext(THEME_KEY, themeState);
}

export function getThemeState() {
  return getContext<ReturnType<typeof setThemeState>>(THEME_KEY);
}
