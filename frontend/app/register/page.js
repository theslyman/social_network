"use client";

import styles from "./styles.module.css";
import Link from "next/link";
import { useState } from "react";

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

  function handleChange(event) {
    const { name, value } = event.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  }

  function handleSubmit(event) {
    event.preventDefault();
    setStatus({ message: "", isError: false });

    if (formData.password.trim().length < 8) {
      setStatus({
        message: "Password must be atleast 8 characters.",
        isError: true,
      });
      return;
    }

    setIsSubmitting(true);

    setStatus({
      message: "Creating your account...",
      isError: false,
    });
    console.log("Register submit", formData);

    // Right now setIsSubmitting(true) and setIsSubmitting(false) run back-to-back
    // in the real flow we’d keep it true while waiting for the backend response, then flip it to false when the API call returns
    setIsSubmitting(false);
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
          <p className={status.isError ? styles.statusError : styles.statusInfo}>
            {status.message}
          </p>
        )}

        <div className={styles.buttonRow}>
          <button className={styles.button} type="submit" disabled={isSubmitting}>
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
