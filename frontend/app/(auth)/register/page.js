"use client";

import styles from "./styles.module.css";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { registerUser } from "@/lib/auth";

export default function RegisterPage() {
  const [formData, setFormData] = useState({
    firstName: "",
    lastName: "",
    email: "",
    password: "",
    dob: "",
    avatar: "",
    nickname: "",
    about: "",
  });

  const [status, setStatus] = useState({ message: "", isError: false });
  const [isSubmitting, setIsSubmitting] = useState(false);
  const router = useRouter();

  function handleChange(event) {
    const { name, value } = event.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  }

  async function handleSubmit(event) {
    event.preventDefault();
    setStatus({ message: "", isError: false });

    if (formData.password.trim().length < 8) {
      setStatus({
        message: "Password must be atleast 8 characters.",
        isError: true,
      });
      return;
    }

    if (!formData.dob) {
      setStatus({
        message: "Date of birth is required.",
        isError: true,
      });
      return;
    }

    const birthDate = new Date(formData.dob);
    if (Number.isNaN(birthDate.getTime())) {
      setStatus({
        message: "Please provide a valid date of birth.",
        isError: true,
      });
      return;
    }

    const now = new Date();
    if (birthDate > now) {
      setStatus({
        message: "Date of birth cannot be in the future.",
        isError: true,
      });
      return;
    }

    const MIN_AGE = 13;
    const minBirthDate = new Date(now);
    minBirthDate.setFullYear(minBirthDate.getFullYear() - MIN_AGE);
    if (birthDate > minBirthDate) {
      setStatus({
        message: `You must be at least ${MIN_AGE} years old to create an account.`,
        isError: true,
      });
      return;
    }

    setIsSubmitting(true);

    setStatus({
      message: "Creating your account...",
      isError: false,
    });

    const payload = {
      firstName: formData.firstName.trim(),
      lastName: formData.lastName.trim(),
      email: formData.email.trim().toLowerCase(),
      password: formData.password.trim(),
      dateOfBirth: formData.dob,
      profilePublic: true,
    };

    const avatar = formData.avatar.trim();
    const nickname = formData.nickname.trim();
    const about = formData.about.trim();

    if (avatar) {
      payload.avatarUrl = avatar;
    }
    if (nickname) {
      payload.nickname = nickname;
    }
    if (about) {
      payload.about = about;
    }

    try {
      await registerUser(payload);
      setStatus({
        message: "Account created! Redirecting to login...",
        isError: false,
      });
      router.push("/login");
    } catch (error) {
      setStatus({
        message: error.message || "Registration failed",
        isError: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <main className={styles.wrapper}>
      <h1 className={styles.heading}>Create Account</h1>
      <form className={styles.form} onSubmit={handleSubmit}>
        <div className={styles.field}>
          <label htmlFor="firstName">First Name</label>
          <input
            id="firstName"
            name="firstName"
            type="text"
            required
            placeholder="John"
            value={formData.firstName}
            onChange={handleChange}
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="lastName">Last Name</label>
          <input
            id="lastName"
            name="lastName"
            type="text"
            required
            placeholder="Doe"
            value={formData.lastName}
            onChange={handleChange}
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            name="email"
            type="email"
            required
            placeholder="JohnDoe@mail.com"
            value={formData.email}
            onChange={handleChange}
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="password">Password</label>
          <input
            id="password"
            name="password"
            type="password"
            required
            value={formData.password}
            onChange={handleChange}
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="dob">Date of Birth</label>
          <input
            id="dob"
            name="dob"
            type="date"
            required
            value={formData.dob}
            onChange={handleChange}
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="avatar">Avatar URL (optional)</label>
          <input
            id="avatar"
            name="avatar"
            type="url"
            placeholder="https://..."
            value={formData.avatar}
            onChange={handleChange}
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="nickname">Nickname (optional)</label>
          <input
            id="nickname"
            name="nickname"
            type="text"
            placeholder="j-dawg123"
            value={formData.nickname}
            onChange={handleChange}
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="about">About Me (optional)</label>
          <textarea
            id="about"
            name="about"
            rows="3"
            placeholder="What are your personal hobbies/interests?"
            value={formData.about}
            onChange={handleChange}
          />
        </div>

        {status.message && (
          <p
            className={status.isError ? styles.statusError : styles.statusInfo}
          >
            {status.message}
          </p>
        )}

        <div className={styles.buttonRow}>
          <button
            className={styles.button}
            type="submit"
            disabled={isSubmitting}
          >
            {isSubmitting ? "Creating account..." : "Sign up"}
          </button>
        </div>
        <p className={styles.helperText}>
          Dont have an account? <Link href="/login">Login</Link>
        </p>
      </form>
    </main>
  );
}
