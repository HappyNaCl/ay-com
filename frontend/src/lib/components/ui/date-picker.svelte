<script lang="ts">
  type Props = {
    id: string;
    label: string;
    value: Date;
    error?: boolean;
  };

  let { id, label, value = $bindable(), error = $bindable() }: Props = $props();

  const date = $state({
    day: value.getDate(),
    month: value.getMonth() + 1,
    year: value.getFullYear(),
  });

  $effect(() => {
    value = new Date(date.year, date.month - 1, date.day);
  });

  const daysInMonth = (month: number, year: number) =>
    new Date(year, month, 0).getDate();

  const currentYear = new Date().getFullYear();
  const years = Array.from({ length: 100 }, (_, i) => currentYear - i);
  const months = [
    "January",
    "February",
    "March",
    "April",
    "May",
    "June",
    "July",
    "August",
    "September",
    "October",
    "November",
    "December",
  ];
</script>

<label class:error for={id}>{label}</label>
<div class:error>
  <select class="day" bind:value={date.day}>
    {#each Array.from({ length: daysInMonth(date.month, date.year) }, (_, i) => i + 1) as dayOption (dayOption)}
      <option value={dayOption}>{dayOption}</option>
    {/each}
  </select>

  <select class="month" bind:value={date.month}>
    {#each months as monthName, i (i)}>
      <option value={i + 1}>{monthName}</option>
    {/each}
  </select>

  <select class="year" bind:value={date.year}>
    {#each years as yearOption (yearOption)}
      <option value={yearOption}>{yearOption}</option>
    {/each}
  </select>
</div>

<style>
  div {
    width: 100%;
    display: flex;
    gap: 0.5rem;
  }

  select {
    padding: 0.5rem;
    font-size: 1rem;
  }

  .month {
    flex: 0.6;
  }

  .day {
    flex: 0.15;
  }

  .year {
    flex: 0.25;
  }

  .error {
    color: red;
  }

  .error select {
    border: 2px solid red;
  }

  label {
    margin-bottom: 0.25rem;
    display: block;
  }
</style>
