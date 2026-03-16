<script lang="ts">
  import { Router, Route } from "svelte-routing";
  import { setToastState } from "./lib/context/toast-state.svelte";
  import Toaster from "./lib/components/ui/toaster.svelte";
  import Login from "./lib/pages/Login.svelte";
  import Register from "./lib/pages/Register.svelte";
  import DarkModeToggle from "./lib/components/ui/dark-mode-toggle.svelte";
  import Landing from "./lib/pages/Landing.svelte";
  import { setThemeState } from "./lib/context/theme-state.svelte";
  import AuthProvider from "./lib/components/provider/AuthProvider.svelte";
  import Home from "./lib/pages/Home.svelte";
  import Forgotten from "./lib/pages/Forgotten.svelte";
  import LeftBar from "./lib/components/ui/left-bar.svelte";
  import RightBar from "./lib/components/ui/right-bar.svelte";
  import Playground from "./lib/pages/Playground.svelte";
  import ThreadDetail from "./lib/pages/ThreadDetail.svelte";
  import Profile from "./lib/pages/Profile.svelte";
  import Notification from "./lib/pages/Notification.svelte";
  import Bookmark from "./lib/pages/Bookmark.svelte";
  import Messages from "./lib/pages/Messages.svelte";
  import MessageNo from "./lib/pages/MessageNo.svelte";
  import Explore from "./lib/pages/Explore.svelte";
  import TagsExplore from "./lib/pages/TagsExplore.svelte";
  import SearchExplore from "./lib/pages/SearchExplore.svelte";
  import Premium from "./lib/pages/Premium.svelte";
  import Admin from "./lib/pages/Admin.svelte";
  import Community from "./lib/pages/Community.svelte";
  import CreateCommunity from "./lib/pages/CreateCommunity.svelte";
  import CommunityDetail from "./lib/pages/CommunityDetail.svelte";
  import Settings from "./lib/pages/Settings.svelte";

  setToastState();
  setThemeState();
  const url = $state("");
</script>

<Router {url}>
  <AuthProvider>
    <Route path="/" exact>
      <Landing />
    </Route>
    <Route path="auth/reset-password"><Forgotten /></Route>
    <Route path="auth/login"><Login /></Route>
    <Route path="auth/register"><Register /></Route>
    <Route path="home">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Home />
        </div>
        <RightBar />
      </main>
    </Route>
    <Route path=":username/status/:threadId" let:params>
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <ThreadDetail id={params.threadId} />
        </div>
        <RightBar />
      </main>
    </Route>
    <Route path="/profile/:userId" let:params>
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Profile id={params.userId} />
        </div>
        <RightBar />
      </main>
    </Route>
    <Route path="/notification/:userId" let:params>
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Notification id={params.userId} />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/bookmark">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Bookmark />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/message">
      <MessageNo />
    </Route>

    <Route path="/message/:chatroomId" let:params>
      <Messages chatroomId={params.chatroomId} />
    </Route>

    <Route path="/explore">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Explore />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/explore/tags/:tag" let:params>
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <TagsExplore tag={params.tag} />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/explore/search">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <SearchExplore />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/premium">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Premium />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/community">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Community />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/community/:id" let:params>
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <CommunityDetail id={params.id} />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/community/create">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <CreateCommunity />
        </div>
        <RightBar />
      </main>
    </Route>

    <Route path="/settings">
      <main class="main-layout">
        <LeftBar />
        <div class="content">
          <Settings />
        </div>
      </main>
    </Route>

    <Route path="/admin">
      <main>
        <Admin />
      </main>
    </Route>

    <Toaster />
    <DarkModeToggle />
  </AuthProvider>

  <Route path="playground">
    <main><Playground /></main>
  </Route>
</Router>

<style>
  main {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
  }

  .main-layout {
    display: flex;
    flex-direction: row;
    align-items: flex-start;
    justify-content: center;
    min-height: 100vh;
    height: fit-content;
    background-color: var(--black);
    padding: 0 8rem;
  }

  @media (max-width: 767px) {
    .main-layout {
      overflow-y: auto;
    }

    .main-layout {
      padding: 0 1rem;
    }
  }

  @media (max-width: 1320px) {
    .main-layout {
      padding: 0 1rem;
    }
  }

  .content {
    flex: 1;
    border-left: 1px solid var(--light);
    border-right: 1px solid var(--light);
    min-height: 100vh;
  }

  :global(body) {
    background: var(--black);
    color: var(--white);

    --black-hover: rgba(20, 20, 20, 0.1);
    --white-hover: rgba(255, 255, 255, 0.1);
  }

  :global(body.dark) {
    --white: #202020;
    --black: #f0efe7;
    --dark: #fbf9fa;
    --light: #323232;
    --black-hover: rgba(255, 255, 255, 0.1);
    --white-hover: rgba(20, 20, 20, 0.1);
  }
</style>
