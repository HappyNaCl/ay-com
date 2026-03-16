<script lang="ts">
  import Button from "../components/ui/button.svelte";
  import Card from "../components/ui/card.svelte";
  import Input from "../components/ui/input.svelte";
  import GoogleLogo from "../assets/GoogleLogo.png";
  import DatePicker from "../components/ui/date-picker.svelte";
  import { getToastState } from "../context/toast-state.svelte";
  import axios from "axios";
  import { onMount } from "svelte";
  import type {
    SecurityQuestion,
    SecurityQuestionResponse,
  } from "../../interfaces/security-questions";
  import GoogleRecaptcha from "../components/ui/google-recaptcha.svelte";
  import Select from "../components/ui/select.svelte";
  import { ArrowLeft, Mail, X } from "lucide-svelte";
  import RadioGroup from "../components/ui/radio-group.svelte";
  import ImageUpload from "../components/ui/image-upload.svelte";
  import { Link, navigate } from "svelte-routing";
  import { isUnauth } from "../utils/auth";

  const toastState = getToastState();

  isUnauth();

  async function createOtp() {
    if (otpDone) {
      return;
    }

    const fd = new FormData();
    fd.append("email", formData.email);
    try {
      const res = await axios.post(
        `${import.meta.env.VITE_API_URL}/auth/otp`,
        fd,
      );
      if (res.status == 200) {
        firstOtp = true;
        toastState.add({
          title: "Success",
          message: "OTP sent to your email!",
          type: "success",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message:
            error.response?.data?.error ||
            error.message ||
            "Unknown Axios error",
          type: "error",
        });
      } else {
        toastState.add({
          title: "Error",
          message: "An unexpected error occurred.",
          type: "error",
        });
      }
    }
  }

  async function validateOtp() {
    const fd = new FormData();

    fd.append("email", formData.email);
    fd.append("otp", formData.otp);
    try {
      const res = await axios.post(
        `${import.meta.env.VITE_API_URL}/auth/otp/verify`,
        fd,
      );
      if (res.status == 200) {
        otpDone = true;
        return true;
      } else {
        toastState.add({
          title: "Error",
          message: "Invalid OTP!",
          type: "error",
        });
        return false;
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message:
            error.response?.data?.error ||
            error.message ||
            "Unknown Axios error",
          type: "error",
        });
      } else {
        toastState.add({
          title: "Error",
          message: "An unexpected error occurred.",
          type: "error",
        });
      }
    }
  }

  function validateStepOne() {
    const nameRegex = /[^a-zA-Z0-9 ]/;
    if (formData.name.length < 4) {
      toastState.add({
        title: "Error",
        message: "Name must be more than 4 characters!",
        type: "error",
      });
      formErrors.name = true;
      return;
    }
    if (nameRegex.test(formData.name)) {
      toastState.add({
        title: "Error",
        message: "Name can not contain special characters!",
        type: "error",
      });
      formErrors.name = true;
      return;
    }
    formErrors.name = false;

    const usernameRegex = /[^a-zA-Z0-9_]/;
    if (usernameRegex.test(formData.username)) {
      toastState.add({
        title: "Error",
        message: "Username can not contain special characters!",
        type: "error",
      });
      formErrors.username = true;
      return;
    }
    formErrors.username = false;

    const emailRegex = /^[a-zA-Z0-9._]+@[a-zA-Z]+\.com$/;
    if (!emailRegex.test(formData.email)) {
      toastState.add({
        title: "Error",
        message: "Email is not valid!",
        type: "error",
      });
      formErrors.email = true;
      return;
    }
    formErrors.email = false;

    if (formData.dob.getFullYear() > new Date().getFullYear()) {
      toastState.add({
        title: "Error",
        message: "Date of Birth is not valid!",
        type: "error",
      });
      formErrors.dob = true;
      return;
    }

    if (new Date().getFullYear() - formData.dob.getFullYear() < 13) {
      toastState.add({
        title: "Error",
        message: "You must be at least 13 years old!",
        type: "error",
      });
      formErrors.dob = true;
      return;
    }
    formErrors.dob = false;

    if (formData.gender == "") {
      toastState.add({
        title: "Error",
        message: "Please select a gender!",
        type: "error",
      });
      formErrors.gender = true;
      return;
    }
    formErrors.gender = false;

    step++;
  }

  function validateStepTwo() {
    if (!formData.recaptcha) {
      toastState.add({
        title: "Error",
        message: "Please do the reCAPTCHA!",
        type: "error",
      });
      return;
    }

    step++;
    if (firstOtp) {
      createOtp();
    }
  }

  async function validateStepThree() {
    if (formData.otp.length != 6) {
      toastState.add({
        title: "Error",
        message: "OTP must be 6 digits!",
        type: "error",
      });
      formErrors.otp = true;
      return;
    }
    formErrors.otp = false;
    const res = await validateOtp();
    if (res) {
      step++;
    }
  }

  async function validateStepFour() {
    if (formData.password.length < 8 || formData.password.length > 20) {
      toastState.add({
        title: "Error",
        message: "Password must be more than 8 characters!",
        type: "error",
      });
      formErrors.password = true;
      return;
    }

    let upperCaseFlag = false;
    let numberFlag = false;
    let specialCharFlag = false;

    for (const char of formData.password) {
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
      formErrors.password = true;
      return;
    }

    if (!numberFlag) {
      toastState.add({
        title: "Error",
        message: "Password must contain at least one number!",
        type: "error",
      });
      formErrors.password = true;
      return;
    }

    if (!specialCharFlag) {
      toastState.add({
        title: "Error",
        message: "Password must contain at least one special character!",
        type: "error",
      });
      formErrors.password = true;
      return;
    }

    if (formData.password != formData.confirmPassword) {
      toastState.add({
        title: "Error",
        message: "Passwords do not match!",
        type: "error",
      });
      formErrors.password = true;
      formErrors.confirmPassword = true;
      return;
    }
    formErrors.confirmPassword = false;
    formErrors.password = false;

    if (formData.questionId == -1) {
      toastState.add({
        title: "Error",
        message: "Please select a security question!",
        type: "error",
      });
      return;
    }

    if (formData.answer.length < 4) {
      toastState.add({
        title: "Error",
        message: "Answer must be more than 4 characters!",
        type: "error",
      });
      formErrors.answer = true;
      return;
    }
    formErrors.answer = false;
    step++;
  }

  async function handleSubmit() {
    formData.name = formData.name.trim();
    formData.email = formData.email.trim();
    formData.password = formData.password.trim();

    if (step == 0) {
      validateStepOne();
    } else if (step == 1) {
      validateStepTwo();
    } else if (step == 2) {
      await validateStepThree();
    } else if (step == 3) {
      await validateStepFour();
    } else if (step == totalStep - 1) {
      const fd = new FormData();
      fd.append("name", formData.name);
      fd.append("email", formData.email);
      fd.append("username", formData.username);
      fd.append("password", formData.password);
      fd.append("confirmPassword", formData.confirmPassword);
      if (formData.avatar) {
        fd.append("avatar", formData.avatar);
      }
      if (formData.banner) {
        fd.append("banner", formData.banner);
      }
      fd.append(
        "dateOfBirth",
        Math.floor(formData.dob.getTime() / 1000).toString(),
      );
      fd.append("gender", formData.gender);
      fd.append("questionId", formData.questionId.toString());
      fd.append("answer", formData.answer);

      try {
        const res = await axios.post(
          `${import.meta.env.VITE_API_URL}/auth/register`,
          fd,
        );

        if (res.status == 200) {
          toastState.add({
            title: "Success",
            message: "Registration successful!",
            type: "success",
          });
          navigate("/auth/login");
        } else {
          toastState.add({
            title: "Error",
            message: "Registration failed!",
            type: "error",
          });
        }
      } catch (error) {
        if (axios.isAxiosError(error)) {
          toastState.add({
            title: "Error",
            message:
              error.response?.data?.error ||
              error.message ||
              "Unknown Axios error",
            type: "error",
          });
        } else {
          toastState.add({
            title: "Error",
            message: "An unexpected error occurred.",
            type: "error",
          });
        }
      }
    }
  }

  let step = $state(0);
  let firstOtp = $state(true);
  let otpDone = $state(false);
  const totalStep = 5;

  const formData = $state({
    name: "",
    username: "",
    email: "",
    password: "",
    confirmPassword: "",
    otp: "",
    questionId: -1,
    gender: "",
    answer: "",
    dob: new Date(),
    avatar: null,
    banner: null,
    recaptcha: false,
  });

  const formErrors = $state({
    name: false,
    username: false,
    email: false,
    password: false,
    confirmPassword: false,
    gender: false,
    answer: false,
    dob: false,
    otp: false,
  });

  const genders = [
    { value: "male", label: "Male" },
    { value: "female", label: "Female" },
  ];

  const securityQuestionsOptions = $state<{ value: number; label: string }[]>(
    [],
  );

  function onBackButtonClick(e: MouseEvent) {
    e.preventDefault();
    if (step > 0) {
      step--;
    }
  }

  onMount(async () => {
    try {
      const res = await axios.get<SecurityQuestionResponse>(
        `${import.meta.env.VITE_API_URL}/auth/question`,
      );
      if (res.status == 200) {
        res.data.data.forEach((question: SecurityQuestion) => {
          securityQuestionsOptions.push({
            value: question.id,
            label: question.question,
          });
        });
      } else {
        toastState.add({
          title: "Error",
          message: "Failed to fetch security questions!",
          type: "error",
        });
      }
    } catch (error) {
      if (axios.isAxiosError(error)) {
        toastState.add({
          title: "Error",
          message:
            error.response?.data?.message ||
            error.message ||
            "Unknown Axios error",
          type: "error",
        });
      } else {
        toastState.add({
          title: "Error",
          message: "An unexpected error occurred.",
          type: "error",
        });
      }
    }
  });
