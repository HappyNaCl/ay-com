<script lang="ts">
  import ChatroomList from "../components/chat/ChatroomList.svelte";
  import LeftBar from "../components/ui/left-bar.svelte";
  import { isAuth } from "../utils/auth";

  isAuth();
</script>

<main class="main-layout">
  <LeftBar />
  <div class="content short-content">
    <div class="chat-app-container">
      <ChatroomList />
      <div class="no-chatroom-selected">
        <p>Select a chatroom to start messaging.</p>
      </div>
    </div>
  </div>
</main>

<style>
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
    min-height: fit-content;
    border-left: 1px solid var(--light);
    border-right: 1px solid var(--light);
  }

  .short-content {
    height: 100vh;
    min-height: 100vh;
    display: flex;
  }

  .chat-app-container {
    display: flex;
    width: 100%;
    height: 100%;
    background-color: var(--dark);
    overflow: hidden;
  }

  .no-chatroom-selected {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    color: var(--light);
    font-size: 1.1em;
    height: 100%;
    padding: 20px;
    background-color: var(--dark);
  }
</style>
