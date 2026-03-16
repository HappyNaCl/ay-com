<script lang="ts">
  import type { ComponentType } from "svelte";
  import {
    Users,
    Mail,
    Inbox,
    Star,
    Flag,
    Tag,
    Library,
    Settings,
    Home,
    Menu,
    X,
  } from "lucide-svelte";
  import { navigate } from "svelte-routing";
  import { isAdmin } from "../utils/auth";
  import CredentialList from "../components/admin/credential-list.svelte";
  import UserReportsList from "../components/admin/user-reports-list.svelte";
  import PremiumRequestList from "../components/admin/premium-request-list.svelte";
  import ThreadCategoryList from "../components/admin/thread-category-list.svelte";
  import NewsletterForm from "../components/admin/newsletter-form.svelte";
  import CommunityCategoryList from "../components/admin/community-category-list.svelte";
  import CommunityRequestList from "../components/admin/community-request-list.svelte";

  interface Tab {
    id: string;
    label: string;
    icon: ComponentType;
  }

  isAdmin();

  const tabs: Tab[] = [
    { id: "users", label: "Users", icon: Users },
    { id: "newsletter", label: "Newsletter", icon: Mail },
    { id: "community-request", label: "Community Request", icon: Inbox },
    { id: "premium-request", label: "Premium Request", icon: Star },
    { id: "report-request", label: "Report Request", icon: Flag },
    { id: "thread-category", label: "Thread Category", icon: Tag },
    { id: "community-category", label: "Community Category", icon: Library },
  ];

  let activeTab = $state<string>(tabs[0].id);
  let isSidebarOpen = $state<boolean>(false);

  function handleNavClick(tabId: string): void {
    activeTab = tabId;
    isSidebarOpen = false;
  }

  function handleHomeClick(): void {
    navigate("/home");
    isSidebarOpen = false;
  }

  function toggleSidebar(): void {
    isSidebarOpen = !isSidebarOpen;
  }
</script>

<div class="admin-layout">
  {#if isSidebarOpen}
    <button
      class="sidebar-backdrop"
      onclick={toggleSidebar}
      onkeydown={toggleSidebar}
      type="button"
      tabindex="0"
    >
      >
    </button>
  {/if}

  <aside class="sidebar" class:open={isSidebarOpen}>
    <div class="sidebar-header">
      <Settings size={24} />
      <h1>Admin Panel</h1>
      <button
        type="button"
        class="close-sidebar-btn"
        onclick={toggleSidebar}
        aria-label="Close menu"
      >
        <X size={24} />
      </button>
    </div>
    <nav class="sidebar-nav">
      {#each tabs as tab (tab.id)}
        <button
          type="button"
          class="nav-item"
          class:active={activeTab === tab.id}
          onclick={() => handleNavClick(tab.id)}
        >
          <tab.icon size={20} strokeWidth={2} />
          <span>{tab.label}</span>
        </button>
      {/each}
      <button type="button" class="nav-item" onclick={handleHomeClick}>
        <Home size={20} strokeWidth={2} />
        <span>Back to Home</span>
      </button>
    </nav>
  </aside>

  <main class="main-content">
    <header class="main-header">
      <button
        type="button"
        class="menu-toggle"
        onclick={toggleSidebar}
        aria-label="Open menu"
      >
        <Menu size={24} />
      </button>
      {#if activeTab === "users"}
        <h1>Users Management</h1>
      {:else if activeTab === "newsletter"}
        <h1>Newsletter Management</h1>
      {:else if activeTab === "community-request"}
        <h1>Community Requests</h1>
      {:else if activeTab === "premium-request"}
        <h1>Premium Requests</h1>
      {:else if activeTab === "report-request"}
        <h1>Report Request</h1>
      {:else if activeTab === "thread-category"}
        <h1>Thread Categories</h1>
      {:else if activeTab === "community-category"}
        <h1>Community Categories</h1>
      {/if}
    </header>

    <div class="content-area">
      {#if activeTab === "users"}
        <CredentialList />
      {:else if activeTab === "newsletter"}
        <NewsletterForm />
      {:else if activeTab === "community-request"}
        <CommunityRequestList />
      {:else if activeTab === "premium-request"}
        <PremiumRequestList />
      {:else if activeTab === "report-request"}
        <UserReportsList />
      {:else if activeTab === "thread-category"}
        <ThreadCategoryList />
      {:else if activeTab === "community-category"}
        <CommunityCategoryList />
      {/if}
    </div>
  </main>
</div>

<style>
  .admin-layout {
    display: flex;
    position: relative;
    height: 100vh;
    width: 100vw;
    overflow: hidden;
    background-color: var(--black);
  }

  .sidebar {
    position: fixed;
    top: 0;
    left: 0;
    z-index: 1000;
    width: 280px;
    height: 100%;
    background-color: var(--dark);
    border-right: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    padding: 1rem;
    box-sizing: border-box;
    transform: translateX(-100%);
    transition: transform 0.3s ease-in-out;
  }

  .sidebar.open {
    transform: translateX(0);
  }

  .sidebar-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.5);
    z-index: 999;
  }

  .sidebar-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem 0.5rem;
    margin-bottom: 1rem;
    color: var(--primary-blue);
  }

  .sidebar-header h1 {
    flex-grow: 1;
    font-size: 1.25rem;
    font-weight: 700;
    margin: 0;
    color: var(--light);
  }

  .close-sidebar-btn {
    display: flex;
    background: none;
    border: none;
    color: var(--light);
    cursor: pointer;
    padding: 0.25rem;
    border-radius: 50%;
  }
  .close-sidebar-btn:hover {
    background-color: var(--white-hover);
  }

  .sidebar-nav {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .nav-item {
    display: flex;
    align-items: center;
    gap: 1rem;
    width: 100%;
    padding: 0.8rem 1rem;
    border-radius: 9999px;
    background: none;
    border: none;
    color: var(--light);
    font-size: 1rem;
    font-weight: 500;
    text-align: left;
    cursor: pointer;
    transition:
      background-color 0.2s ease,
      color 0.2s ease;
  }

  .nav-item:hover {
    background-color: var(--black-hover);
  }

  .nav-item.active {
    background-color: var(--primary-blue);
    color: var(--white);
    font-weight: 700;
  }

  .nav-item.active:hover {
    background-color: var(--primary-blue-hover);
  }

  .nav-item span {
    flex: 1;
  }

  .main-content {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow-y: auto;
  }

  .main-header {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 1rem 1.5rem;
    background-color: var(--dark);
    border-bottom: 1px solid var(--border-color);
  }

  .main-header h1 {
    margin: 0;
    color: var(--light);
    font-size: 1.5rem;
    font-weight: 700;
  }

  .menu-toggle {
    display: flex;
    background: none;
    border: none;
    color: var(--light);
    cursor: pointer;
  }

  .content-area {
    flex-grow: 1;
    padding: 1.5rem;
  }

  @media (min-width: 992px) {
    .sidebar {
      position: static;
      transform: translateX(0);
      flex-shrink: 0;
    }

    .main-content {
      width: auto;
      flex-grow: 1;
    }

    .main-header {
      padding: 2rem 3rem;
    }

    .content-area {
      padding: 2rem 3rem;
    }

    .menu-toggle,
    .close-sidebar-btn,
    .sidebar-backdrop {
      display: none;
    }
  }
</style>
