<script lang="ts">
</script>

<div class="flex">
  <div class="avatar"></div>
  <div class="text-lines">
    <div class="line short"></div>
    <div class="line medium"></div>
    <div class="line long"></div>
  </div>
</div>

<style>
  .flex {
    display: flex;
    gap: 1rem;
    width: 95%;
    padding: 4px 16px 12px 16px;
  }

  .avatar,
  .line {
    background-color: #e0e0e0;
    border-radius: 4px;
    animation: pulse 1.5s infinite;
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
  }

  .text-lines {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .line.short {
    width: 30%;
    height: 12px;
  }

  .line.medium {
    width: 100%;
    height: 10px;
  }

  .line.long {
    width: 80%;
    height: 10px;
  }

  @keyframes pulse {
    0% {
      opacity: 0.5;
    }
    50% {
      opacity: 0.25;
    }
    100% {
      opacity: 0.5;
    }
  }
</style>
