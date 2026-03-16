<script lang="ts">
  import axios from "axios";
  import Button from "../components/ui/button.svelte";
  import Card from "../components/ui/card.svelte";
  import Input from "../components/ui/input.svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import api from "../utils/axios";
  import type { SecurityQuestion } from "../../interfaces/security-questions";
  import { Link, navigate } from "svelte-routing";
  import { X } from "lucide-svelte";
  import { isUnauth } from "../utils/auth";

  isUnauth();

  const toastState = getToastState();
  let question = $state<SecurityQuestion>();

  let step = $state<number>(0);

  const inputFields = $state({
    email: "",
    answer: "",
    newPassword: "",
  });

  const inputError = $state({
    email: false,
    answer: false,
    newPassword: false,
  });

  async function validateStepOne() {
    if (inputFields.email == "") {
      inputError.email = true;
      toastState.add({
        title: "Error",
        message: "Email can not be empty",
        type: "error",
      });
      return;
    }

    try {
      const formData = new FormData();
      formData.append("email", inputFields.email);
      const res = await api.post("/auth/email", formData);
      if (res.status === 200 && res.data.status === true) {
        step++;
        const res = await api.post("/auth/user-question", formData);
        if (res.status === 200 && res.data.message === "success") {
          question = res.data.data;
        }
      }
      inputError.email = false;
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message: error.response?.data.error || "An error occurred",
          type: "error",
        });
      }
      inputError.email = true;
    }
  }

  async function validateStepTwo() {
    if (inputFields.answer === "") {
      inputError.answer = true;
      toastState.add({
        title: "Error",
        message: "Answer must be filled!",
        type: "error",
      });
      return;
    }

    try {
      const formData = new FormData();
      formData.append("email", inputFields.email);
      formData.append("answer", inputFields.answer);

      const res = await api.post("/auth/answer", formData);
      if (res.status === 200 && res.data.status === true) {
        step++;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message: error.response?.data.error || "An error occurred",
          type: "error",
        });
        inputError.answer = false;
      }
    }
  }

  async function validateStepThree() {
    if (inputFields.newPassword === "") {
      toastState.add({
        title: "Error",
        message: "New Password Can't Be Empty",
        type: "error",
      });
      inputError.newPassword = true;
      return;
    }

    let upperCaseFlag = false;
    let numberFlag = false;
    let specialCharFlag = false;

    for (const char of inputFields.newPassword) {
      if (char >= "A" && char <= "Z") {
        upperCaseFlag = true;
      } else if (/\d/.test(char)) {
        numberFlag = true;
      } else if (/[\p{P}\p{S}]/u.test(char)) {
        specialCharFlag = true;
      }
    }
    if (!upperCaseFlag) {
      toastState.add({
        title: "Error",
        message: "Password must contain at least one uppercase letter!",
        type: "error",
      });
      inputError.newPassword = true;
      return;
    }

    if (!numberFlag) {
      toastState.add({
        title: "Error",
        message: "Password must contain at least one number!",
        type: "error",
      });
      inputError.newPassword = true;
      return;
    }

    if (!specialCharFlag) {
      toastState.add({
        title: "Error",
        message: "Password must contain at least one special character!",
        type: "error",
      });
      inputError.newPassword = true;
      return;
    }

    try {
      const formData = new FormData();
      formData.append("email", inputFields.email);
      formData.append("answer", inputFields.answer);
      formData.append("password", inputFields.newPassword);
      const res = await api.post("/auth/password/reset", formData);
      if (res.status === 200) {
        toastState.add({
          title: "Success",
          message: "Password changed successfully!",
          type: "success",
        });

        navigate("/auth/login");
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message: error.response?.data.error || "An error occurred",
          type: "error",
        });
        inputError.answer = false;
      }
    }
  }

  const handleSubmit = async () => {
    if (step == 0) {
      validateStepOne();
    } else if (step == 1) {
      validateStepTwo();
    } else if (step == 2) {
      validateStepThree();
    }
  };
</script>

<main class="container">
  <Card width={30} height={34}>
    <Link class="close-button" to="/"><X /></Link>
    <div class="form-container">
      <div class="step-label">
        {#if step === 0}
          <h1>Forgot Password</h1>
          <p>Enter your email address to reset your password</p>
        {:else if step === 1}
          <h1>Security Question</h1>
          <p>Answer the security question to verify it's you</p>
          <p class="question">{question?.question}</p>
        {:else if step === 2}
          <h1>Reset Password</h1>
          <p>Enter your new password</p>
        {/if}
      </div>

      <form
        onsubmit={(e) => {
          e.preventDefault();
          handleSubmit();
        }}
      >
        {#if step === 0}
          <Input
            id="email"
            type="email"
            placeholder="Email"
            bind:value={inputFields.email}
            bind:error={inputError.email}
          />
        {:else if step === 1}
          <Input
            id="answer"
            type="text"
            placeholder="Answer"
            bind:value={inputFields.answer}
            bind:error={inputError.answer}
          />
        {:else if step === 2}
          <Input
            id="password"
            type="password"
            placeholder="New Password"
            bind:value={inputFields.newPassword}
            bind:error={inputError.newPassword}
          />
        {/if}

        <Button type="submit">Submit</Button>
      </form>
    </div>
  </Card>
</main>

<style>
  main {
    background-color: var(--black);
  }

  .form-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-start;
    height: 100%;
    padding: 1rem;
  }

  .step-label {
    align-self: flex-start;
    margin-bottom: 2rem;
  }

  .form-container > form {
    display: flex;
    flex-direction: column;
    align-items: center;
    width: 100%;
  }

  .question {
    font-size: x-large;
    font-weight: 600;
    padding: 2rem 0;
  }
</style>
