<script lang="ts">
  import api from "../../utils/axios";
  import axios from "axios";
  import type { Profile } from "../../../interfaces/profile";
  import { authStore } from "../../stores/authStore";
  import Modal from "./modal.svelte";
  import {
    AtSign,
    CalendarDays,
    Check,
    Flag,
    Image,
    Lock,
    User,
    Users,
    X,
  } from "lucide-svelte";
  import { getToastState } from "../../context/toast-state.svelte";
  import FollowButton from "./follow-button.svelte";
  import ReportForm from "./report-form.svelte";

  type Props = {
    id: string;
    username: string | undefined;
  };

  let { id, username = $bindable() }: Props = $props();
  let profile = $state<Profile>();
  let isOwnProfile = $derived(authStore.getUserId() === id);
  let showAvatar = $state(false);
  let showEdit = $state(false);
  let showReport = $state(false);

  const toastState = getToastState();

  $effect(() => {
    fetchUserData(id);
  });

  function formatUnixDate(unixTime: number | undefined): string {
    if (!unixTime) {
      return "";
    }
    const date = new Date(unixTime * 1000); // Convert seconds to milliseconds
    const options: Intl.DateTimeFormatOptions = {
      year: "numeric",
      month: "long",
      day: "numeric",
    };
    return date.toLocaleDateString("en-US", options);
  }

  function formatUnixDateWithoutYear(unixTime: number | undefined): string {
    if (!unixTime) return "";
    const date = new Date(unixTime * 1000); // Convert seconds to milliseconds
    const options: Intl.DateTimeFormatOptions = {
      month: "long",
      day: "numeric",
    };
    return date.toLocaleDateString("en-US", options);
  }

  async function fetchUserData(userId: string) {
    try {
      const res = await api.get(`/profile/${userId}`);
      if (res.status === 200) {
        profile = res.data.data;
        username = profile?.username;
        editInputs.name = profile?.name || "";
        editInputs.username = profile?.username || "";
        editInputs.gender = "";
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          type: "error",
          message:
            error.response?.data.message || "Failed to fetch profile data.",
          title: "Error",
        });
      } else {
        toastState.add({
          type: "error",
          message: "An unexpected error occurred while fetching profile data.",
          title: "Error",
        });
      }
    }
  }

  const toast = getToastState();

  let profilePicPreview: string = $state("");
  let bannerPreview: string = $state("");

  const editInputs = $state<{
    name: string;
    username: string;
    gender: string;
    currentPassword: string;
    newPassword: string;
    confirmPassword: string;
    avatar: File | null;
    banner: File | null;
  }>({
    name: "",
    username: "",
    gender: "",
    currentPassword: "",
    newPassword: "",
    confirmPassword: "",
    avatar: null,
    banner: null,
  });

  function removeImage(type: "profile" | "banner") {
    if (type === "profile") {
      profilePicPreview = "";
      editInputs.avatar = null;
    } else {
      bannerPreview = "";
      editInputs.banner = null;
    }
  }

  function handleFileChange(event: Event, type: "profile" | "banner") {
    const target = event.target as HTMLInputElement;
    const file = target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (e) => {
      if (type === "profile") {
        editInputs.avatar = file;
        profilePicPreview = e.target?.result as string;
      } else {
        editInputs.banner = file;
        bannerPreview = e.target?.result as string;
      }
    };
    reader.readAsDataURL(file);

    target.value = "";
  }

  async function handleEditProfile(event: Event) {
    event.preventDefault();
    const nameRegex = /[^a-zA-Z0-9 ]/;
    if (editInputs.name.length < 4) {
      toast.add({
        title: "Error",
        message: "Name must be more than 4 characters!",
        type: "error",
      });
      return;
    }
    if (nameRegex.test(editInputs.name)) {
      toast.add({
        title: "Error",
        message: "Name can not contain special characters!",
        type: "error",
      });
      return;
    }

    const usernameRegex = /[^a-zA-Z0-9_]/;
    if (usernameRegex.test(editInputs.username)) {
      toast.add({
        title: "Error",
        message: "Username can not contain special characters!",
        type: "error",
      });
      return;
    }

    const formData = new FormData();
    formData.append("name", editInputs.name);
    formData.append("username", editInputs.username);
    formData.append("gender", editInputs.gender);
    if (editInputs.avatar) {
      formData.append("avatar", editInputs.avatar);
    }
    if (editInputs.banner) {
      formData.append("banner", editInputs.banner);
    }
    if (
      editInputs.currentPassword != "" &&
      editInputs.newPassword != "" &&
      editInputs.confirmPassword != ""
    ) {
      if (editInputs.newPassword !== editInputs.confirmPassword) {
        toast.add({
          type: "error",
          message: "New password and confirm password do not match!",
          title: "Error",
        });
        return;
      }
      formData.append("currentPassword", editInputs.currentPassword);
      formData.append("newPassword", editInputs.newPassword);
      formData.append("confirmPassword", editInputs.confirmPassword);
    }

    try {
      const res = await api.put(`/profile/${id}`, formData);
      if (res.status === 200) {
        toast.add({
          type: "success",
          message: "Profile updated successfully!",
          title: "Success",
        });
        showEdit = false;
        fetchUserData(id);
      } else {
        toast.add({
          type: "error",
          message: res.data.message,
          title: "Error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toast.add({
          type: "error",
          message: error.response?.data.message,
          title: "Error",
        });
      } else {
        toast.add({
          type: "error",
          message: "An unexpected error occurred.",
          title: "Error",
        });
      }
    }
  }
