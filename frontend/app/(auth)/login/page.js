"use client"; // mark run on the client
import { useState } from "react"; //capture form values
import { useRouter } from "next/navigation";
import styles from "./styles.module.css";
import Link from "next/link";
import { loginUser } from "@/lib/auth";

export default function LoginPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [status, setStatus] = useState({ message: "", isError: false });
  const [isSubmitting, setIsSubmitting] = useState(false);
  const router = useRouter();

  async function handleSubmit(event) {
    event.preventDefault();

    if (password.trim().length < 8) {
      setStatus({
        message: "Password must be atleast 8 characters.",
        isError: true,
      });
      return;
    }

    setIsSubmitting(true);

    // console.log({ email, password });
    setStatus({
      message: "Attempting to sign you in...",
      isError: false,
    });

    try {
      const user = await loginUser({
        email: email.trim(),
        password: password.trim(),
      });

      console.log("Login successful:", user);

      setStatus({
        message: "Signed in! Redirect coming soon.",
        isError: false,
      });

      router.push("/");
    } catch (error) {
      setStatus({ message: error.message || "Login failed", isError: true });
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <main className={styles.wrapper}>
      <h1 className={styles.heading}>Login</h1>
      <form className={styles.form} onSubmit={handleSubmit}>
        <div className={styles.field}>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            name="email"
            type="email"
            required
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            placeholder="JohnDoe@mail.com"
          />
        </div>
        <div className={styles.field}>
          <label htmlFor="password">Password</label>
          <input
            id="password"
            name="password"
            type="password"
            required
            value={password}
            onChange={(event) => setPassword(event.target.value)}
          />
        </div>
        {status.message && (
          <p
            className={status.isError ? styles.statusError : styles.statusInfo}
          >
            {status.message}
          </p>
        )}
        <button className={styles.button} type="submit" disabled={isSubmitting}>
          {isSubmitting ? "Signing in..." : "Sign in"}
        </button>
        <p className={styles.helperText}>
          Dont have an account? <Link href="/register">Create one</Link>
        </p>
      </form>
    </main>
  );
}