</script>

<main>
  <Card width={25} height={44}>
    {#if step == 0}
      <Link class="close-button" to="/"><X /></Link>
    {/if}

    {#if step >= 1}
      <button onclick={onBackButtonClick} type="button" class="back-button"
        ><ArrowLeft /></button
      >
    {/if}
    <div class="form">
      <div class="form-header">
        <span class="form-header-text">Register</span>
      </div>
      <hr class="separator" />
      <div class="form-body">
        <form
          onsubmit={(e) => {
            e.preventDefault();
            handleSubmit();
          }}
        >
          {#if step == 0}
            <Input
              bind:value={formData.name}
              bind:error={formErrors.name}
              placeholder="Enter your name"
              label="Name"
              id="name"
            />
            <Input
              bind:value={formData.username}
              bind:error={formErrors.username}
              placeholder="Enter your username"
              label="Username"
              id="username"
            />
            <Input
              bind:value={formData.email}
              bind:error={formErrors.email}
              placeholder="Enter your email"
              label="Email"
              id="email"
            />
            <DatePicker
              id="dob"
              bind:value={formData.dob}
              bind:error={formErrors.dob}
              label="Date of Birth"
            />
            <RadioGroup
              label="Gender"
              bind:value={formData.gender}
              options={genders}
              horizontal={true}
            />
            <button type="button" class="google-button">
              <img src={GoogleLogo} alt="" />
              Login with Google
            </button>
          {:else if step == 1}
            <GoogleRecaptcha bind:value={formData.recaptcha} />
          {:else if step == 2}
            <div class="otp-container">
              <label for="otp">Enter your One-Time password (OTP)</label>
              <div class="otp-input">
                <input
                  type="text"
                  id="otp"
                  maxlength="6"
                  bind:value={formData.otp}
                />
                <button type="button" onclick={createOtp} disabled={otpDone}
                  ><Mail /></button
                >
              </div>
              <span>We have sent an email to your email account </span>
            </div>
          {:else if step == 3}
            <Input
              bind:value={formData.password}
              bind:error={formErrors.password}
              placeholder="Enter your password"
              label="Password"
              id="password"
              type="password"
            />
            <Input
              bind:value={formData.confirmPassword}
              bind:error={formErrors.confirmPassword}
              placeholder="Confirm your password"
              label="Confirm Password"
              id="confirmPassword"
              type="password"
            />
            <div class="form-select">
              <label for="questions">Choose a security question</label>
              <span>
                Select a security question. This question will help us verify
                <br />
                your identity should you forget your password
              </span>
              <Select
                options={securityQuestionsOptions}
                bind:value={formData.questionId}
                id="questions"
                initialValue={formData.questionId}
                placeholder="Select a security question"
              />
            </div>
            <Input
              bind:value={formData.answer}
              bind:error={formErrors.answer}
              placeholder="Enter your answer"
              id="answer"
            />
          {:else if step == 4}
            <div class="image-upload-wrapper">
              <div class="image-upload-block">
                <h3>Avatar</h3>
                <ImageUpload bind:file={formData.avatar} />
              </div>

              <div class="image-upload-block">
                <h3>Banner</h3>
                <ImageUpload bind:file={formData.banner} />
              </div>
            </div>
          {/if}
          <Button className="mt-auto" type="submit">
            {step == totalStep - 1 ? "Register" : "Next"}
          </Button>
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
    padding: 0 1.8rem;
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
    gap: 0.45rem;
    height: 100%;
  }

  .form-select {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .form-select > label {
    font-size: 1.2rem;
    font-weight: 550;
  }

  .form-select > span {
    font-size: 0.9rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .separator {
    border: 1px solid var(--black);
    width: 100%;
  }

  .otp-container {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    gap: 0.5rem;
  }

  .otp-container > label {
    font-size: 1.2rem;
    font-weight: 500;
  }

  .otp-input {
    display: flex;
    flex-direction: row;
    justify-content: center;
    align-items: center;
    border-radius: 12px;
    border: 2px solid var(--white);
  }

  .otp-input > button {
    background-color: transparent;
    border: none;
    color: var(--white);
    padding: 0 1rem;
    transition: all;
    transition-duration: 200ms;
    display: flex;
    justify-content: center;
    align-items: center;
    height: 100%;
  }

  .otp-input > button:hover {
    cursor: pointer;
    background-color: rgba(0, 0, 0, 0.4);
  }

  .otp-input > input {
    font-size: 1.2rem;
    padding: 0.5rem;
    width: 100%;
    border-radius: 12px 0 0 12px;
    border: none;
    border-right: 2px solid var(--white);
  }

  .otp-input > input:focus {
    outline: none;
  }

  .google-button {
    font-size: 1.2rem;
    background-color: #fff;
    border-radius: 12px;
    border: 4px solid #f0f0f0;
    padding: 0.4rem 0.5rem;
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

  .image-upload-wrapper {
    display: flex;
    flex-direction: column;
    gap: 2rem;
    max-width: 600px;
    margin: 0 auto;
  }

  .image-upload-block {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    align-items: center;
  }

  .back-button {
    background-color: transparent;
    border: none;
    color: var(--white);
    padding: 0.5rem 1rem;
    transition: all;
    transition-duration: 200ms;
    display: flex;
    justify-content: center;
    align-items: center;
    position: absolute;
    top: 2rem;
    left: 0.5rem;
  }
</style>