</script>

<div class="profile-card">
  <div class="banner">
    {#if profile?.bannerUrl}
      <img src={profile?.bannerUrl} alt="{profile?.name}'s profile banner" />
    {/if}
  </div>

  <div class="profile-content">
    <div class="header-row">
      <div class="avatar-container">
        <button
          type="button"
          class="avatar-button"
          onclick={() => (showAvatar = true)}
        >
          <img
            class="avatar"
            src={profile?.avatarUrl}
            alt="{profile?.name}'s avatar"
          />
        </button>
      </div>
      {#if isOwnProfile}
        <button
          type="button"
          class="edit-button"
          onclick={() => {
            showEdit = true;
          }}>Edit profile</button
        >
      {:else}
        <button
          class="report-btn"
          type="button"
          onclick={() => (showReport = true)}><Flag size={15} /></button
        >
        <button
          class="edit-button"
          type="button"
          onclick={() => (showReport = true)}
        >
          Report
        </button>
        <FollowButton id={profile?.id} isFollowing={profile?.isFollowing} />
      {/if}
    </div>

    <div class="user-info">
      <div class="profile-name">
        <h2 class="name">{profile?.name}</h2>
        {#if profile?.isVerified}
          <span class="verified-badge">
            <Check size="12" color="white" />
          </span>
        {/if}
      </div>
      <span class="handle">@{profile?.username}</span>
    </div>

    {#if profile?.bio}
      <p class="bio">{profile?.bio}</p>
    {/if}

    <div class="metadata">
      <span class="meta-item">
        <CalendarDays size={18} strokeWidth={1.5} aria-hidden="true" />
        <span>Born {formatUnixDate(profile?.dob)}</span>
      </span>
      {#if profile?.createdAt}
        <span class="meta-item">
          <CalendarDays size={18} strokeWidth={1.5} aria-hidden="true" />
          <span>Joined {formatUnixDateWithoutYear(profile?.createdAt)}</span>
        </span>
      {/if}
    </div>

    <div class="follow-stats">
      <span class="stat-link">
        <span class="stat-count">{profile?.followingCount}</span>
        <span class="stat-label">Following</span>
      </span>
      <span class="stat-link">
        <span class="stat-count">{profile?.followerCount}</span>
        <span class="stat-label">Followers</span>
      </span>
    </div>
  </div>
</div>

<Modal bind:showModal={showAvatar}>
  <img class="avatar-modal" src={profile?.avatarUrl} alt="" />
</Modal>

{#if !isOwnProfile}
  <Modal bind:showModal={showReport} showCloseButton={false}>
    <ReportForm
      closeModal={() => (showReport = false)}
      targetId={profile?.id}
    />
  </Modal>
{/if}

{#if isOwnProfile}
  <Modal bind:showModal={showEdit}>
    <div class="edit-profile-form">
      <div class="form-group banner-group">
        <label for="banner-upload">
          <!-- <Camera size={16} strokeWidth={2.5} /> -->
          Background Banner
        </label>
        <div
          class="image-preview banner-preview"
          class:has-image={!!bannerPreview}
        >
          {#if bannerPreview}
            <img src={bannerPreview} alt="Background banner preview" />
            <button
              type="button"
              class="remove-image-btn"
              onclick={() => removeImage("banner")}
              aria-label="Remove banner image"
            >
              <X size={16} strokeWidth={3} />
            </button>
          {:else}
            <div class="placeholder-content">
              <Image size={40} strokeWidth={1.5} />
              <span>No Banner Uploaded</span>
            </div>
          {/if}
        </div>
        <input
          id="banner-upload"
          type="file"
          accept="image/*"
          onchange={(e) => handleFileChange(e, "banner")}
        />
      </div>

      <div class="form-group profile-pic-group">
        <label for="profile-pic-upload">
          <!-- <Camera size={16} strokeWidth={2.5} /> -->
          Profile Picture
        </label>
        <div
          class="image-preview profile-pic-preview"
          class:has-image={!!profilePicPreview}
        >
          {#if profilePicPreview}
            <img src={profilePicPreview} alt="Profile preview" />
            <button
              type="button"
              class="remove-image-btn"
              onclick={() => removeImage("profile")}
              aria-label="Remove profile picture"
            >
              <X size={14} strokeWidth={3} />
            </button>
          {:else}
            <div class="placeholder-content">
              <User size={30} strokeWidth={1.5} />
            </div>
          {/if}
        </div>
        <input
          id="profile-pic-upload"
          type="file"
          accept="image/*"
          onchange={(e) => handleFileChange(e, "profile")}
        />
      </div>

      <div class="form-group">
        <label for="name">
          <User size={16} strokeWidth={2.5} />
          Name
        </label>
        <input
          id="name"
          type="text"
          bind:value={editInputs.name}
          placeholder="Your full name"
        />
      </div>

      <div class="form-group">
        <label for="username">
          <AtSign size={16} strokeWidth={2.5} />
          Username
        </label>
        <input
          id="username"
          type="text"
          bind:value={editInputs.username}
          placeholder="Choose a username"
        />
      </div>

      <div class="form-group">
        <label for="gender">
          <Users size={16} strokeWidth={2.5} />
          Gender
        </label>
        <select id="gender" bind:value={editInputs.gender}>
          <option value="" disabled>Select gender</option>
          <option value="male">Male</option>
          <option value="female">Female</option>
        </select>
      </div>

      <hr class="divider" />

      <h3 class="password-section-title">
        <Lock size={16} strokeWidth={2.5} />
        Change Password (optional)
      </h3>

      <div class="form-group">
        <label for="current-password">Current Password</label>
        <input
          id="current-password"
          type="password"
          bind:value={editInputs.currentPassword}
          placeholder="Required to set new password"
        />
      </div>

      <div class="form-group">
        <label for="new-password">New Password</label>
        <input
          id="new-password"
          type="password"
          bind:value={editInputs.newPassword}
          placeholder="Leave blank to keep current"
        />
      </div>

      <div class="form-group">
        <label for="confirm-password">Confirm New Password</label>
        <input
          id="confirm-password"
          type="password"
          bind:value={editInputs.confirmPassword}
          placeholder="Confirm your new password"
        />
      </div>

      <div class="form-actions">
        <button
          type="button"
          class="button secondary-button"
          onclick={() => {
            showEdit = false;
          }}
        >
          Cancel
        </button>
        <button
          type="submit"
          class="button primary-button"
          onclick={handleEditProfile}
        >
          Save Changes
        </button>
      </div>
    </div>
  </Modal>
{/if}

<style>
  .profile-card {
    background-color: var(--black);
    border: 1px solid var(--border-color);
    border-top: 0;
    border-bottom-left-radius: 4px;
    border-bottom-right-radius: 4px;
    overflow: hidden;
    color: var(--light);
    font-family:
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Ubuntu,
      "Helvetica Neue",
      sans-serif;
  }

  .banner {
    background-color: var(--media-background);
    height: 200px;
    position: relative;
  }

  .banner img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  .profile-content {
    padding: 12px 16px;
    position: relative;
  }

  .header-row {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 12px;
    min-height: 56px;
  }

  .avatar-container {
    margin-top: -80px;
    border-radius: 50%;
    padding: 4px;
    background-color: var(--black);
    display: inline-block;
    z-index: 1;
    position: relative;
  }

  .avatar {
    display: block;
    width: 134px;
    height: 134px;
    border-radius: 50%;
    object-fit: cover;
    background-color: var(--dark);
  }

  .avatar-modal {
    max-width: 90vw;
    max-height: 80vh;
    width: auto;
    height: auto;
    object-fit: contain;
  }

  .edit-button {
    padding: 8px 16px;
    border-radius: 9999px;
    font-weight: bold;
    font-size: 15px;
    cursor: pointer;
    transition: background-color 0.2s ease;
    border: 1px solid var(--border-color);
    margin-top: 12px;
    height: fit-content;
  }

  .edit-button {
    background-color: transparent;
    color: var(--light);
    border: 1px solid var(--border-color);
  }
  .edit-button:hover {
    background-color: var(--white-hover);
  }

  .user-info {
    margin-top: 4px;
    margin-bottom: 12px;
  }

  .name {
    font-size: 20px;
    font-weight: 800;
    line-height: 1.2;
    margin: 0;
    color: var(--light);
    white-space: nowrap;
    overflow: hidden !important;
    text-overflow: ellipsis;
  }

  .handle {
    font-size: 15px;
    color: var(--placeholder-color);
    line-height: 1.3;
  }

  .bio {
    font-size: 15px;
    line-height: 1.4;
    margin: 0 0 12px 0;
    color: var(--light);
    white-space: pre-wrap;
    word-wrap: break-word;
  }

  .metadata {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;
    margin-bottom: 12px;
    font-size: 15px;
    color: var(--placeholder-color);
  }

  .meta-item {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .follow-stats {
    display: flex;
    gap: 20px;
    font-size: 15px;
    color: var(--light);
  }

  .stat-link {
    color: inherit;
    text-decoration: none;
  }
  .stat-link:hover {
    text-decoration: underline;
  }

  .stat-count {
    font-weight: bold;
    color: var(--light);
  }

  .stat-label {
    color: var(--placeholder-color);
    margin-left: 4px;
  }

  .avatar-button {
    background: none;
    border: none;
    padding: 0;
    cursor: pointer;
    display: block;
    border-radius: 50%;
    overflow: hidden;
  }

  /* --- Edit Profile Modal Styles --- */
  .edit-profile-form {
    width: 100%;
    max-width: 600px;
    color: var(--white);
    background-color: var(--black);
  }

  .form-group {
    margin-bottom: 1.25rem;
  }

  .banner-group {
    margin-bottom: 1rem;
    position: relative;
    width: 100%;
    display: flex;
    flex-direction: column;
  }

  .profile-pic-group {
    margin-top: -50px;
    margin-bottom: 1.5rem;
    position: relative;
    z-index: 2;
    padding-left: 1rem;
  }

  label {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 0.5rem;
    font-weight: 500;
    color: var(--white);
    font-size: 0.9rem;
  }
  label :global(svg) {
    color: var(--placeholder-color);
    flex-shrink: 0;
  }

  input[type="text"],
  input[type="password"],
  select {
    width: 100%;
    padding: 0.75rem 1rem;
    background-color: var(--black);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    color: var(--white);
    font-size: 1rem;
    box-sizing: border-box;
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease;
  }

  select {
    appearance: none;
    background-image: url("data:image/svg+xml,%3csvg xmlns='http://www.w3.org/2000/svg' fill='none' viewBox='0 0 20 20'%3e%3cpath stroke='%2371767b' stroke-linecap='round' stroke-linejoin='round' stroke-width='1.5' d='M6 8l4 4 4-4'/%3e%3c/svg%3e");
    background-position: right 0.75rem center;
    background-repeat: no-repeat;
    background-size: 1em;
    padding-right: 2.5rem;
  }

  input::placeholder {
    color: var(--placeholder-color);
  }

  input:focus,
  select:focus {
    outline: none;
    border-color: var(--primary-blue);
    box-shadow: 0 0 0 2px rgba(29, 155, 240, 0.3);
  }

  input[type="file"] {
    display: none;
  }

  .image-preview {
    background-color: var(--media-background);
    position: relative;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--placeholder-color);
    border: 1px dashed var(--border-color);
    cursor: pointer;
  }
  .image-preview:hover {
    border-color: var(--primary-blue);
  }
  .image-preview.has-image {
    border: 1px solid var(--border-color);
    cursor: default;
  }
  .image-preview.has-image:hover {
    border-color: var(--border-color);
  }

  .profile-name {
    display: flex;
    gap: 1rem;
  }

  .image-preview .placeholder-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    text-align: center;
    padding: 1rem;
    font-size: 0.9rem;
  }
  .image-preview .placeholder-content :global(svg) {
    color: var(--placeholder-color);
    opacity: 0.7;
  }

  .image-preview.banner-preview {
    width: 100%;
    padding-top: 33.33%;
    border-radius: 8px;
  }
  .image-preview.banner-preview img {
    position: absolute;
    top: 0;
    left: 0;
  }

  .image-preview.profile-pic-preview {
    width: 100px;
    height: 100px;
    border-radius: 50%;
    border: 4px solid var(--black);
    box-sizing: border-box;
    background-color: var(--dark);
    margin-bottom: 0.5rem;
  }

  .image-preview img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  label[for="banner-upload"],
  label[for="profile-pic-upload"] {
    margin-bottom: 0;
    cursor: pointer;
    font-size: 0;
    z-index: 100;
  }

  .banner-group label[for="banner-upload"] {
    display: block;
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    z-index: 100;
  }
  .profile-pic-group label[for="profile-pic-upload"] {
    display: block;
    width: 100px;
    height: 100px;
    position: absolute;
    top: 0;
    left: 0;
    z-index: 3;
    border-radius: 50%;
  }

  .remove-image-btn {
    position: absolute;
    top: 8px;
    right: 8px;
    background-color: var(--media-remove-bg);
    color: var(--white);
    border: none;
    border-radius: 50%;
    width: 28px;
    height: 28px;
    padding: 0;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s ease;
    z-index: 4;
  }
  .remove-image-btn:hover {
    background-color: var(--media-remove-hover-bg);
  }
  .remove-image-btn :global(svg) {
    color: var(--white);
  }

  .report-btn {
    margin: 0 1rem 0 auto;
    padding: 8px 16px;
    border-radius: 9999px;
    font-weight: bold;
    font-size: 15px;
    cursor: pointer;
    transition: background-color 0.2s ease;
    border: 1px solid var(--border-color);
    margin-top: 12px;
    height: fit-content;
    background-color: var(--light);
    color: var(--black);
    border-color: transparent;
  }

  .profile-pic-preview + .remove-image-btn,
  .profile-pic-preview .remove-image-btn {
    top: 4px;
    right: 4px;
    width: 24px;
    height: 24px;
  }
  .profile-pic-group .remove-image-btn {
    top: calc(4px + 4px);
    right: calc(4px + 4px);
  }

  .divider {
    border: none;
    border-top: 1px solid var(--border-color);
    margin: 2rem 0 1.5rem;
  }

  .password-section-title {
    font-size: 1rem;
    font-weight: 600;
    margin-bottom: 1rem;
    color: var(--white);
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .password-section-title :global(svg) {
    color: var(--placeholder-color);
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
    margin-top: 1.5rem;
    padding-top: 1rem;
    border-top: 1px solid var(--border-color);
  }

  .button {
    padding: 0.75rem 1.5rem;
    border: none;
    border-radius: 999px;
    font-size: 0.9rem;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s ease;
  }
  .button:disabled {
    cursor: not-allowed;
    opacity: 0.7;
  }

  .primary-button {
    background-color: var(--primary-blue);
    color: var(--white);
  }
  .primary-button:hover:not(:disabled) {
    background-color: var(--primary-blue-hover);
  }
  .primary-button:disabled {
    background-color: var(--primary-blue-disabled);
    color: rgba(255, 255, 255, 0.7);
  }

  .secondary-button {
    background-color: var(--dark);
    color: var(--light);
    border: 1px solid var(--border-color);
  }
  .secondary-button:hover:not(:disabled) {
    background-color: var(--white-hover);
  }
  .secondary-button:disabled {
    opacity: 0.5;
  }
</style>
